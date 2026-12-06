package servidor

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"correos-integrador/app-go/internal/modelos"
)

func TestEncryptedStorageAndWrongKey(t *testing.T) {
	path := filepath.Join(t.TempDir(), "messages.json")
	key := bytes.Repeat([]byte{12}, 32)
	storage, err := NewEncryptedStorage(path, key)
	if err != nil { t.Fatal(err) }
	message := modelos.Message{ID: "mensaje1", Subject: "asunto reservado", Body: "contenido muy privado"}
	if err := storage.Save(message); err != nil { t.Fatal(err) }
	onDisk, err := os.ReadFile(path)
	if err != nil { t.Fatal(err) }
	if bytes.Contains(onDisk, []byte(message.Body)) || bytes.Contains(onDisk, []byte(message.Subject)) {
		t.Fatal("el correo quedó en texto plano")
	}
	if !bytes.Contains(onDisk, []byte(`"ciphertext"`)) { t.Fatal("sin contenedor cifrado") }
	reloaded, err := NewEncryptedStorage(path, key)
	if err != nil { t.Fatal(err) }
	actual, err := reloaded.Load()
	if err != nil || len(actual) != 1 || actual[0].Body != message.Body { t.Fatal("no se pudo recuperar el correo", err) }
	wrong := bytes.Repeat([]byte{45}, 32)
	if _, err := NewEncryptedStorage(path, wrong); err == nil { t.Fatal("se aceptó una clave incorrecta") }
	if _, err := NewEncryptedStorage(path, key[:10]); err == nil { t.Fatal("se aceptó una clave incompleta") }
}

func TestMigratePlainMessagesToEncryption(t *testing.T) {
	path := filepath.Join(t.TempDir(), "messages.json")
	storage, err := NewStorage(path)
	if err != nil { t.Fatal(err) }
	message := modelos.Message{ID: "anterior", Subject: "Correo viejo", Body: "Se debe conservar"}
	if err := storage.Save(message); err != nil { t.Fatal(err) }
	key := bytes.Repeat([]byte{25}, 32)
	migrated, err := NewEncryptedStorage(path, key)
	if err != nil { t.Fatal(err) }
	items, err := migrated.Load()
	if err != nil || len(items) != 1 || items[0].ID != message.ID { t.Fatal("perdió los correos durante la migración", err) }
	onDisk, err := os.ReadFile(path)
	if err != nil { t.Fatal(err) }
	if bytes.Contains(onDisk, []byte(message.Body)) { t.Fatal("no se migró el contenido a cifrado") }
	if _, err := NewEncryptedStorage(path, key); err != nil { t.Fatal("no puede reabrir tras la migración", err) }
}
