package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	_ "github.com/lib/pq"
	"github.com/redis/go-redis/v9"
	"github.com/shopflow/backend/internal/config"
	"github.com/shopflow/backend/internal/jobs"
	"github.com/shopflow/backend/internal/middleware"
	"github.com/shopflow/backend/internal/rutas"
	"github.com/shopflow/backend/internal/utils"
)

func main() {
	// Cargar configuración desde variables de entorno
	cfg := config.CargarConfig()
	log.Printf("[SHOPFLOW] Iniciando en modo: %s", cfg.Env)

	// Inicializar módulo de cifrado AES-256-GCM
	if err := utils.InitCrypto(cfg.EncryptionKey); err != nil {
		log.Fatalf("[FATAL] Error al inicializar cifrado: %v", err)
	}
	log.Println("[SHOPFLOW] Módulo de cifrado inicializado correctamente")

	// Conectar a PostgreSQL
	db, err := sql.Open("postgres", cfg.DatabaseDSN())
	if err != nil {
		log.Fatalf("[FATAL] Error al conectar a PostgreSQL: %v", err)
	}
	defer db.Close()

	// Configurar pool de conexiones
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(10)
	db.SetConnMaxLifetime(5 * time.Minute)

	// Verificar conexión a BD
	if err := db.Ping(); err != nil {
		log.Fatalf("[FATAL] No se pudo conectar a PostgreSQL: %v", err)
	}
	log.Println("[SHOPFLOW] Conectado a PostgreSQL exitosamente")

	// Ejecutar migraciones SQL
	ejecutarMigraciones(db)

	// Conectar a Redis
	redisClient := redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%s", cfg.RedisHost, cfg.RedisPort),
		Password: cfg.RedisPassword,
		DB:       0,
	})
	defer redisClient.Close()

	ctx := context.Background()
	if err := redisClient.Ping(ctx).Err(); err != nil {
		log.Printf("[ADVERTENCIA] No se pudo conectar a Redis: %v (rate limiting deshabilitado)", err)
	} else {
		log.Println("[SHOPFLOW] Conectado a Redis exitosamente")
	}

	// Crear superadmin inicial si no existe
	crearSuperAdminInicial(db, cfg)

	// Configurar modo de Gin según entorno
	if cfg.EsProduccion() {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.New()

	// Middlewares globales — orden: logger → error → audit
	router.Use(middleware.LoggerMiddleware())
	router.Use(middleware.ErrorMiddleware())
	router.Use(middleware.AuditMiddleware(db))

	// Configurar CORS
	router.Use(cors.New(cors.Config{
		AllowOrigins:     []string{cfg.CORSOrigin},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "PATCH", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	// Health check
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":  "ok",
			"version": "1.0.0",
			"env":     cfg.Env,
		})
	})

	// Configurar todas las rutas de la API
	rutas.ConfigurarRutas(router, db, redisClient, cfg)

	// Iniciar jobs automáticos (cron)
	jobs.IniciarJobs(db, cfg)

	// Servidor HTTP con graceful shutdown
	srv := &http.Server{
		Addr:         fmt.Sprintf("%s:%s", cfg.ServerHost, cfg.ServerPort),
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Iniciar servidor en goroutine
	go func() {
		log.Printf("[SHOPFLOW] Servidor iniciado en %s:%s", cfg.ServerHost, cfg.ServerPort)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("[FATAL] Error al iniciar servidor: %v", err)
		}
	}()

	// Esperar señal de apagado (SIGINT o SIGTERM)
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("[SHOPFLOW] Apagando servidor...")
	ctxShutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctxShutdown); err != nil {
		log.Fatalf("[FATAL] Error en shutdown: %v", err)
	}
	log.Println("[SHOPFLOW] Servidor apagado correctamente")
}

// ejecutarMigraciones ejecuta todos los archivos SQL de migraciones en orden
func ejecutarMigraciones(db *sql.DB) {
	log.Println("[SHOPFLOW] Ejecutando migraciones...")

	archivos := []string{
		"migrations/001_plataforma_planes.sql",
		"migrations/002_tenants_suscripciones.sql",
		"migrations/003_usuarios_auth.sql",
		"migrations/004_tienda_configuracion.sql",
		"migrations/005_catalogo_categorias_marcas.sql",
		"migrations/006_catalogo_productos.sql",
		"migrations/007_inventario_proveedores.sql",
		"migrations/008_inventario_movimientos.sql",
		"migrations/009_clientes.sql",
		"migrations/010_pedidos.sql",
		"migrations/011_ventas_caja.sql",
		"migrations/012_reportes_alertas.sql",
		"migrations/013_audit_log.sql",
		"migrations/014_rls_policies.sql",
		"migrations/015_indices_especializados.sql",
	}

	for _, archivo := range archivos {
		contenido, err := os.ReadFile(archivo)
		if err != nil {
			log.Printf("[MIGRACIÓN] Archivo no encontrado: %s (omitiendo)", archivo)
			continue
		}
		if _, err := db.Exec(string(contenido)); err != nil {
			log.Printf("[MIGRACIÓN] Error en %s: %v", archivo, err)
		} else {
			log.Printf("[MIGRACIÓN] Ejecutada: %s", archivo)
		}
	}
	log.Println("[SHOPFLOW] Migraciones completadas")
}

// crearSuperAdminInicial crea el superadmin por defecto si no existe ninguno
func crearSuperAdminInicial(db *sql.DB, cfg *config.Config) {
	if cfg.SuperAdminEmail == "" || cfg.SuperAdminPassword == "" {
		return
	}

	correoCifrado, err := utils.EncryptCorreo(cfg.SuperAdminEmail)
	if err != nil {
		log.Printf("[ADVERTENCIA] No se pudo cifrar correo del superadmin: %v", err)
		return
	}

	// Verificar si ya existe algún superadmin
	var count int
	err = db.QueryRow("SELECT COUNT(*) FROM superadmins WHERE correo = $1", correoCifrado).Scan(&count)
	if err != nil {
		log.Printf("[ADVERTENCIA] Error al verificar superadmin: %v", err)
		return
	}

	if count > 0 {
		log.Println("[SHOPFLOW] SuperAdmin ya existe")
		return
	}

	// Crear superadmin inicial
	hashContrasena, err := utils.HashPassword(cfg.SuperAdminPassword)
	if err != nil {
		log.Printf("[ADVERTENCIA] Error al hashear contraseña: %v", err)
		return
	}

	_, err = db.Exec(`
		INSERT INTO superadmins (nombre, apellidos, correo, contrasena, nivel)
		VALUES ($1, $2, $3, $4, $5)
	`, "Super", "Admin", correoCifrado, hashContrasena, "superadmin")

	if err != nil {
		log.Printf("[ADVERTENCIA] Error al crear superadmin: %v", err)
		return
	}
	log.Println("[SHOPFLOW] SuperAdmin inicial creado exitosamente")
}
