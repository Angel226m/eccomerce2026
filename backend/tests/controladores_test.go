package tests

// =============================================================================
// Tests de Controladores — ShopFlow Backend
// Usa httptest + gin test mode para verificar respuestas HTTP
// =============================================================================

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/gin-gonic/gin"
	"github.com/shopflow/backend/internal/config"
	controladores "github.com/shopflow/backend/internal/controladores"
	serviciosAuth "github.com/shopflow/backend/internal/servicios/auth"
	serviciosCatalogo "github.com/shopflow/backend/internal/servicios/catalogo"
	"github.com/shopflow/backend/internal/utils"
)

func init() {
	gin.SetMode(gin.TestMode)
}

// ─────────────────────────────────────────────
// Helpers de test HTTP
// ─────────────────────────────────────────────

// crearRouterTest crea un router Gin en modo test con un handler dado
func crearRouterTest(method, path string, handler gin.HandlerFunc, contextVars map[string]interface{}) *gin.Engine {
	router := gin.New()
	router.Handle(method, path, func(c *gin.Context) {
		// Inyectar valores de contexto (simulando middleware de auth)
		for k, v := range contextVars {
			c.Set(k, v)
		}
		handler(c)
	})
	return router
}

// hacerRequest crea y ejecuta una petición HTTP de prueba
func hacerRequest(t *testing.T, router *gin.Engine, method, url string, body interface{}) *httptest.ResponseRecorder {
	t.Helper()
	var bodyBytes []byte
	if body != nil {
		var err error
		bodyBytes, err = json.Marshal(body)
		if err != nil {
			t.Fatalf("Error al serializar body: %v", err)
		}
	}
	req := httptest.NewRequest(method, url, bytes.NewBuffer(bodyBytes))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	return w
}

// ─────────────────────────────────────────────
// Tests de AuthController
// ─────────────────────────────────────────────

func TestAuthControllerLogout_Exitoso(t *testing.T) {
	cfg := nuevaConfigTest()
	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatalf("Error al crear sqlmock: %v", err)
	}
	defer db.Close()

	servicio := serviciosAuth.NuevoAuthServicio(db, cfg)
	ctrl := controladores.NuevoAuthController(servicio, cfg)

	router := crearRouterTest("POST", "/logout", ctrl.Logout, nil)
	w := hacerRequest(t, router, "POST", "/logout", nil)

	if w.Code != http.StatusOK {
		t.Errorf("Status esperado %d, obtenido %d", http.StatusOK, w.Code)
	}

	var resp map[string]interface{}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("Error al deserializar respuesta: %v", err)
	}
	if exito, ok := resp["exito"].(bool); !ok || !exito {
		t.Error("La respuesta debería tener 'exito': true")
	}
}

func TestAuthControllerLogin_DatosInvalidos(t *testing.T) {
	cfg := nuevaConfigTest()
	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatalf("Error al crear sqlmock: %v", err)
	}
	defer db.Close()

	servicio := serviciosAuth.NuevoAuthServicio(db, cfg)
	ctrl := controladores.NuevoAuthController(servicio, cfg)

	router := crearRouterTest("POST", "/login", ctrl.Login, nil)

	// Body JSON inválido (cadena en lugar de objeto)
	req := httptest.NewRequest("POST", "/login", bytes.NewBufferString("invalid json"))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Status esperado %d (BadRequest), obtenido %d", http.StatusBadRequest, w.Code)
	}
}

func TestAuthControllerLogin_CredencialesIncorrectas(t *testing.T) {
	inicializarCryptoParaServicio(t)

	cfg := nuevaConfigTest()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("Error al crear sqlmock: %v", err)
	}
	defer db.Close()

	// Mock: usuario no encontrado
	mock.ExpectQuery(".*usuarios.*").
		WillReturnRows(sqlmock.NewRows([]string{}))

	servicio := serviciosAuth.NuevoAuthServicio(db, cfg)
	ctrl := controladores.NuevoAuthController(servicio, cfg)

	router := crearRouterTest("POST", "/login", ctrl.Login, nil)
	body := map[string]interface{}{
		"correo":     "noexiste@shop.com",
		"contrasena": "password123",
	}
	w := hacerRequest(t, router, "POST", "/login", body)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("Status esperado %d (Unauthorized), obtenido %d", http.StatusUnauthorized, w.Code)
	}
}

func TestAuthControllerLogin_Exitoso(t *testing.T) {
	inicializarCryptoParaServicio(t)

	cfg := &config.Config{
		Env:              "development", // para incluir tokens en la respuesta
		JWTSecret:        testJWTSecret,
		JWTRefreshSecret: testRefreshSecret,
		EncryptionKey:    claveEncriptacionTest,
	}

	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("Error al crear sqlmock: %v", err)
	}
	defer db.Close()

	correoOriginal := "admin@shopflow.com"
	contrasena := "Password123"
	correoCifrado, _ := utils.EncryptCorreo(correoOriginal)
	hashPass, _ := utils.HashPassword(contrasena)
	ahora := time.Now()

	columnas := []string{
		"id", "tenant_id", "sede_id", "nombre", "apellidos", "correo",
		"numero_celular", "contrasena", "rol", "avatar_url", "activo",
		"eliminado", "ultimo_login", "created_at", "updated_at",
	}
	filas := sqlmock.NewRows(columnas).AddRow(
		1, "tenant-dev", nil, "Admin", "Dev", correoCifrado,
		"", hashPass, "OWNER", "", true, false, nil, ahora, ahora,
	)
	mock.ExpectQuery(".*usuarios.*").WillReturnRows(filas)
	mock.ExpectExec("UPDATE usuarios").WillReturnResult(sqlmock.NewResult(1, 1))

	servicio := serviciosAuth.NuevoAuthServicio(db, cfg)
	ctrl := controladores.NuevoAuthController(servicio, cfg)

	router := crearRouterTest("POST", "/login", ctrl.Login, nil)
	body := map[string]interface{}{
		"correo":     correoOriginal,
		"contrasena": contrasena,
	}
	w := hacerRequest(t, router, "POST", "/login", body)

	if w.Code != http.StatusOK {
		t.Errorf("Status esperado %d (OK), obtenido %d. Body: %s", http.StatusOK, w.Code, w.Body.String())
	}

	var resp map[string]interface{}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("Error al deserializar respuesta: %v", err)
	}
	if exito, ok := resp["exito"].(bool); !ok || !exito {
		t.Errorf("La respuesta debería tener 'exito': true, obtenido: %v", resp)
	}
}

func TestAuthControllerRefrescarToken_SinCookie(t *testing.T) {
	cfg := nuevaConfigTest()
	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatalf("Error al crear sqlmock: %v", err)
	}
	defer db.Close()

	servicio := serviciosAuth.NuevoAuthServicio(db, cfg)
	ctrl := controladores.NuevoAuthController(servicio, cfg)

	router := crearRouterTest("POST", "/refresh", ctrl.RefrescarToken, nil)
	// Sin cookie de refresh → debe devolver 401
	w := hacerRequest(t, router, "POST", "/refresh", nil)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("Status esperado %d (Unauthorized), obtenido %d", http.StatusUnauthorized, w.Code)
	}
}

func TestAuthControllerObtenerPerfil_Autenticado(t *testing.T) {
	cfg := nuevaConfigTest()
	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatalf("Error al crear sqlmock: %v", err)
	}
	defer db.Close()

	servicio := serviciosAuth.NuevoAuthServicio(db, cfg)
	ctrl := controladores.NuevoAuthController(servicio, cfg)

	ctx := map[string]interface{}{
		"user_id":   42,
		"tenant_id": "tenant-abc",
		"rol":       "ADMIN",
		"sede_id":   1,
	}
	router := crearRouterTest("GET", "/perfil", ctrl.ObtenerPerfil, ctx)
	w := hacerRequest(t, router, "GET", "/perfil", nil)

	if w.Code != http.StatusOK {
		t.Errorf("Status esperado %d, obtenido %d", http.StatusOK, w.Code)
	}

	var resp map[string]interface{}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("Error al deserializar respuesta: %v", err)
	}

	data, ok := resp["data"].(map[string]interface{})
	if !ok {
		t.Fatal("Respuesta debería tener campo 'data'")
	}
	if data["rol"] != "ADMIN" {
		t.Errorf("Rol incorrecto en perfil: %v", data["rol"])
	}
	if data["tenant_id"] != "tenant-abc" {
		t.Errorf("TenantID incorrecto: %v", data["tenant_id"])
	}
}

// ─────────────────────────────────────────────
// Tests de CategoriaController
// ─────────────────────────────────────────────

func TestCategoriaControllerObtenerPorID_IDInvalido(t *testing.T) {
	cfg := nuevaConfigTest()
	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatalf("Error al crear sqlmock: %v", err)
	}
	defer db.Close()

	servicio := serviciosCatalogo.NuevoCategoriaServicio(db, cfg)
	ctrl := controladores.NuevoCategoriaController(servicio, cfg)

	router := gin.New()
	router.GET("/categorias/:id", ctrl.ObtenerPorID)

	req := httptest.NewRequest("GET", "/categorias/abc_invalido", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Status esperado %d (BadRequest) para ID inválido, obtenido %d", http.StatusBadRequest, w.Code)
	}
}

func TestCategoriaControllerObtenerPorID_NoEncontrada(t *testing.T) {
	cfg := nuevaConfigTest()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("Error al crear sqlmock: %v", err)
	}
	defer db.Close()

	mock.ExpectQuery("FROM categorias").
		WithArgs(999, "tenant-test").
		WillReturnRows(sqlmock.NewRows([]string{}))

	servicio := serviciosCatalogo.NuevoCategoriaServicio(db, cfg)
	ctrl := controladores.NuevoCategoriaController(servicio, cfg)

	router := gin.New()
	router.GET("/categorias/:id", func(c *gin.Context) {
		c.Set("tenant_id", "tenant-test")
		ctrl.ObtenerPorID(c)
	})

	req := httptest.NewRequest("GET", "/categorias/999", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("Status esperado %d (NotFound), obtenido %d", http.StatusNotFound, w.Code)
	}
}

func TestCategoriaControllerCrear_DatosInvalidos(t *testing.T) {
	cfg := nuevaConfigTest()
	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatalf("Error al crear sqlmock: %v", err)
	}
	defer db.Close()

	servicio := serviciosCatalogo.NuevoCategoriaServicio(db, cfg)
	ctrl := controladores.NuevoCategoriaController(servicio, cfg)

	router := gin.New()
	router.POST("/categorias", func(c *gin.Context) {
		c.Set("tenant_id", "tenant-test")
		ctrl.Crear(c)
	})

	// JSON inválido
	req := httptest.NewRequest("POST", "/categorias", bytes.NewBufferString("{invalid}"))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Status esperado %d (BadRequest), obtenido %d", http.StatusBadRequest, w.Code)
	}
}

// ─────────────────────────────────────────────
// Tests de ProductoController
// ─────────────────────────────────────────────

func TestProductoControllerObtenerPorID_IDInvalido(t *testing.T) {
	cfg := nuevaConfigTest()
	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatalf("Error al crear sqlmock: %v", err)
	}
	defer db.Close()

	servicioProducto := serviciosCatalogo.NuevoProductoServicio(db, cfg)
	ctrl := controladores.NuevoProductoController(servicioProducto, cfg)

	router := gin.New()
	router.GET("/productos/:id", ctrl.ObtenerPorID)

	req := httptest.NewRequest("GET", "/productos/no_es_numero", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Status esperado %d (BadRequest), obtenido %d", http.StatusBadRequest, w.Code)
	}
}

func TestProductoControllerCrear_DatosInvalidos(t *testing.T) {
	cfg := nuevaConfigTest()
	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatalf("Error al crear sqlmock: %v", err)
	}
	defer db.Close()

	servicioProducto := serviciosCatalogo.NuevoProductoServicio(db, cfg)
	ctrl := controladores.NuevoProductoController(servicioProducto, cfg)

	router := gin.New()
	router.POST("/productos", func(c *gin.Context) {
		c.Set("tenant_id", "tenant-test")
		ctrl.Crear(c)
	})

	req := httptest.NewRequest("POST", "/productos", bytes.NewBufferString("not json"))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Status esperado %d (BadRequest), obtenido %d", http.StatusBadRequest, w.Code)
	}
}
