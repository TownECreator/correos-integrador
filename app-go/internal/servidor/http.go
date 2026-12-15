package servidor

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net"
	"net/http"
	"strings"
	"time"

	"correos-integrador/app-go/internal/modelos"
)

type MailServer struct {
	Handlers *HTTPHandlers
}

func NewMailServer(storage *Storage, auth *AuthClient, activity *ActivityLog) *MailServer {
	return &MailServer{Handlers: &HTTPHandlers{
		sessions: NewSessionManager(auth), accounts: NewAccountManager(storage, auth), auth: auth, log: activity,
	}}
}

type HTTPHandlers struct {
	sessions *SessionManager
	accounts *AccountManager
	auth     *AuthClient
	log      *ActivityLog
}

type auditKey struct{}
type auditContext struct {
	username string
	result   string
}

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(code int) { w.status = code; w.ResponseWriter.WriteHeader(code) }
func (w *statusWriter) Write(p []byte) (int, error) {
	if w.status == 0 {
		w.WriteHeader(http.StatusOK)
	}
	return w.ResponseWriter.Write(p)
}

func (h *HTTPHandlers) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	audit := &auditContext{username: "sin sesión"}
	r = r.WithContext(context.WithValue(r.Context(), auditKey{}, audit))
	wrapper := &statusWriter{ResponseWriter: w}
	start := time.Now()
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("POST /api/login", h.HandleLogin)
	mux.HandleFunc("POST /api/logout", h.HandleLogout)
	mux.HandleFunc("POST /api/messages", h.HandleSend)
	mux.HandleFunc("GET /api/inbox", h.HandleInbox)
	mux.HandleFunc("GET /api/sent", h.HandleSent)
	mux.HandleFunc("GET /api/recipients/{username}/exists", h.HandleRecipientExists)
	mux.HandleFunc("GET /api/admin/users", h.HandleAdminList)
	mux.HandleFunc("POST /api/admin/users", h.HandleAdminRegister)
	mux.HandleFunc("DELETE /api/admin/users/{username}", h.HandleAdminDelete)
	mux.HandleFunc("GET /api/admin/activity", h.HandleAdminActivity)
	mux.HandleFunc("GET /api/messages/{id}", h.HandleRead)
	mux.HandleFunc("DELETE /api/messages/{id}", h.HandleDelete)
	RecoverHTTP(mux).ServeHTTP(wrapper, r)
	if strings.HasPrefix(r.URL.Path, "/api/") {
		result := "ok"
		if wrapper.status >= 400 {
			result = "error"
		}
		if audit.result != "" && wrapper.status == http.StatusNotFound {
			result = audit.result
		}
		// No se registra ni el token ni el cuerpo de la petición.
		origin := r.RemoteAddr
		if host, _, err := net.SplitHostPort(origin); err == nil {
			origin = host
		}
		code := wrapper.status
		if code == 0 {
			code = http.StatusOK
		}
		entry := modelos.LogEntry{Date: start.UTC(), Username: audit.username,
			Origin: origin, Action: r.Method + " " + routeForLog(r.URL.Path), Result: result,
			StatusCode: code, DurationMS: time.Since(start).Milliseconds()}
		if err := h.log.Record(entry); err != nil {
			log.Printf("Error escribiendo auditoría: %v", err)
		}
	}
}

func routeForLog(path string) string {
	if strings.HasPrefix(path, "/api/messages/") {
		return "/api/messages/{id}"
	}
	return path
}

func (h *HTTPHandlers) authorized(w http.ResponseWriter, r *http.Request) (string, bool) {
	parts := strings.Fields(r.Header.Get("Authorization"))
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
		writeError(w, ErrUnauthorized)
		return "", false
	}
	user, err := h.sessions.ValidateSession(r.Context(), parts[1])
	if err != nil {
		writeError(w, err)
		return "", false
	}
	r.Context().Value(auditKey{}).(*auditContext).username = user
	return user, true
}

func decodeJSON(w http.ResponseWriter, r *http.Request, value any) error {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(value); err != nil {
		return ErrInvalidData
	}
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		return ErrInvalidData
	}
	return nil
}

func writeJSON(w http.ResponseWriter, code int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(value)
}

func writeError(w http.ResponseWriter, err error) {
	code, message := http.StatusInternalServerError, "error interno del servidor"
	switch {
	case errors.Is(err, ErrInvalidData):
		code, message = 400, err.Error()
	case errors.Is(err, ErrInvalidUserData):
		code, message = 400, err.Error()
	case errors.Is(err, ErrInvalidLogin):
		code, message = 401, err.Error()
	case errors.Is(err, ErrLoginLocked):
		code, message = 429, err.Error()
	case errors.Is(err, ErrUnauthorized):
		code, message = 401, err.Error()
	case errors.Is(err, ErrAuthUnavailable):
		code, message = 503, err.Error()
	case errors.Is(err, ErrNotFound), errors.Is(err, ErrAccessDenied):
		code, message = http.StatusNotFound, "Mensaje no encontrado"
	case errors.Is(err, ErrAccountNotFound):
		code, message = 404, err.Error()

	case errors.Is(err, ErrAccountProtected):
		code, message = 403, err.Error()
	case errors.Is(err, ErrForbidden):
		code, message = 403, err.Error()
	case errors.Is(err, ErrUserExists):
		code, message = 409, err.Error()
	case err != nil && err.Error() == "destinatario no existe":
		code, message = 400, err.Error()
	}
	writeJSON(w, code, map[string]string{"error": message})
}

func (h *HTTPHandlers) HandleLogin(w http.ResponseWriter, r *http.Request) {
	var input modelos.LoginRequest
	if err := decodeJSON(w, r, &input); err != nil {
		writeError(w, err)
		return
	}
	user := strings.ToLower(strings.TrimSpace(input.Username))
	if !validUser(user) || input.Password == "" {
		writeError(w, ErrInvalidLogin)
		return
	}
	r.Context().Value(auditKey{}).(*auditContext).username = user
	// El servidor solo pasa las credenciales a FastAPI; jamás las persiste.
	token, err := h.sessions.CreateSession(r.Context(), user, input.Password)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, 200, modelos.LoginResponse{Token: token, Username: user, Role: h.sessions.SessionRole(token)})
}

func (h *HTTPHandlers) HandleLogout(w http.ResponseWriter, r *http.Request) {
	if _, ok := h.authorized(w, r); !ok {
		return
	}
	parts := strings.Fields(r.Header.Get("Authorization"))
	err := h.auth.RevokeToken(r.Context(), parts[1])
	h.sessions.ExpireSession(parts[1])
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, 200, map[string]string{"message": "sesión cerrada"})
}

func (h *HTTPHandlers) HandleSend(w http.ResponseWriter, r *http.Request) {
	user, ok := h.authorized(w, r)
	if !ok {
		return
	}
	var input modelos.SendRequest
	if err := decodeJSON(w, r, &input); err != nil {
		writeError(w, err)
		return
	}
	token := strings.Fields(r.Header.Get("Authorization"))[1]
	msg, err := h.accounts.RouteMessage(r.Context(), token, user, input)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, msg)
}

// HandleRecipientExists permite validar un destinatario antes de redactar.
// Solo responde a sesiones autenticadas y no expone credenciales ni roles.
func (h *HTTPHandlers) HandleRecipientExists(w http.ResponseWriter, r *http.Request) {
	if _, ok := h.authorized(w, r); !ok {
		return
	}
	username := strings.ToLower(strings.TrimSpace(r.PathValue("username")))
	if !validUser(username) {
		writeError(w, ErrInvalidUserData)
		return
	}
	token := strings.Fields(r.Header.Get("Authorization"))[1]
	exists, err := h.auth.UserExists(r.Context(), token, username)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"exists": exists})
}

func (h *HTTPHandlers) HandleInbox(w http.ResponseWriter, r *http.Request) {
	user, ok := h.authorized(w, r)
	if !ok {
		return
	}
	messages, err := h.accounts.FetchInbox(user)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, 200, messages)
}

func (h *HTTPHandlers) HandleSent(w http.ResponseWriter, r *http.Request) {
	user, ok := h.authorized(w, r)
	if !ok {
		return
	}
	messages, err := h.accounts.FetchSent(user)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, 200, messages)
}

// writeMessageError oculta la existencia del correo al cliente, pero conserva
// la causa real en la auditoría administrativa, sin registrar el ID ni el contenido.
func writeMessageError(w http.ResponseWriter, r *http.Request, err error) {
	if audit, ok := r.Context().Value(auditKey{}).(*auditContext); ok {
		switch {
		case errors.Is(err, ErrAccessDenied):
			audit.result = "error: acceso denegado"
		case errors.Is(err, ErrNotFound):
			audit.result = "error: mensaje no encontrado"
		}
	}
	writeError(w, err)
}

func (h *HTTPHandlers) HandleRead(w http.ResponseWriter, r *http.Request) {
	user, ok := h.authorized(w, r)
	if !ok {
		return
	}
	msg, err := h.accounts.ReadMessage(user, r.PathValue("id"))
	if err != nil {
		writeMessageError(w, r, err)
		return
	}
	writeJSON(w, 200, msg)
}

func (h *HTTPHandlers) HandleDelete(w http.ResponseWriter, r *http.Request) {
	user, ok := h.authorized(w, r)
	if !ok {
		return
	}
	if err := h.accounts.DeleteMsg(user, r.PathValue("id")); err != nil {
		writeMessageError(w, r, err)
		return
	}
	writeJSON(w, 200, map[string]string{"message": "mensaje eliminado del buzón"})
}

func (h *HTTPHandlers) HandleAdminList(w http.ResponseWriter, r *http.Request) {
	if _, ok := h.authorized(w, r); !ok {
		return
	}
	token := strings.Fields(r.Header.Get("Authorization"))[1]
	if !h.sessions.IsAdmin(token) {
		writeError(w, ErrForbidden)
		return
	}
	users, err := h.auth.ListUsers(r.Context(), token)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, users)
}

func (h *HTTPHandlers) HandleAdminActivity(w http.ResponseWriter, r *http.Request) {
	if _, ok := h.authorized(w, r); !ok {
		return
	}
	token := strings.Fields(r.Header.Get("Authorization"))[1]
	if !h.sessions.IsAdmin(token) {
		writeError(w, ErrForbidden)
		return
	}
	report, err := h.log.Report()
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, report)
}

func (h *HTTPHandlers) HandleAdminRegister(w http.ResponseWriter, r *http.Request) {
	if _, ok := h.authorized(w, r); !ok {
		return
	}
	token := strings.Fields(r.Header.Get("Authorization"))[1]
	if !h.sessions.IsAdmin(token) {
		writeError(w, ErrForbidden)
		return
	}
	var input modelos.LoginRequest
	if err := decodeJSON(w, r, &input); err != nil {
		writeError(w, err)
		return
	}
	input.Username = strings.ToLower(strings.TrimSpace(input.Username))
	if !validUser(input.Username) || len(input.Password) < 12 || len(input.Password) > 128 {
		writeError(w, ErrInvalidUserData)
		return
	}
	if err := h.auth.RegisterUser(r.Context(), token, input); err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"message": "usuario registrado", "username": input.Username})
}

func (h *HTTPHandlers) HandleAdminDelete(w http.ResponseWriter, r *http.Request) {
	actor, ok := h.authorized(w, r)
	if !ok {
		return
	}

	token := strings.Fields(r.Header.Get("Authorization"))[1]

	if !h.sessions.IsAdmin(token) {
		writeError(w, ErrForbidden)
		return
	}

	username := strings.ToLower(
		strings.TrimSpace(r.PathValue("username")),
	)

	if !validUser(username) {
		writeError(w, ErrInvalidUserData)
		return
	}

	if username == actor {
		writeError(w, ErrAccountProtected)
		return
	}

	if err := h.auth.DeleteUser(r.Context(), token, username); err != nil {
		writeError(w, err)
		return
	}

	h.sessions.ExpireUser(username)

	writeJSON(w, http.StatusOK, map[string]string{
		"message":  "Usuario eliminado correctamente",
		"username": username,
	})
}
