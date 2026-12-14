package servidor

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"correos-integrador/app-go/internal/modelos"
)

// Fake de FastAPI para probar Go de forma independiente en Fase 4.
func fakeAuth() *httptest.Server {
	var mu sync.Mutex
	users := map[string]string{"usuario1": "employee", "usuario2": "employee", "tercero": "employee", "admin1": "admin"}
	passwords := map[string]string{"usuario1": "correcta", "usuario2": "correcta", "tercero": "correcta", "admin1": "correcta"}
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/auth/login" && r.Method == http.MethodPost {
			var v modelos.LoginRequest
			_ = json.NewDecoder(r.Body).Decode(&v)
			if _, exists := users[v.Username]; !exists || v.Password != passwords[v.Username] {
				w.WriteHeader(401)
				return
			}
			fmt.Fprintf(w, `{"access_token":"token-%s"}`, v.Username)
			return
		}
		token := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		if !strings.HasPrefix(token, "token-") { w.WriteHeader(401); return }
		user := strings.TrimPrefix(token, "token-")
		role, knownUser := users[user]
		if !knownUser { w.WriteHeader(401); return }
		if r.URL.Path == "/auth/validate" {
			fmt.Fprintf(w, `{"username":"%s","role":"%s"}`, user, role)
			return
		}
		if r.URL.Path == "/auth/logout" && r.Method == http.MethodPost {
			_, _ = w.Write([]byte(`{"message":"Sesión revocada"}`))
			return
		}
		if r.URL.Path == "/admin/users" {
			if role != "admin" { w.WriteHeader(403); return }
			if r.Method == http.MethodGet {
				values := make([]modelos.UserInfo, 0, len(users))
				for name, userRole := range users { values = append(values, modelos.UserInfo{Username: name, Role: userRole}) }
				_ = json.NewEncoder(w).Encode(map[string]any{"users": values})
				return
			}
			if r.Method == http.MethodPost {
				var body modelos.LoginRequest
				_ = json.NewDecoder(r.Body).Decode(&body)
				if _, exists := users[body.Username]; exists { w.WriteHeader(409); return }
				if len(body.Password) < 12 { w.WriteHeader(400); return }
				users[body.Username] = "employee"
				passwords[body.Username] = body.Password
				w.WriteHeader(201)
				return
			}
		}
		if strings.HasPrefix(r.URL.Path, "/users/") && strings.HasSuffix(r.URL.Path, "/exists") {
			dest := strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, "/users/"), "/exists")
			_, exists := users[dest]
			fmt.Fprintf(w, `{"exists":%t}`, exists)
			return
		}
		w.WriteHeader(404)
	}))
}

func TestAdminPermissionsAndRegistration(t *testing.T) {
	auth := fakeAuth()
	defer auth.Close()
	dir := t.TempDir()
	storage, err := NewStorage(filepath.Join(dir, "messages.json"))
	if err != nil { t.Fatal(err) }
	h := NewMailServer(storage, NewAuthClient(auth.URL), NewActivityLog(filepath.Join(dir, "activity.jsonl"))).Handlers
	employeeToken := login(t, h, "usuario1")
	adminToken := login(t, h, "admin1")
	person := modelos.LoginRequest{Username: "nuevo", Password: "contra-segura-123"}
	if r := call(t, h, "POST", "/api/admin/users", employeeToken, person); r.Code != 403 {
		t.Fatalf("un empleado pudo registrar a otra persona, HTTP %d", r.Code)
	}
	if r := call(t, h, "GET", "/api/admin/users", employeeToken, nil); r.Code != 403 {
		t.Fatalf("un empleado pudo listar usuarios, HTTP %d", r.Code)
	}
	if r := call(t, h, "GET", "/api/admin/activity", employeeToken, nil); r.Code != 403 {
		t.Fatalf("un empleado accedió a auditoría, HTTP %d", r.Code)
	}
	if r := call(t, h, "POST", "/api/admin/users", adminToken, modelos.LoginRequest{Username: "corto", Password: "1234567890"}); r.Code != 400 {
		t.Fatalf("una contraseña de menos de 12 caracteres fue aceptada: %d", r.Code)
	}
	if r := call(t, h, "POST", "/api/admin/users", adminToken, person); r.Code != 201 {
		t.Fatalf("registro administrador falló: %d %s", r.Code, r.Body.String())
	}
	if r := call(t, h, "POST", "/api/admin/users", adminToken, person); r.Code != 409 {
		t.Fatalf("registro duplicado no fue rechazado: %d", r.Code)
	}
	if r := call(t, h, "GET", "/api/admin/users", adminToken, nil); r.Code != 200 || !strings.Contains(r.Body.String(), "nuevo") {
		t.Fatalf("lista administrativa incorrecta: %d %s", r.Code, r.Body.String())
	}
	if r := call(t, h, "GET", "/api/admin/activity", adminToken, nil); r.Code != 200 || !strings.Contains(r.Body.String(), `"origin"`) || !strings.Contains(r.Body.String(), `"metrics"`) {
		t.Fatalf("auditoría administrativa incorrecta: %d %s", r.Code, r.Body.String())
	}
	response := call(t, h, "POST", "/api/login", "", person)
	if response.Code != 200 { t.Fatalf("la nueva cuenta no pudo iniciar sesión: %d", response.Code) }
	var credentials modelos.LoginResponse
	if err := json.Unmarshal(response.Body.Bytes(), &credentials); err != nil { t.Fatal(err) }
	newToken := credentials.Token
	if r := call(t, h, "POST", "/api/messages", newToken, modelos.SendRequest{Receiver: "usuario1", Subject: "Hola", Body: "Cuenta nueva activa"}); r.Code != 201 {
		t.Fatalf("la cuenta nueva no pudo enviar: %d %s", r.Code, r.Body.String())
	}
}

func TestSessionTimeout(t *testing.T) {
	auth := fakeAuth()
	defer auth.Close()
	dir := t.TempDir()
	storage, err := NewStorage(filepath.Join(dir, "messages.json"))
	if err != nil { t.Fatal(err) }
	h := NewMailServer(storage, NewAuthClient(auth.URL), NewActivityLog(filepath.Join(dir, "activity.jsonl"))).Handlers
	token := login(t, h, "usuario1")
	h.sessions.mu.Lock()
	sess := h.sessions.sessions[token]
	sess.LastActivity = time.Now().Add(-31 * time.Minute)
	h.sessions.sessions[token] = sess
	h.sessions.mu.Unlock()
	if r := call(t, h, "GET", "/api/inbox", token, nil); r.Code != 401 {
		t.Fatalf("una sesión con 31 minutos de inactividad debería caducar, HTTP %d", r.Code)
	}
}

func call(t *testing.T, handler http.Handler, method, path, token string, body any) *httptest.ResponseRecorder {
	t.Helper()
	var data []byte
	if body != nil { data, _ = json.Marshal(body) }
	req := httptest.NewRequest(method, path, bytes.NewReader(data))
	if token != "" { req.Header.Set("Authorization", "Bearer "+token) }
	res := httptest.NewRecorder()
	handler.ServeHTTP(res, req)
	return res
}

func login(t *testing.T, handler http.Handler, user string) string {
	t.Helper()
	res := call(t, handler, "POST", "/api/login", "", modelos.LoginRequest{Username: user, Password: "correcta"})
	if res.Code != 200 { t.Fatalf("login %s: %d %s", user, res.Code, res.Body.String()) }
	var value modelos.LoginResponse
	if err := json.Unmarshal(res.Body.Bytes(), &value); err != nil { t.Fatal(err) }
	return value.Token
}

func TestCorreosIntegrados(t *testing.T) {
	auth := fakeAuth()
	defer auth.Close()
	dir := t.TempDir()
	path := filepath.Join(dir, "messages.json")
	logs := filepath.Join(dir, "activity.jsonl")
	storage, err := NewStorage(path)
	if err != nil { t.Fatal(err) }
	server := NewMailServer(storage, NewAuthClient(auth.URL), NewActivityLog(logs))
	h := server.Handlers
	if r := call(t, h, "GET", "/api/inbox", "", nil); r.Code != 401 { t.Fatalf("sin sesión: %d", r.Code) }
	if r := call(t, h, "GET", "/api/inbox", "inventado", nil); r.Code != 401 { t.Fatalf("token inventado: %d", r.Code) }
	if r := call(t, h, "POST", "/api/login", "", modelos.LoginRequest{Username: "usuario1", Password: "mala"}); r.Code != 401 { t.Fatalf("contraseña mala: %d", r.Code) }
	token1 := login(t, h, "usuario1")
	token2 := login(t, h, "usuario2")
	if r := call(t, h, "GET", "/api/recipients/usuario2/exists", "", nil); r.Code != 401 { t.Fatalf("consulta de destinatario sin sesión: %d", r.Code) }
	if r := call(t, h, "GET", "/api/recipients/usuario2/exists", token1, nil); r.Code != 200 || !strings.Contains(r.Body.String(), `"exists":true`) { t.Fatalf("destinatario válido no reconocido: %d %s", r.Code, r.Body.String()) }
	if r := call(t, h, "GET", "/api/recipients/inexistente/exists", token1, nil); r.Code != 200 || !strings.Contains(r.Body.String(), `"exists":false`) { t.Fatalf("destinatario inexistente mal validado: %d %s", r.Code, r.Body.String()) }
	if r := call(t, h, "GET", "/api/recipients/usuario%4010/exists", token1, nil); r.Code != 400 { t.Fatalf("destinatario mal formado aceptado: %d", r.Code) }
	bad := modelos.SendRequest{Receiver: "fantasma", Subject: "Hola", Body: "Texto"}
	if r := call(t, h, "POST", "/api/messages", token1, bad); r.Code != 400 { t.Fatalf("destinatario inexistente: %d", r.Code) }
	bad.Receiver, bad.Subject = "usuario2", ""
	if r := call(t, h, "POST", "/api/messages", token1, bad); r.Code != 400 { t.Fatalf("sin asunto: %d", r.Code) }
	bad.Subject = "<script>alert(1)</script>"
	if r := call(t, h, "POST", "/api/messages", token1, bad); r.Code != 400 { t.Fatalf("no rechazó script en asunto: %d", r.Code) }
	bad.Subject = "' OR 1=1 --"
	if r := call(t, h, "POST", "/api/messages", token1, bad); r.Code != 400 { t.Fatalf("no rechazó patrón de inyección: %d", r.Code) }
	msg := modelos.SendRequest{Receiver: "usuario2", Subject: "Reunión", Body: "Nos vemos mañana"}
	res := call(t, h, "POST", "/api/messages", token1, msg)
	if res.Code != 201 { t.Fatalf("envío: %d %s", res.Code, res.Body.String()) }
	var created modelos.Message
	if err := json.Unmarshal(res.Body.Bytes(), &created); err != nil { t.Fatal(err) }
	if created.Sender != "usuario1" || created.Receiver != "usuario2" { t.Fatal("remitente o destinatario incorrecto") }
	res = call(t, h, "GET", "/api/inbox", token2, nil)
	var inbox []modelos.Message
	if err := json.Unmarshal(res.Body.Bytes(), &inbox); err != nil || len(inbox) != 1 { t.Fatal("bandeja vacía:", res.Body.String(), err) }
	if r := call(t, h, "GET", "/api/messages/"+created.ID, token1, nil); r.Code != 200 { t.Fatal("remitente no puede consultar enviado") }
	if r := call(t, h, "GET", "/api/messages/"+created.ID, "token-tercero", nil); r.Code != 401 { t.Fatalf("tercero no inició sesión: %d", r.Code) }
	token3 := login(t, h, "tercero")
	if r := call(t, h, "GET", "/api/messages/"+created.ID, token3, nil); r.Code != 404 { t.Fatalf("tercero leyó correo ajeno: %d", r.Code) }
	if r := call(t, h, "DELETE", "/api/messages/"+created.ID, token3, nil); r.Code != 404 { t.Fatalf("tercero eliminó correo ajeno: %d", r.Code) }
	res = call(t, h, "GET", "/api/messages/"+created.ID, token2, nil)
	var read modelos.Message
	_ = json.Unmarshal(res.Body.Bytes(), &read)
	if res.Code != 200 || !read.Read { t.Fatal("lectura no marcó leído") }
	if r := call(t, h, "DELETE", "/api/messages/"+created.ID, token1, nil); r.Code != 200 { t.Fatal("borrado del remitente") }
	res = call(t, h, "GET", "/api/inbox", token2, nil)
	_ = json.Unmarshal(res.Body.Bytes(), &inbox)
	if len(inbox) != 1 { t.Fatal("eliminar de enviados borró la bandeja ajena") }
	if r := call(t, h, "GET", "/api/sent", token1, nil); !strings.Contains(r.Body.String(), "[]") { t.Fatal("enviados no quedó vacío") }
	// Simulación de reinicio del servidor.
	reloaded, err := NewStorage(path)
	if err != nil { t.Fatal(err) }
	all, err := reloaded.Load()
	if err != nil || len(all) != 1 || all[0].ID != created.ID { t.Fatal("persistencia falló", err) }
	if r := call(t, h, "DELETE", "/api/messages/"+created.ID, token2, nil); r.Code != 200 { t.Fatal("borrado del destinatario") }
	if r := call(t, h, "DELETE", "/api/messages/"+created.ID, token2, nil); r.Code != 404 { t.Fatal("borrado repetido no fue rechazado") }
	if r := call(t, h, "POST", "/api/logout", token2, nil); r.Code != 200 { t.Fatal("logout falló") }
	if r := call(t, h, "GET", "/api/inbox", token2, nil); r.Code != 401 { t.Fatal("logout no invalidó token local") }
	logData, err := os.ReadFile(logs)
	if err != nil || !strings.Contains(string(logData), "duration_ms") { t.Fatal("sin registro de actividad", err) }
	if strings.Contains(string(logData), "mala") || strings.Contains(string(logData), "correcta") { t.Fatal("se registraron contraseñas") }
}
