package controladores

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/shopflow/backend/internal/config"
	entidades "github.com/shopflow/backend/internal/entidades/auth"
	servicios "github.com/shopflow/backend/internal/servicios/auth"
	"github.com/shopflow/backend/internal/utils"
)

// AuthController maneja las rutas de autenticacion
type AuthController struct {
	servicio *servicios.AuthServicio
	cfg      *config.Config
}

// NuevoAuthController crea una nueva instancia del controlador de autenticacion
func NuevoAuthController(servicio *servicios.AuthServicio, cfg *config.Config) *AuthController {
	return &AuthController{servicio: servicio, cfg: cfg}
}

// Login maneja POST /api/auth/login
func (ctrl *AuthController) Login(c *gin.Context) {
	var req entidades.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequestResponse(c, "Datos de inicio de sesion invalidos", err)
		return
	}

	resp, err := ctrl.servicio.LoginUsuario(req)
	if err != nil {
		utils.ErrorResponse(c, http.StatusUnauthorized, err.Error(), nil)
		return
	}

	// Establecer cookies HttpOnly
	esDev := ctrl.cfg.EsDesarrollo()
	utils.SetAccessCookie(c, resp.AccessToken, esDev)
	utils.SetRefreshCookie(c, resp.RefreshToken, esDev, req.RememberMe)

	// En desarrollo, incluir tokens en body para debug con Postman
	if !esDev {
		resp.AccessToken = ""
		resp.RefreshToken = ""
	}

	utils.SuccessResponse(c, "Inicio de sesion exitoso", resp)
}

// LoginSuperAdmin maneja POST /api/auth/superadmin/login
func (ctrl *AuthController) LoginSuperAdmin(c *gin.Context) {
	var req entidades.LoginSuperAdminRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequestResponse(c, "Datos de inicio de sesion invalidos", err)
		return
	}

	resp, err := ctrl.servicio.LoginSuperAdmin(req)
	if err != nil {
		utils.ErrorResponse(c, http.StatusUnauthorized, err.Error(), nil)
		return
	}

	esDev := ctrl.cfg.EsDesarrollo()
	utils.SetAccessCookie(c, resp.AccessToken, esDev)
	utils.SetRefreshCookie(c, resp.RefreshToken, esDev, false)

	// En desarrollo, incluir tokens en body para debug con Postman
	if !esDev {
		resp.AccessToken = ""
		resp.RefreshToken = ""
	}

	utils.SuccessResponse(c, "Inicio de sesion de superadmin exitoso", resp)
}

// RefrescarToken maneja POST /api/auth/refresh
func (ctrl *AuthController) RefrescarToken(c *gin.Context) {
	// Obtener el refresh token desde la cookie
	refreshToken, err := utils.ObtenerTokenDeCookie(c, "refresh_token")
	if err != nil {
		utils.UnauthorizedResponse(c, "Token de refresco no encontrado")
		return
	}

	// Generar un nuevo access token usando el refresh token
	nuevoAccessToken, err := ctrl.servicio.RefrescarToken(refreshToken)
	if err != nil {
		utils.UnauthorizedResponse(c, err.Error())
		return
	}

	// Establecer la nueva cookie del access token
	esDev := ctrl.cfg.EsDesarrollo()
	utils.SetAccessCookie(c, nuevoAccessToken, esDev)

	respData := gin.H{"message": "Token refrescado exitosamente"}
	if esDev {
		respData["access_token"] = nuevoAccessToken
	}

	utils.SuccessResponse(c, "Token refrescado exitosamente", respData)
}

// Logout maneja POST /api/auth/logout
func (ctrl *AuthController) Logout(c *gin.Context) {
	// Limpiar todas las cookies de autenticacion
	esDev := ctrl.cfg.EsDesarrollo()
	utils.LimpiarCookiesAuth(c, esDev)
	utils.SuccessResponse(c, "Sesion cerrada exitosamente", nil)
}

// ObtenerPerfil maneja GET /api/auth/perfil
func (ctrl *AuthController) ObtenerPerfil(c *gin.Context) {
	// Obtener datos del usuario autenticado desde el contexto del middleware
	userID, _ := c.Get("user_id")
	tenantID, _ := c.Get("tenant_id")
	rol, _ := c.Get("rol")
	sedeID, _ := c.Get("sede_id")

	perfil := gin.H{
		"user_id":   userID,
		"tenant_id": tenantID,
		"rol":       rol,
		"sede_id":   sedeID,
	}

	utils.SuccessResponse(c, "Perfil obtenido exitosamente", perfil)
}

// CambiarContrasena maneja PUT /api/auth/cambiar-contrasena
func (ctrl *AuthController) CambiarContrasena(c *gin.Context) {
	var req entidades.CambiarContrasenaRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequestResponse(c, "Datos invalidos", err)
		return
	}

	// Obtener el ID del usuario y tenant desde el contexto
	userID := c.GetInt("user_id")
	tenantID, _ := c.Get("tenant_id")

	err := ctrl.servicio.CambiarContrasena(userID, tenantID.(string), req)
	if err != nil {
		utils.BadRequestResponse(c, err.Error(), nil)
		return
	}

	utils.SuccessResponse(c, "Contrasena cambiada exitosamente", nil)
}
