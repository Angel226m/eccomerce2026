package utils

import (
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

// JWTClaims contiene los claims personalizados del access token
type JWTClaims struct {
	UserID   int    `json:"user_id"`
	TenantID string `json:"tenant_id"`
	Rol      string `json:"rol"`
	SedeID   int    `json:"sede_id"`
	jwt.RegisteredClaims
}

// RefreshClaims contiene los claims personalizados del refresh token
type RefreshClaims struct {
	UserID   int    `json:"user_id"`
	TenantID string `json:"tenant_id"`
	jwt.RegisteredClaims
}

// Duraciones de los tokens
const (
	// DuracionAccessToken duración del access token: 15 minutos
	DuracionAccessToken = 15 * time.Minute
	// DuracionRefreshToken duración del refresh token estándar: 1 hora
	DuracionRefreshToken = 1 * time.Hour
	// DuracionRefreshTokenRecordar duración del refresh token con "recuérdame": 7 días
	DuracionRefreshTokenRecordar = 7 * 24 * time.Hour
)

// Nombres de las cookies de autenticación
const (
	// NombreCookieAccess nombre de la cookie del access token
	NombreCookieAccess = "access_token"
	// NombreCookieRefresh nombre de la cookie del refresh token
	NombreCookieRefresh = "refresh_token"
)

// GenerarAccessToken genera un access token JWT con los claims del usuario
// Expira en 15 minutos
func GenerarAccessToken(userID int, tenantID string, rol string, sedeID int, secret string) (string, error) {
	if secret == "" {
		return "", errors.New("el secreto JWT no puede estar vacío")
	}
	ahora := time.Now()
	claims := JWTClaims{
		UserID:   userID,
		TenantID: tenantID,
		Rol:      rol,
		SedeID:   sedeID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(ahora.Add(DuracionAccessToken)),
			IssuedAt:  jwt.NewNumericDate(ahora),
			Issuer:    "shopflow",
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(secret))
}

// GenerarRefreshToken genera un refresh token JWT
// Si rememberMe es true, expira en 7 días; si no, en 1 hora
func GenerarRefreshToken(userID int, tenantID string, secret string, rememberMe bool) (string, error) {
	if secret == "" {
		return "", errors.New("el secreto JWT no puede estar vacío")
	}
	duracion := DuracionRefreshToken
	if rememberMe {
		duracion = DuracionRefreshTokenRecordar
	}
	ahora := time.Now()
	claims := RefreshClaims{
		UserID:   userID,
		TenantID: tenantID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(ahora.Add(duracion)),
			IssuedAt:  jwt.NewNumericDate(ahora),
			Issuer:    "shopflow",
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(secret))
}

// ValidarAccessToken valida un access token y retorna los claims
func ValidarAccessToken(tokenStr, secret string) (*JWTClaims, error) {
	if tokenStr == "" {
		return nil, errors.New("el token no puede estar vacío")
	}
	token, err := jwt.ParseWithClaims(tokenStr, &JWTClaims{}, func(t *jwt.Token) (interface{}, error) {
		// Verificar que el método de firma sea HMAC
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("método de firma no válido")
		}
		return []byte(secret), nil
	})
	if err != nil {
		return nil, errors.New("token inválido o expirado")
	}
	claims, ok := token.Claims.(*JWTClaims)
	if !ok || !token.Valid {
		return nil, errors.New("claims del token no válidos")
	}
	return claims, nil
}

// ValidarRefreshToken valida un refresh token y retorna los claims
func ValidarRefreshToken(tokenStr, secret string) (*RefreshClaims, error) {
	if tokenStr == "" {
		return nil, errors.New("el token no puede estar vacío")
	}
	token, err := jwt.ParseWithClaims(tokenStr, &RefreshClaims{}, func(t *jwt.Token) (interface{}, error) {
		// Verificar que el método de firma sea HMAC
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("método de firma no válido")
		}
		return []byte(secret), nil
	})
	if err != nil {
		return nil, errors.New("refresh token inválido o expirado")
	}
	claims, ok := token.Claims.(*RefreshClaims)
	if !ok || !token.Valid {
		return nil, errors.New("claims del refresh token no válidos")
	}
	return claims, nil
}

// SetAccessCookie establece la cookie del access token
// En desarrollo: Secure=false, SameSite=Lax
// En producción: Secure=true, SameSite=None
func SetAccessCookie(c *gin.Context, token string, esDev bool) {
	maxAge := int(DuracionAccessToken.Seconds())
	if esDev {
		// Entorno de desarrollo local
		c.SetSameSite(http.SameSiteLaxMode)
		c.SetCookie(NombreCookieAccess, token, maxAge, "/", "", false, true)
	} else {
		// Entorno de producción
		c.SetSameSite(http.SameSiteNoneMode)
		c.SetCookie(NombreCookieAccess, token, maxAge, "/", "", true, true)
	}
}

// SetRefreshCookie establece la cookie del refresh token
// Si rememberMe es true, la cookie dura 7 días; si no, 1 hora
// En desarrollo: Secure=false, SameSite=Lax
// En producción: Secure=true, SameSite=None
func SetRefreshCookie(c *gin.Context, token string, esDev bool, rememberMe bool) {
	duracion := DuracionRefreshToken
	if rememberMe {
		duracion = DuracionRefreshTokenRecordar
	}
	maxAge := int(duracion.Seconds())
	if esDev {
		// Entorno de desarrollo local
		c.SetSameSite(http.SameSiteLaxMode)
		c.SetCookie(NombreCookieRefresh, token, maxAge, "/", "", false, true)
	} else {
		// Entorno de producción
		c.SetSameSite(http.SameSiteNoneMode)
		c.SetCookie(NombreCookieRefresh, token, maxAge, "/", "", true, true)
	}
}

// LimpiarCookiesAuth elimina las cookies de autenticación (logout)
// Establece MaxAge=-1 para que el navegador las elimine inmediatamente
func LimpiarCookiesAuth(c *gin.Context, esDev bool) {
	if esDev {
		// Entorno de desarrollo local
		c.SetSameSite(http.SameSiteLaxMode)
		c.SetCookie(NombreCookieAccess, "", -1, "/", "", false, true)
		c.SetCookie(NombreCookieRefresh, "", -1, "/", "", false, true)
	} else {
		// Entorno de producción
		c.SetSameSite(http.SameSiteNoneMode)
		c.SetCookie(NombreCookieAccess, "", -1, "/", "", true, true)
		c.SetCookie(NombreCookieRefresh, "", -1, "/", "", true, true)
	}
}

// ObtenerTokenDeCookie obtiene el valor de una cookie de autenticación por nombre
func ObtenerTokenDeCookie(c *gin.Context, nombre string) (string, error) {
	token, err := c.Cookie(nombre)
	if err != nil {
		return "", errors.New("cookie '" + nombre + "' no encontrada")
	}
	if token == "" {
		return "", errors.New("cookie '" + nombre + "' está vacía")
	}
	return token, nil
}
