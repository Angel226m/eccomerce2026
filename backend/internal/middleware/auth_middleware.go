package middleware

import (
	"database/sql"

	"github.com/gin-gonic/gin"
	"github.com/shopflow/backend/internal/config"
	"github.com/shopflow/backend/internal/utils"
)

// AuthMiddleware valida el JWT de access token desde la cookie.
// Si el rol del JWT no coincide con BD, regenera tokens automáticamente
// para mantener la coherencia entre el estado de la base de datos y el token.
func AuthMiddleware(db *sql.DB, cfg *config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Obtener token de cookie
		tokenStr, err := utils.ObtenerTokenDeCookie(c, "access_token")
		if err != nil {
			utils.UnauthorizedResponse(c, "Token de acceso no encontrado")
			c.Abort()
			return
		}

		// Validar token
		claims, err := utils.ValidarAccessToken(tokenStr, cfg.JWTSecret)
		if err != nil {
			utils.UnauthorizedResponse(c, "Token de acceso inválido o expirado")
			c.Abort()
			return
		}

		// Verificar que el usuario existe y está activo en BD
		var rolBD string
		var activo bool
		var eliminado bool
		err = db.QueryRow(
			"SELECT rol, activo, eliminado FROM usuarios WHERE id = $1 AND tenant_id = $2",
			claims.UserID, claims.TenantID,
		).Scan(&rolBD, &activo, &eliminado)
		if err != nil {
			utils.UnauthorizedResponse(c, "Usuario no encontrado")
			c.Abort()
			return
		}
		if !activo || eliminado {
			utils.UnauthorizedResponse(c, "Usuario inactivo o eliminado")
			c.Abort()
			return
		}

		// Regla crítica: si el rol del JWT no coincide con BD, regenerar tokens
		if rolBD != claims.Rol {
			// Regenerar access token con el rol correcto
			nuevoToken, err := utils.GenerarAccessToken(claims.UserID, claims.TenantID, rolBD, claims.SedeID, cfg.JWTSecret)
			if err == nil {
				esDev := cfg.EsDesarrollo()
				utils.SetAccessCookie(c, nuevoToken, esDev)
			}
			claims.Rol = rolBD
		}

		// Guardar datos del usuario en el contexto
		c.Set("user_id", claims.UserID)
		c.Set("tenant_id", claims.TenantID)
		c.Set("rol", claims.Rol)
		c.Set("sede_id", claims.SedeID)

		c.Next()
	}
}

// AuthSuperAdminMiddleware valida JWT de superadmin.
// Verifica que el TenantID sea "superadmin" y que el superadmin exista y esté activo.
func AuthSuperAdminMiddleware(db *sql.DB, cfg *config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		tokenStr, err := utils.ObtenerTokenDeCookie(c, "access_token")
		if err != nil {
			utils.UnauthorizedResponse(c, "Token de acceso no encontrado")
			c.Abort()
			return
		}

		// Para superadmin, el TenantID será "superadmin"
		claims, err := utils.ValidarAccessToken(tokenStr, cfg.JWTSecret)
		if err != nil {
			utils.UnauthorizedResponse(c, "Token de acceso inválido o expirado")
			c.Abort()
			return
		}

		if claims.TenantID != "superadmin" {
			utils.ForbiddenResponse(c, "Acceso exclusivo para superadministradores")
			c.Abort()
			return
		}

		// Verificar que el superadmin existe y está activo
		var activo bool
		var eliminado bool
		err = db.QueryRow(
			"SELECT activo, eliminado FROM superadmins WHERE id = $1",
			claims.UserID,
		).Scan(&activo, &eliminado)
		if err != nil {
			utils.UnauthorizedResponse(c, "Superadmin no encontrado")
			c.Abort()
			return
		}
		if !activo || eliminado {
			utils.UnauthorizedResponse(c, "Superadmin inactivo o eliminado")
			c.Abort()
			return
		}

		c.Set("superadmin_id", claims.UserID)
		c.Set("nivel", claims.Rol)

		c.Next()
	}
}
