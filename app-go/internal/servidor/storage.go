package servidor

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"sync"

	"correos-integrador/app-go/internal/modelos"
)

var ErrNotFound = errors.New("mensaje no encontrado")

// Storage conserva los mensajes y protege las escrituras concurrentes.
type Storage struct {
	mu       sync.Mutex
	filePath string
	messages []modelos.Message
	key      []byte
}

type encryptedFile struct {
	Version    int    `json:"version"`
	Nonce      string `json:"nonce"`
	Ciphertext string `json:"ciphertext"`
}

func NewStorage(filePath string) (*Storage, error) {
	s := &Storage{filePath: filePath, messages: []modelos.Message{}}
	data, err := os.ReadFile(filePath)
	if errors.Is(err, os.ErrNotExist) {
		return s, nil
	}
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(data, &s.messages); err != nil {
		return nil, err // No sobreescribir datos dañados silenciosamente.
	}
	return s, nil
}

// NewEncryptedStorage usa AES-256-GCM. La clave debe permanecer fuera del código
// y conservarse para poder leer los correos después de reiniciar el servidor.
func NewEncryptedStorage(filePath string, key []byte) (*Storage, error) {
	if len(key) != 32 { return nil, errors.New("MAIL_ENCRYPTION_KEY debe contener 32 bytes (64 caracteres hexadecimales)") }
	s := &Storage{filePath: filePath, messages: []modelos.Message{}, key: append([]byte(nil), key...)}
	data, err := os.ReadFile(filePath)
	if errors.Is(err, os.ErrNotExist) { return s, nil }
	if err != nil { return nil, err }
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 { return nil, errors.New("archivo de correos vacío: se conserva intacto para revisión") }
	if trimmed[0] == '[' {
		// Migración atómica desde JSON anterior. Si el cifrado falla, el
		// archivo original permanece sin cambios.
		if err := json.Unmarshal(trimmed, &s.messages); err != nil { return nil, err }
		if err := s.persist(s.messages); err != nil { return nil, fmt.Errorf("migración de correos: %w", err) }
		return s, nil
	}
	var wrapper encryptedFile
	if err := json.Unmarshal(trimmed, &wrapper); err != nil { return nil, err }
	if wrapper.Version != 1 { return nil, errors.New("versión de cifrado no compatible") }
	nonce, err := base64.StdEncoding.DecodeString(wrapper.Nonce)
	if err != nil { return nil, err }
	content, err := base64.StdEncoding.DecodeString(wrapper.Ciphertext)
	if err != nil { return nil, err }
	block, err := aes.NewCipher(s.key)
	if err != nil { return nil, err }
	gcm, err := cipher.NewGCM(block)
	if err != nil { return nil, err }
	if len(nonce) != gcm.NonceSize() { return nil, errors.New("archivo cifrado inválido: nonce incorrecto") }
	plain, err := gcm.Open(nil, nonce, content, nil)
	if err != nil { return nil, errors.New("no se pueden descifrar los correos: verifica la clave de cifrado") }
	if err := json.Unmarshal(plain, &s.messages); err != nil { return nil, err }
	return s, nil
}

func (s *Storage) Load() ([]modelos.Message, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]modelos.Message(nil), s.messages...), nil
}

func (s *Storage) Save(msg modelos.Message) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	next := append(append([]modelos.Message(nil), s.messages...), msg)
	if err := s.persist(next); err != nil {
		return err
	}
	s.messages = next
	return nil
}

// Update actualiza solo una entrada y confirma el cambio tras persistirlo.
func (s *Storage) Update(id string, fn func(*modelos.Message) error) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	next := append([]modelos.Message(nil), s.messages...)
	for i := range next {
		if next[i].ID == id {
			if err := fn(&next[i]); err != nil {
				return err
			}
			if err := s.persist(next); err != nil {
				return err
			}
			s.messages = next
			return nil
		}
	}
	return ErrNotFound
}

func (s *Storage) persist(messages []modelos.Message) error {
	if err := os.MkdirAll(filepath.Dir(s.filePath), 0700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(s.filePath), ".correo-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if err := tmp.Chmod(0600); err != nil {
		tmp.Close()
		return err
	}
	var content any = messages
	if len(s.key) != 0 {
		plain, err := json.Marshal(messages)
		if err != nil { tmp.Close(); return err }
		block, err := aes.NewCipher(s.key)
		if err != nil { tmp.Close(); return err }
		gcm, err := cipher.NewGCM(block)
		if err != nil { tmp.Close(); return err }
		nonce := make([]byte, gcm.NonceSize())
		if _, err := io.ReadFull(rand.Reader, nonce); err != nil { tmp.Close(); return err }
		content = encryptedFile{Version: 1, Nonce: base64.StdEncoding.EncodeToString(nonce),
			Ciphertext: base64.StdEncoding.EncodeToString(gcm.Seal(nil, nonce, plain, nil))}
	}
	enc := json.NewEncoder(tmp)
	enc.SetIndent("", "  ")
	if err := enc.Encode(content); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), s.filePath)
}

func sortNewest(messages []modelos.Message) {
	sort.Slice(messages, func(i, j int) bool {
		return messages[i].Timestamp.After(messages[j].Timestamp)
	})
}
