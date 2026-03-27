package utils

import (
	"errors"
	"strings"

	"golang.org/x/crypto/bcrypt"
)

// CostoBcrypt define el costo de bcrypt — 14 para producción
const CostoBcrypt = 14

// HashPassword genera un hash bcrypt con costo 14
// NUNCA loguear passwords ni hashes
func HashPassword(password string) (string, error) {
	if password == "" {
		return "", errors.New("la contraseña no puede estar vacía")
	}
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), CostoBcrypt)
	if err != nil {
		return "", errors.New("error al generar hash de contraseña")
	}
	return string(bytes), nil
}

// CheckPasswordHash verifica una contraseña contra su hash bcrypt
// Valida prefijo $2a$/$2b$/$2y$ y usa defer/recover por seguridad
func CheckPasswordHash(password, hash string) bool {
	defer func() {
		recover() // Protección contra panics de bcrypt
	}()
	if password == "" || hash == "" {
		return false
	}
	// Validar que sea un hash bcrypt válido
	if !strings.HasPrefix(hash, "$2a$") && !strings.HasPrefix(hash, "$2b$") && !strings.HasPrefix(hash, "$2y$") {
		return false
	}
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}
