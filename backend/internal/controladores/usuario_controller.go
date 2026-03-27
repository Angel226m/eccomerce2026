package controladores

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/shopflow/backend/internal/config"
	entidades "github.com/shopflow/backend/internal/entidades/auth"
	servicios "github.com/shopflow/backend/internal/servicios/auth"
	"github.com/shopflow/backend/internal/utils"
)

// UsuarioController maneja las rutas de gestion de usuarios
type UsuarioController struct {
	servicio *servicios.UsuarioServicio
	cfg      *config.Config
}

// NuevoUsuarioController crea una nueva instancia del controlador de usuarios
func NuevoUsuarioController(servicio *servicios.UsuarioServicio, cfg *config.Config) *UsuarioController {
	return &UsuarioController{servicio: servicio, cfg: cfg}
}

// Crear maneja POST /api/usuarios
// Crea un nuevo usuario dentro del tenant autenticado
func (ctrl *UsuarioController) Crear(c *gin.Context) {
	var req entidades.NuevoUsuarioRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequestResponse(c, "Datos de usuario invalidos", err)
		return
	}

	// Obtener el tenant_id del contexto (inyectado por el middleware de autenticacion)
	tenantID, _ := c.Get("tenant_id")

	usuario, err := ctrl.servicio.Crear(tenantID.(string), req)
	if err != nil {
		utils.BadRequestResponse(c, err.Error(), nil)
		return
	}

	utils.CreatedResponse(c, "Usuario creado exitosamente", usuario)
}

// ObtenerPorID maneja GET /api/usuarios/:id
// Obtiene un usuario por su ID dentro del tenant
func (ctrl *UsuarioController) ObtenerPorID(c *gin.Context) {
	// Parsear el ID del parametro de la URL
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.BadRequestResponse(c, "ID de usuario invalido", err)
		return
	}

	tenantID, _ := c.Get("tenant_id")

	usuario, err := ctrl.servicio.ObtenerPorID(tenantID.(string), id)
	if err != nil {
		utils.NotFoundResponse(c, "Usuario no encontrado")
		return
	}

	utils.SuccessResponse(c, "Usuario obtenido exitosamente", usuario)
}

// Listar maneja GET /api/usuarios
// Lista todos los usuarios del tenant con paginacion
func (ctrl *UsuarioController) Listar(c *gin.Context) {
	tenantID, _ := c.Get("tenant_id")
	pagina, limite := utils.ValidarPaginacion(c)

	usuarios, total, err := ctrl.servicio.Listar(tenantID.(string), pagina, limite)
	if err != nil {
		utils.InternalErrorResponse(c, "Error al listar usuarios")
		return
	}

	utils.PaginatedResponse(c, "Usuarios obtenidos exitosamente", usuarios, total, pagina, limite)
}

// Actualizar maneja PUT /api/usuarios/:id
// Actualiza los datos de un usuario existente
func (ctrl *UsuarioController) Actualizar(c *gin.Context) {
	// Parsear el ID del parametro de la URL
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.BadRequestResponse(c, "ID de usuario invalido", err)
		return
	}

	var req entidades.ActualizarUsuarioRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequestResponse(c, "Datos de actualizacion invalidos", err)
		return
	}

	tenantID, _ := c.Get("tenant_id")

	usuario, err := ctrl.servicio.Actualizar(tenantID.(string), id, req)
	if err != nil {
		utils.BadRequestResponse(c, err.Error(), nil)
		return
	}

	utils.SuccessResponse(c, "Usuario actualizado exitosamente", usuario)
}

// Eliminar maneja DELETE /api/usuarios/:id
// Realiza eliminacion logica de un usuario (soft delete)
func (ctrl *UsuarioController) Eliminar(c *gin.Context) {
	// Parsear el ID del parametro de la URL
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.BadRequestResponse(c, "ID de usuario invalido", err)
		return
	}

	tenantID, _ := c.Get("tenant_id")

	err = ctrl.servicio.Eliminar(tenantID.(string), id)
	if err != nil {
		utils.BadRequestResponse(c, err.Error(), nil)
		return
	}

	utils.SuccessResponse(c, "Usuario eliminado exitosamente", nil)
}
