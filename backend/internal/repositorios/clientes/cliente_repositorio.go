// Paquete clientes contiene los repositorios de acceso a datos
// del modulo de clientes (clientes, direcciones, movimientos de puntos).
package clientes

import (
	"database/sql"
	"fmt"
	"strings"

	entidades "github.com/shopflow/backend/internal/entidades/clientes"
)

// ClienteRepositorio gestiona el acceso a datos de los clientes del negocio
type ClienteRepositorio struct {
	db *sql.DB
}

// NuevoClienteRepositorio crea una nueva instancia de ClienteRepositorio
func NuevoClienteRepositorio(db *sql.DB) *ClienteRepositorio {
	return &ClienteRepositorio{db: db}
}

// Crear inserta un nuevo cliente en la base de datos y retorna el ID y timestamps generados
func (r *ClienteRepositorio) Crear(c *entidades.Cliente) error {
	return r.db.QueryRow(`
		INSERT INTO clientes (tenant_id, tipo_documento, numero_documento, nombres, apellidos,
			razon_social, correo, numero_celular, fecha_nacimiento, sexo, contrasena, tiene_cuenta_portal)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12) RETURNING id, created_at, updated_at`,
		c.TenantID, c.TipoDocumento, c.NumeroDocumento, c.Nombres, c.Apellidos, c.RazonSocial,
		c.Correo, c.NumeroCelular, c.FechaNacimiento, c.Sexo, c.Contrasena, c.TieneCuentaPortal,
	).Scan(&c.ID, &c.CreatedAt, &c.UpdatedAt)
}

// ObtenerPorID busca un cliente activo por su identificador y tenant
func (r *ClienteRepositorio) ObtenerPorID(id int64, tenantID string) (*entidades.Cliente, error) {
	c := &entidades.Cliente{}
	err := r.db.QueryRow(`
		SELECT id, tenant_id, tipo_documento, numero_documento, nombres, apellidos, razon_social,
			correo, numero_celular, fecha_nacimiento, sexo, tiene_cuenta_portal,
			puntos_fidelidad, total_compras, numero_compras, activo, eliminado, created_at, updated_at
		FROM clientes WHERE id=$1 AND tenant_id=$2 AND eliminado=false`, id, tenantID,
	).Scan(&c.ID, &c.TenantID, &c.TipoDocumento, &c.NumeroDocumento, &c.Nombres, &c.Apellidos,
		&c.RazonSocial, &c.Correo, &c.NumeroCelular, &c.FechaNacimiento, &c.Sexo,
		&c.TieneCuentaPortal, &c.PuntosFidelidad, &c.TotalCompras, &c.NumeroCompras,
		&c.Activo, &c.Eliminado, &c.CreatedAt, &c.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return c, nil
}

// ObtenerPorDocumento busca un cliente por tipo y numero de documento cifrado dentro del tenant.
// El numero de documento debe estar previamente cifrado con EncryptFast para la busqueda.
func (r *ClienteRepositorio) ObtenerPorDocumento(tipoDoc, numDocCifrado, tenantID string) (*entidades.Cliente, error) {
	c := &entidades.Cliente{}
	err := r.db.QueryRow(`
		SELECT id, tenant_id, tipo_documento, numero_documento, nombres, apellidos, razon_social,
			correo, numero_celular, fecha_nacimiento, sexo, tiene_cuenta_portal,
			puntos_fidelidad, total_compras, numero_compras, activo, eliminado, created_at, updated_at
		FROM clientes WHERE tipo_documento=$1 AND numero_documento=$2 AND tenant_id=$3 AND eliminado=false`,
		tipoDoc, numDocCifrado, tenantID,
	).Scan(&c.ID, &c.TenantID, &c.TipoDocumento, &c.NumeroDocumento, &c.Nombres, &c.Apellidos,
		&c.RazonSocial, &c.Correo, &c.NumeroCelular, &c.FechaNacimiento, &c.Sexo,
		&c.TieneCuentaPortal, &c.PuntosFidelidad, &c.TotalCompras, &c.NumeroCompras,
		&c.Activo, &c.Eliminado, &c.CreatedAt, &c.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return c, nil
}

// Listar devuelve una lista paginada de clientes del tenant con conteo total y busqueda opcional
func (r *ClienteRepositorio) Listar(tenantID string, pagina, limite int, busqueda string, activo *bool) ([]entidades.Cliente, int64, error) {
	// Construir cláusula WHERE dinámica
	where := "tenant_id=$1 AND eliminado=false"
	args := []interface{}{tenantID}
	argIdx := 2

	if busqueda != "" {
		where += fmt.Sprintf(" AND (LOWER(nombres) LIKE $%d OR LOWER(apellidos) LIKE $%d OR LOWER(razon_social) LIKE $%d)", argIdx, argIdx, argIdx)
		args = append(args, "%"+strings.ToLower(busqueda)+"%")
		argIdx++
	}

	if activo != nil {
		where += fmt.Sprintf(" AND activo=$%d", argIdx)
		args = append(args, *activo)
		argIdx++
	}

	// Obtener el total de registros para la paginacion
	var total int64
	r.db.QueryRow("SELECT COUNT(*) FROM clientes WHERE "+where, args...).Scan(&total)

	// Calcular offset para la pagina solicitada
	offset := (pagina - 1) * limite
	args = append(args, limite, offset)
	rows, err := r.db.Query(fmt.Sprintf(`
		SELECT id, tenant_id, tipo_documento, numero_documento, nombres, apellidos, razon_social,
			correo, numero_celular, fecha_nacimiento, sexo, tiene_cuenta_portal,
			puntos_fidelidad, total_compras, numero_compras, activo, eliminado, created_at, updated_at
		FROM clientes WHERE %s ORDER BY created_at DESC LIMIT $%d OFFSET $%d`, where, argIdx, argIdx+1),
		args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	// Iterar sobre los resultados y construir el slice de clientes
	var clientes []entidades.Cliente
	for rows.Next() {
		var c entidades.Cliente
		rows.Scan(&c.ID, &c.TenantID, &c.TipoDocumento, &c.NumeroDocumento, &c.Nombres, &c.Apellidos,
			&c.RazonSocial, &c.Correo, &c.NumeroCelular, &c.FechaNacimiento, &c.Sexo,
			&c.TieneCuentaPortal, &c.PuntosFidelidad, &c.TotalCompras, &c.NumeroCompras,
			&c.Activo, &c.Eliminado, &c.CreatedAt, &c.UpdatedAt)
		clientes = append(clientes, c)
	}
	return clientes, total, nil
}

// Actualizar modifica los datos basicos de un cliente existente (borrado logico respetado)
func (r *ClienteRepositorio) Actualizar(c *entidades.Cliente) error {
	_, err := r.db.Exec(`UPDATE clientes SET nombres=$1, apellidos=$2, razon_social=$3, correo=$4,
		numero_celular=$5, activo=$6, updated_at=NOW() WHERE id=$7 AND tenant_id=$8 AND eliminado=false`,
		c.Nombres, c.Apellidos, c.RazonSocial, c.Correo, c.NumeroCelular, c.Activo, c.ID, c.TenantID)
	return err
}

// Eliminar realiza un borrado logico del cliente marcandolo como eliminado
func (r *ClienteRepositorio) Eliminar(id int64, tenantID string) error {
	_, err := r.db.Exec("UPDATE clientes SET eliminado=true, updated_at=NOW() WHERE id=$1 AND tenant_id=$2", id, tenantID)
	return err
}

// ActualizarPuntos establece el saldo de puntos de fidelidad del cliente
func (r *ClienteRepositorio) ActualizarPuntos(id int64, tenantID string, puntos int) error {
	_, err := r.db.Exec("UPDATE clientes SET puntos_fidelidad=$1, updated_at=NOW() WHERE id=$2 AND tenant_id=$3", puntos, id, tenantID)
	return err
}

// ActualizarTotalCompras incrementa el total de compras y el contador de compras del cliente
func (r *ClienteRepositorio) ActualizarTotalCompras(id int64, tenantID string, monto float64) error {
	_, err := r.db.Exec(`UPDATE clientes SET total_compras=total_compras+$1, numero_compras=numero_compras+1,
		updated_at=NOW() WHERE id=$2 AND tenant_id=$3`, monto, id, tenantID)
	return err
}
