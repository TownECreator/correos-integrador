package cliente

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"correos-integrador/app-go/internal/modelos"
)

// IMessageSender es la interfaz que implementa MailClient.
type IMessageSender interface {
	SendMessage(msg modelos.SendRequest) error
}

type MailClient struct {
	serverURL string
	token     string
	username  string
	role      string
	http      *http.Client
}

func NewMailClient(serverURL string) *MailClient {
	return &MailClient{serverURL: strings.TrimRight(serverURL, "/"), http: &http.Client{Timeout: 5 * time.Second}}
}

func (c *MailClient) request(method, endpoint string, body any, out any) error {
	var data []byte
	if body != nil {
		var err error
		data, err = json.Marshal(body)
		if err != nil { return err }
	}
	req, err := http.NewRequest(method, c.serverURL+endpoint, bytes.NewReader(data))
	if err != nil { return fmt.Errorf("dirección del servidor incorrecta: %w", err) }
	req.Header.Set("Content-Type", "application/json")
	if c.token != "" { req.Header.Set("Authorization", "Bearer "+c.token) }
	resp, err := c.http.Do(req)
	if err != nil { return errors.New("no se pudo conectar con el servidor (máximo 5 segundos)") }
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		var problem struct { Error string `json:"error"` }
		_ = json.NewDecoder(resp.Body).Decode(&problem)
		if problem.Error == "" { problem.Error = "falló la operación" }
		return fmt.Errorf("%s (HTTP %d)", problem.Error, resp.StatusCode)
	}
	if out != nil {
		if err := json.NewDecoder(resp.Body).Decode(out); err != nil { return errors.New("respuesta inválida del servidor") }
	}
	return nil
}

func (c *MailClient) Connect() error { return c.request(http.MethodGet, "/health", nil, nil) }

func (c *MailClient) Login(user, pass string) error {
	var response modelos.LoginResponse
	// No conservar el token anterior si un nuevo acceso falla.
	c.token = ""
	c.username = ""
	c.role = ""
	if err := c.request(http.MethodPost, "/api/login", modelos.LoginRequest{Username: user, Password: pass}, &response); err != nil {
		return err
	}
	c.token = response.Token
	c.username = response.Username
	c.role = response.Role
	return nil
}

func (c *MailClient) Logout() error {
	var err error
	if c.token != "" { err = c.request(http.MethodPost, "/api/logout", nil, nil) }
	c.token = ""
	c.username = ""
	c.role = ""
	return err
}

func (c *MailClient) SendMessage(msg modelos.SendRequest) error {
	return c.request(http.MethodPost, "/api/messages", msg, nil)
}

func (c *MailClient) RecipientExists(username string) (bool, error) {
	var result struct { Exists bool `json:"exists"` }
	endpoint := "/api/recipients/" + url.PathEscape(username) + "/exists"
	if err := c.request(http.MethodGet, endpoint, nil, &result); err != nil { return false, err }
	return result.Exists, nil
}

func (c *MailClient) FetchInbox() ([]modelos.Message, error) {
	var messages []modelos.Message
	err := c.request(http.MethodGet, "/api/inbox", nil, &messages)
	return messages, err
}

func (c *MailClient) FetchSent() ([]modelos.Message, error) {
	var messages []modelos.Message
	err := c.request(http.MethodGet, "/api/sent", nil, &messages)
	return messages, err
}

func (c *MailClient) ReadMessage(msgID string) (modelos.Message, error) {
	var message modelos.Message
	err := c.request(http.MethodGet, "/api/messages/"+msgID, nil, &message)
	return message, err
}

func (c *MailClient) DeleteMessage(msgID string) error {
	return c.request(http.MethodDelete, "/api/messages/"+msgID, nil, nil)
}

func (c *MailClient) RegisterUser(user, password string) error {
	return c.request(http.MethodPost, "/api/admin/users", modelos.LoginRequest{Username: user, Password: password}, nil)
}

func (c *MailClient) FetchUsers() ([]modelos.UserInfo, error) {
	var users []modelos.UserInfo
	err := c.request(http.MethodGet, "/api/admin/users", nil, &users)
	return users, err
}

func (c *MailClient) FetchAudit() (modelos.AuditReport, error) {
	var report modelos.AuditReport
	err := c.request(http.MethodGet, "/api/admin/activity", nil, &report)
	return report, err
}
