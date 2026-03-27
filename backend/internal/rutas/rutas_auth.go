package rutas

import (
	"database/sql"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"github.com/shopflow/backend/internal/config"
	"github.com/shopflow/backend/internal/controladores"
	"github.com/shopflow/backend/internal/middleware"
	servicios "github.com/shopflow/backend/internal/servicios/auth"
)

// ConfigurarRutasAuth configura las rutas de autenticación.
// Incluye rutas públicas (login, refresh, logout) con rate limiting
// y rutas protegidas (perfil, cambiar contraseña, gestión de usuarios).
func ConfigurarRutasAuth(api *gin.RouterGroup, db *sql.DB, redisClient *redis.Client, cfg *config.Config) {
	// Inicializar servicio y controlador de autenticación
	authServicio := servicios.NuevoAuthServicio(db, cfg)
	authCtrl := controladores.NuevoAuthController(authServicio, cfg)

	// Rutas públicas de autenticación
	auth := api.Group("/auth")
	{
		// Login de tenants con límite de 5 intentos por minuto
		auth.POST("/login", middleware.RateLimitMiddleware(redisClient, 5, 60), authCtrl.Login)

		// Login de superadmin con límite de 5 intentos por minuto
		auth.POST("/superadmin/login", middleware.RateLimitMiddleware(redisClient, 5, 60), authCtrl.LoginSuperAdmin)

		// Refrescar token de acceso usando refresh token
		auth.POST("/refresh", authCtrl.RefrescarToken)

		// Cerrar sesión e invalidar tokens
		auth.POST("/logout", authCtrl.Logout)
	}

	// Rutas protegidas de perfil de usuario
	protegido := api.Group("/auth")
	protegido.Use(middleware.AuthMiddleware(db, cfg))
	protegido.Use(middleware.TenantMiddleware(db))
	{
		// Obtener datos del perfil del usuario autenticado
		protegido.GET("/perfil", authCtrl.ObtenerPerfil)

		// Cambiar contraseña del usuario autenticado
		protegido.PUT("/cambiar-contrasena", authCtrl.CambiarContrasena)
	}

	// Rutas de gestión de usuarios (solo OWNER y ADMIN)
	usuarioServicio := servicios.NuevoUsuarioServicio(db, cfg)
	usuarioCtrl := controladores.NuevoUsuarioController(usuarioServicio, cfg)

	usuarios := api.Group("/usuarios")
	usuarios.Use(middleware.AuthMiddleware(db, cfg))
	usuarios.Use(middleware.TenantMiddleware(db))
	usuarios.Use(middleware.PlanMiddleware(db))
	usuarios.Use(middleware.RoleMiddleware("OWNER", "ADMIN"))
	{
		// Crear nuevo usuario en el tenant
		usuarios.POST("", usuarioCtrl.Crear)

		// Listar todos los usuarios del tenant
		usuarios.GET("", usuarioCtrl.Listar)

		// Obtener un usuario por su ID
		usuarios.GET("/:id", usuarioCtrl.ObtenerPorID)

		// Actualizar datos de un usuario
		usuarios.PUT("/:id", usuarioCtrl.Actualizar)

		// Eliminar (soft delete) un usuario
		usuarios.DELETE("/:id", usuarioCtrl.Eliminar)
	}
}
