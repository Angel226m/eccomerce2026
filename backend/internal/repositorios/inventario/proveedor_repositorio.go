// Paquete inventario contiene los repositorios de acceso a datos
// del modulo de inventario (proveedores, ordenes de compra, movimientos).
package inventario

import (
	"database/sql"

	entidades "github.com/shopflow/backend/internal/entidades/inventario"
)

// ProveedorRepositorio gestiona el acceso a datos de los proveedores
type ProveedorRepositorio struct {
	db *sql.DB
}

// NuevoProveedorRepositorio crea una nueva instancia de ProveedorRepositorio
func NuevoProveedorRepositorio(db *sql.DB) *ProveedorRepositorio {
	return &ProveedorRepositorio{db: db}
}

// Crear inserta un nuevo proveedor en la base de datos y retorna el ID y timestamps generados
func (r *ProveedorRepositorio) Crear(p *entidades.Proveedor) error {
	return r.db.QueryRow(`
		INSERT INTO proveedores (tenant_id, razon_social, ruc, correo, telefono, direccion, distrito, ciudad,
			contacto_nombre, contacto_cargo, condicion_pago, cuenta_bancaria, banco, notas)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14) RETURNING id, created_at, updated_at`,
		p.TenantID, p.RazonSocial, p.RUC, p.Correo, p.Telefono, p.Direccion, p.Distrito, p.Ciudad,
		p.ContactoNombre, p.ContactoCargo, p.CondicionPago, p.CuentaBancaria, p.Banco, p.Notas,
	).Scan(&p.ID, &p.CreatedAt, &p.UpdatedAt)
}

// ObtenerPorID busca un proveedor activo por su identificador y tenant
func (r *ProveedorRepositorio) ObtenerPorID(id int, tenantID string) (*entidades.Proveedor, error) {
	p := &entidades.Proveedor{}
	err := r.db.QueryRow(`
		SELECT id, tenant_id, razon_social, ruc, correo, telefono, direccion, distrito, ciudad,
			contacto_nombre, contacto_cargo, condicion_pago, cuenta_bancaria, banco, notas,
			activo, eliminado, created_at, updated_at
		FROM proveedores WHERE id = $1 AND tenant_id = $2 AND eliminado = false`, id, tenantID,
	).Scan(&p.ID, &p.TenantID, &p.RazonSocial, &p.RUC, &p.Correo, &p.Telefono, &p.Direccion,
		&p.Distrito, &p.Ciudad, &p.ContactoNombre, &p.ContactoCargo, &p.CondicionPago,
		&p.CuentaBancaria, &p.Banco, &p.Notas, &p.Activo, &p.Eliminado, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return p, nil
}

// Listar devuelve una lista paginada de proveedores del tenant con conteo total
func (r *ProveedorRepositorio) Listar(tenantID string, pagina, limite int) ([]entidades.Proveedor, int64, error) {
	// Obtener el total de registros para la paginacion
	var total int64
	r.db.QueryRow("SELECT COUNT(*) FROM proveedores WHERE tenant_id=$1 AND eliminado=false", tenantID).Scan(&total)

	// Calcular offset para la pagina solicitada
	offset := (pagina - 1) * limite
	rows, err := r.db.Query(`
		SELECT id, tenant_id, razon_social, ruc, correo, telefono, direccion, distrito, ciudad,
			contacto_nombre, contacto_cargo, condicion_pago, cuenta_bancaria, banco, notas,
			activo, eliminado, created_at, updated_at
		FROM proveedores WHERE tenant_id=$1 AND eliminado=false ORDER BY razon_social LIMIT $2 OFFSET $3`,
		tenantID, limite, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	// Iterar sobre los resultados y construir el slice de proveedores
	var proveedores []entidades.Proveedor
	for rows.Next() {
		var p entidades.Proveedor
		rows.Scan(&p.ID, &p.TenantID, &p.RazonSocial, &p.RUC, &p.Correo, &p.Telefono, &p.Direccion,
			&p.Distrito, &p.Ciudad, &p.ContactoNombre, &p.ContactoCargo, &p.CondicionPago,
			&p.CuentaBancaria, &p.Banco, &p.Notas, &p.Activo, &p.Eliminado, &p.CreatedAt, &p.UpdatedAt)
		proveedores = append(proveedores, p)
	}
	return proveedores, total, nil
}

// Actualizar modifica los datos de un proveedor existente (borrado logico respetado)
func (r *ProveedorRepositorio) Actualizar(p *entidades.Proveedor) error {
	_, err := r.db.Exec(`UPDATE proveedores SET razon_social=$1, ruc=$2, correo=$3, telefono=$4,
		direccion=$5, distrito=$6, ciudad=$7, contacto_nombre=$8, contacto_cargo=$9,
		condicion_pago=$10, cuenta_bancaria=$11, banco=$12, notas=$13, activo=$14, updated_at=NOW()
		WHERE id=$15 AND tenant_id=$16 AND eliminado=false`,
		p.RazonSocial, p.RUC, p.Correo, p.Telefono, p.Direccion, p.Distrito, p.Ciudad,
		p.ContactoNombre, p.ContactoCargo, p.CondicionPago, p.CuentaBancaria, p.Banco,
		p.Notas, p.Activo, p.ID, p.TenantID)
	return err
}

// Eliminar realiza un borrado logico del proveedor marcandolo como eliminado
func (r *ProveedorRepositorio) Eliminar(id int, tenantID string) error {
	_, err := r.db.Exec("UPDATE proveedores SET eliminado=true, updated_at=NOW() WHERE id=$1 AND tenant_id=$2", id, tenantID)
	return err
}
