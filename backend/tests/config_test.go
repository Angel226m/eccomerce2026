package tests

import (
	"os"
	"strings"
	"testing"

	"github.com/shopflow/backend/internal/config"
)

// =============================================================================
// Helpers para configurar variables de entorno en los tests
// =============================================================================

// configurarEnvMinimo establece las variables de entorno minimas requeridas para que
// CargarConfig no falle por validacion (JWT_SECRET, JWT_REFRESH_SECRET, ENCRYPTION_KEY)
func configurarEnvMinimo(t *testing.T) {
	t.Helper()
	t.Setenv("JWT_SECRET", "clave_secreta_jwt_32_caracteres!!")
	t.Setenv("JWT_REFRESH_SECRET", "clave_refresh_jwt_32_caracteres!!")
	t.Setenv("ENCRYPTION_KEY", "12345678901234567890123456789012")
}

// limpiarEnvConfig elimina todas las variables de entorno de configuracion
// para que los tests validen los valores por defecto correctamente
func limpiarEnvConfig(t *testing.T) {
	t.Helper()
	envVars := []string{
		"ENV", "GIN_MODE", "SERVER_PORT", "SERVER_HOST",
		"DB_HOST", "DB_PORT", "DB_NAME", "DB_USER", "DB_PASSWORD",
		"REDIS_HOST", "REDIS_PORT", "REDIS_PASSWORD",
		"CORS_ORIGIN", "RESEND_API_KEY",
		"MERCADOPAGO_ACCESS_TOKEN", "MERCADOPAGO_WEBHOOK_SECRET", "MERCADOPAGO_PUBLIC_KEY",
		"B2_KEY_ID", "B2_APP_KEY", "B2_BUCKET",
		"SUPERADMIN_EMAIL", "SUPERADMIN_PASSWORD",
	}
	for _, v := range envVars {
		t.Setenv(v, "")
	}
}

// =============================================================================
// Tests para CargarConfig con valores por defecto
// =============================================================================

// TestCargarConfigValoresPorDefecto verifica que CargarConfig asigna los valores
// por defecto correctos cuando las variables de entorno no estan definidas
func TestCargarConfigValoresPorDefecto(t *testing.T) {
	limpiarEnvConfig(t)
	configurarEnvMinimo(t)

	cfg := config.CargarConfig()

	// Verificar entorno por defecto
	if cfg.Env != "development" {
		t.Errorf("Env por defecto deberia ser 'development', obtenido '%s'", cfg.Env)
	}
	if cfg.GinMode != "debug" {
		t.Errorf("GinMode por defecto deberia ser 'debug', obtenido '%s'", cfg.GinMode)
	}

	// Verificar servidor por defecto
	if cfg.ServerPort != "8080" {
		t.Errorf("ServerPort por defecto deberia ser '8080', obtenido '%s'", cfg.ServerPort)
	}
	if cfg.ServerHost != "0.0.0.0" {
		t.Errorf("ServerHost por defecto deberia ser '0.0.0.0', obtenido '%s'", cfg.ServerHost)
	}

	// Verificar base de datos por defecto
	if cfg.DBHost != "localhost" {
		t.Errorf("DBHost por defecto deberia ser 'localhost', obtenido '%s'", cfg.DBHost)
	}
	if cfg.DBPort != "5432" {
		t.Errorf("DBPort por defecto deberia ser '5432', obtenido '%s'", cfg.DBPort)
	}
	if cfg.DBName != "shopflow_dev" {
		t.Errorf("DBName por defecto deberia ser 'shopflow_dev', obtenido '%s'", cfg.DBName)
	}
	if cfg.DBUser != "postgres" {
		t.Errorf("DBUser por defecto deberia ser 'postgres', obtenido '%s'", cfg.DBUser)
	}
	if cfg.DBPassword != "postgres" {
		t.Errorf("DBPassword por defecto deberia ser 'postgres', obtenido '%s'", cfg.DBPassword)
	}

	// Verificar Redis por defecto
	if cfg.RedisHost != "localhost" {
		t.Errorf("RedisHost por defecto deberia ser 'localhost', obtenido '%s'", cfg.RedisHost)
	}
	if cfg.RedisPort != "6379" {
		t.Errorf("RedisPort por defecto deberia ser '6379', obtenido '%s'", cfg.RedisPort)
	}

	// Verificar CORS por defecto
	if cfg.CORSOrigin != "http://localhost:3000" {
		t.Errorf("CORSOrigin por defecto deberia ser 'http://localhost:3000', obtenido '%s'", cfg.CORSOrigin)
	}

	// Verificar superadmin por defecto
	if cfg.SuperAdminEmail != "admin@shopflow.local" {
		t.Errorf("SuperAdminEmail por defecto deberia ser 'admin@shopflow.local', obtenido '%s'", cfg.SuperAdminEmail)
	}
}

// TestCargarConfigVariablesPersonalizadas verifica que CargarConfig lee correctamente
// las variables de entorno cuando estas estan definidas
func TestCargarConfigVariablesPersonalizadas(t *testing.T) {
	limpiarEnvConfig(t)
	configurarEnvMinimo(t)
	t.Setenv("ENV", "production")
	t.Setenv("GIN_MODE", "release")
	t.Setenv("SERVER_PORT", "3000")
	t.Setenv("SERVER_HOST", "127.0.0.1")
	t.Setenv("DB_HOST", "db.produccion.com")
	t.Setenv("DB_PORT", "5433")
	t.Setenv("DB_NAME", "shopflow_prod")

	cfg := config.CargarConfig()

	if cfg.Env != "production" {
		t.Errorf("Env deberia ser 'production', obtenido '%s'", cfg.Env)
	}
	if cfg.GinMode != "release" {
		t.Errorf("GinMode deberia ser 'release', obtenido '%s'", cfg.GinMode)
	}
	if cfg.ServerPort != "3000" {
		t.Errorf("ServerPort deberia ser '3000', obtenido '%s'", cfg.ServerPort)
	}
	if cfg.ServerHost != "127.0.0.1" {
		t.Errorf("ServerHost deberia ser '127.0.0.1', obtenido '%s'", cfg.ServerHost)
	}
	if cfg.DBHost != "db.produccion.com" {
		t.Errorf("DBHost deberia ser 'db.produccion.com', obtenido '%s'", cfg.DBHost)
	}
	if cfg.DBPort != "5433" {
		t.Errorf("DBPort deberia ser '5433', obtenido '%s'", cfg.DBPort)
	}
	if cfg.DBName != "shopflow_prod" {
		t.Errorf("DBName deberia ser 'shopflow_prod', obtenido '%s'", cfg.DBName)
	}
}

// =============================================================================
// Tests para Validar (validacion de configuracion critica)
// =============================================================================

// TestValidarJWTSecretCorto verifica que Validar falla cuando JWT_SECRET es demasiado corto
func TestValidarJWTSecretCorto(t *testing.T) {
	limpiarEnvConfig(t)
	t.Setenv("JWT_SECRET", "corta")
	t.Setenv("JWT_REFRESH_SECRET", "clave_refresh_jwt_32_caracteres!!")
	t.Setenv("ENCRYPTION_KEY", "12345678901234567890123456789012")

	cfg := config.CargarConfig()
	err := cfg.Validar()
	if err == nil {
		t.Error("Validar deberia fallar cuando JWT_SECRET tiene menos de 32 caracteres")
	}
}

// TestValidarJWTRefreshSecretCorto verifica que Validar falla cuando JWT_REFRESH_SECRET es demasiado corto
func TestValidarJWTRefreshSecretCorto(t *testing.T) {
	limpiarEnvConfig(t)
	t.Setenv("JWT_SECRET", "clave_secreta_jwt_32_caracteres!!")
	t.Setenv("JWT_REFRESH_SECRET", "corta")
	t.Setenv("ENCRYPTION_KEY", "12345678901234567890123456789012")

	cfg := config.CargarConfig()
	err := cfg.Validar()
	if err == nil {
		t.Error("Validar deberia fallar cuando JWT_REFRESH_SECRET tiene menos de 32 caracteres")
	}
}

// TestValidarEncryptionKeyCorta verifica que Validar falla cuando ENCRYPTION_KEY no tiene 32 caracteres
func TestValidarEncryptionKeyCorta(t *testing.T) {
	limpiarEnvConfig(t)
	t.Setenv("JWT_SECRET", "clave_secreta_jwt_32_caracteres!!")
	t.Setenv("JWT_REFRESH_SECRET", "clave_refresh_jwt_32_caracteres!!")
	t.Setenv("ENCRYPTION_KEY", "clave_muy_corta")

	cfg := config.CargarConfig()
	err := cfg.Validar()
	if err == nil {
		t.Error("Validar deberia fallar cuando ENCRYPTION_KEY no tiene exactamente 32 caracteres")
	}
}

// TestValidarEncryptionKeyLarga verifica que Validar falla con ENCRYPTION_KEY de mas de 32 caracteres
func TestValidarEncryptionKeyLarga(t *testing.T) {
	limpiarEnvConfig(t)
	t.Setenv("JWT_SECRET", "clave_secreta_jwt_32_caracteres!!")
	t.Setenv("JWT_REFRESH_SECRET", "clave_refresh_jwt_32_caracteres!!")
	t.Setenv("ENCRYPTION_KEY", "12345678901234567890123456789012EXTRA")

	cfg := config.CargarConfig()
	err := cfg.Validar()
	if err == nil {
		t.Error("Validar deberia fallar cuando ENCRYPTION_KEY tiene mas de 32 caracteres")
	}
}

// TestValidarConfigValida verifica que Validar retorna nil con configuracion correcta
func TestValidarConfigValida(t *testing.T) {
	limpiarEnvConfig(t)
	configurarEnvMinimo(t)

	cfg := config.CargarConfig()
	err := cfg.Validar()
	if err != nil {
		t.Errorf("Validar no deberia fallar con config valida: %v", err)
	}
}

// TestValidarMultiplesErrores verifica que Validar reporta todos los errores de una vez
func TestValidarMultiplesErrores(t *testing.T) {
	limpiarEnvConfig(t)
	// Todas las claves invalidas
	t.Setenv("JWT_SECRET", "corta")
	t.Setenv("JWT_REFRESH_SECRET", "corta")
	t.Setenv("ENCRYPTION_KEY", "corta")

	cfg := config.CargarConfig()
	err := cfg.Validar()
	if err == nil {
		t.Fatal("Validar deberia fallar con multiples errores")
	}

	errMsg := err.Error()
	if !strings.Contains(errMsg, "JWT_SECRET") {
		t.Error("El error deberia mencionar JWT_SECRET")
	}
	if !strings.Contains(errMsg, "JWT_REFRESH_SECRET") {
		t.Error("El error deberia mencionar JWT_REFRESH_SECRET")
	}
	if !strings.Contains(errMsg, "ENCRYPTION_KEY") {
		t.Error("El error deberia mencionar ENCRYPTION_KEY")
	}
}

// =============================================================================
// Tests para EsDesarrollo y EsProduccion
// =============================================================================

// TestEsDesarrollo verifica que EsDesarrollo retorna true para "development"
func TestEsDesarrollo(t *testing.T) {
	limpiarEnvConfig(t)
	configurarEnvMinimo(t)

	cfg := config.CargarConfig()

	if !cfg.EsDesarrollo() {
		t.Error("EsDesarrollo deberia retornar true cuando Env es 'development'")
	}
	if cfg.EsProduccion() {
		t.Error("EsProduccion deberia retornar false cuando Env es 'development'")
	}
}

// TestEsProduccion verifica que EsProduccion retorna true para "production"
func TestEsProduccion(t *testing.T) {
	limpiarEnvConfig(t)
	configurarEnvMinimo(t)
	t.Setenv("ENV", "production")

	cfg := config.CargarConfig()

	if !cfg.EsProduccion() {
		t.Error("EsProduccion deberia retornar true cuando Env es 'production'")
	}
	if cfg.EsDesarrollo() {
		t.Error("EsDesarrollo deberia retornar false cuando Env es 'production'")
	}
}

// TestEsDesarrolloConMayusculas verifica que EsDesarrollo normaliza mayusculas
func TestEsDesarrolloConMayusculas(t *testing.T) {
	limpiarEnvConfig(t)
	configurarEnvMinimo(t)
	t.Setenv("ENV", "Development")

	cfg := config.CargarConfig()

	if !cfg.EsDesarrollo() {
		t.Error("EsDesarrollo deberia normalizar mayusculas y retornar true para 'Development'")
	}
}

// TestEntornoNiDesarrolloNiProduccion verifica que staging no es ni desarrollo ni produccion
func TestEntornoNiDesarrolloNiProduccion(t *testing.T) {
	limpiarEnvConfig(t)
	configurarEnvMinimo(t)
	t.Setenv("ENV", "staging")

	cfg := config.CargarConfig()

	if cfg.EsDesarrollo() {
		t.Error("EsDesarrollo deberia retornar false para 'staging'")
	}
	if cfg.EsProduccion() {
		t.Error("EsProduccion deberia retornar false para 'staging'")
	}
}

// =============================================================================
// Tests para DSN (cadena de conexion de base de datos)
// =============================================================================

// TestDSNDesarrollo verifica que DSN usa sslmode=disable en desarrollo
func TestDSNDesarrollo(t *testing.T) {
	limpiarEnvConfig(t)
	configurarEnvMinimo(t)

	cfg := config.CargarConfig()
	dsn := cfg.DSN()

	if !strings.Contains(dsn, "sslmode=disable") {
		t.Error("DSN en desarrollo deberia tener sslmode=disable")
	}
	if !strings.Contains(dsn, "host=localhost") {
		t.Error("DSN deberia contener el host configurado")
	}
	if !strings.Contains(dsn, "port=5432") {
		t.Error("DSN deberia contener el puerto configurado")
	}
	if !strings.Contains(dsn, "dbname=shopflow_dev") {
		t.Error("DSN deberia contener el nombre de la base de datos")
	}
	if !strings.Contains(dsn, "user=postgres") {
		t.Error("DSN deberia contener el usuario configurado")
	}
	if !strings.Contains(dsn, "password=postgres") {
		t.Error("DSN deberia contener la contrasena configurada")
	}
}

// TestDSNProduccion verifica que DSN usa sslmode=require en produccion
func TestDSNProduccion(t *testing.T) {
	limpiarEnvConfig(t)
	configurarEnvMinimo(t)
	t.Setenv("ENV", "production")

	cfg := config.CargarConfig()
	dsn := cfg.DSN()

	if !strings.Contains(dsn, "sslmode=require") {
		t.Error("DSN en produccion deberia tener sslmode=require")
	}
}

// TestDSNConParametrosPersonalizados verifica que DSN refleja parametros personalizados
func TestDSNConParametrosPersonalizados(t *testing.T) {
	limpiarEnvConfig(t)
	configurarEnvMinimo(t)
	t.Setenv("DB_HOST", "mi-servidor-db.com")
	t.Setenv("DB_PORT", "5433")
	t.Setenv("DB_NAME", "mi_base_datos")
	t.Setenv("DB_USER", "mi_usuario")
	t.Setenv("DB_PASSWORD", "mi_password_segura")

	cfg := config.CargarConfig()
	dsn := cfg.DSN()

	if !strings.Contains(dsn, "host=mi-servidor-db.com") {
		t.Error("DSN deberia reflejar el host personalizado")
	}
	if !strings.Contains(dsn, "port=5433") {
		t.Error("DSN deberia reflejar el puerto personalizado")
	}
	if !strings.Contains(dsn, "dbname=mi_base_datos") {
		t.Error("DSN deberia reflejar el nombre de BD personalizado")
	}
	if !strings.Contains(dsn, "user=mi_usuario") {
		t.Error("DSN deberia reflejar el usuario personalizado")
	}
}

// TestDatabaseDSNAlias verifica que DatabaseDSN y DSN devuelven lo mismo
func TestDatabaseDSNAlias(t *testing.T) {
	limpiarEnvConfig(t)
	configurarEnvMinimo(t)

	cfg := config.CargarConfig()
	if cfg.DSN() != cfg.DatabaseDSN() {
		t.Error("DSN() y DatabaseDSN() deberian devolver el mismo resultado")
	}
}

// =============================================================================
// Tests para DireccionServidor
// =============================================================================

// TestDireccionServidorPorDefecto verifica la direccion del servidor por defecto
func TestDireccionServidorPorDefecto(t *testing.T) {
	limpiarEnvConfig(t)
	configurarEnvMinimo(t)

	cfg := config.CargarConfig()
	direccion := cfg.DireccionServidor()

	if direccion != "0.0.0.0:8080" {
		t.Errorf("DireccionServidor por defecto deberia ser '0.0.0.0:8080', obtenido '%s'", direccion)
	}
}

// TestDireccionServidorPersonalizada verifica la direccion del servidor personalizada
func TestDireccionServidorPersonalizada(t *testing.T) {
	limpiarEnvConfig(t)
	configurarEnvMinimo(t)
	t.Setenv("SERVER_HOST", "127.0.0.1")
	t.Setenv("SERVER_PORT", "3000")

	cfg := config.CargarConfig()
	direccion := cfg.DireccionServidor()

	if direccion != "127.0.0.1:3000" {
		t.Errorf("DireccionServidor deberia ser '127.0.0.1:3000', obtenido '%s'", direccion)
	}
}

// =============================================================================
// Tests para ObtenerOrigenesCORS
// =============================================================================

// TestObtenerOrigenesCORSUnico verifica un solo origen CORS
func TestObtenerOrigenesCORSUnico(t *testing.T) {
	limpiarEnvConfig(t)
	configurarEnvMinimo(t)

	cfg := config.CargarConfig()
	origenes := cfg.ObtenerOrigenesCORS()

	if len(origenes) != 1 {
		t.Fatalf("Deberia haber 1 origen CORS por defecto, obtenido %d", len(origenes))
	}
	if origenes[0] != "http://localhost:3000" {
		t.Errorf("Origen CORS por defecto deberia ser 'http://localhost:3000', obtenido '%s'", origenes[0])
	}
}

// TestObtenerOrigenesCORSMultiples verifica multiples origenes CORS separados por coma
func TestObtenerOrigenesCORSMultiples(t *testing.T) {
	limpiarEnvConfig(t)
	configurarEnvMinimo(t)
	t.Setenv("CORS_ORIGIN", "http://localhost:3000,https://mitienda.com,https://admin.mitienda.com")

	cfg := config.CargarConfig()
	origenes := cfg.ObtenerOrigenesCORS()

	if len(origenes) != 3 {
		t.Fatalf("Deberia haber 3 origenes CORS, obtenido %d", len(origenes))
	}
	if origenes[0] != "http://localhost:3000" {
		t.Errorf("Primer origen incorrecto: '%s'", origenes[0])
	}
	if origenes[1] != "https://mitienda.com" {
		t.Errorf("Segundo origen incorrecto: '%s'", origenes[1])
	}
	if origenes[2] != "https://admin.mitienda.com" {
		t.Errorf("Tercer origen incorrecto: '%s'", origenes[2])
	}
}

// TestObtenerOrigenesCORSConEspacios verifica que limpia espacios en los origenes
func TestObtenerOrigenesCORSConEspacios(t *testing.T) {
	limpiarEnvConfig(t)
	configurarEnvMinimo(t)
	t.Setenv("CORS_ORIGIN", "http://localhost:3000 , https://mitienda.com , https://admin.mitienda.com")

	cfg := config.CargarConfig()
	origenes := cfg.ObtenerOrigenesCORS()

	if len(origenes) != 3 {
		t.Fatalf("Deberia haber 3 origenes CORS (limpiando espacios), obtenido %d", len(origenes))
	}
	for _, origen := range origenes {
		if strings.HasPrefix(origen, " ") || strings.HasSuffix(origen, " ") {
			t.Errorf("Origen CORS no deberia tener espacios: '%s'", origen)
		}
	}
}

// =============================================================================
// Tests para DireccionRedis
// =============================================================================

// TestDireccionRedisPorDefecto verifica la direccion de Redis por defecto
func TestDireccionRedisPorDefecto(t *testing.T) {
	limpiarEnvConfig(t)
	configurarEnvMinimo(t)

	cfg := config.CargarConfig()
	direccion := cfg.DireccionRedis()

	if direccion != "localhost:6379" {
		t.Errorf("DireccionRedis por defecto deberia ser 'localhost:6379', obtenido '%s'", direccion)
	}
}

// TestDireccionRedisPersonalizada verifica la direccion de Redis personalizada
func TestDireccionRedisPersonalizada(t *testing.T) {
	limpiarEnvConfig(t)
	configurarEnvMinimo(t)
	t.Setenv("REDIS_HOST", "redis.produccion.com")
	t.Setenv("REDIS_PORT", "6380")

	cfg := config.CargarConfig()
	direccion := cfg.DireccionRedis()

	if direccion != "redis.produccion.com:6380" {
		t.Errorf("DireccionRedis deberia ser 'redis.produccion.com:6380', obtenido '%s'", direccion)
	}
}

// =============================================================================
// Tests para obtenerEnv (verificacion indirecta)
// =============================================================================

// TestObtenerEnvConValor verifica que lee la variable de entorno cuando existe
func TestObtenerEnvConValor(t *testing.T) {
	limpiarEnvConfig(t)
	configurarEnvMinimo(t)

	valorEsperado := "valor_personalizado"
	os.Setenv("SUPERADMIN_EMAIL", valorEsperado)
	defer os.Unsetenv("SUPERADMIN_EMAIL")

	cfg := config.CargarConfig()
	if cfg.SuperAdminEmail != valorEsperado {
		t.Errorf("Deberia leer el valor de la variable de entorno: esperado '%s', obtenido '%s'",
			valorEsperado, cfg.SuperAdminEmail)
	}
}

// TestObtenerEnvSinValor verifica que usa valor por defecto cuando la variable no existe
func TestObtenerEnvSinValor(t *testing.T) {
	limpiarEnvConfig(t)
	configurarEnvMinimo(t)

	cfg := config.CargarConfig()

	// SUPERADMIN_EMAIL fue limpiado a "", asi que el default se aplica
	// pero limpiarEnvConfig usa t.Setenv("SUPERADMIN_EMAIL", "") que setea a vacío
	// y obtenerEnv trata "" como ausente, retornando el default
	if cfg.SuperAdminEmail != "admin@shopflow.local" {
		t.Errorf("Deberia usar valor por defecto: esperado 'admin@shopflow.local', obtenido '%s'",
			cfg.SuperAdminEmail)
	}
}

// =============================================================================
// Tests para campos de MercadoPago y B2
// =============================================================================

// TestConfigMercadoPago verifica que los campos de MercadoPago se cargan correctamente
func TestConfigMercadoPago(t *testing.T) {
	limpiarEnvConfig(t)
	configurarEnvMinimo(t)
	t.Setenv("MERCADOPAGO_ACCESS_TOKEN", "TEST-token-123")
	t.Setenv("MERCADOPAGO_WEBHOOK_SECRET", "webhook-secret-456")
	t.Setenv("MERCADOPAGO_PUBLIC_KEY", "APP_USR-pub-key")

	cfg := config.CargarConfig()

	if cfg.MercadoPagoAccessToken != "TEST-token-123" {
		t.Errorf("MercadoPagoAccessToken incorrecto: '%s'", cfg.MercadoPagoAccessToken)
	}
	if cfg.MercadoPagoWebhookSecret != "webhook-secret-456" {
		t.Errorf("MercadoPagoWebhookSecret incorrecto: '%s'", cfg.MercadoPagoWebhookSecret)
	}
	if cfg.MercadoPagoPublicKey != "APP_USR-pub-key" {
		t.Errorf("MercadoPagoPublicKey incorrecto: '%s'", cfg.MercadoPagoPublicKey)
	}
}

// TestConfigB2 verifica que los campos de Backblaze B2 se cargan correctamente
func TestConfigB2(t *testing.T) {
	limpiarEnvConfig(t)
	configurarEnvMinimo(t)
	t.Setenv("B2_KEY_ID", "key-id-123")
	t.Setenv("B2_APP_KEY", "app-key-456")
	t.Setenv("B2_BUCKET", "mi-bucket")

	cfg := config.CargarConfig()

	if cfg.B2KeyID != "key-id-123" {
		t.Errorf("B2KeyID incorrecto: '%s'", cfg.B2KeyID)
	}
	if cfg.B2AppKey != "app-key-456" {
		t.Errorf("B2AppKey incorrecto: '%s'", cfg.B2AppKey)
	}
	if cfg.B2Bucket != "mi-bucket" {
		t.Errorf("B2Bucket incorrecto: '%s'", cfg.B2Bucket)
	}
}
