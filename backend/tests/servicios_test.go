package tests

// =============================================================================
// Tests de Servicios — ShopFlow Backend
// Usa sqlmock para simular la capa de base de datos con lógica de negocio real
// =============================================================================

import (
	"testing"
	"time"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/shopflow/backend/internal/config"
	entidadesAuth "github.com/shopflow/backend/internal/entidades/auth"
	serviciosAuth "github.com/shopflow/backend/internal/servicios/auth"
	"github.com/shopflow/backend/internal/utils"
)

// claveEncriptacionTest es la clave AES-256-GCM de 32 chars para los tests de servicio
const claveEncriptacionTest = "12345678901234567890123456789012"

// inicializarCryptoParaServicio inicializa el módulo crypto si aún no fue inicializado
func inicializarCryptoParaServicio(t *testing.T) {
	t.Helper()
	// InitCrypto tiene sync.Once — solo se ejecuta la primera vez
	if err := utils.InitCrypto(claveEncriptacionTest); err != nil {
		// Puede fallar si ya fue inicializado con otra clave (en las pruebas anteriores)
		// En ese caso ignoramos el error ya que ya está listo
		t.Logf("Crypto ya inicializado (normal en suite de tests): %v", err)
	}
}

// nuevaConfigTest crea una configuración mínima para usar en los tests
func nuevaConfigTest() *config.Config {
	return &config.Config{
		Env:              "test",
		JWTSecret:        testJWTSecret,
		JWTRefreshSecret: testRefreshSecret,
		EncryptionKey:    claveEncriptacionTest,
	}
}

// ─────────────────────────────────────────────
// Tests de AuthServicio
// ─────────────────────────────────────────────

func TestAuthServicioLoginUsuario_CredencialesInvalidas_CorreoNoExiste(t *testing.T) {
	inicializarCryptoParaServicio(t)

	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("Error al crear sqlmock: %v", err)
	}
	defer db.Close()

	cfg := nuevaConfigTest()
	servicio := serviciosAuth.NuevoAuthServicio(db, cfg)

	// Mock: correo no encontrado en la BD
	mock.ExpectQuery(".*usuarios.*").
		WillReturnRows(sqlmock.NewRows([]string{}))

	req := entidadesAuth.LoginRequest{
		Correo:     "noexiste@test.com",
		Contrasena: "cualquier",
	}

	_, err = servicio.LoginUsuario(req)
	if err == nil {
		t.Error("Debería devolver error cuando el correo no existe")
	}
}

func TestAuthServicioLoginUsuario_CredencialesInvalidas_ContrasenaIncorrecta(t *testing.T) {
	inicializarCryptoParaServicio(t)

	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("Error al crear sqlmock: %v", err)
	}
	defer db.Close()

	cfg := nuevaConfigTest()
	servicio := serviciosAuth.NuevoAuthServicio(db, cfg)

	ahora := time.Now()
	// Hash de la contraseña "correcta123" generado con bcrypt
	hashCorrecto, _ := utils.HashPassword("correcta123")

	columnas := []string{
		"id", "tenant_id", "sede_id", "nombre", "apellidos", "correo",
		"numero_celular", "contrasena", "rol", "avatar_url", "activo",
		"eliminado", "ultimo_login", "created_at", "updated_at",
	}
	filas := sqlmock.NewRows(columnas).AddRow(
		1, "tenant-abc", nil, "Juan", "Pérez", "enc_correo",
		"", hashCorrecto, "ADMIN", "", true,
		false, nil, ahora, ahora,
	)
	mock.ExpectQuery(".*usuarios.*").WillReturnRows(filas)

	req := entidadesAuth.LoginRequest{
		Correo:     "juan@test.com",
		Contrasena: "contrasena_incorrecta",
	}

	_, err = servicio.LoginUsuario(req)
	if err == nil {
		t.Error("Debería devolver error cuando la contraseña es incorrecta")
	}
}

func TestAuthServicioLoginUsuario_UsuarioInactivo(t *testing.T) {
	inicializarCryptoParaServicio(t)

	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("Error al crear sqlmock: %v", err)
	}
	defer db.Close()

	cfg := nuevaConfigTest()
	servicio := serviciosAuth.NuevoAuthServicio(db, cfg)

	ahora := time.Now()
	hashPass, _ := utils.HashPassword("pass123")

	columnas := []string{
		"id", "tenant_id", "sede_id", "nombre", "apellidos", "correo",
		"numero_celular", "contrasena", "rol", "avatar_url", "activo",
		"eliminado", "ultimo_login", "created_at", "updated_at",
	}
	// Usuario con activo = false
	filas := sqlmock.NewRows(columnas).AddRow(
		2, "tenant-xyz", nil, "Inactivo", "User", "enc_correo",
		"", hashPass, "VENDEDOR", "", false,
		false, nil, ahora, ahora,
	)
	mock.ExpectQuery(".*usuarios.*").WillReturnRows(filas)

	req := entidadesAuth.LoginRequest{
		Correo:     "inactivo@test.com",
		Contrasena: "pass123",
	}

	_, err = servicio.LoginUsuario(req)
	if err == nil {
		t.Error("Debería devolver error cuando el usuario está inactivo")
	}
	if err != nil && err.Error() == "credenciales invalidas" {
		t.Logf("Error esperado para inactivo, puede ser 'desactivada' o 'invalidas'")
	}
}

func TestAuthServicioLoginUsuario_Exitoso(t *testing.T) {
	inicializarCryptoParaServicio(t)

	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("Error al crear sqlmock: %v", err)
	}
	defer db.Close()

	cfg := nuevaConfigTest()
	servicio := serviciosAuth.NuevoAuthServicio(db, cfg)

	ahora := time.Now()
	contrasena := "MiContrasena123"
	hashPass, err := utils.HashPassword(contrasena)
	if err != nil {
		t.Fatalf("Error al generar hash: %v", err)
	}

	// Cifrar el correo para simular lo que devolvería la BD
	correoOriginal := "juan@test.com"
	correoCifrado, err := utils.EncryptCorreo(correoOriginal)
	if err != nil {
		t.Fatalf("Error al cifrar correo: %v", err)
	}

	columnas := []string{
		"id", "tenant_id", "sede_id", "nombre", "apellidos", "correo",
		"numero_celular", "contrasena", "rol", "avatar_url", "activo",
		"eliminado", "ultimo_login", "created_at", "updated_at",
	}
	filas := sqlmock.NewRows(columnas).AddRow(
		10, "tenant-test", nil, "Juan", "López", correoCifrado,
		"", hashPass, "ADMIN", "", true,
		false, nil, ahora, ahora,
	)

	// Mock: encontrar usuario
	mock.ExpectQuery(".*usuarios.*").WillReturnRows(filas)

	// Mock: actualizar ultimo login (Exec, no Query)
	mock.ExpectExec("UPDATE usuarios").
		WithArgs(sqlmock.AnyArg()).
		WillReturnResult(sqlmock.NewResult(1, 1))

	req := entidadesAuth.LoginRequest{
		Correo:     correoOriginal,
		Contrasena: contrasena,
		RememberMe: false,
	}

	resp, err := servicio.LoginUsuario(req)
	if err != nil {
		t.Fatalf("Login debería ser exitoso, error: %v", err)
	}
	if resp == nil {
		t.Fatal("La respuesta no debería ser nil")
	}
	if resp.AccessToken == "" {
		t.Error("AccessToken no debería estar vacío")
	}
	if resp.RefreshToken == "" {
		t.Error("RefreshToken no debería estar vacío")
	}
	if resp.Usuario.ID != 10 {
		t.Errorf("ID de usuario incorrecto: esperado 10, obtenido %d", resp.Usuario.ID)
	}
	if resp.Usuario.Rol != "ADMIN" {
		t.Errorf("Rol incorrecto: %s", resp.Usuario.Rol)
	}
}

func TestAuthServicioRefrescarToken_TokenInvalido(t *testing.T) {
	inicializarCryptoParaServicio(t)

	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatalf("Error al crear sqlmock: %v", err)
	}
	defer db.Close()

	cfg := nuevaConfigTest()
	servicio := serviciosAuth.NuevoAuthServicio(db, cfg)

	_, err = servicio.RefrescarToken("token_invalido_xyz")
	if err == nil {
		t.Error("Debería devolver error con token inválido")
	}
}

func TestAuthServicioRefrescarToken_TokenExpirado(t *testing.T) {
	inicializarCryptoParaServicio(t)

	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatalf("Error al crear sqlmock: %v", err)
	}
	defer db.Close()

	cfg := nuevaConfigTest()
	servicio := serviciosAuth.NuevoAuthServicio(db, cfg)

	// Token expirado (creado con claims de expiración pasada)
	tokenExpirado := "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VyX2lkIjoxLCJ0ZW5hbnRfaWQiOiJ0ZXN0IiwiZXhwIjoxNjAwMDAwMDAwfQ.invalid"

	_, err = servicio.RefrescarToken(tokenExpirado)
	if err == nil {
		t.Error("Debería devolver error con token expirado/inválido")
	}
}

// ─────────────────────────────────────────────
// Tests de UsuarioServicio
// ─────────────────────────────────────────────

func TestUsuarioServicioObtenerPorID_Encontrado(t *testing.T) {
	inicializarCryptoParaServicio(t)

	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("Error al crear sqlmock: %v", err)
	}
	defer db.Close()

	cfg := nuevaConfigTest()
	servicio := serviciosAuth.NuevoUsuarioServicio(db, cfg)

	ahora := time.Now()
	correo := "test@usuario.com"
	celular := "999888777"
	correoCifrado, _ := utils.EncryptCorreo(correo)
	celularCifrado, _ := utils.EncryptNumeroCelular(celular)

	columnas := []string{
		"id", "tenant_id", "sede_id", "nombre", "apellidos", "correo",
		"numero_celular", "contrasena", "rol", "avatar_url", "activo",
		"eliminado", "ultimo_login", "created_at", "updated_at",
	}
	filas := sqlmock.NewRows(columnas).AddRow(
		5, "tenant-001", nil, "Ana", "García", correoCifrado,
		celularCifrado, "hash", "VENDEDOR", "", true,
		false, nil, ahora, ahora,
	)

	mock.ExpectQuery(".*FROM usuarios.*").
		WithArgs(5, "tenant-001").
		WillReturnRows(filas)

	usuario, err := servicio.ObtenerPorID("tenant-001", 5)
	if err != nil {
		t.Fatalf("Error inesperado: %v", err)
	}
	if usuario.ID != 5 {
		t.Errorf("ID esperado 5, obtenido %d", usuario.ID)
	}
	if usuario.Nombre != "Ana" {
		t.Errorf("Nombre incorrecto: %s", usuario.Nombre)
	}
	// El correo debería venir descifrado
	if usuario.Correo != correo {
		t.Errorf("Correo descifrado incorrecto: esperado '%s', obtenido '%s'", correo, usuario.Correo)
	}
}

func TestUsuarioServicioObtenerPorID_NoEncontrado(t *testing.T) {
	inicializarCryptoParaServicio(t)

	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("Error al crear sqlmock: %v", err)
	}
	defer db.Close()

	cfg := nuevaConfigTest()
	servicio := serviciosAuth.NuevoUsuarioServicio(db, cfg)

	mock.ExpectQuery(".*FROM usuarios.*").
		WithArgs(999, "tenant-001").
		WillReturnRows(sqlmock.NewRows([]string{}))

	_, err = servicio.ObtenerPorID("tenant-001", 999)
	if err == nil {
		t.Error("Debería devolver error para usuario no encontrado")
	}
}

func TestUsuarioServicioCrear_CorreoYaExiste(t *testing.T) {
	inicializarCryptoParaServicio(t)

	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("Error al crear sqlmock: %v", err)
	}
	defer db.Close()

	cfg := nuevaConfigTest()
	servicio := serviciosAuth.NuevoUsuarioServicio(db, cfg)

	ahora := time.Now()
	correo := "existente@test.com"
	correoCifrado, _ := utils.EncryptCorreo(correo)

	columnas := []string{
		"id", "tenant_id", "sede_id", "nombre", "apellidos", "correo",
		"numero_celular", "contrasena", "rol", "avatar_url", "activo",
		"eliminado", "ultimo_login", "created_at", "updated_at",
	}
	// Simular que el correo ya existe: ObtenerPorCorreo devuelve un usuario
	filas := sqlmock.NewRows(columnas).AddRow(
		1, "tenant-001", nil, "Existente", "User", correoCifrado,
		"", "hash", "ADMIN", "", true, false, nil, ahora, ahora,
	)
	mock.ExpectQuery(".*FROM usuarios.*").WillReturnRows(filas)

	req := entidadesAuth.NuevoUsuarioRequest{
		Nombre:     "Nuevo",
		Apellidos:  "Usuario",
		Correo:     correo,
		Contrasena: "pass12345",
		Rol:        "VENDEDOR",
	}

	_, err = servicio.Crear("tenant-001", req)
	if err == nil {
		t.Error("Debería devolver error cuando el correo ya existe")
	}
}

func TestUsuarioServicioListar(t *testing.T) {
	inicializarCryptoParaServicio(t)

	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("Error al crear sqlmock: %v", err)
	}
	defer db.Close()

	cfg := nuevaConfigTest()
	servicio := serviciosAuth.NuevoUsuarioServicio(db, cfg)

	// Mock COUNT
	mock.ExpectQuery("SELECT COUNT").
		WithArgs("tenant-001").
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(3))

	ahora := time.Now()
	correo1, _ := utils.EncryptCorreo("a@test.com")
	correo2, _ := utils.EncryptCorreo("b@test.com")
	correo3, _ := utils.EncryptCorreo("c@test.com")

	columnasList := []string{
		"id", "tenant_id", "sede_id", "nombre", "apellidos", "correo",
		"numero_celular", "rol", "avatar_url", "activo",
		"eliminado", "ultimo_login", "created_at", "updated_at",
	}
	filas := sqlmock.NewRows(columnasList).
		AddRow(1, "tenant-001", nil, "Ana", "A", correo1, "", "ADMIN", "", true, false, nil, ahora, ahora).
		AddRow(2, "tenant-001", nil, "Bea", "B", correo2, "", "VENDEDOR", "", true, false, nil, ahora, ahora).
		AddRow(3, "tenant-001", nil, "Carlos", "C", correo3, "", "CAJERO", "", true, false, nil, ahora, ahora)

	mock.ExpectQuery(".*FROM usuarios.*").
		WithArgs("tenant-001", 10, 0).
		WillReturnRows(filas)

	usuarios, total, err := servicio.Listar("tenant-001", 1, 10)
	if err != nil {
		t.Fatalf("Error inesperado en Listar: %v", err)
	}
	if total != 3 {
		t.Errorf("Total esperado 3, obtenido %d", total)
	}
	if len(usuarios) != 3 {
		t.Errorf("Esperados 3 usuarios, obtenidos %d", len(usuarios))
	}
	// Verificar que los correos fueron descifrados
	for _, u := range usuarios {
		if u.Correo == "" {
			t.Error("El correo descifrado no debería estar vacío")
		}
	}
}
