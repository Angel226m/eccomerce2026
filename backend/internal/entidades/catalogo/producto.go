package catalogo

import "time"

// Producto representa un producto del catalogo con todos sus atributos,
// precios, stock y configuracion de visibilidad.
type Producto struct {
	ID                    int64     `json:"id" db:"id"`
	TenantID              string    `json:"tenant_id" db:"tenant_id"`
	CategoriaID           *int      `json:"categoria_id,omitempty" db:"categoria_id"`
	MarcaID               *int      `json:"marca_id,omitempty" db:"marca_id"`
	UnidadMedidaID        *int      `json:"unidad_medida_id,omitempty" db:"unidad_medida_id"`
	ImpuestoID            *int      `json:"impuesto_id,omitempty" db:"impuesto_id"`
	Nombre                string    `json:"nombre" db:"nombre"`
	Descripcion           string    `json:"descripcion,omitempty" db:"descripcion"`
	DescripcionCorta      string    `json:"descripcion_corta,omitempty" db:"descripcion_corta"`
	CodigoBarras          string    `json:"codigo_barras,omitempty" db:"codigo_barras"`
	CodigoInterno         string    `json:"codigo_interno,omitempty" db:"codigo_interno"`
	CodigoProveedor       string    `json:"codigo_proveedor,omitempty" db:"codigo_proveedor"`
	PrecioCosto           float64   `json:"precio_costo" db:"precio_costo"`
	PrecioVenta           float64   `json:"precio_venta" db:"precio_venta"`
	PrecioMayoreo         *float64  `json:"precio_mayoreo,omitempty" db:"precio_mayoreo"`
	CantidadMinimaMayoreo *float64  `json:"cantidad_minima_mayoreo,omitempty" db:"cantidad_minima_mayoreo"`
	StockActual           float64   `json:"stock_actual" db:"stock_actual"`
	StockMinimo           float64   `json:"stock_minimo" db:"stock_minimo"`
	StockMaximo           *float64  `json:"stock_maximo,omitempty" db:"stock_maximo"`
	ImagenPrincipalURL    string    `json:"imagen_principal_url,omitempty" db:"imagen_principal_url"`
	PermiteVentaSinStock  bool      `json:"permite_venta_sin_stock" db:"permite_venta_sin_stock"`
	EsServicio            bool      `json:"es_servicio" db:"es_servicio"`
	TieneVariantes        bool      `json:"tiene_variantes" db:"tiene_variantes"`
	Destacado             bool      `json:"destacado" db:"destacado"`
	VisiblePortal         bool      `json:"visible_portal" db:"visible_portal"`
	Activo                bool      `json:"activo" db:"activo"`
	Eliminado             bool      `json:"eliminado" db:"eliminado"`
	CreatedAt             time.Time `json:"created_at" db:"created_at"`
	UpdatedAt             time.Time `json:"updated_at" db:"updated_at"`

	// Campos calculados (no almacenados en BD)
	CategoriaNombre string            `json:"categoria_nombre,omitempty" db:"-"`
	MarcaNombre     string            `json:"marca_nombre,omitempty" db:"-"`
	Imagenes        []ProductoImagen  `json:"imagenes,omitempty" db:"-"`
	Variantes       []VarianteProducto `json:"variantes,omitempty" db:"-"`
}

// NuevoProductoRequest datos necesarios para crear un nuevo producto
type NuevoProductoRequest struct {
	CategoriaID           *int     `json:"categoria_id"`
	MarcaID               *int     `json:"marca_id"`
	UnidadMedidaID        *int     `json:"unidad_medida_id"`
	ImpuestoID            *int     `json:"impuesto_id"`
	Nombre                string   `json:"nombre" validate:"required,min=2,max=300"`
	Descripcion           string   `json:"descripcion"`
	DescripcionCorta      string   `json:"descripcion_corta" validate:"omitempty,max=500"`
	CodigoBarras          string   `json:"codigo_barras" validate:"omitempty,max=50"`
	CodigoInterno         string   `json:"codigo_interno" validate:"omitempty,max=50"`
	CodigoProveedor       string   `json:"codigo_proveedor" validate:"omitempty,max=100"`
	PrecioCosto           float64  `json:"precio_costo" validate:"gte=0"`
	PrecioVenta           float64  `json:"precio_venta" validate:"required,gt=0"`
	PrecioMayoreo         *float64 `json:"precio_mayoreo"`
	CantidadMinimaMayoreo *float64 `json:"cantidad_minima_mayoreo"`
	StockActual           float64  `json:"stock_actual" validate:"gte=0"`
	StockMinimo           float64  `json:"stock_minimo" validate:"gte=0"`
	StockMaximo           *float64 `json:"stock_maximo"`
	ImagenPrincipalURL    string   `json:"imagen_principal_url"`
	PermiteVentaSinStock  bool     `json:"permite_venta_sin_stock"`
	EsServicio            bool     `json:"es_servicio"`
	TieneVariantes        bool     `json:"tiene_variantes"`
	Destacado             bool     `json:"destacado"`
	VisiblePortal         bool     `json:"visible_portal"`
}

// ActualizarProductoRequest datos opcionales para actualizar un producto existente
type ActualizarProductoRequest struct {
	CategoriaID           *int     `json:"categoria_id"`
	MarcaID               *int     `json:"marca_id"`
	UnidadMedidaID        *int     `json:"unidad_medida_id"`
	ImpuestoID            *int     `json:"impuesto_id"`
	Nombre                *string  `json:"nombre" validate:"omitempty,min=2,max=300"`
	Descripcion           *string  `json:"descripcion"`
	DescripcionCorta      *string  `json:"descripcion_corta" validate:"omitempty,max=500"`
	CodigoBarras          *string  `json:"codigo_barras"`
	CodigoInterno         *string  `json:"codigo_interno"`
	CodigoProveedor       *string  `json:"codigo_proveedor"`
	PrecioCosto           *float64 `json:"precio_costo"`
	PrecioVenta           *float64 `json:"precio_venta"`
	PrecioMayoreo         *float64 `json:"precio_mayoreo"`
	CantidadMinimaMayoreo *float64 `json:"cantidad_minima_mayoreo"`
	StockMinimo           *float64 `json:"stock_minimo"`
	StockMaximo           *float64 `json:"stock_maximo"`
	ImagenPrincipalURL    *string  `json:"imagen_principal_url"`
	PermiteVentaSinStock  *bool    `json:"permite_venta_sin_stock"`
	EsServicio            *bool    `json:"es_servicio"`
	TieneVariantes        *bool    `json:"tiene_variantes"`
	Destacado             *bool    `json:"destacado"`
	VisiblePortal         *bool    `json:"visible_portal"`
	Activo                *bool    `json:"activo"`
}

// ProductoFiltros parametros de busqueda y filtrado para listar productos
type ProductoFiltros struct {
	// Busqueda por texto libre (nombre, codigo, descripcion)
	Busqueda string `json:"busqueda"`

	// Filtros por relacion
	CategoriaID *int `json:"categoria_id"`
	MarcaID     *int `json:"marca_id"`

	// Filtros por precio
	PrecioMinimo *float64 `json:"precio_minimo"`
	PrecioMaximo *float64 `json:"precio_maximo"`

	// Filtros por estado y visibilidad
	Activo        *bool `json:"activo"`
	Destacado     *bool `json:"destacado"`
	VisiblePortal *bool `json:"visible_portal"`
	EsServicio    *bool `json:"es_servicio"`
	ConStock      *bool `json:"con_stock"`

	// Paginacion
	Pagina   int `json:"pagina"`
	Cantidad int `json:"cantidad"`

	// Ordenamiento (nombre, precio_venta, created_at, stock_actual)
	OrdenarPor string `json:"ordenar_por"`
	Direccion  string `json:"direccion"` // asc o desc
}
