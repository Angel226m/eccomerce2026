// Paquete ventas contiene los repositorios de acceso a datos
// para el modulo de ventas usando SQL puro con database/sql.
package ventas

import (
	"database/sql"
	"errors"
	"fmt"

	entidades "github.com/shopflow/backend/internal/entidades/ventas"
)

// CierreCajaRepositorio gestiona las operaciones de base de datos
// para los cierres (sesiones) de caja.
type CierreCajaRepositorio struct {
	db *sql.DB
}

// NuevoCierreCajaRepositorio crea una nueva instancia del repositorio.
func NuevoCierreCajaRepositorio(db *sql.DB) *CierreCajaRepositorio {
	return &CierreCajaRepositorio{db: db}
}

// Crear inserta un nuevo cierre de caja (abre la caja).
func (r *CierreCajaRepositorio) Crear(cc *entidades.CierreCaja) error {
	query := `
		INSERT INTO cierres_caja (
			tenant_id, sede_id, usuario_id, estado,
			monto_inicial, notas
		) VALUES ($1, $2, $3, 'abierto', $4, $5)
		RETURNING id, fecha_apertura, created_at
	`

	err := r.db.QueryRow(
		query,
		cc.TenantID, cc.SedeID, cc.UsuarioID,
		cc.MontoInicial, cc.Notas,
	).Scan(&cc.ID, &cc.FechaApertura, &cc.CreatedAt)

	if err != nil {
		return fmt.Errorf("error al abrir caja: %w", err)
	}

	cc.Estado = "abierto"
	return nil
}

// CrearConTx inserta un nuevo cierre de caja dentro de una transaccion.
func (r *CierreCajaRepositorio) CrearConTx(tx *sql.Tx, cc *entidades.CierreCaja) error {
	query := `
		INSERT INTO cierres_caja (
			tenant_id, sede_id, usuario_id, estado,
			monto_inicial, notas
		) VALUES ($1, $2, $3, 'abierto', $4, $5)
		RETURNING id, fecha_apertura, created_at
	`

	err := tx.QueryRow(
		query,
		cc.TenantID, cc.SedeID, cc.UsuarioID,
		cc.MontoInicial, cc.Notas,
	).Scan(&cc.ID, &cc.FechaApertura, &cc.CreatedAt)

	if err != nil {
		return fmt.Errorf("error al abrir caja en transaccion: %w", err)
	}

	cc.Estado = "abierto"
	return nil
}

// ObtenerPorID obtiene un cierre de caja por su ID.
func (r *CierreCajaRepositorio) ObtenerPorID(id int64, tenantID string) (*entidades.CierreCaja, error) {
	query := `
		SELECT
			id, tenant_id, sede_id, usuario_id, estado,
			fecha_apertura, fecha_cierre, monto_inicial,
			monto_final_declarado, monto_final_sistema, diferencia,
			total_ventas, numero_ventas, COALESCE(notas, ''), created_at
		FROM cierres_caja
		WHERE id = $1 AND tenant_id = $2
	`

	var cc entidades.CierreCaja
	err := r.db.QueryRow(query, id, tenantID).Scan(
		&cc.ID, &cc.TenantID, &cc.SedeID, &cc.UsuarioID, &cc.Estado,
		&cc.FechaApertura, &cc.FechaCierre, &cc.MontoInicial,
		&cc.MontoFinalDeclarado, &cc.MontoFinalSistema, &cc.Diferencia,
		&cc.TotalVentas, &cc.NumeroVentas, &cc.Notas, &cc.CreatedAt,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("cierre de caja con ID %d no encontrado", id)
		}
		return nil, fmt.Errorf("error al obtener cierre de caja: %w", err)
	}

	return &cc, nil
}

// ObtenerCajaAbierta busca una caja abierta para un usuario y sede especificos.
// Retorna error si no hay caja abierta.
func (r *CierreCajaRepositorio) ObtenerCajaAbierta(usuarioID int, sedeID int, tenantID string) (*entidades.CierreCaja, error) {
	query := `
		SELECT
			id, tenant_id, sede_id, usuario_id, estado,
			fecha_apertura, fecha_cierre, monto_inicial,
			monto_final_declarado, monto_final_sistema, diferencia,
			total_ventas, numero_ventas, COALESCE(notas, ''), created_at
		FROM cierres_caja
		WHERE usuario_id = $1 AND sede_id = $2 AND tenant_id = $3
			AND estado = 'abierto'
		ORDER BY created_at DESC
		LIMIT 1
	`

	var cc entidades.CierreCaja
	err := r.db.QueryRow(query, usuarioID, sedeID, tenantID).Scan(
		&cc.ID, &cc.TenantID, &cc.SedeID, &cc.UsuarioID, &cc.Estado,
		&cc.FechaApertura, &cc.FechaCierre, &cc.MontoInicial,
		&cc.MontoFinalDeclarado, &cc.MontoFinalSistema, &cc.Diferencia,
		&cc.TotalVentas, &cc.NumeroVentas, &cc.Notas, &cc.CreatedAt,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("no se encontro caja abierta para usuario %d en sede %d", usuarioID, sedeID)
		}
		return nil, fmt.Errorf("error al buscar caja abierta: %w", err)
	}

	return &cc, nil
}

// Cerrar cierra una caja calculando el monto del sistema y la diferencia.
func (r *CierreCajaRepositorio) Cerrar(id int64, tenantID string, montoDeclarado float64) error {
	query := `
		UPDATE cierres_caja
		SET
			estado = 'cerrado',
			fecha_cierre = NOW(),
			monto_final_declarado = $3,
			monto_final_sistema = monto_inicial + total_ventas,
			diferencia = $3 - (monto_inicial + total_ventas)
		WHERE id = $1 AND tenant_id = $2 AND estado = 'abierto'
	`

	resultado, err := r.db.Exec(query, id, tenantID, montoDeclarado)
	if err != nil {
		return fmt.Errorf("error al cerrar caja: %w", err)
	}

	filas, err := resultado.RowsAffected()
	if err != nil {
		return fmt.Errorf("error al verificar filas afectadas: %w", err)
	}

	if filas == 0 {
		return fmt.Errorf("caja con ID %d no encontrada o ya esta cerrada", id)
	}

	return nil
}

// Listar obtiene una lista paginada de cierres de caja con filtro opcional por sede.
func (r *CierreCajaRepositorio) Listar(tenantID string, sedeID *int, pagina, limite int) ([]entidades.CierreCaja, int64, error) {
	// Construir consulta base con filtros dinamicos
	baseQuery := `
		FROM cierres_caja
		WHERE tenant_id = $1
	`

	args := []interface{}{tenantID}
	argIdx := 2

	// Filtro por sede
	if sedeID != nil {
		baseQuery += fmt.Sprintf(" AND sede_id = $%d", argIdx)
		args = append(args, *sedeID)
		argIdx++
	}

	// Contar total de registros
	var total int64
	countQuery := "SELECT COUNT(*) " + baseQuery
	err := r.db.QueryRow(countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("error al contar cierres de caja: %w", err)
	}

	// Obtener registros paginados
	selectQuery := `
		SELECT
			id, tenant_id, sede_id, usuario_id, estado,
			fecha_apertura, fecha_cierre, monto_inicial,
			monto_final_declarado, monto_final_sistema, diferencia,
			total_ventas, numero_ventas, COALESCE(notas, ''), created_at
	` + baseQuery + fmt.Sprintf(" ORDER BY created_at DESC LIMIT $%d OFFSET $%d", argIdx, argIdx+1)

	offset := (pagina - 1) * limite
	args = append(args, limite, offset)

	rows, err := r.db.Query(selectQuery, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("error al listar cierres de caja: %w", err)
	}
	defer rows.Close()

	var cierres []entidades.CierreCaja
	for rows.Next() {
		var cc entidades.CierreCaja
		err := rows.Scan(
			&cc.ID, &cc.TenantID, &cc.SedeID, &cc.UsuarioID, &cc.Estado,
			&cc.FechaApertura, &cc.FechaCierre, &cc.MontoInicial,
			&cc.MontoFinalDeclarado, &cc.MontoFinalSistema, &cc.Diferencia,
			&cc.TotalVentas, &cc.NumeroVentas, &cc.Notas, &cc.CreatedAt,
		)
		if err != nil {
			return nil, 0, fmt.Errorf("error al escanear cierre de caja: %w", err)
		}
		cierres = append(cierres, cc)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("error al iterar cierres de caja: %w", err)
	}

	return cierres, total, nil
}

// ActualizarTotales incrementa el total de ventas y numero de ventas del cierre de caja.
func (r *CierreCajaRepositorio) ActualizarTotales(id int64, tenantID string, montoVenta float64) error {
	query := `
		UPDATE cierres_caja
		SET
			total_ventas = total_ventas + $3,
			numero_ventas = numero_ventas + 1
		WHERE id = $1 AND tenant_id = $2 AND estado = 'abierto'
	`

	resultado, err := r.db.Exec(query, id, tenantID, montoVenta)
	if err != nil {
		return fmt.Errorf("error al actualizar totales del cierre de caja: %w", err)
	}

	filas, err := resultado.RowsAffected()
	if err != nil {
		return fmt.Errorf("error al verificar filas afectadas: %w", err)
	}

	if filas == 0 {
		return fmt.Errorf("cierre de caja con ID %d no encontrado o no esta abierto", id)
	}

	return nil
}

// ActualizarTotalesConTx incrementa los totales del cierre de caja dentro de una transaccion.
func (r *CierreCajaRepositorio) ActualizarTotalesConTx(tx *sql.Tx, id int64, tenantID string, montoVenta float64) error {
	query := `
		UPDATE cierres_caja
		SET
			total_ventas = total_ventas + $3,
			numero_ventas = numero_ventas + 1
		WHERE id = $1 AND tenant_id = $2 AND estado = 'abierto'
	`

	resultado, err := tx.Exec(query, id, tenantID, montoVenta)
	if err != nil {
		return fmt.Errorf("error al actualizar totales en transaccion: %w", err)
	}

	filas, err := resultado.RowsAffected()
	if err != nil {
		return fmt.Errorf("error al verificar filas afectadas: %w", err)
	}

	if filas == 0 {
		return fmt.Errorf("cierre de caja con ID %d no encontrado o no esta abierto", id)
	}

	return nil
}
