package servidor

import (
	"bytes"
	"log"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestRecoverHTTP(t *testing.T) {
	var logs bytes.Buffer
	previous := log.Writer()
	log.SetOutput(&logs)
	defer log.SetOutput(previous)
	mux := http.NewServeMux()
	// Only in tests: never expose a panic endpoint in the real application.
	mux.HandleFunc("/test-panic", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Length", "999")
		w.Header().Set("X-Private", "dato-ficticio")
		panic("secreto-ficticio-de-prueba")
	})
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 200, map[string]string{"status": "ok"})
	})
	server := httptest.NewServer(RecoverHTTP(mux))
	defer server.Close()
	res, err := server.Client().Get(server.URL + "/test-panic")
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	var body bytes.Buffer
	if _, err := body.ReadFrom(res.Body); err != nil {
		t.Fatal(err)
	}
	if res.StatusCode != 500 || !strings.Contains(body.String(), `"error"`) || res.Header.Get("X-Private") != "" {
		t.Fatalf("Respuesta inesperada: HTTP %d %s", res.StatusCode, body.String())
	}
	if strings.Contains(body.String(), "secreto-ficticio") || strings.Contains(logs.String(), "secreto-ficticio") || !strings.Contains(logs.String(), "Pánico recuperado") {
		t.Fatal("Registro o respuesta de recuperación incorrectos")
	}
	res2, err := server.Client().Get(server.URL + "/health")
	if err != nil {
		t.Fatal(err)
	}
	defer res2.Body.Close()
	if res2.StatusCode != 200 {
		t.Fatalf("Servidor no disponible: %d", res2.StatusCode)
	}
	t.Log("Pánico controlado: HTTP 500; /health posterior: HTTP 200; sin datos sensibles")
}

func TestRecoverHTTPAfterResponseStarted(t *testing.T) {
	h := RecoverHTTP(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("respuesta parcial"))
		panic("fallo ficticio")
	}))
	w := httptest.NewRecorder()
	defer func() {
		if recover() != http.ErrAbortHandler {
			t.Fatal("La respuesta parcial debe abortarse")
		}
		if w.Code != 200 || w.Body.String() != "respuesta parcial" {
			t.Fatal("Se alteró la respuesta ya iniciada")
		}
		t.Log("Respuesta parcial abortada sin añadir un segundo estado HTTP")
	}()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/", nil))
}

func TestRecoverAPIAudit(t *testing.T) {
	auth := fakeAuth()
	defer auth.Close()
	dir := t.TempDir()
	storage, err := NewStorage(filepath.Join(dir, "messages.json"))
	if err != nil {
		t.Fatal(err)
	}
	activity := NewActivityLog(filepath.Join(dir, "activity.jsonl"))
	h := NewMailServer(storage, NewAuthClient(auth.URL), activity).Handlers
	token := login(t, h, "usuario1")
	// Simulated internal fault, confined to this test instance.
	accounts := h.accounts
	h.accounts = nil
	res := call(t, h, "GET", "/api/inbox", token, nil)
	h.accounts = accounts
	if res.Code != 500 {
		t.Fatalf("Esperado HTTP 500, recibido %d", res.Code)
	}
	if res := call(t, h, "GET", "/api/inbox", token, nil); res.Code != 200 {
		t.Fatalf("Buzón posterior: %d", res.Code)
	}
	report, err := activity.Report()
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range report.Events {
		if e.StatusCode == 500 && e.Result == "error" && e.Username == "usuario1" {
			t.Log("Incidente registrado en auditoría; buzón disponible después del fallo")
			return
		}
	}
	t.Fatal("Falta registro de auditoría del incidente")
}

func TestRunSafelyGoroutine(t *testing.T) {
	results := make(chan bool, 2)
	go func() { results <- RunSafely(func() { panic("fallo concurrente ficticio") }) }()
	select {
	case ok := <-results:
		if ok {
			t.Fatal("No se detectó el pánico")
		}
	case <-time.After(3 * time.Second):
		t.Fatal("La goroutine no terminó")
	}
	go func() { results <- RunSafely(func() {}) }()
	select {
	case ok := <-results:
		if !ok {
			t.Fatal("La tarea sana falló")
		}
	case <-time.After(3 * time.Second):
		t.Fatal("La tarea sana no terminó")
	}
	t.Log("Pánico recuperado dentro de su goroutine; otra tarea terminó normalmente")
}
