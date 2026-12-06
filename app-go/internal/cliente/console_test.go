package cliente

import "testing"

func TestValidAccountName(t *testing.T) {
	for _, username := range []string{"admin1", "usuario_2", "empleado.test", "usuario-3"} {
		if !validAccountName(username) { t.Fatalf("rechazó un nombre válido: %s", username) }
	}
	for _, username := range []string{"", "usuario con espacios", "usuario@dominio", "nombre!"} {
		if validAccountName(username) { t.Fatalf("aceptó un nombre inválido: %s", username) }
	}
}

func TestCancelWord(t *testing.T) {
	if !wantsCancel("  CaNcElAr  ") { t.Fatal("no reconoció cancelar") }
	if wantsCancel("continuar") { t.Fatal("interpretó incorrectamente una respuesta normal") }
}
