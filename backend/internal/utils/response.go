package utils

import (
	"fmt"
	"math"
	"net/http"

	"github.com/gin-gonic/gin"
)

// RespuestaExitosa estructura estándar de respuesta exitosa
type RespuestaExitosa struct {
	Exito   bool        `json:"exito"`
	Mensaje string      `json:"mensaje"`
	Data    interface{} `json:"data,omitempty"`
}

// RespuestaError estructura estándar de respuesta de error
type RespuestaError struct {
	Exito   bool   `json:"exito"`
	Mensaje string `json:"mensaje"`
	Error   string `json:"error,omitempty"`
}

// RespuestaPaginada estructura estándar de respuesta paginada
type RespuestaPaginada struct {
	Exito      bool        `json:"exito"`
	Mensaje    string      `json:"mensaje"`
	Data       interface{} `json:"data"`
	Paginacion Paginacion  `json:"paginacion"`
}

// Paginacion información de paginación
type Paginacion struct {
	Total        int64 `json:"total"`
	Pagina       int   `json:"pagina"`
	Limite       int   `json:"limite"`
	TotalPaginas int   `json:"total_paginas"`
}

// SuccessResponse respuesta exitosa 200
func SuccessResponse(c *gin.Context, mensaje string, data interface{}) {
	c.JSON(http.StatusOK, RespuestaExitosa{Exito: true, Mensaje: mensaje, Data: data})
}

// CreatedResponse respuesta de creación exitosa 201
func CreatedResponse(c *gin.Context, mensaje string, data interface{}) {
	c.JSON(http.StatusCreated, RespuestaExitosa{Exito: true, Mensaje: mensaje, Data: data})
}

// ErrorResponse respuesta de error genérica
func ErrorResponse(c *gin.Context, statusCode int, mensaje string, err error) {
	errMsg := ""
	if err != nil {
		errMsg = err.Error()
	}
	c.JSON(statusCode, RespuestaError{Exito: false, Mensaje: mensaje, Error: errMsg})
}

// BadRequestResponse error 400
func BadRequestResponse(c *gin.Context, mensaje string, err error) {
	ErrorResponse(c, http.StatusBadRequest, mensaje, err)
}

// UnauthorizedResponse error 401
func UnauthorizedResponse(c *gin.Context, mensaje string) {
	ErrorResponse(c, http.StatusUnauthorized, mensaje, nil)
}

// ForbiddenResponse error 403
func ForbiddenResponse(c *gin.Context, mensaje string) {
	ErrorResponse(c, http.StatusForbidden, mensaje, nil)
}

// NotFoundResponse error 404
func NotFoundResponse(c *gin.Context, mensaje string) {
	ErrorResponse(c, http.StatusNotFound, mensaje, nil)
}

// ConflictResponse error 409
func ConflictResponse(c *gin.Context, mensaje string) {
	ErrorResponse(c, http.StatusConflict, mensaje, nil)
}

// TooManyRequestsResponse error 429
func TooManyRequestsResponse(c *gin.Context, mensaje string, retryAfter int) {
	c.Header("Retry-After", fmt.Sprintf("%d", retryAfter))
	ErrorResponse(c, http.StatusTooManyRequests, mensaje, nil)
}

// InternalErrorResponse error 500
func InternalErrorResponse(c *gin.Context, mensaje string) {
	ErrorResponse(c, http.StatusInternalServerError, mensaje, nil)
}

// PaginatedResponse respuesta paginada 200
func PaginatedResponse(c *gin.Context, mensaje string, data interface{}, total int64, pagina, limite int) {
	totalPaginas := int(math.Ceil(float64(total) / float64(limite)))
	c.JSON(http.StatusOK, RespuestaPaginada{
		Exito:   true,
		Mensaje: mensaje,
		Data:    data,
		Paginacion: Paginacion{
			Total:        total,
			Pagina:       pagina,
			Limite:       limite,
			TotalPaginas: totalPaginas,
		},
	})
}
