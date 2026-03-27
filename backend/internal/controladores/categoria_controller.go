package controladores

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/shopflow/backend/internal/config"
	entidades "github.com/shopflow/backend/internal/entidades/catalogo"
	servicios "github.com/shopflow/backend/internal/servicios/catalogo"
	"github.com/shopflow/backend/internal/utils"
)

// CategoriaController maneja las rutas de gestion de categorias de productos
type CategoriaController struct {
	servicio *servicios.CategoriaServicio
	cfg      *config.Config
}

// NuevoCategoriaController crea una nueva instancia del controlador de categorias
func NuevoCategoriaController(servicio *servicios.CategoriaServicio, cfg *config.Config) *CategoriaController {
	return &CategoriaController{servicio: servicio, cfg: cfg}
}

// Crear maneja POST /api/categorias
func (ctrl *CategoriaController) Crear(c *gin.Context) {
	var req entidades.NuevaCategoriaRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequestResponse(c, "Datos de categoria invalidos", err)
		return
	}

	tenantID, _ := c.Get("tenant_id")

	categoria, err := ctrl.servicio.Crear(tenantID.(string), req)
	if err != nil {
		utils.BadRequestResponse(c, err.Error(), nil)
		return
	}

	utils.CreatedResponse(c, "Categoria creada exitosamente", categoria)
}

// ObtenerPorID maneja GET /api/categorias/:id
func (ctrl *CategoriaController) ObtenerPorID(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.BadRequestResponse(c, "ID de categoria invalido", err)
		return
	}

	tenantID, _ := c.Get("tenant_id")

	categoria, err := ctrl.servicio.ObtenerPorID(tenantID.(string), id)
	if err != nil {
		utils.NotFoundResponse(c, "Categoria no encontrada")
		return
	}

	utils.SuccessResponse(c, "Categoria obtenida exitosamente", categoria)
}

// Listar maneja GET /api/categorias
func (ctrl *CategoriaController) Listar(c *gin.Context) {
	tenantID, _ := c.Get("tenant_id")
	pagina, limite := utils.ValidarPaginacion(c)

	categorias, total, err := ctrl.servicio.Listar(tenantID.(string), pagina, limite)
	if err != nil {
		utils.InternalErrorResponse(c, "Error al listar categorias")
		return
	}

	utils.PaginatedResponse(c, "Categorias obtenidas exitosamente", categorias, total, pagina, limite)
}

// Actualizar maneja PUT /api/categorias/:id
func (ctrl *CategoriaController) Actualizar(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.BadRequestResponse(c, "ID de categoria invalido", err)
		return
	}

	var req entidades.ActualizarCategoriaRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequestResponse(c, "Datos de actualizacion invalidos", err)
		return
	}

	tenantID, _ := c.Get("tenant_id")

	categoria, err := ctrl.servicio.Actualizar(tenantID.(string), id, req)
	if err != nil {
		utils.BadRequestResponse(c, err.Error(), nil)
		return
	}

	utils.SuccessResponse(c, "Categoria actualizada exitosamente", categoria)
}

// Eliminar maneja DELETE /api/categorias/:id
func (ctrl *CategoriaController) Eliminar(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.BadRequestResponse(c, "ID de categoria invalido", err)
		return
	}

	tenantID, _ := c.Get("tenant_id")

	err = ctrl.servicio.Eliminar(tenantID.(string), id)
	if err != nil {
		utils.BadRequestResponse(c, err.Error(), nil)
		return
	}

	utils.SuccessResponse(c, "Categoria eliminada exitosamente", nil)
}
