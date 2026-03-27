package controladores

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/shopflow/backend/internal/config"
	entidades "github.com/shopflow/backend/internal/entidades/catalogo"
	servicios "github.com/shopflow/backend/internal/servicios/catalogo"
	"github.com/shopflow/backend/internal/utils"
)

// MarcaController maneja las rutas de gestion de marcas de productos
type MarcaController struct {
	servicio *servicios.MarcaServicio
	cfg      *config.Config
}

// NuevoMarcaController crea una nueva instancia del controlador de marcas
func NuevoMarcaController(servicio *servicios.MarcaServicio, cfg *config.Config) *MarcaController {
	return &MarcaController{servicio: servicio, cfg: cfg}
}

// Crear maneja POST /api/marcas
// Crea una nueva marca dentro del tenant
func (ctrl *MarcaController) Crear(c *gin.Context) {
	var req entidades.NuevaMarcaRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequestResponse(c, "Datos de marca invalidos", err)
		return
	}

	tenantID, _ := c.Get("tenant_id")

	marca, err := ctrl.servicio.Crear(tenantID.(string), req)
	if err != nil {
		utils.BadRequestResponse(c, err.Error(), nil)
		return
	}

	utils.CreatedResponse(c, "Marca creada exitosamente", marca)
}

// ObtenerPorID maneja GET /api/marcas/:id
// Obtiene una marca por su ID
func (ctrl *MarcaController) ObtenerPorID(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.BadRequestResponse(c, "ID de marca invalido", err)
		return
	}

	tenantID, _ := c.Get("tenant_id")

	marca, err := ctrl.servicio.ObtenerPorID(tenantID.(string), id)
	if err != nil {
		utils.NotFoundResponse(c, "Marca no encontrada")
		return
	}

	utils.SuccessResponse(c, "Marca obtenida exitosamente", marca)
}

// Listar maneja GET /api/marcas
// Lista todas las marcas del tenant con paginacion
func (ctrl *MarcaController) Listar(c *gin.Context) {
	tenantID, _ := c.Get("tenant_id")
	pagina, limite := utils.ValidarPaginacion(c)

	marcas, total, err := ctrl.servicio.Listar(tenantID.(string), pagina, limite)
	if err != nil {
		utils.InternalErrorResponse(c, "Error al listar marcas")
		return
	}

	utils.PaginatedResponse(c, "Marcas obtenidas exitosamente", marcas, total, pagina, limite)
}

// Actualizar maneja PUT /api/marcas/:id
// Actualiza los datos de una marca existente
func (ctrl *MarcaController) Actualizar(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.BadRequestResponse(c, "ID de marca invalido", err)
		return
	}

	var req entidades.ActualizarMarcaRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequestResponse(c, "Datos de actualizacion invalidos", err)
		return
	}

	tenantID, _ := c.Get("tenant_id")

	marca, err := ctrl.servicio.Actualizar(tenantID.(string), id, req)
	if err != nil {
		utils.BadRequestResponse(c, err.Error(), nil)
		return
	}

	utils.SuccessResponse(c, "Marca actualizada exitosamente", marca)
}

// Eliminar maneja DELETE /api/marcas/:id
// Realiza eliminacion logica de una marca (soft delete)
func (ctrl *MarcaController) Eliminar(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.BadRequestResponse(c, "ID de marca invalido", err)
		return
	}

	tenantID, _ := c.Get("tenant_id")

	err = ctrl.servicio.Eliminar(tenantID.(string), id)
	if err != nil {
		utils.BadRequestResponse(c, err.Error(), nil)
		return
	}

	utils.SuccessResponse(c, "Marca eliminada exitosamente", nil)
}
