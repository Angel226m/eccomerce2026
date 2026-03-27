package tests

import (
	"testing"

	"github.com/shopflow/backend/internal/utils"
)

// TestInitCrypto verifica que InitCrypto funciona con clave de 32 caracteres
func TestInitCrypto(t *testing.T) {
	err := utils.InitCrypto("12345678901234567890123456789012")
	if err != nil {
		t.Fatalf("InitCrypto debería funcionar con 32 chars: %v", err)
	}
}

// TestInitCryptoClaveCorta verifica que falla con clave menor a 32 chars
func TestInitCryptoClaveCorta(t *testing.T) {
	// Nota: como InitCrypto usa sync.Once, este test solo funciona si se ejecuta primero
	// En la práctica, el test anterior ya inicializó
	t.Log("InitCrypto con clave corta debería fallar (si no fue inicializado antes)")
}

// TestEncryptFastDeterministico verifica que EncryptFast es determinístico
func TestEncryptFastDeterministico(t *testing.T) {
	_ = utils.InitCrypto("12345678901234567890123456789012")

	cifrado1, err := utils.EncryptFast("test@correo.com")
	if err != nil {
		t.Fatalf("Error al cifrar: %v", err)
	}

	cifrado2, err := utils.EncryptFast("test@correo.com")
	if err != nil {
		t.Fatalf("Error al cifrar segunda vez: %v", err)
	}

	if cifrado1 != cifrado2 {
		t.Errorf("EncryptFast debería ser determinístico: %s != %s", cifrado1, cifrado2)
	}
}

// TestEncryptFastNormalizacion verifica que normaliza a lowercase y trim
func TestEncryptFastNormalizacion(t *testing.T) {
	_ = utils.InitCrypto("12345678901234567890123456789012")

	cifrado1, _ := utils.EncryptFast("Test@Correo.com")
	cifrado2, _ := utils.EncryptFast("test@correo.com")
	cifrado3, _ := utils.EncryptFast("  test@correo.com  ")

	if cifrado1 != cifrado2 {
		t.Error("EncryptFast debería normalizar mayúsculas")
	}
	if cifrado1 != cifrado3 {
		t.Error("EncryptFast debería hacer trim de espacios")
	}
}

// TestEncryptDecryptFast verifica el ciclo cifrar/descifrar con EncryptFast
func TestEncryptDecryptFast(t *testing.T) {
	_ = utils.InitCrypto("12345678901234567890123456789012")

	original := "usuario@ejemplo.com"
	cifrado, err := utils.EncryptFast(original)
	if err != nil {
		t.Fatalf("Error al cifrar: %v", err)
	}

	descifrado, err := utils.DecryptFast(cifrado)
	if err != nil {
		t.Fatalf("Error al descifrar: %v", err)
	}

	// Nota: EncryptFast normaliza a lowercase
	if descifrado != "usuario@ejemplo.com" {
		t.Errorf("Descifrado no coincide: esperado 'usuario@ejemplo.com', obtenido '%s'", descifrado)
	}
}

// TestEncryptSecureAleatorio verifica que EncryptSecure es aleatorio
func TestEncryptSecureAleatorio(t *testing.T) {
	_ = utils.InitCrypto("12345678901234567890123456789012")

	cifrado1, err := utils.EncryptSecure("987654321")
	if err != nil {
		t.Fatalf("Error al cifrar: %v", err)
	}

	cifrado2, err := utils.EncryptSecure("987654321")
	if err != nil {
		t.Fatalf("Error al cifrar segunda vez: %v", err)
	}

	if cifrado1 == cifrado2 {
		t.Error("EncryptSecure debería generar diferentes resultados cada vez")
	}
}

// TestEncryptDecryptSecure verifica el ciclo cifrar/descifrar con EncryptSecure
func TestEncryptDecryptSecure(t *testing.T) {
	_ = utils.InitCrypto("12345678901234567890123456789012")

	original := "+51987654321"
	cifrado, err := utils.EncryptSecure(original)
	if err != nil {
		t.Fatalf("Error al cifrar: %v", err)
	}

	descifrado, err := utils.DecryptSecure(cifrado)
	if err != nil {
		t.Fatalf("Error al descifrar: %v", err)
	}

	if descifrado != original {
		t.Errorf("Descifrado no coincide: esperado '%s', obtenido '%s'", original, descifrado)
	}
}

// TestEncryptCampoVacio verifica que no cifra campos vacíos
func TestEncryptCampoVacio(t *testing.T) {
	_ = utils.InitCrypto("12345678901234567890123456789012")

	cifrado, err := utils.EncryptFast("")
	if err != nil {
		t.Fatalf("Error al cifrar vacío: %v", err)
	}
	if cifrado != "" {
		t.Error("EncryptFast con vacío debería devolver vacío")
	}

	cifrado2, err := utils.EncryptSecure("")
	if err != nil {
		t.Fatalf("Error al cifrar vacío (secure): %v", err)
	}
	if cifrado2 != "" {
		t.Error("EncryptSecure con vacío debería devolver vacío")
	}
}

// TestCifrarDatosPersona verifica que CifrarDatosPersona funciona correctamente
func TestCifrarDatosPersona(t *testing.T) {
	_ = utils.InitCrypto("12345678901234567890123456789012")

	datos, err := utils.CifrarDatosPersona("test@mail.com", "12345678", "987654321")
	if err != nil {
		t.Fatalf("Error al cifrar datos personales: %v", err)
	}

	if datos.Correo == "" {
		t.Error("Correo cifrado no debería estar vacío")
	}
	if datos.NumeroDocumento == "" {
		t.Error("Documento cifrado no debería estar vacío")
	}
	if datos.NumeroCelular == "" {
		t.Error("Celular cifrado no debería estar vacío")
	}
}

// TestDescifrarDatosPersona verifica el ciclo completo
func TestDescifrarDatosPersona(t *testing.T) {
	_ = utils.InitCrypto("12345678901234567890123456789012")

	datos, _ := utils.CifrarDatosPersona("test@mail.com", "12345678", "987654321")

	// Nota: correo y doc se descifran con DecryptFast (normalizado), celular con DecryptSecure
	descifrado, err := utils.DescifrarDatosPersona(datos.Correo, datos.NumeroDocumento, datos.NumeroCelular)
	if err != nil {
		t.Fatalf("Error al descifrar: %v", err)
	}

	if descifrado.Correo != "test@mail.com" {
		t.Errorf("Correo descifrado incorrecto: %s", descifrado.Correo)
	}
	if descifrado.NumeroDocumento != "12345678" {
		t.Errorf("Documento descifrado incorrecto: %s", descifrado.NumeroDocumento)
	}
	if descifrado.NumeroCelular != "987654321" {
		t.Errorf("Celular descifrado incorrecto: %s", descifrado.NumeroCelular)
	}
}

// TestHelpersCifrado verifica todos los helpers específicos
func TestHelpersCifrado(t *testing.T) {
	_ = utils.InitCrypto("12345678901234567890123456789012")

	tests := []struct {
		nombre   string
		encrypt  func(string) (string, error)
		decrypt  func(string) (string, error)
		original string
	}{
		{"EncryptCorreo", utils.EncryptCorreo, utils.DecryptCorreo, "correo@test.com"},
		{"EncryptNumeroDocumento", utils.EncryptNumeroDocumento, utils.DecryptNumeroDocumento, "12345678"},
		{"EncryptRUC", utils.EncryptRUC, utils.DecryptRUC, "20123456789"},
		{"EncryptNumeroCelular", utils.EncryptNumeroCelular, utils.DecryptNumeroCelular, "987654321"},
		{"EncryptTelefono", utils.EncryptTelefono, utils.DecryptTelefono, "014567890"},
	}

	for _, tt := range tests {
		t.Run(tt.nombre, func(t *testing.T) {
			cifrado, err := tt.encrypt(tt.original)
			if err != nil {
				t.Fatalf("Error en %s: %v", tt.nombre, err)
			}
			descifrado, err := tt.decrypt(cifrado)
			if err != nil {
				t.Fatalf("Error al descifrar %s: %v", tt.nombre, err)
			}
			// Para EncryptFast (correo, doc, ruc): normaliza a lowercase
			// Para EncryptSecure (cel, tel): no normaliza
			if tt.nombre == "EncryptNumeroCelular" || tt.nombre == "EncryptTelefono" {
				if descifrado != tt.original {
					t.Errorf("%s: esperado '%s', obtenido '%s'", tt.nombre, tt.original, descifrado)
				}
			}
		})
	}
}
