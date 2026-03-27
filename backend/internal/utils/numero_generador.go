package utils

import (
	"database/sql"
	"fmt"
	"time"
)

// GenerarNumero genera un número secuencial con formato PREFIJO-AÑO-NNNNNN
// Ejemplo: OC-2025-000001, PED-2025-000001, V-2025-000001
// Usa una subconsulta con MAX y COALESCE para obtener el siguiente número
// disponible filtrando por tenant_id, tabla y año actual
func GenerarNumero(db *sql.DB, tenantID string, tabla string, prefijo string) (string, error) {
	anioActual := time.Now().Year()

	// Patrón para buscar el último número del año actual
	// Ejemplo: "OC-2025-%" para encontrar todos los números del año 2025
	patron := fmt.Sprintf("%s-%d-%%", prefijo, anioActual)

	// Consulta para obtener el número máximo actual de la tabla
	// COALESCE retorna 0 si no hay registros previos
	query := fmt.Sprintf(`
		SELECT COALESCE(
			MAX(
				CAST(
					SUBSTRING(numero FROM '%s-[0-9]{4}-([0-9]+)')
					AS INTEGER
				)
			), 0
		) + 1
		FROM %s
		WHERE tenant_id = $1
		AND numero LIKE $2
	`, prefijo, tabla)

	var siguiente int
	err := db.QueryRow(query, tenantID, patron).Scan(&siguiente)
	if err != nil {
		return "", fmt.Errorf("error al generar número secuencial para %s: %w", tabla, err)
	}

	// Formatear con 6 dígitos rellenados con ceros
	// Ejemplo: OC-2025-000001
	numero := fmt.Sprintf("%s-%d-%06d", prefijo, anioActual, siguiente)
	return numero, nil
}
