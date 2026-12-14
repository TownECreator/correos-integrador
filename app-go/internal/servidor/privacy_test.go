package servidor

import (
	"correos-integrador/app-go/internal/modelos"
	"encoding/json"
	"net/http"
	"path/filepath"
	"testing"
)

func TestMessagePrivacyCP13(t *testing.T) {
	auth := fakeAuth()
	defer auth.Close()
	dir := t.TempDir()
	storage, err := NewStorage(filepath.Join(dir, "messages.json"))
	if err != nil {
		t.Fatal(err)
	}
	activity := NewActivityLog(filepath.Join(dir, "activity.jsonl"))
	h := NewMailServer(storage, NewAuthClient(auth.URL), activity).Handlers
	owner := login(t, h, "usuario1")
	recipient := login(t, h, "usuario2")
	other := login(t, h, "tercero")
	created := call(t, h, "POST", "/api/messages", owner, modelos.SendRequest{Receiver: "usuario2", Subject: "Prueba", Body: "Contenido privado"})
	var msg modelos.Message
	if created.Code != 201 {
		t.Fatalf("envío: %d", created.Code)
	}
	if err := json.Unmarshal(created.Body.Bytes(), &msg); err != nil || msg.ID == "" {
		t.Fatal("mensaje inválido", err)
	}
	for _, method := range []string{http.MethodGet, http.MethodDelete} {
		missing := call(t, h, method, "/api/messages/9999", other, nil)
		foreign := call(t, h, method, "/api/messages/"+msg.ID, other, nil)
		if missing.Code != 404 || foreign.Code != 404 || missing.Body.String() != foreign.Body.String() || missing.Body.String() != "{\"error\":\"Mensaje no encontrado\"}\n" {
			t.Fatalf("%s: las respuestas no coinciden: %d %q / %d %q", method, missing.Code, missing.Body.String(), foreign.Code, foreign.Body.String())
		}
		t.Logf("%s: correo inexistente y ajeno devuelven HTTP 404 y Mensaje no encontrado", method)
	}
	report, err := activity.Report()
	if err != nil {
		t.Fatal(err)
	}
	for _, method := range []string{http.MethodGet, http.MethodDelete} {
		causes := map[string]bool{}
		for _, entry := range report.Events {
			if entry.Username == "tercero" && entry.Action == method+" /api/messages/{id}" && entry.StatusCode == 404 {
				causes[entry.Result] = true
			}
		}
		if !causes["error: acceso denegado"] || !causes["error: mensaje no encontrado"] {
			t.Fatalf("%s: auditoría no distingue las causas: %v", method, causes)
		}
	}
	all, err := storage.Load()
	if err != nil || len(all) != 1 || all[0].Read || all[0].DeletedBySender || all[0].DeletedByReceiver {
		t.Fatal("los intentos rechazados alteraron el correo", err)
	}
	if r := call(t, h, "GET", "/api/messages/"+msg.ID, recipient, nil); r.Code != 200 {
		t.Fatal("el destinatario autorizado no puede leer", r.Code)
	}
	if r := call(t, h, "GET", "/api/admin/users", other, nil); r.Code != 403 {
		t.Fatal("el rechazo administrativo debe conservar HTTP 403", r.Code)
	}
	t.Log("Auditoría distingue las causas; correo intacto y acceso legítimo permitido")
}
