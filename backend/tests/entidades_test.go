package tests

// =============================================================================
// Tests de Entidades — ShopFlow Backend
// Verifica inicialización, valores, JSON tags y lógica de los structs de dominio
// =============================================================================

import (
	"encoding/json"
	"testing"
	"time"

	entidadesAuth "github.com/shopflow/backend/internal/entidades/auth"
	entidadesCatalogo "github.com/shopflow/backend/internal/entidades/catalogo"
	entidadesClientes "github.com/shopflow/backend/internal/entidades/clientes"
	entidadesPedidos "github.com/shopflow/backend/internal/entidades/pedidos"
	entidadesVentas "github.com/shopflow/backend/internal/entidades/ventas"
)

// ─────────────────────────────────────────────
// Entidades AUTH
// ─────────────────────────────────────────────

func TestUsuarioEstructura(t *testing.T) {
	ahora := time.Now()
	sedeID := 3
	u := entidadesAuth.Usuario{
		ID:            1,
		TenantID:      "tenant-abc",
		SedeID:        &sedeID,
		Nombre:        "Juan",
		Apellidos:     "Pérez",
		Correo:        "juan@test.com",
		NumeroCelular: "987654321",
		Contrasena:    "hash123",
		Rol:           "ADMIN",
		Activo:        true,
		Eliminado:     false,
		CreatedAt:     ahora,
		UpdatedAt:     ahora,
	}

	if u.ID != 1 {
		t.Errorf("ID esperado 1, obtenido %d", u.ID)
	}
	if u.TenantID != "tenant-abc" {
		t.Errorf("TenantID esperado 'tenant-abc', obtenido '%s'", u.TenantID)
	}
	if u.SedeID == nil || *u.SedeID != 3 {
		t.Error("SedeID debería ser 3")
	}
	if u.Rol != "ADMIN" {
		t.Errorf("Rol esperado 'ADMIN', obtenido '%s'", u.Rol)
	}
	if !u.Activo {
		t.Error("Activo debería ser true")
	}
}

func TestUsuarioJSONNoExponedContrasena(t *testing.T) {
	u := entidadesAuth.Usuario{
		ID:         1,
		Nombre:     "Juan",
		Contrasena: "hash_secreto",
	}
	data, err := json.Marshal(u)
	if err != nil {
		t.Fatalf("Error al serializar Usuario: %v", err)
	}
	if string(data) == "" {
		t.Error("JSON no debería estar vacío")
	}
	// La contraseña tiene json:"-" → no debe aparecer en el JSON
	var m map[string]interface{}
	_ = json.Unmarshal(data, &m)
	if _, ok := m["contrasena"]; ok {
		t.Error("La contraseña NO debería aparecer en el JSON (tiene json:\"-\")")
	}
}

func TestLoginRequestCampos(t *testing.T) {
	req := entidadesAuth.LoginRequest{
		Correo:     "admin@shop.com",
		Contrasena: "pass1234",
		RememberMe: true,
	}
	if req.Correo != "admin@shop.com" {
		t.Errorf("Correo incorrecto: %s", req.Correo)
	}
	if !req.RememberMe {
		t.Error("RememberMe debería ser true")
	}
}

func TestLoginResponseJSON(t *testing.T) {
	resp := entidadesAuth.LoginResponse{
		Usuario: entidadesAuth.UsuarioInfo{
			ID:       1,
			TenantID: "tenant-xyz",
			Nombre:   "Ana",
			Rol:      "VENDEDOR",
		},
		AccessToken:  "access.jwt.token",
		RefreshToken: "refresh.jwt.token",
	}
	data, err := json.Marshal(resp)
	if err != nil {
		t.Fatalf("Error al serializar LoginResponse: %v", err)
	}
	var parsed map[string]interface{}
	if err := json.Unmarshal(data, &parsed); err != nil {
		t.Fatalf("Error al deserializar: %v", err)
	}
	if _, ok := parsed["access_token"]; !ok {
		t.Error("access_token debería estar en el JSON")
	}
	if _, ok := parsed["usuario"]; !ok {
		t.Error("usuario debería estar en el JSON")
	}
}

func TestNuevoUsuarioRequestCampos(t *testing.T) {
	sedeID := 5
	req := entidadesAuth.NuevoUsuarioRequest{
		Nombre:        "María",
		Apellidos:     "García",
		Correo:        "maria@shop.com",
		NumeroCelular: "999888777",
		Contrasena:    "securepass",
		Rol:           "CAJERO",
		SedeID:        &sedeID,
	}
	if req.Rol != "CAJERO" {
		t.Errorf("Rol incorrecto: %s", req.Rol)
	}
	if req.SedeID == nil || *req.SedeID != 5 {
		t.Error("SedeID debería ser 5")
	}
}

func TestActualizarUsuarioRequestCamposOpcionales(t *testing.T) {
	// Puede tener todos los campos nil (actualización parcial)
	req := entidadesAuth.ActualizarUsuarioRequest{}
	if req.Nombre != nil {
		t.Error("Nombre debería ser nil por defecto")
	}
	if req.Rol != nil {
		t.Error("Rol debería ser nil por defecto")
	}
	if req.Activo != nil {
		t.Error("Activo debería ser nil por defecto")
	}
}

func TestCambiarContrasenaRequest(t *testing.T) {
	req := entidadesAuth.CambiarContrasenaRequest{
		ContrasenaActual: "vieja123",
		ContrasenaNueva:  "nueva456",
	}
	if req.ContrasenaActual != "vieja123" {
		t.Errorf("ContrasenaActual incorrecto: %s", req.ContrasenaActual)
	}
	if req.ContrasenaNueva != "nueva456" {
		t.Errorf("ContrasenaNueva incorrecto: %s", req.ContrasenaNueva)
	}
}

func TestSuperAdminEstructura(t *testing.T) {
	sa := entidadesAuth.SuperAdmin{
		ID:        10,
		Nombre:    "Luis",
		Apellidos: "Torres",
		Correo:    "super@admin.com",
		Nivel:     "superadmin",
		Activo:    true,
		Eliminado: false,
		CreatedAt: time.Now(),
	}
	if sa.ID != 10 {
		t.Errorf("ID esperado 10, obtenido %d", sa.ID)
	}
	if sa.Nivel != "superadmin" {
		t.Errorf("Nivel incorrecto: %s", sa.Nivel)
	}
}

func TestSuperAdminJSONOcultoContrasena(t *testing.T) {
	sa := entidadesAuth.SuperAdmin{
		ID:         1,
		Nombre:     "Admin",
		Contrasena: "super_secret_hash",
	}
	data, _ := json.Marshal(sa)
	var m map[string]interface{}
	_ = json.Unmarshal(data, &m)
	if _, ok := m["contrasena"]; ok {
		t.Error("Contrasena no debe aparecer en JSON del SuperAdmin")
	}
}

func TestLoginSuperAdminRequest(t *testing.T) {
	req := entidadesAuth.LoginSuperAdminRequest{
		Correo:     "root@platform.com",
		Contrasena: "rootpass123",
	}
	if req.Correo == "" || req.Contrasena == "" {
		t.Error("LoginSuperAdminRequest no debería tener campos vacíos")
	}
}

// ─────────────────────────────────────────────
// Entidades CATÁLOGO
// ─────────────────────────────────────────────

func TestProductoEstructura(t *testing.T) {
	precioMayoreo := 80.0
	p := entidadesCatalogo.Producto{
		ID:           1,
		TenantID:     "tenant-001",
		Nombre:       "Laptop HP",
		PrecioCosto:  500.0,
		PrecioVenta:  999.99,
		PrecioMayoreo: &precioMayoreo,
		StockActual:  50,
		StockMinimo:  5,
		Activo:       true,
		EsServicio:   false,
	}
	if p.PrecioVenta <= p.PrecioCosto {
		t.Error("PrecioVenta debería ser mayor que PrecioCosto")
	}
	if p.PrecioMayoreo == nil || *p.PrecioMayoreo != 80.0 {
		t.Error("PrecioMayoreo debería ser 80.0")
	}
	if p.EsServicio {
		t.Error("EsServicio debería ser false")
	}
}

func TestProductoJSONEstado(t *testing.T) {
	p := entidadesCatalogo.Producto{
		ID:          1,
		Nombre:      "Producto Test",
		PrecioVenta: 10.0,
		Activo:      true,
		Eliminado:   false,
	}
	data, err := json.Marshal(p)
	if err != nil {
		t.Fatalf("Error serializando Producto: %v", err)
	}
	var m map[string]interface{}
	_ = json.Unmarshal(data, &m)
	if _, ok := m["nombre"]; !ok {
		t.Error("nombre debería estar en JSON")
	}
	if _, ok := m["precio_venta"]; !ok {
		t.Error("precio_venta debería estar en JSON")
	}
}

func TestNuevoProductoRequestValidacion(t *testing.T) {
	req := entidadesCatalogo.NuevoProductoRequest{
		Nombre:      "Silla Ergonómica",
		PrecioVenta: 299.99,
		PrecioCosto: 150.0,
		StockActual: 10,
		StockMinimo: 2,
	}
	if req.PrecioVenta <= 0 {
		t.Error("PrecioVenta debería ser mayor que 0")
	}
	if req.StockActual < 0 {
		t.Error("StockActual no debería ser negativo")
	}
}

func TestCategoriaEstructura(t *testing.T) {
	padreID := 1
	c := entidadesCatalogo.Categoria{
		ID:               5,
		TenantID:         "tenant-001",
		CategoriaPadreID: &padreID,
		Nombre:           "Electrónica",
		Slug:             "electronica",
		Orden:            1,
		Activo:           true,
		Eliminado:        false,
	}
	if c.Nombre != "Electrónica" {
		t.Errorf("Nombre incorrecto: %s", c.Nombre)
	}
	if c.CategoriaPadreID == nil || *c.CategoriaPadreID != 1 {
		t.Error("CategoriaPadreID debería ser 1")
	}
}

func TestNuevaCategoriaRequest(t *testing.T) {
	req := entidadesCatalogo.NuevaCategoriaRequest{
		Nombre: "Muebles",
		Orden:  2,
		Slug:   "muebles",
	}
	if req.Nombre == "" {
		t.Error("Nombre no debería estar vacío")
	}
	if req.Orden < 0 {
		t.Error("Orden no debería ser negativo")
	}
}

func TestActualizarCategoriaRequestOpcional(t *testing.T) {
	req := entidadesCatalogo.ActualizarCategoriaRequest{}
	if req.Nombre != nil || req.Activo != nil {
		t.Error("Todos los campos deberían ser nil (actualización parcial)")
	}
}

// ─────────────────────────────────────────────
// Entidades CLIENTES
// ─────────────────────────────────────────────

func TestClienteEstructura(t *testing.T) {
	puntos := 150
	c := entidadesClientes.Cliente{
		ID:              1,
		TenantID:        "tenant-abc",
		TipoDocumento:   "DNI",
		NumeroDocumento: "12345678",
		Nombres:         "Carlos",
		Apellidos:       "Ramírez",
		Correo:          "carlos@mail.com",
		PuntosFidelidad: puntos,
		TotalCompras:    500.0,
		NumeroCompras:   3,
		Activo:          true,
		Eliminado:       false,
	}
	if c.TipoDocumento != "DNI" {
		t.Errorf("TipoDocumento incorrecto: %s", c.TipoDocumento)
	}
	if c.PuntosFidelidad != 150 {
		t.Errorf("PuntosFidelidad incorrecto: %d", c.PuntosFidelidad)
	}
	if c.TotalCompras <= 0 {
		t.Error("TotalCompras debería ser mayor que 0")
	}
}

func TestClienteJSONOcultaContrasena(t *testing.T) {
	c := entidadesClientes.Cliente{
		ID:         1,
		Nombres:    "Pedro",
		Contrasena: "hash_oculto",
	}
	data, _ := json.Marshal(c)
	var m map[string]interface{}
	_ = json.Unmarshal(data, &m)
	if _, ok := m["contrasena"]; ok {
		t.Error("Contrasena NO debe aparecer en JSON del Cliente")
	}
}

func TestNuevoClienteRequestCampos(t *testing.T) {
	req := entidadesClientes.NuevoClienteRequest{
		TipoDocumento:   "RUC",
		NumeroDocumento: "20512345678",
		RazonSocial:     "Mi Empresa S.A.C.",
		Correo:          "empresa@ruc.com",
		CrearCuenta:     true,
	}
	if req.TipoDocumento != "RUC" {
		t.Errorf("TipoDocumento incorrecto: %s", req.TipoDocumento)
	}
	if !req.CrearCuenta {
		t.Error("CrearCuenta debería ser true")
	}
}

// ─────────────────────────────────────────────
// Entidades PEDIDOS
// ─────────────────────────────────────────────

func TestPedidoEstructura(t *testing.T) {
	ahora := time.Now()
	p := entidadesPedidos.Pedido{
		ID:           1,
		TenantID:     "tenant-001",
		ClienteID:    5,
		NumeroPedido: "PED-2025-000001",
		Origen:       "portal",
		Estado:       "pendiente",
		TipoEntrega:  "delivery",
		Subtotal:     100.0,
		IGV:          18.0,
		Total:        118.0,
		EstadoPago:   "pendiente",
		CreatedAt:    ahora,
	}
	if p.Total != p.Subtotal+p.IGV {
		t.Errorf("Total debería ser Subtotal+IGV=%.2f, obtenido %.2f", p.Subtotal+p.IGV, p.Total)
	}
	if p.Estado != "pendiente" {
		t.Errorf("Estado incorrecto: %s", p.Estado)
	}
}

func TestDetallePedidoEstructura(t *testing.T) {
	d := entidadesPedidos.DetallePedido{
		ID:             1,
		PedidoID:       1,
		ProductoID:     10,
		Cantidad:       3,
		PrecioUnitario: 50.0,
		Subtotal:       150.0,
	}
	esperado := d.Cantidad * d.PrecioUnitario
	if d.Subtotal != esperado {
		t.Errorf("Subtotal esperado %.2f, obtenido %.2f", esperado, d.Subtotal)
	}
}

func TestPedidoDetallesCalculados(t *testing.T) {
	p := entidadesPedidos.Pedido{
		ID:       1,
		TenantID: "t1",
		Detalles: []entidadesPedidos.DetallePedido{
			{ID: 1, ProductoID: 1, Cantidad: 2, PrecioUnitario: 25.0, Subtotal: 50.0},
			{ID: 2, ProductoID: 2, Cantidad: 1, PrecioUnitario: 100.0, Subtotal: 100.0},
		},
	}
	if len(p.Detalles) != 2 {
		t.Errorf("Detalles esperados 2, obtenidos %d", len(p.Detalles))
	}
	totalCalculado := 0.0
	for _, d := range p.Detalles {
		totalCalculado += d.Subtotal
	}
	if totalCalculado != 150.0 {
		t.Errorf("Total calculado incorrecto: %.2f", totalCalculado)
	}
}

// ─────────────────────────────────────────────
// Entidades VENTAS
// ─────────────────────────────────────────────

func TestVentaEstructura(t *testing.T) {
	ahora := time.Now()
	v := entidadesVentas.Venta{
		ID:              1,
		TenantID:        "tenant-001",
		UsuarioID:       2,
		SedeID:          1,
		NumeroVenta:     "VNT-2025-000001",
		TipoComprobante: "BOLETA",
		Subtotal:        100.0,
		IGV:             18.0,
		Total:           118.0,
		Estado:          "completada",
		CreatedAt:       ahora,
	}
	if v.Total != v.Subtotal+v.IGV {
		t.Errorf("Total esperado %.2f, obtenido %.2f", v.Subtotal+v.IGV, v.Total)
	}
	if v.TipoComprobante != "BOLETA" {
		t.Errorf("TipoComprobante incorrecto: %s", v.TipoComprobante)
	}
}

func TestDetalleVentaMargen(t *testing.T) {
	dv := entidadesVentas.DetalleVenta{
		ID:             1,
		VentaID:        1,
		ProductoID:     5,
		Cantidad:       4,
		PrecioUnitario: 25.0,
		CostoUnitario:  10.0,
		Subtotal:       100.0,
	}
	margen := (dv.PrecioUnitario - dv.CostoUnitario) * dv.Cantidad
	if margen != 60.0 {
		t.Errorf("Margen esperado 60.0, obtenido %.2f", margen)
	}
}

func TestPagoVentaEstructura(t *testing.T) {
	ahora := time.Now()
	pago := entidadesVentas.PagoVenta{
		ID:           1,
		TenantID:     "tenant-001",
		VentaID:      1,
		MetodoPagoID: 2,
		Monto:        118.0,
		CreatedAt:    ahora,
	}
	if pago.Monto <= 0 {
		t.Error("Monto de pago debería ser mayor que 0")
	}
}

func TestVentaConDetallesYPagos(t *testing.T) {
	v := entidadesVentas.Venta{
		ID:       1,
		TenantID: "t1",
		Total:    200.0,
		Detalles: []entidadesVentas.DetalleVenta{
			{ID: 1, Cantidad: 2, PrecioUnitario: 100.0, Subtotal: 200.0},
		},
		Pagos: []entidadesVentas.PagoVenta{
			{ID: 1, Monto: 200.0},
		},
	}
	if len(v.Detalles) != 1 {
		t.Errorf("Esperado 1 detalle, obtenidos %d", len(v.Detalles))
	}
	if len(v.Pagos) != 1 {
		t.Errorf("Esperado 1 pago, obtenidos %d", len(v.Pagos))
	}
	if v.Pagos[0].Monto != v.Total {
		t.Error("El pago debería cubrir el total de la venta")
	}
}

// ─────────────────────────────────────────────
// Tests de serialización / deserialización JSON
// ─────────────────────────────────────────────

func TestUsuarioDesdeJSON(t *testing.T) {
	rawJSON := `{
		"id": 42,
		"tenant_id": "tenant-test",
		"nombre": "Laura",
		"apellidos": "López",
		"correo": "laura@test.com",
		"rol": "ADMIN",
		"activo": true
	}`
	var u entidadesAuth.Usuario
	if err := json.Unmarshal([]byte(rawJSON), &u); err != nil {
		t.Fatalf("Error al deserializar Usuario: %v", err)
	}
	if u.ID != 42 {
		t.Errorf("ID esperado 42, obtenido %d", u.ID)
	}
	if u.Nombre != "Laura" {
		t.Errorf("Nombre esperado 'Laura', obtenido '%s'", u.Nombre)
	}
	if !u.Activo {
		t.Error("Activo debería ser true")
	}
}

func TestProductoDesdeJSON(t *testing.T) {
	rawJSON := `{
		"id": 10,
		"tenant_id": "tenant-001",
		"nombre": "Monitor 24\"",
		"precio_venta": 450.00,
		"precio_costo": 300.00,
		"stock_actual": 20,
		"activo": true
	}`
	var p entidadesCatalogo.Producto
	if err := json.Unmarshal([]byte(rawJSON), &p); err != nil {
		t.Fatalf("Error al deserializar Producto: %v", err)
	}
	if p.PrecioVenta != 450.00 {
		t.Errorf("PrecioVenta incorrecto: %.2f", p.PrecioVenta)
	}
	if p.StockActual != 20 {
		t.Errorf("StockActual incorrecto: %.0f", p.StockActual)
	}
}
