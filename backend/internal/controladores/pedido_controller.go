package controladores

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/shopflow/backend/internal/config"
	entidades "github.com/shopflow/backend/internal/entidades/pedidos"
	servicios "github.com/shopflow/backend/internal/servicios/pedidos"
	"github.com/shopflow/backend/internal/utils"
)

// PedidoController maneja las rutas de gestion de pedidos
type PedidoController struct {
	servicio *servicios.PedidoServicio
	cfg      *config.Config
}

// NuevoPedidoController crea una nueva instancia del controlador de pedidos
func NuevoPedidoController(servicio *servicios.PedidoServicio, cfg *config.Config) *PedidoController {
	return &PedidoController{servicio: servicio, cfg: cfg}
}

// Crear maneja POST /api/pedidos
func (ctrl *PedidoController) Crear(c *gin.Context) {
	var req entidades.NuevoPedidoRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequestResponse(c, "Datos de pedido invalidos", err)
		return
	}

	tenantID, _ := c.Get("tenant_id")

	pedido, err := ctrl.servicio.Crear(tenantID.(string), req)
	if err != nil {
		utils.BadRequestResponse(c, err.Error(), nil)
		return
	}

	utils.CreatedResponse(c, "Pedido creado exitosamente", pedido)
}

// ObtenerPorID maneja GET /api/pedidos/:id
func (ctrl *PedidoController) ObtenerPorID(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		utils.BadRequestResponse(c, "ID de pedido invalido", err)
		return
	}

	tenantID, _ := c.Get("tenant_id")

	pedido, err := ctrl.servicio.ObtenerPorID(id, tenantID.(string))
	if err != nil {
		utils.NotFoundResponse(c, "Pedido no encontrado")
		return
	}

	utils.SuccessResponse(c, "Pedido obtenido exitosamente", pedido)
}

// Listar maneja GET /api/pedidos
func (ctrl *PedidoController) Listar(c *gin.Context) {
	tenantID, _ := c.Get("tenant_id")
	pagina, limite := utils.ValidarPaginacion(c)

	estado := c.Query("estado")
	var sedeID *int
	if sid := c.Query("sede_id"); sid != "" {
		parsed, err := strconv.Atoi(sid)
		if err == nil {
			sedeID = &parsed
		}
	}

	pedidos, total, err := ctrl.servicio.Listar(tenantID.(string), pagina, limite, estado, sedeID)
	if err != nil {
		utils.InternalErrorResponse(c, "Error al listar pedidos")
		return
	}

	utils.PaginatedResponse(c, "Pedidos obtenidos exitosamente", pedidos, total, pagina, limite)
}

// CambiarEstado maneja PUT /api/pedidos/:id/estado
func (ctrl *PedidoController) CambiarEstado(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		utils.BadRequestResponse(c, "ID de pedido invalido", err)
		return
	}

	var req struct {
		Estado string `json:"estado" validate:"required"`
		Motivo string `json:"motivo"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequestResponse(c, "Datos de estado invalidos", err)
		return
	}

	tenantID, _ := c.Get("tenant_id")
	userID := c.GetInt("user_id")

	err = ctrl.servicio.CambiarEstado(id, tenantID.(string), req.Estado, userID, req.Motivo)
	if err != nil {
		utils.BadRequestResponse(c, err.Error(), nil)
		return
	}

	utils.SuccessResponse(c, "Estado del pedido actualizado exitosamente", nil)
}

// RegistrarPago maneja POST /api/pedidos/:id/pagos
func (ctrl *PedidoController) RegistrarPago(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		utils.BadRequestResponse(c, "ID de pedido invalido", err)
		return
	}

	var req entidades.PagoPedidoRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequestResponse(c, "Datos de pago invalidos", err)
		return
	}

	tenantID, _ := c.Get("tenant_id")

	err = ctrl.servicio.RegistrarPago(id, tenantID.(string), req)
	if err != nil {
		utils.BadRequestResponse(c, err.Error(), nil)
		return
	}

	utils.CreatedResponse(c, "Pago registrado exitosamente", nil)
}

// ConvertirAVenta maneja POST /api/pedidos/:id/convertir-venta
func (ctrl *PedidoController) ConvertirAVenta(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		utils.BadRequestResponse(c, "ID de pedido invalido", err)
		return
	}

	tenantID, _ := c.Get("tenant_id")
	userID := c.GetInt("user_id")
	sedeID := c.GetInt("sede_id")

	venta, err := ctrl.servicio.ConvertirAVenta(id, tenantID.(string), userID, sedeID)
	if err != nil {
		utils.BadRequestResponse(c, err.Error(), nil)
		return
	}

	utils.CreatedResponse(c, "Pedido convertido a venta exitosamente", venta)
}
