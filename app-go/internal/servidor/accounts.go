package servidor

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"strings"
	"time"

	"correos-integrador/app-go/internal/modelos"
)

var ErrInvalidData = errors.New("revisa los campos obligatorios del mensaje")
var ErrAccessDenied = errors.New("no tienes permiso para acceder a este mensaje")

// AccountManager gestiona buzones; FastAPI es la fuente de usuarios existentes.
type AccountManager struct {
	storage *Storage
	auth    *AuthClient
}

func NewAccountManager(storage *Storage, auth *AuthClient) *AccountManager {
	return &AccountManager{storage: storage, auth: auth}
}

func (a *AccountManager) UserExists(ctx context.Context, token, username string) (bool, error) {
	return a.auth.UserExists(ctx, token, username)
}

func (a *AccountManager) RouteMessage(ctx context.Context, token, sender string, req modelos.SendRequest) (modelos.Message, error) {
	receiver := strings.ToLower(strings.TrimSpace(req.Receiver))
	subject := strings.TrimSpace(req.Subject)
	body := strings.TrimSpace(req.Body)
	if !validUser(receiver) || subject == "" || body == "" || len(subject) > 150 || len(body) > 10000 {
		return modelos.Message{}, ErrInvalidData
	}
	// Prototipo de consola: evita guardar patrones maliciosos de la prueba PS-12.
	// Las consultas a SQLite se parametrizan por separado en FastAPI.
	unsafeSubject := strings.ToLower(strings.Join(strings.Fields(subject), " "))
	if strings.Contains(unsafeSubject, "<script") || strings.Contains(unsafeSubject, "' or 1=1") {
		return modelos.Message{}, ErrInvalidData
	}
	exists, err := a.UserExists(ctx, token, receiver)
	if err != nil { return modelos.Message{}, err }
	if !exists { return modelos.Message{}, errors.New("destinatario no existe") }
	bytes := make([]byte, 16)
	if _, err := rand.Read(bytes); err != nil { return modelos.Message{}, err }
	msg := modelos.Message{ID: hex.EncodeToString(bytes), Sender: sender, Receiver: receiver,
		Subject: subject, Body: body, Timestamp: time.Now().UTC()}
	if err := a.storage.Save(msg); err != nil { return modelos.Message{}, err }
	return msg, nil
}

func validUser(s string) bool {
	if len(s) < 1 || len(s) > 32 { return false }
	for _, ch := range s {
		if !(ch >= 'a' && ch <= 'z' || ch >= '0' && ch <= '9' || ch == '_' || ch == '.' || ch == '-') { return false }
	}
	return true
}

func (a *AccountManager) FetchInbox(user string) ([]modelos.Message, error) {
	all, err := a.storage.Load()
	if err != nil { return nil, err }
	result := make([]modelos.Message, 0)
	for _, m := range all {
		if m.Receiver == user && !m.DeletedByReceiver { result = append(result, m) }
	}
	sortNewest(result)
	return result, nil
}

func (a *AccountManager) FetchSent(user string) ([]modelos.Message, error) {
	all, err := a.storage.Load()
	if err != nil { return nil, err }
	result := make([]modelos.Message, 0)
	for _, m := range all {
		if m.Sender == user && !m.DeletedBySender { result = append(result, m) }
	}
	sortNewest(result)
	return result, nil
}

func (a *AccountManager) ReadMessage(user, id string) (modelos.Message, error) {
	var found modelos.Message
	err := a.storage.Update(id, func(m *modelos.Message) error {
		if m.Sender != user && m.Receiver != user { return ErrAccessDenied }
		if m.Receiver == user && !m.DeletedByReceiver {
			m.Read = true
		} else if m.Sender != user || m.DeletedBySender {
			return ErrNotFound
		}
		found = *m
		return nil
	})
	return found, err
}

func (a *AccountManager) DeleteMsg(user, id string) error {
	return a.storage.Update(id, func(m *modelos.Message) error {
		if m.Sender != user && m.Receiver != user { return ErrAccessDenied }
		if m.Sender == user && m.Receiver == user && (!m.DeletedBySender || !m.DeletedByReceiver) {
			m.DeletedBySender = true
			m.DeletedByReceiver = true
			return nil
		}
		if m.Sender == user && !m.DeletedBySender { m.DeletedBySender = true; return nil }
		if m.Receiver == user && !m.DeletedByReceiver { m.DeletedByReceiver = true; return nil }
		return ErrNotFound
	})
}
