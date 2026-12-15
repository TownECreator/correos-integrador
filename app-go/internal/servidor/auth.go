package servidor

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"correos-integrador/app-go/internal/modelos"
)

var (
	ErrUnauthorized     = errors.New("sesión inválida o vencida")
	ErrInvalidLogin     = errors.New("credenciales inválidas")
	ErrLoginLocked      = errors.New("cuenta bloqueada temporalmente por intentos fallidos; espera cinco minutos")
	ErrAuthUnavailable  = errors.New("servicio de autenticación no disponible")
	ErrForbidden        = errors.New("solo un administrador puede registrar o consultar usuarios")
	ErrUserExists       = errors.New("el usuario ya existe; elige otro nombre")
	ErrAccountNotFound  = errors.New("usuario no encontrado")
	ErrAccountProtected = errors.New("no se puede eliminar esta cuenta o no tienes permiso")
	ErrInvalidUserData  = errors.New("usuario inválido (1 a 32 caracteres: letras minúsculas, números, puntos, guiones y guiones bajos) o contraseña fuera de rango (entre 12 y 128 caracteres)")
)

// AuthClient consulta la API FastAPI externa. Go no almacena contraseñas.
type AuthClient struct {
	baseURL string
	client  *http.Client
}

func NewAuthClient(baseURL string) *AuthClient {
	return &AuthClient{baseURL: strings.TrimRight(baseURL, "/"), client: &http.Client{Timeout: 4 * time.Second}}
}

func (a *AuthClient) Authenticate(ctx context.Context, user, pass string) (string, error) {
	data, _ := json.Marshal(modelos.LoginRequest{Username: user, Password: pass})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, a.baseURL+"/auth/login", bytes.NewReader(data))
	if err != nil {
		return "", ErrAuthUnavailable
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := a.client.Do(req)
	if err != nil {
		return "", ErrAuthUnavailable
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusUnauthorized {
		return "", ErrInvalidLogin
	}
	if resp.StatusCode == http.StatusTooManyRequests {
		return "", ErrLoginLocked
	}
	if resp.StatusCode != http.StatusOK {
		return "", ErrAuthUnavailable
	}
	var result struct {
		AccessToken string `json:"access_token"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil || result.AccessToken == "" {
		return "", ErrAuthUnavailable
	}
	return result.AccessToken, nil
}

func (a *AuthClient) WhoAmI(ctx context.Context, token string) (modelos.UserInfo, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, a.baseURL+"/auth/validate", nil)
	if err != nil {
		return modelos.UserInfo{}, ErrAuthUnavailable
	}
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := a.client.Do(req)
	if err != nil {
		return modelos.UserInfo{}, ErrAuthUnavailable
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusUnauthorized {
		return modelos.UserInfo{}, ErrUnauthorized
	}
	if resp.StatusCode != http.StatusOK {
		return modelos.UserInfo{}, ErrAuthUnavailable
	}
	var result modelos.UserInfo
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil || result.Username == "" {
		return modelos.UserInfo{}, ErrAuthUnavailable
	}
	if result.Role == "" {
		result.Role = "employee"
	}
	return result, nil
}

func (a *AuthClient) ValidateRemote(ctx context.Context, token string) (string, error) {
	user, err := a.WhoAmI(ctx, token)
	return user.Username, err
}

func (a *AuthClient) RevokeToken(ctx context.Context, token string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, a.baseURL+"/auth/logout", nil)
	if err != nil {
		return ErrAuthUnavailable
	}
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := a.client.Do(req)
	if err != nil {
		return ErrAuthUnavailable
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusUnauthorized {
		return ErrUnauthorized
	}
	if resp.StatusCode != http.StatusOK {
		return ErrAuthUnavailable
	}
	return nil
}

func (a *AuthClient) RegisterUser(ctx context.Context, token string, data modelos.LoginRequest) error {
	body, _ := json.Marshal(data)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, a.baseURL+"/admin/users", bytes.NewReader(body))
	if err != nil {
		return ErrAuthUnavailable
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	resp, err := a.client.Do(req)
	if err != nil {
		return ErrAuthUnavailable
	}
	defer resp.Body.Close()
	switch resp.StatusCode {
	case http.StatusCreated:
		return nil
	case http.StatusBadRequest:
		return ErrInvalidUserData
	case http.StatusConflict:
		return ErrUserExists
	case http.StatusForbidden:
		return ErrForbidden
	case http.StatusUnauthorized:
		return ErrUnauthorized
	default:
		return ErrAuthUnavailable
	}
}

func (a *AuthClient) ListUsers(ctx context.Context, token string) ([]modelos.UserInfo, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, a.baseURL+"/admin/users", nil)
	if err != nil {
		return nil, ErrAuthUnavailable
	}
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := a.client.Do(req)
	if err != nil {
		return nil, ErrAuthUnavailable
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusForbidden {
		return nil, ErrForbidden
	}
	if resp.StatusCode == http.StatusUnauthorized {
		return nil, ErrUnauthorized
	}
	if resp.StatusCode != http.StatusOK {
		return nil, ErrAuthUnavailable
	}
	var result struct {
		Users []modelos.UserInfo `json:"users"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, ErrAuthUnavailable
	}
	return result.Users, nil
}

func (a *AuthClient) UserExists(ctx context.Context, token, username string) (bool, error) {
	endpoint := fmt.Sprintf("%s/users/%s/exists", a.baseURL, url.PathEscape(username))
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return false, ErrAuthUnavailable
	}
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := a.client.Do(req)
	if err != nil {
		return false, ErrAuthUnavailable
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusUnauthorized {
		return false, ErrUnauthorized
	}
	if resp.StatusCode != http.StatusOK {
		return false, ErrAuthUnavailable
	}
	var result struct {
		Exists bool `json:"exists"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return false, ErrAuthUnavailable
	}
	return result.Exists, nil
}

type Session struct {
	Username     string
	Role         string
	LastActivity time.Time
}

// SessionManager aplica caducidad por inactividad de 30 minutos.
type SessionManager struct {
	mu             sync.Mutex
	sessions       map[string]Session
	auth           *AuthClient
	timeoutMinutes int
}

func NewSessionManager(auth *AuthClient) *SessionManager {
	return &SessionManager{sessions: make(map[string]Session), auth: auth, timeoutMinutes: 30}
}

func (s *SessionManager) CreateSession(ctx context.Context, user, pass string) (string, error) {
	token, err := s.auth.Authenticate(ctx, user, pass)
	if err != nil {
		return "", err
	}
	// Evita confiar en un token inválido aunque el endpoint login esté mal configurado.
	profile, err := s.auth.WhoAmI(ctx, token)
	if err != nil {
		return "", err
	}
	if !strings.EqualFold(profile.Username, user) {
		return "", ErrUnauthorized
	}
	s.mu.Lock()
	s.sessions[token] = Session{Username: profile.Username, Role: profile.Role, LastActivity: time.Now()}
	s.mu.Unlock()
	return token, nil
}

func (s *SessionManager) ValidateSession(ctx context.Context, token string) (string, error) {
	if token == "" {
		return "", ErrUnauthorized
	}
	s.mu.Lock()
	session, ok := s.sessions[token]
	if ok && time.Since(session.LastActivity) >= time.Duration(s.timeoutMinutes)*time.Minute {
		delete(s.sessions, token)
		ok = false
	}
	s.mu.Unlock()
	if !ok {
		return "", ErrUnauthorized
	}
	profile, err := s.auth.WhoAmI(ctx, token)
	if err != nil {
		return "", err
	}
	if profile.Username != session.Username || profile.Role != session.Role {
		return "", ErrUnauthorized
	}
	s.mu.Lock()
	// No reactivar sesiones expulsadas entre la validación remota y este bloqueo.
	current, stillActive := s.sessions[token]
	if !stillActive || time.Since(current.LastActivity) >= time.Duration(s.timeoutMinutes)*time.Minute {
		delete(s.sessions, token)
		s.mu.Unlock()
		return "", ErrUnauthorized
	}
	s.sessions[token] = Session{Username: session.Username, Role: session.Role, LastActivity: time.Now()}
	s.mu.Unlock()
	return session.Username, nil
}

func (s *SessionManager) IsAdmin(token string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	session, ok := s.sessions[token]
	return ok && session.Role == "admin"
}

func (s *SessionManager) SessionRole(token string) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.sessions[token].Role
}

func (s *SessionManager) ExpireSession(token string) {
	s.mu.Lock()
	delete(s.sessions, token)
	s.mu.Unlock()
}

func (a *AuthClient) DeleteUser(ctx context.Context, token, username string) error {
	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodDelete,
		a.baseURL+"/admin/users/"+url.PathEscape(username),
		nil,
	)

	if err != nil {
		return ErrAuthUnavailable
	}

	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := a.client.Do(req)
	if err != nil {
		return ErrAuthUnavailable
	}

	defer resp.Body.Close()

	switch resp.StatusCode {
	case http.StatusOK:
		return nil
	case http.StatusUnauthorized:
		return ErrUnauthorized
	case http.StatusForbidden:
		return ErrAccountProtected
	case http.StatusNotFound:
		return ErrAccountNotFound
	case http.StatusBadRequest:
		return ErrInvalidUserData
	default:
		return ErrAuthUnavailable
	}
}

func (s *SessionManager) ExpireUser(username string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	for token, session := range s.sessions {
		if session.Username == username {
			delete(s.sessions, token)
		}
	}
}
