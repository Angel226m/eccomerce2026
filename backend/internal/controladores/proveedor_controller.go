package controladores

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/shopflow/backend/internal/config"
	entidades "github.com/shopflow/backend/internal/entidades/inventario"
	servicios "github.com/shopflow/backend/internal/servicios/inventario"
	"github.com/shopflow/backend/internal/utils"
)

// ProveedorController maneja las rutas de gestion de proveedores
type ProveedorController struct {
	servicio *servicios.ProveedorServicio
	cfg      *config.Config
}

// NuevoProveedorController crea una nueva instancia del controlador de proveedores
func NuevoProveedorController(servicio *servicios.ProveedorServicio, cfg *config.Config) *ProveedorController {
	return &ProveedorController{servicio: servicio, cfg: cfg}
}

// Crear maneja POST /api/proveedores
func (ctrl *ProveedorController) Crear(c *gin.Context) {
	var req entidades.NuevoProveedorRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequestResponse(c, "Datos de proveedor invalidos", err)
		return
	}

	tenantID, _ := c.Get("tenant_id")

	proveedor, err := ctrl.servicio.Crear(tenantID.(string), req)
	if err != nil {
		utils.BadRequestResponse(c, err.Error(), nil)
		return
	}

	utils.CreatedResponse(c, "Proveedor creado exitosamente", proveedor)
}

// ObtenerPorID maneja GET /api/proveedores/:id
func (ctrl *ProveedorController) ObtenerPorID(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.BadRequestResponse(c, "ID de proveedor invalido", err)
		return
	}

	tenantID, _ := c.Get("tenant_id")

	proveedor, err := ctrl.servicio.ObtenerPorID(tenantID.(string), id)
	if err != nil {
		utils.NotFoundResponse(c, "Proveedor no encontrado")
		return
	}

	utils.SuccessResponse(c, "Proveedor obtenido exitosamente", proveedor)
}

// Listar maneja GET /api/proveedores
func (ctrl *ProveedorController) Listar(c *gin.Context) {
	tenantID, _ := c.Get("tenant_id")
	pagina, limite := utils.ValidarPaginacion(c)

	proveedores, total, err := ctrl.servicio.Listar(tenantID.(string), pagina, limite)
	if err != nil {
		utils.InternalErrorResponse(c, "Error al listar proveedores")
		return
	}

	utils.PaginatedResponse(c, "Proveedores obtenidos exitosamente", proveedores, total, pagina, limite)
}

// Actualizar maneja PUT /api/proveedores/:id
func (ctrl *ProveedorController) Actualizar(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.BadRequestResponse(c, "ID de proveedor invalido", err)
		return
	}

	var req entidades.ActualizarProveedorRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequestResponse(c, "Datos de actualizacion invalidos", err)
		return
	}

	tenantID, _ := c.Get("tenant_id")

	proveedor, err := ctrl.servicio.Actualizar(tenantID.(string), id, req)
	if err != nil {
		utils.BadRequestResponse(c, err.Error(), nil)
		return
	}

	utils.SuccessResponse(c, "Proveedor actualizado exitosamente", proveedor)
}

// Eliminar maneja DELETE /api/proveedores/:id
func (ctrl *ProveedorController) Eliminar(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.BadRequestResponse(c, "ID de proveedor invalido", err)
		return
	}

	tenantID, _ := c.Get("tenant_id")

	err = ctrl.servicio.Eliminar(tenantID.(string), id)
	if err != nil {
		utils.BadRequestResponse(c, err.Error(), nil)
		return
	}

	utils.SuccessResponse(c, "Proveedor eliminado exitosamente", nil)
}
