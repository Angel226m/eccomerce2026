package tests

import (
	"strings"
	"testing"
	"time"

	"github.com/shopflow/backend/internal/utils"
)

// =============================================================================
// Tests para ValidarUUID
// =============================================================================

// TestValidarUUIDValido verifica que acepta UUIDs con formato correcto
func TestValidarUUIDValido(t *testing.T) {
	uuidsValidos := []string{
		"550e8400-e29b-41d4-a716-446655440000",
		"6ba7b810-9dad-11d1-80b4-00c04fd430c8",
		"f47ac10b-58cc-4372-a567-0e02b2c3d479",
		"A550C811-22BB-43CC-DD44-EE5566778899",
	}

	for _, uuid := range uuidsValidos {
		if !utils.ValidarUUID(uuid) {
			t.Errorf("ValidarUUID debería aceptar UUID válido: %s", uuid)
		}
	}
}

// TestValidarUUIDInvalido verifica que rechaza cadenas que no son UUID
func TestValidarUUIDInvalido(t *testing.T) {
	uuidsInvalidos := []string{
		"",
		"no-es-un-uuid",
		"550e8400-e29b-41d4-a716",
		"550e8400e29b41d4a716446655440000",
		"550e8400-e29b-41d4-a716-44665544000g",
		"123",
		"550e8400-e29b-41d4-a716-4466554400001",
	}

	for _, uuid := range uuidsInvalidos {
		if utils.ValidarUUID(uuid) {
			t.Errorf("ValidarUUID debería rechazar UUID inválido: '%s'", uuid)
		}
	}
}

// =============================================================================
// Tests para ValidarEmail
// =============================================================================

// TestValidarEmailValido verifica que acepta correos con formato correcto
func TestValidarEmailValido(t *testing.T) {
	correosValidos := []string{
		"usuario@ejemplo.com",
		"nombre.apellido@dominio.org",
		"correo+tag@gmail.com",
		"user123@sub.dominio.com",
		"test@dominio.pe",
	}

	for _, correo := range correosValidos {
		if !utils.ValidarEmail(correo) {
			t.Errorf("ValidarEmail debería aceptar correo válido: %s", correo)
		}
	}
}

// TestValidarEmailInvalido verifica que rechaza correos mal formados
func TestValidarEmailInvalido(t *testing.T) {
	correosInvalidos := []string{
		"",
		"sin-arroba",
		"@dominio.com",
		"usuario@",
		"usuario@.com",
		"espacios en@correo.com",
	}

	for _, correo := range correosInvalidos {
		if utils.ValidarEmail(correo) {
			t.Errorf("ValidarEmail debería rechazar correo inválido: '%s'", correo)
		}
	}
}

// =============================================================================
// Tests para ValidarPeriodo
// =============================================================================

// TestValidarPeriodoValido verifica que acepta todos los periodos definidos
func TestValidarPeriodoValido(t *testing.T) {
	periodosValidos := []string{
		"hoy",
		"semana",
		"mes",
		"trimestre",
		"semestre",
		"anio",
		"personalizado",
	}

	for _, periodo := range periodosValidos {
		if !utils.ValidarPeriodo(periodo) {
			t.Errorf("ValidarPeriodo debería aceptar periodo válido: %s", periodo)
		}
	}
}

// TestValidarPeriodoConMayusculas verifica que normaliza mayúsculas y espacios
func TestValidarPeriodoConMayusculas(t *testing.T) {
	// Debe normalizar a lowercase y hacer trim
	if !utils.ValidarPeriodo("HOY") {
		t.Error("ValidarPeriodo debería aceptar 'HOY' (normalizado a lowercase)")
	}
	if !utils.ValidarPeriodo("  mes  ") {
		t.Error("ValidarPeriodo debería aceptar '  mes  ' (con trim)")
	}
	if !utils.ValidarPeriodo("Semana") {
		t.Error("ValidarPeriodo debería aceptar 'Semana' (normalizado)")
	}
}

// TestValidarPeriodoInvalido verifica que rechaza periodos no definidos
func TestValidarPeriodoInvalido(t *testing.T) {
	periodosInvalidos := []string{
		"",
		"ayer",
		"bimestre",
		"lustro",
		"decada",
		"invalido",
	}

	for _, periodo := range periodosInvalidos {
		if utils.ValidarPeriodo(periodo) {
			t.Errorf("ValidarPeriodo debería rechazar periodo inválido: '%s'", periodo)
		}
	}
}

// =============================================================================
// Tests para SanitizarBusqueda
// =============================================================================

// TestSanitizarBusquedaNormal verifica que retorna texto limpio
func TestSanitizarBusquedaNormal(t *testing.T) {
	resultado := utils.SanitizarBusqueda("producto de prueba")
	if resultado != "producto de prueba" {
		t.Errorf("SanitizarBusqueda debería retornar texto sin cambios: '%s'", resultado)
	}
}

// TestSanitizarBusquedaConEspacios verifica que hace trim de espacios
func TestSanitizarBusquedaConEspacios(t *testing.T) {
	resultado := utils.SanitizarBusqueda("   texto con espacios   ")
	if resultado != "texto con espacios" {
		t.Errorf("SanitizarBusqueda debería hacer trim: esperado 'texto con espacios', obtenido '%s'", resultado)
	}
}

// TestSanitizarBusquedaVacia verifica que retorna vacío para cadena vacía
func TestSanitizarBusquedaVacia(t *testing.T) {
	resultado := utils.SanitizarBusqueda("")
	if resultado != "" {
		t.Errorf("SanitizarBusqueda con vacío debería retornar vacío: '%s'", resultado)
	}
}

// TestSanitizarBusquedaLongitudMaxima verifica que trunca a 100 caracteres
func TestSanitizarBusquedaLongitudMaxima(t *testing.T) {
	// Crear una cadena de 150 caracteres
	textoLargo := strings.Repeat("a", 150)
	resultado := utils.SanitizarBusqueda(textoLargo)

	if len(resultado) != 100 {
		t.Errorf("SanitizarBusqueda debería truncar a 100 chars: tiene %d", len(resultado))
	}
}

// TestSanitizarBusquedaExacto100 verifica que no trunca cadenas de exactamente 100 caracteres
func TestSanitizarBusquedaExacto100(t *testing.T) {
	textoExacto := strings.Repeat("b", 100)
	resultado := utils.SanitizarBusqueda(textoExacto)

	if len(resultado) != 100 {
		t.Errorf("SanitizarBusqueda no debería truncar cadenas de 100 chars: tiene %d", len(resultado))
	}
}

// TestSanitizarBusquedaMenor100 verifica que no modifica cadenas menores a 100 caracteres
func TestSanitizarBusquedaMenor100(t *testing.T) {
	texto := "búsqueda corta"
	resultado := utils.SanitizarBusqueda(texto)

	if resultado != texto {
		t.Errorf("SanitizarBusqueda no debería modificar cadenas cortas: '%s'", resultado)
	}
}

// =============================================================================
// Tests para ObtenerFechasPeriodo
// =============================================================================

// TestObtenerFechasPeriodoHoy verifica el periodo "hoy"
func TestObtenerFechasPeriodoHoy(t *testing.T) {
	inicio, fin, err := utils.ObtenerFechasPeriodo("hoy", "", "")
	if err != nil {
		t.Fatalf("Error al obtener fechas para 'hoy': %v", err)
	}

	ahora := time.Now()

	// El inicio debe ser a las 00:00:00 del día actual
	if inicio.Year() != ahora.Year() || inicio.Month() != ahora.Month() || inicio.Day() != ahora.Day() {
		t.Error("La fecha de inicio para 'hoy' debería ser el día actual")
	}
	if inicio.Hour() != 0 || inicio.Minute() != 0 || inicio.Second() != 0 {
		t.Error("La hora de inicio para 'hoy' debería ser 00:00:00")
	}

	// El fin debe ser a las 23:59:59 del día actual
	if fin.Year() != ahora.Year() || fin.Month() != ahora.Month() || fin.Day() != ahora.Day() {
		t.Error("La fecha de fin para 'hoy' debería ser el día actual")
	}
	if fin.Hour() != 23 || fin.Minute() != 59 || fin.Second() != 59 {
		t.Error("La hora de fin para 'hoy' debería ser 23:59:59")
	}
}

// TestObtenerFechasPeriodoSemana verifica el periodo "semana"
func TestObtenerFechasPeriodoSemana(t *testing.T) {
	inicio, fin, err := utils.ObtenerFechasPeriodo("semana", "", "")
	if err != nil {
		t.Fatalf("Error al obtener fechas para 'semana': %v", err)
	}

	// La fecha de inicio debe ser un lunes (Weekday == 1)
	if inicio.Weekday() != time.Monday {
		t.Errorf("La fecha de inicio de 'semana' debería ser lunes, obtenido %s", inicio.Weekday())
	}

	// La fecha de fin debe ser el día actual
	ahora := time.Now()
	if fin.Day() != ahora.Day() {
		t.Error("La fecha de fin de 'semana' debería ser el día actual")
	}

	// Verificar que inicio no sea posterior a fin
	if inicio.After(fin) {
		t.Error("La fecha de inicio no debería ser posterior a la fecha de fin")
	}
}

// TestObtenerFechasPeriodoMes verifica el periodo "mes"
func TestObtenerFechasPeriodoMes(t *testing.T) {
	inicio, fin, err := utils.ObtenerFechasPeriodo("mes", "", "")
	if err != nil {
		t.Fatalf("Error al obtener fechas para 'mes': %v", err)
	}

	ahora := time.Now()

	// El inicio debe ser el día 1 del mes actual
	if inicio.Day() != 1 {
		t.Errorf("La fecha de inicio de 'mes' debería ser el día 1, obtenido %d", inicio.Day())
	}
	if inicio.Month() != ahora.Month() {
		t.Errorf("El mes de inicio debería ser %s, obtenido %s", ahora.Month(), inicio.Month())
	}

	// La fecha de fin debe ser el día actual
	if fin.Day() != ahora.Day() {
		t.Errorf("La fecha de fin de 'mes' debería ser el día actual (%d), obtenido %d", ahora.Day(), fin.Day())
	}
}

// TestObtenerFechasPeriodoTrimestre verifica el periodo "trimestre"
func TestObtenerFechasPeriodoTrimestre(t *testing.T) {
	inicio, fin, err := utils.ObtenerFechasPeriodo("trimestre", "", "")
	if err != nil {
		t.Fatalf("Error al obtener fechas para 'trimestre': %v", err)
	}

	ahora := time.Now()
	hace3Meses := ahora.AddDate(0, -3, 0)

	// La fecha de inicio debe ser aproximadamente 3 meses atrás
	if inicio.Month() != hace3Meses.Month() {
		t.Errorf("El mes de inicio de 'trimestre' debería ser %s, obtenido %s", hace3Meses.Month(), inicio.Month())
	}

	// La fecha de fin debe ser el día actual
	if fin.Day() != ahora.Day() {
		t.Error("La fecha de fin de 'trimestre' debería ser el día actual")
	}
}

// TestObtenerFechasPeriodoAnio verifica el periodo "anio"
func TestObtenerFechasPeriodoAnio(t *testing.T) {
	inicio, fin, err := utils.ObtenerFechasPeriodo("anio", "", "")
	if err != nil {
		t.Fatalf("Error al obtener fechas para 'anio': %v", err)
	}

	ahora := time.Now()

	// El inicio debe ser el 1 de enero del año actual
	if inicio.Month() != time.January || inicio.Day() != 1 {
		t.Errorf("La fecha de inicio de 'anio' debería ser 1 de enero, obtenido %s %d", inicio.Month(), inicio.Day())
	}
	if inicio.Year() != ahora.Year() {
		t.Errorf("El año de inicio debería ser %d, obtenido %d", ahora.Year(), inicio.Year())
	}

	// La fecha de fin debe ser el día actual del año actual
	if fin.Year() != ahora.Year() || fin.Day() != ahora.Day() {
		t.Error("La fecha de fin de 'anio' debería ser el día actual del año actual")
	}
}

// TestObtenerFechasPeriodoPersonalizado verifica el periodo "personalizado" con fechas válidas
func TestObtenerFechasPeriodoPersonalizado(t *testing.T) {
	inicio, fin, err := utils.ObtenerFechasPeriodo("personalizado", "2025-01-01", "2025-06-30")
	if err != nil {
		t.Fatalf("Error al obtener fechas personalizadas: %v", err)
	}

	// Verificar fecha de inicio
	if inicio.Year() != 2025 || inicio.Month() != time.January || inicio.Day() != 1 {
		t.Errorf("Fecha de inicio incorrecta: %v", inicio)
	}

	// Verificar fecha de fin (debe ser al final del día)
	if fin.Year() != 2025 || fin.Month() != time.June || fin.Day() != 30 {
		t.Errorf("Fecha de fin incorrecta: %v", fin)
	}
	if fin.Hour() != 23 || fin.Minute() != 59 || fin.Second() != 59 {
		t.Error("La fecha de fin personalizada debería ajustarse al final del día")
	}
}

// TestObtenerFechasPeriodoPersonalizadoSinFechas verifica que falla sin fechas
func TestObtenerFechasPeriodoPersonalizadoSinFechas(t *testing.T) {
	_, _, err := utils.ObtenerFechasPeriodo("personalizado", "", "")
	if err == nil {
		t.Error("Debería fallar cuando 'personalizado' no tiene fechas")
	}
}

// TestObtenerFechasPeriodoPersonalizadoFechaInicioSinFin verifica que falla sin fecha fin
func TestObtenerFechasPeriodoPersonalizadoFechaInicioSinFin(t *testing.T) {
	_, _, err := utils.ObtenerFechasPeriodo("personalizado", "2025-01-01", "")
	if err == nil {
		t.Error("Debería fallar cuando 'personalizado' no tiene fecha_fin")
	}
}

// TestObtenerFechasPeriodoPersonalizadoFormatoInvalido verifica que rechaza formatos de fecha incorrectos
func TestObtenerFechasPeriodoPersonalizadoFormatoInvalido(t *testing.T) {
	_, _, err := utils.ObtenerFechasPeriodo("personalizado", "01-01-2025", "30-06-2025")
	if err == nil {
		t.Error("Debería rechazar formato de fecha inválido (DD-MM-YYYY)")
	}

	_, _, err = utils.ObtenerFechasPeriodo("personalizado", "2025/01/01", "2025/06/30")
	if err == nil {
		t.Error("Debería rechazar formato de fecha con barras")
	}
}

// TestObtenerFechasPeriodoPersonalizadoInicioMayorQueFin verifica que rechaza inicio > fin
func TestObtenerFechasPeriodoPersonalizadoInicioMayorQueFin(t *testing.T) {
	_, _, err := utils.ObtenerFechasPeriodo("personalizado", "2025-12-31", "2025-01-01")
	if err == nil {
		t.Error("Debería rechazar cuando fecha_inicio es posterior a fecha_fin")
	}
}

// TestObtenerFechasPeriodoInvalido verifica que rechaza periodos no reconocidos
func TestObtenerFechasPeriodoInvalido(t *testing.T) {
	_, _, err := utils.ObtenerFechasPeriodo("invalido", "", "")
	if err == nil {
		t.Error("Debería rechazar periodo no válido")
	}
}

// TestObtenerFechasPeriodoVacio verifica que rechaza periodo vacío
func TestObtenerFechasPeriodoVacio(t *testing.T) {
	_, _, err := utils.ObtenerFechasPeriodo("", "", "")
	if err == nil {
		t.Error("Debería rechazar periodo vacío")
	}
}

// =============================================================================
// Tests para constantes de paginación
// =============================================================================

// TestConstantesPaginacion verifica que las constantes de paginación tienen los valores correctos
func TestConstantesPaginacion(t *testing.T) {
	if utils.PaginaDefault != 1 {
		t.Errorf("PaginaDefault debería ser 1, obtenido %d", utils.PaginaDefault)
	}
	if utils.LimiteDefault != 20 {
		t.Errorf("LimiteDefault debería ser 20, obtenido %d", utils.LimiteDefault)
	}
	if utils.LimiteMaximo != 100 {
		t.Errorf("LimiteMaximo debería ser 100, obtenido %d", utils.LimiteMaximo)
	}
	if utils.LongitudMaximaBusqueda != 100 {
		t.Errorf("LongitudMaximaBusqueda debería ser 100, obtenido %d", utils.LongitudMaximaBusqueda)
	}
}
