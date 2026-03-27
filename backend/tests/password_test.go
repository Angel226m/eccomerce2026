package tests

import (
	"strings"
	"testing"

	"github.com/shopflow/backend/internal/utils"
)

// TestHashPassword verifica que genera un hash válido
func TestHashPassword(t *testing.T) {
	hash, err := utils.HashPassword("MiContrasena123!")
	if err != nil {
		t.Fatalf("Error al generar hash: %v", err)
	}

	if !strings.HasPrefix(hash, "$2a$") && !strings.HasPrefix(hash, "$2b$") {
		t.Error("El hash debería tener prefijo bcrypt válido")
	}

	// Verificar costo 14
	if !strings.Contains(hash, "$14$") {
		t.Error("El hash debería usar costo 14")
	}
}

// TestCheckPasswordHash verifica la validación de contraseñas
func TestCheckPasswordHash(t *testing.T) {
	password := "MiContrasena123!"
	hash, _ := utils.HashPassword(password)

	if !utils.CheckPasswordHash(password, hash) {
		t.Error("La contraseña correcta debería validar")
	}

	if utils.CheckPasswordHash("ContraseñaIncorrecta", hash) {
		t.Error("Una contraseña incorrecta no debería validar")
	}
}

// TestHashPasswordVacia verifica que rechaza contraseñas vacías
func TestHashPasswordVacia(t *testing.T) {
	_, err := utils.HashPassword("")
	if err == nil {
		t.Error("Debería rechazar contraseña vacía")
	}
}

// TestCheckPasswordHashVacia verifica que rechaza valores vacíos
func TestCheckPasswordHashVacia(t *testing.T) {
	if utils.CheckPasswordHash("", "hash") {
		t.Error("Debería rechazar password vacía")
	}
	if utils.CheckPasswordHash("password", "") {
		t.Error("Debería rechazar hash vacío")
	}
}

// TestCheckPasswordHashInvalido verifica que rechaza hashes no bcrypt
func TestCheckPasswordHashInvalido(t *testing.T) {
	if utils.CheckPasswordHash("password", "no-es-un-hash-bcrypt") {
		t.Error("Debería rechazar hash no bcrypt")
	}
}
