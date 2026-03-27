package tests

// =============================================================================
// Tests de Repositorios — ShopFlow Backend
// Usa sqlmock para simular respuestas de base de datos sin conexión real
// =============================================================================

import (
	"database/sql"
	"regexp"
	"testing"
	"time"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	entidadesAuth "github.com/shopflow/backend/internal/entidades/auth"
	repositoriosAuth "github.com/shopflow/backend/internal/repositorios/auth"
	repositoriosCatalogo "github.com/shopflow/backend/internal/repositorios/catalogo"
)

// ─────────────────────────────────────────────
// Helpers para sqlmock
// ─────────────────────────────────────────────

// nuevaMockDB crea una nueva instancia de sqlmock para los tests
func nuevaMockDB(t *testing.T) (*sql.DB, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("Error al crear sqlmock: %v", err)
	}
	t.Cleanup(func() { db.Close() })
	return db, mock
}

// ─────────────────────────────────────────────
// Tests de UsuarioRepositorio
// ─────────────────────────────────────────────

func TestUsuarioRepositorioObtenerPorID_Encontrado(t *testing.T) {
	db, mock := nuevaMockDB(t)
	repo := repositoriosAuth.NuevoUsuarioRepositorio(db)

	ahora := time.Now()
	columnas := []string{
		"id", "tenant_id", "sede_id", "nombre", "apellidos", "correo",
		"numero_celular", "contrasena", "rol", "avatar_url", "activo",
		"eliminado", "ultimo_login", "created_at", "updated_at",
	}
	filas := sqlmock.NewRows(columnas).AddRow(
		1, "tenant-abc", nil, "Juan", "Pérez", "correo_cifrado",
		"987654321", "hash_contrasena", "ADMIN", "", true,
		false, nil, ahora, ahora,
	)

	mock.ExpectQuery(regexp.QuoteMeta(`FROM usuarios`)).
		WithArgs(1, "tenant-abc").
		WillReturnRows(filas)

	usuario, err := repo.ObtenerPorID(1, "tenant-abc")
	if err != nil {
		t.Fatalf("Error inesperado: %v", err)
	}
	if usuario.ID != 1 {
		t.Errorf("ID esperado 1, obtenido %d", usuario.ID)
	}
	if usuario.Nombre != "Juan" {
		t.Errorf("Nombre esperado 'Juan', obtenido '%s'", usuario.Nombre)
	}
	if usuario.Rol != "ADMIN" {
		t.Errorf("Rol esperado 'ADMIN', obtenido '%s'", usuario.Rol)
	}
	if !usuario.Activo {
		t.Error("Activo debería ser true")
	}
}

func TestUsuarioRepositorioObtenerPorID_NoEncontrado(t *testing.T) {
	db, mock := nuevaMockDB(t)
	repo := repositoriosAuth.NuevoUsuarioRepositorio(db)

	mock.ExpectQuery(regexp.QuoteMeta(`FROM usuarios`)).
		WithArgs(999, "tenant-abc").
		WillReturnRows(sqlmock.NewRows([]string{}))

	_, err := repo.ObtenerPorID(999, "tenant-abc")
	if err == nil {
		t.Error("Debería devolver error para usuario no encontrado")
	}
}

func TestUsuarioRepositorioObtenerPorCorreoGlobal_Encontrado(t *testing.T) {
	db, mock := nuevaMockDB(t)
	repo := repositoriosAuth.NuevoUsuarioRepositorio(db)

	ahora := time.Now()
	columnas := []string{
		"id", "tenant_id", "sede_id", "nombre", "apellidos", "correo",
		"numero_celular", "contrasena", "rol", "avatar_url", "activo",
		"eliminado", "ultimo_login", "created_at", "updated_at",
	}
	filas := sqlmock.NewRows(columnas).AddRow(
		5, "tenant-xyz", nil, "María", "García", "correo_enc",
		"", "hash_pass", "VENDEDOR", "", true,
		false, nil, ahora, ahora,
	)

	mock.ExpectQuery(".*activo = true.*").
		WillReturnRows(filas)

	usuario, err := repo.ObtenerPorCorreoGlobal("correo_enc")
	if err != nil {
		t.Fatalf("Error inesperado: %v", err)
	}
	if usuario.ID != 5 {
		t.Errorf("ID esperado 5, obtenido %d", usuario.ID)
	}
	if usuario.Rol != "VENDEDOR" {
		t.Errorf("Rol esperado 'VENDEDOR', obtenido '%s'", usuario.Rol)
	}
}

func TestUsuarioRepositorioObtenerPorCorreoGlobal_NoEncontrado(t *testing.T) {
	db, mock := nuevaMockDB(t)
	repo := repositoriosAuth.NuevoUsuarioRepositorio(db)

	mock.ExpectQuery(".*activo = true.*").
		WillReturnRows(sqlmock.NewRows([]string{}))

	_, err := repo.ObtenerPorCorreoGlobal("correo_inexistente")
	if err == nil {
		t.Error("Debería devolver error cuando el correo no existe")
	}
}

func TestUsuarioRepositorioCrear(t *testing.T) {
	db, mock := nuevaMockDB(t)
	repo := repositoriosAuth.NuevoUsuarioRepositorio(db)
	ahora := time.Now()

	filas := sqlmock.NewRows([]string{"id", "created_at", "updated_at"}).
		AddRow(10, ahora, ahora)

	mock.ExpectQuery("INSERT INTO usuarios").WillReturnRows(filas)

	u := &entidadesAuth.Usuario{
		TenantID:      "tenant-001",
		Nombre:        "Nuevo",
		Apellidos:     "Usuario",
		Correo:        "correo_cifrado",
		NumeroCelular: "987000000",
		Contrasena:    "hash_pass",
		Rol:           "VENDEDOR",
	}

	err := repo.Crear(u)
	if err != nil {
		t.Fatalf("Error al crear usuario: %v", err)
	}
	if u.ID != 10 {
		t.Errorf("ID esperado 10 (del RETURNING), obtenido %d", u.ID)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("Expectativas no cumplidas: %v", err)
	}
}

func TestUsuarioRepositorioListar(t *testing.T) {
	db, mock := nuevaMockDB(t)
	repo := repositoriosAuth.NuevoUsuarioRepositorio(db)

	// Expectativa para COUNT
	mock.ExpectQuery("SELECT COUNT").
		WithArgs("tenant-001").
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(2))

	// Columnas del SELECT de Listar (NO incluye contrasena)
	ahora := time.Now()
	columnasList := []string{
		"id", "tenant_id", "sede_id", "nombre", "apellidos", "correo",
		"numero_celular", "rol", "avatar_url", "activo",
		"eliminado", "ultimo_login", "created_at", "updated_at",
	}
	filas := sqlmock.NewRows(columnasList).
		AddRow(1, "tenant-001", nil, "Ana", "López", "enc1", "", "ADMIN", "", true, false, nil, ahora, ahora).
		AddRow(2, "tenant-001", nil, "Carlos", "Torres", "enc2", "", "VENDEDOR", "", true, false, nil, ahora, ahora)

	mock.ExpectQuery(".*FROM usuarios.*").
		WithArgs("tenant-001", 10, 0).
		WillReturnRows(filas)

	usuarios, total, err := repo.Listar("tenant-001", 1, 10)
	if err != nil {
		t.Fatalf("Error inesperado en Listar: %v", err)
	}
	if total != 2 {
		t.Errorf("Total esperado 2, obtenido %d", total)
	}
	if len(usuarios) != 2 {
		t.Errorf("Esperados 2 usuarios, obtenidos %d", len(usuarios))
	}
}

// ─────────────────────────────────────────────
// Tests de SuperAdminRepositorio
// ─────────────────────────────────────────────

func TestSuperAdminRepositorioObtenerPorID_Encontrado(t *testing.T) {
	db, mock := nuevaMockDB(t)
	repo := repositoriosAuth.NuevoSuperAdminRepositorio(db)

	ahora := time.Now()
	columnas := []string{
		"id", "nombre", "apellidos", "correo", "numero_celular", "contrasena",
		"nivel", "activo", "eliminado", "ultimo_login", "created_at", "updated_at",
	}
	filas := sqlmock.NewRows(columnas).AddRow(
		1, "Super", "Admin", "enc_correo", "", "hash",
		"superadmin", true, false, nil, ahora, ahora,
	)

	mock.ExpectQuery("FROM superadmins").
		WithArgs(1).
		WillReturnRows(filas)

	sa, err := repo.ObtenerPorID(1)
	if err != nil {
		t.Fatalf("Error inesperado: %v", err)
	}
	if sa.ID != 1 {
		t.Errorf("ID esperado 1, obtenido %d", sa.ID)
	}
	if sa.Nivel != "superadmin" {
		t.Errorf("Nivel incorrecto: %s", sa.Nivel)
	}
	if !sa.Activo {
		t.Error("Activo debería ser true")
	}
}

func TestSuperAdminRepositorioObtenerPorID_NoEncontrado(t *testing.T) {
	db, mock := nuevaMockDB(t)
	repo := repositoriosAuth.NuevoSuperAdminRepositorio(db)

	mock.ExpectQuery("FROM superadmins").
		WithArgs(99).
		WillReturnRows(sqlmock.NewRows([]string{}))

	_, err := repo.ObtenerPorID(99)
	if err == nil {
		t.Error("Debería devolver error para superadmin no encontrado")
	}
}

func TestSuperAdminRepositorioObtenerPorCorreo_Encontrado(t *testing.T) {
	db, mock := nuevaMockDB(t)
	repo := repositoriosAuth.NuevoSuperAdminRepositorio(db)

	ahora := time.Now()
	columnas := []string{
		"id", "nombre", "apellidos", "correo", "numero_celular", "contrasena",
		"nivel", "activo", "eliminado", "ultimo_login", "created_at", "updated_at",
	}
	filas := sqlmock.NewRows(columnas).AddRow(
		2, "Root", "Admin", "enc_correo_root", "", "hash_root",
		"superadmin", true, false, nil, ahora, ahora,
	)

	mock.ExpectQuery(".*activo = true.*").
		WillReturnRows(filas)

	sa, err := repo.ObtenerPorCorreo("enc_correo_root")
	if err != nil {
		t.Fatalf("Error inesperado: %v", err)
	}
	if sa.ID != 2 {
		t.Errorf("ID esperado 2, obtenido %d", sa.ID)
	}
}

func TestSuperAdminRepositorioObtenerPorCorreo_NoEncontrado(t *testing.T) {
	db, mock := nuevaMockDB(t)
	repo := repositoriosAuth.NuevoSuperAdminRepositorio(db)

	mock.ExpectQuery(".*activo = true.*").
		WillReturnRows(sqlmock.NewRows([]string{}))

	_, err := repo.ObtenerPorCorreo("correo_inexistente")
	if err == nil {
		t.Error("Debería devolver error cuando el correo no existe")
	}
}

// ─────────────────────────────────────────────
// Tests de CategoriaRepositorio
// ─────────────────────────────────────────────

func TestCategoriaRepositorioObtenerPorID_Encontrado(t *testing.T) {
	db, mock := nuevaMockDB(t)
	repo := repositoriosCatalogo.NuevoCategoriaRepositorio(db)

	ahora := time.Now()
	columnas := []string{
		"id", "tenant_id", "categoria_padre_id", "nombre", "descripcion",
		"imagen_url", "slug", "orden", "activo", "eliminado", "created_at", "updated_at",
	}
	filas := sqlmock.NewRows(columnas).AddRow(
		1, "tenant-001", nil, "Electrónica", "Productos electrónicos",
		"", "electronica", 1, true, false, ahora, ahora,
	)

	mock.ExpectQuery("FROM categorias").
		WithArgs(1, "tenant-001").
		WillReturnRows(filas)

	categoria, err := repo.ObtenerPorID("tenant-001", 1)
	if err != nil {
		t.Fatalf("Error inesperado: %v", err)
	}
	if categoria.ID != 1 {
		t.Errorf("ID esperado 1, obtenido %d", categoria.ID)
	}
	if categoria.Nombre != "Electrónica" {
		t.Errorf("Nombre incorrecto: %s", categoria.Nombre)
	}
}

func TestCategoriaRepositorioObtenerPorID_NoEncontrada(t *testing.T) {
	db, mock := nuevaMockDB(t)
	repo := repositoriosCatalogo.NuevoCategoriaRepositorio(db)

	mock.ExpectQuery("FROM categorias").
		WithArgs(999, "tenant-001").
		WillReturnRows(sqlmock.NewRows([]string{}))

	_, err := repo.ObtenerPorID("tenant-001", 999)
	if err == nil {
		t.Error("Debería devolver error para categoría no encontrada")
	}
}
