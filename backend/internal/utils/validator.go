package utils

import (
	"errors"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

// Expresiones regulares compiladas para validaciones
var (
	// regexUUID valida formato UUID v4
	regexUUID = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)
	// regexEmail valida formato básico de correo electrónico
	regexEmail = regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)
)

// Periodos válidos para filtros de fecha
var periodosValidos = map[string]bool{
	"hoy":           true,
	"semana":        true,
	"mes":           true,
	"trimestre":     true,
	"semestre":      true,
	"anio":          true,
	"personalizado": true,
}

// Límites de paginación
const (
	// PaginaDefault página por defecto
	PaginaDefault = 1
	// LimiteDefault límite por defecto de registros por página
	LimiteDefault = 20
	// LimiteMaximo límite máximo de registros por página
	LimiteMaximo = 100
	// LongitudMaximaBusqueda longitud máxima para texto de búsqueda
	LongitudMaximaBusqueda = 100
)

// ValidarPaginacion extrae y valida los parámetros de paginación del query string
// Retorna página (mínimo 1) y límite (mínimo 1, máximo 100, default 20)
func ValidarPaginacion(c *gin.Context) (pagina int, limite int) {
	pagina = PaginaDefault
	limite = LimiteDefault

	// Obtener página del query string
	if p := c.Query("pagina"); p != "" {
		if val, err := strconv.Atoi(p); err == nil && val > 0 {
			pagina = val
		}
	}

	// Obtener límite del query string
	if l := c.Query("limite"); l != "" {
		if val, err := strconv.Atoi(l); err == nil && val > 0 {
			limite = val
		}
	}

	// Aplicar límite máximo
	if limite > LimiteMaximo {
		limite = LimiteMaximo
	}

	return pagina, limite
}

// ValidarUUID verifica si una cadena tiene formato UUID válido
func ValidarUUID(id string) bool {
	return regexUUID.MatchString(id)
}

// ValidarEmail verifica si una cadena tiene formato de correo electrónico válido
func ValidarEmail(email string) bool {
	if email == "" {
		return false
	}
	return regexEmail.MatchString(email)
}

// ValidarPeriodo verifica si un periodo es válido
// Periodos válidos: hoy, semana, mes, trimestre, semestre, anio, personalizado
func ValidarPeriodo(periodo string) bool {
	return periodosValidos[strings.ToLower(strings.TrimSpace(periodo))]
}

// ObtenerFechasPeriodo calcula las fechas de inicio y fin según el periodo indicado
// Para "personalizado" se requieren fechaInicio y fechaFin en formato "2006-01-02"
// Para los demás periodos se calculan automáticamente desde la fecha actual
func ObtenerFechasPeriodo(periodo, fechaInicio, fechaFin string) (time.Time, time.Time, error) {
	ahora := time.Now()
	periodo = strings.ToLower(strings.TrimSpace(periodo))

	if !ValidarPeriodo(periodo) {
		return time.Time{}, time.Time{}, errors.New("periodo no válido: use hoy, semana, mes, trimestre, semestre, anio o personalizado")
	}

	switch periodo {
	case "hoy":
		// Desde el inicio del día hasta el final del día
		inicio := time.Date(ahora.Year(), ahora.Month(), ahora.Day(), 0, 0, 0, 0, ahora.Location())
		fin := time.Date(ahora.Year(), ahora.Month(), ahora.Day(), 23, 59, 59, 999999999, ahora.Location())
		return inicio, fin, nil

	case "semana":
		// Desde el lunes de la semana actual hasta ahora
		diasDesLunes := int(ahora.Weekday()) - 1
		if diasDesLunes < 0 {
			diasDesLunes = 6 // Domingo
		}
		inicio := time.Date(ahora.Year(), ahora.Month(), ahora.Day()-diasDesLunes, 0, 0, 0, 0, ahora.Location())
		fin := time.Date(ahora.Year(), ahora.Month(), ahora.Day(), 23, 59, 59, 999999999, ahora.Location())
		return inicio, fin, nil

	case "mes":
		// Desde el primer día del mes actual hasta ahora
		inicio := time.Date(ahora.Year(), ahora.Month(), 1, 0, 0, 0, 0, ahora.Location())
		fin := time.Date(ahora.Year(), ahora.Month(), ahora.Day(), 23, 59, 59, 999999999, ahora.Location())
		return inicio, fin, nil

	case "trimestre":
		// Últimos 3 meses desde hoy
		inicio := ahora.AddDate(0, -3, 0)
		inicio = time.Date(inicio.Year(), inicio.Month(), inicio.Day(), 0, 0, 0, 0, ahora.Location())
		fin := time.Date(ahora.Year(), ahora.Month(), ahora.Day(), 23, 59, 59, 999999999, ahora.Location())
		return inicio, fin, nil

	case "semestre":
		// Últimos 6 meses desde hoy
		inicio := ahora.AddDate(0, -6, 0)
		inicio = time.Date(inicio.Year(), inicio.Month(), inicio.Day(), 0, 0, 0, 0, ahora.Location())
		fin := time.Date(ahora.Year(), ahora.Month(), ahora.Day(), 23, 59, 59, 999999999, ahora.Location())
		return inicio, fin, nil

	case "anio":
		// Desde el 1 de enero del año actual hasta ahora
		inicio := time.Date(ahora.Year(), 1, 1, 0, 0, 0, 0, ahora.Location())
		fin := time.Date(ahora.Year(), ahora.Month(), ahora.Day(), 23, 59, 59, 999999999, ahora.Location())
		return inicio, fin, nil

	case "personalizado":
		// Parsear fechas personalizadas proporcionadas por el usuario
		if fechaInicio == "" || fechaFin == "" {
			return time.Time{}, time.Time{}, errors.New("para periodo personalizado se requieren fecha_inicio y fecha_fin")
		}
		inicio, err := time.Parse("2006-01-02", fechaInicio)
		if err != nil {
			return time.Time{}, time.Time{}, errors.New("formato de fecha_inicio inválido, use YYYY-MM-DD")
		}
		fin, err := time.Parse("2006-01-02", fechaFin)
		if err != nil {
			return time.Time{}, time.Time{}, errors.New("formato de fecha_fin inválido, use YYYY-MM-DD")
		}
		if inicio.After(fin) {
			return time.Time{}, time.Time{}, errors.New("fecha_inicio no puede ser posterior a fecha_fin")
		}
		// Ajustar fin al final del día
		fin = time.Date(fin.Year(), fin.Month(), fin.Day(), 23, 59, 59, 999999999, fin.Location())
		return inicio, fin, nil
	}

	return time.Time{}, time.Time{}, errors.New("periodo no reconocido")
}

// SanitizarBusqueda limpia y normaliza el texto de búsqueda
// Recorta espacios y limita la longitud máxima a 100 caracteres
func SanitizarBusqueda(q string) string {
	q = strings.TrimSpace(q)
	if len(q) > LongitudMaximaBusqueda {
		q = q[:LongitudMaximaBusqueda]
	}
	return q
}
