// Paquete config proporciona la carga y validacion de configuracion
// desde variables de entorno para el backend de ShopFlow.
package config

import (
	"fmt"
	"os"
	"strings"
)

// Config contiene toda la configuracion de la aplicacion.
// Las variables se cargan desde el entorno al iniciar el servidor.
type Config struct {
	// Entorno de ejecucion (development, production, staging)
	Env string
	// Modo de Gin (debug, release, test)
	GinMode string

	// Configuracion del servidor HTTP
	ServerPort string
	ServerHost string

	// Configuracion de la base de datos PostgreSQL
	DBHost     string
	DBPort     string
	DBName     string
	DBUser     string
	DBPassword string

	// Configuracion de Redis para cache y sesiones
	RedisHost     string
	RedisPort     string
	RedisPassword string

	// Claves para tokens JWT de autenticacion
	JWTSecret        string
	JWTRefreshSecret string

	// Clave de cifrado para datos sensibles (debe ser exactamente 32 caracteres)
	EncryptionKey string

	// Origenes permitidos para CORS (separados por coma)
	CORSOrigin string

	// Clave de API para el servicio de correo Resend
	ResendAPIKey string

	// Configuracion de MercadoPago para procesamiento de pagos
	MercadoPagoAccessToken   string
	MercadoPagoWebhookSecret string
	MercadoPagoPublicKey     string

	// Configuracion de Backblaze B2 para almacenamiento de archivos
	B2KeyID  string
	B2AppKey string
	B2Bucket string

	// Credenciales del superadministrador inicial
	SuperAdminEmail    string
	SuperAdminPassword string
}

// CargarConfig lee todas las variables de entorno y devuelve una instancia
// de Config con valores por defecto para desarrollo local.
func CargarConfig() *Config {
	cfg := &Config{
		// Variables generales del entorno
		Env:     obtenerEnv("ENV", "development"),
		GinMode: obtenerEnv("GIN_MODE", "debug"),

		// Servidor
		ServerPort: obtenerEnv("SERVER_PORT", "8080"),
		ServerHost: obtenerEnv("SERVER_HOST", "0.0.0.0"),

		// Base de datos PostgreSQL
		DBHost:     obtenerEnv("DB_HOST", "localhost"),
		DBPort:     obtenerEnv("DB_PORT", "5432"),
		DBName:     obtenerEnv("DB_NAME", "shopflow_dev"),
		DBUser:     obtenerEnv("DB_USER", "postgres"),
		DBPassword: obtenerEnv("DB_PASSWORD", "postgres"),

		// Redis
		RedisHost:     obtenerEnv("REDIS_HOST", "localhost"),
		RedisPort:     obtenerEnv("REDIS_PORT", "6379"),
		RedisPassword: obtenerEnv("REDIS_PASSWORD", ""),

		// JWT
		JWTSecret:        obtenerEnv("JWT_SECRET", ""),
		JWTRefreshSecret: obtenerEnv("JWT_REFRESH_SECRET", ""),

		// Cifrado
		EncryptionKey: obtenerEnv("ENCRYPTION_KEY", ""),

		// CORS
		CORSOrigin: obtenerEnv("CORS_ORIGIN", "http://localhost:3000"),

		// Resend (correo electronico)
		ResendAPIKey: obtenerEnv("RESEND_API_KEY", ""),

		// MercadoPago
		MercadoPagoAccessToken:   obtenerEnv("MERCADOPAGO_ACCESS_TOKEN", ""),
		MercadoPagoWebhookSecret: obtenerEnv("MERCADOPAGO_WEBHOOK_SECRET", ""),
		MercadoPagoPublicKey:     obtenerEnv("MERCADOPAGO_PUBLIC_KEY", ""),

		// Backblaze B2
		B2KeyID:  obtenerEnv("B2_KEY_ID", ""),
		B2AppKey: obtenerEnv("B2_APP_KEY", ""),
		B2Bucket: obtenerEnv("B2_BUCKET", ""),

		// Superadministrador
		SuperAdminEmail:    obtenerEnv("SUPERADMIN_EMAIL", "admin@shopflow.local"),
		SuperAdminPassword: obtenerEnv("SUPERADMIN_PASSWORD", ""),
	}

	// Validar configuracion critica antes de continuar
	if err := cfg.Validar(); err != nil {
		// En desarrollo, solo advertir; en produccion, es fatal
		if cfg.EsProduccion() {
			panic(fmt.Sprintf("[FATAL] Configuracion invalida: %v", err))
		}
		fmt.Printf("[ADVERTENCIA] Configuracion: %v\n", err)
	}

	return cfg
}

// Validar comprueba que los valores criticos de configuracion cumplan
// los requisitos minimos de seguridad y formato.
func (c *Config) Validar() error {
	var errores []string

	// Verificar longitud minima de JWT_SECRET (32 caracteres para seguridad)
	if len(c.JWTSecret) < 32 {
		errores = append(errores, fmt.Sprintf("JWT_SECRET debe tener al menos 32 caracteres (tiene %d)", len(c.JWTSecret)))
	}

	// Verificar longitud minima de JWT_REFRESH_SECRET (32 caracteres para seguridad)
	if len(c.JWTRefreshSecret) < 32 {
		errores = append(errores, fmt.Sprintf("JWT_REFRESH_SECRET debe tener al menos 32 caracteres (tiene %d)", len(c.JWTRefreshSecret)))
	}

	// Verificar que ENCRYPTION_KEY tenga exactamente 32 caracteres (requerido para AES-256)
	if len(c.EncryptionKey) != 32 {
		errores = append(errores, fmt.Sprintf("ENCRYPTION_KEY debe tener exactamente 32 caracteres (tiene %d)", len(c.EncryptionKey)))
	}

	if len(errores) > 0 {
		return fmt.Errorf("errores de configuracion: %s", strings.Join(errores, "; "))
	}

	return nil
}

// DatabaseDSN construye la cadena de conexion para PostgreSQL en formato
// compatible con lib/pq y database/sql.
func (c *Config) DatabaseDSN() string {
	// Determinar modo SSL segun el entorno
	sslMode := "disable"
	if c.EsProduccion() {
		sslMode = "require"
	}

	return fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		c.DBHost,
		c.DBPort,
		c.DBUser,
		c.DBPassword,
		c.DBName,
		sslMode,
	)
}

// DSN es un alias de DatabaseDSN para compatibilidad.
func (c *Config) DSN() string {
	return c.DatabaseDSN()
}

// EsDesarrollo devuelve true si el entorno actual es de desarrollo.
func (c *Config) EsDesarrollo() bool {
	return strings.ToLower(c.Env) == "development"
}

// EsProduccion devuelve true si el entorno actual es de produccion.
func (c *Config) EsProduccion() bool {
	return strings.ToLower(c.Env) == "production"
}

// DireccionServidor devuelve la direccion completa host:puerto para
// iniciar el servidor HTTP.
func (c *Config) DireccionServidor() string {
	return fmt.Sprintf("%s:%s", c.ServerHost, c.ServerPort)
}

// ObtenerOrigenesCORS divide la cadena de origenes CORS separados por
// coma y devuelve un slice limpio de strings.
func (c *Config) ObtenerOrigenesCORS() []string {
	origenes := strings.Split(c.CORSOrigin, ",")
	// Limpiar espacios en blanco de cada origen
	resultado := make([]string, 0, len(origenes))
	for _, origen := range origenes {
		limpio := strings.TrimSpace(origen)
		if limpio != "" {
			resultado = append(resultado, limpio)
		}
	}
	return resultado
}

// DireccionRedis devuelve la direccion completa host:puerto para
// conectar con el servidor Redis.
func (c *Config) DireccionRedis() string {
	return fmt.Sprintf("%s:%s", c.RedisHost, c.RedisPort)
}

// obtenerEnv busca una variable de entorno por nombre. Si no existe
// o esta vacia, devuelve el valor por defecto proporcionado.
func obtenerEnv(clave, valorDefecto string) string {
	valor := os.Getenv(clave)
	if valor == "" {
		return valorDefecto
	}
	return valor
}
