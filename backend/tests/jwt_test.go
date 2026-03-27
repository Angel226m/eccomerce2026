package tests

import (
	"testing"

	"github.com/shopflow/backend/internal/utils"
)

const testJWTSecret = "clave_secreta_jwt_32_caracteres!!"
const testRefreshSecret = "clave_refresh_jwt_32_caracteres!!"

// TestGenerarAccessToken verifica la generación de access tokens
func TestGenerarAccessToken(t *testing.T) {
	token, err := utils.GenerarAccessToken(1, "tenant-uuid-123", "ADMIN", 5, testJWTSecret)
	if err != nil {
		t.Fatalf("Error al generar access token: %v", err)
	}
	if token == "" {
		t.Error("El token no debería estar vacío")
	}
}

// TestValidarAccessToken verifica la validación de access tokens
func TestValidarAccessToken(t *testing.T) {
	token, _ := utils.GenerarAccessToken(42, "tenant-uuid-456", "VENDEDOR", 3, testJWTSecret)

	claims, err := utils.ValidarAccessToken(token, testJWTSecret)
	if err != nil {
		t.Fatalf("Error al validar token: %v", err)
	}

	if claims.UserID != 42 {
		t.Errorf("UserID incorrecto: esperado 42, obtenido %d", claims.UserID)
	}
	if claims.TenantID != "tenant-uuid-456" {
		t.Errorf("TenantID incorrecto: esperado 'tenant-uuid-456', obtenido '%s'", claims.TenantID)
	}
	if claims.Rol != "VENDEDOR" {
		t.Errorf("Rol incorrecto: esperado 'VENDEDOR', obtenido '%s'", claims.Rol)
	}
	if claims.SedeID != 3 {
		t.Errorf("SedeID incorrecto: esperado 3, obtenido %d", claims.SedeID)
	}
}

// TestValidarAccessTokenInvalido rechaza tokens con clave incorrecta
func TestValidarAccessTokenInvalido(t *testing.T) {
	token, _ := utils.GenerarAccessToken(1, "tenant", "ADMIN", 0, testJWTSecret)

	_, err := utils.ValidarAccessToken(token, "clave_incorrecta_32_caracteres!!!")
	if err == nil {
		t.Error("Debería rechazar token con clave incorrecta")
	}
}

// TestGenerarRefreshToken verifica la generación de refresh tokens
func TestGenerarRefreshToken(t *testing.T) {
	token, err := utils.GenerarRefreshToken(1, "tenant-uuid-123", testRefreshSecret, false)
	if err != nil {
		t.Fatalf("Error al generar refresh token: %v", err)
	}
	if token == "" {
		t.Error("El refresh token no debería estar vacío")
	}
}

// TestValidarRefreshToken verifica la validación de refresh tokens
func TestValidarRefreshToken(t *testing.T) {
	token, _ := utils.GenerarRefreshToken(77, "tenant-uuid-789", testRefreshSecret, true)

	claims, err := utils.ValidarRefreshToken(token, testRefreshSecret)
	if err != nil {
		t.Fatalf("Error al validar refresh token: %v", err)
	}

	if claims.UserID != 77 {
		t.Errorf("UserID incorrecto: esperado 77, obtenido %d", claims.UserID)
	}
	if claims.TenantID != "tenant-uuid-789" {
		t.Errorf("TenantID incorrecto: esperado 'tenant-uuid-789', obtenido '%s'", claims.TenantID)
	}
}

// TestTokensDiferentesSecretos verifica que access y refresh usan diferentes secretos
func TestTokensDiferentesSecretos(t *testing.T) {
	accessToken, _ := utils.GenerarAccessToken(1, "t", "ADMIN", 0, testJWTSecret)
	refreshToken, _ := utils.GenerarRefreshToken(1, "t", testRefreshSecret, false)

	// Access token no debería validar como refresh y viceversa
	_, err := utils.ValidarRefreshToken(accessToken, testRefreshSecret)
	if err == nil {
		t.Error("Access token no debería validar como refresh token")
	}

	_, err = utils.ValidarAccessToken(refreshToken, testJWTSecret)
	if err == nil {
		t.Error("Refresh token no debería validar como access token")
	}
}
