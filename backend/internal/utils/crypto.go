package utils

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"io"
	"strings"
	"sync"
)

// Variables globales del módulo de cifrado
var (
	cipherBlock cipher.Block
	gcmCipher   cipher.AEAD
	cryptoOnce  sync.Once
	cryptoReady bool
)

// InitCrypto inicializa el módulo de cifrado AES-256-GCM
// La clave DEBE tener exactamente 32 caracteres
func InitCrypto(masterKey string) error {
	if len(masterKey) != 32 {
		return errors.New("la clave de cifrado debe tener exactamente 32 caracteres")
	}
	var initErr error
	cryptoOnce.Do(func() {
		block, err := aes.NewCipher([]byte(masterKey))
		if err != nil {
			initErr = err
			return
		}
		gcm, err := cipher.NewGCM(block)
		if err != nil {
			initErr = err
			return
		}
		cipherBlock = block
		gcmCipher = gcm
		cryptoReady = true
	})
	return initErr
}

// EncryptFast cifra de forma DETERMINÍSTICA (mismo input = mismo output)
// Normaliza: strings.ToLower + strings.TrimSpace
// Nonce derivado del plaintext — permite búsquedas exactas con WHERE campo = $1
// Usar en: correos, documentos, RUC
func EncryptFast(plaintext string) (string, error) {
	if plaintext == "" {
		return "", nil
	}
	if !cryptoReady {
		return "", errors.New("módulo de cifrado no inicializado")
	}
	// Normalizar para consistencia
	normalized := strings.ToLower(strings.TrimSpace(plaintext))
	nonce := make([]byte, gcmCipher.NonceSize())
	// Derivar nonce del plaintext normalizado (determinístico)
	copy(nonce, []byte(normalized))
	ciphertext := gcmCipher.Seal(nonce, nonce, []byte(normalized), nil)
	return base64.StdEncoding.EncodeToString(ciphertext), nil
}

// DecryptFast descifra datos cifrados con EncryptFast
func DecryptFast(ciphertext string) (string, error) {
	if ciphertext == "" {
		return "", nil
	}
	if !cryptoReady {
		return "", errors.New("módulo de cifrado no inicializado")
	}
	data, err := base64.StdEncoding.DecodeString(ciphertext)
	if err != nil {
		return "", errors.New("error al decodificar base64")
	}
	nonceSize := gcmCipher.NonceSize()
	if len(data) < nonceSize {
		return "", errors.New("datos cifrados inválidos")
	}
	nonce, encrypted := data[:nonceSize], data[nonceSize:]
	plaintext, err := gcmCipher.Open(nil, nonce, encrypted, nil)
	if err != nil {
		return "", errors.New("error al descifrar datos")
	}
	return string(plaintext), nil
}

// EncryptSecure cifra de forma ALEATORIA (diferente output cada vez)
// Nonce aleatorio con crypto/rand — NO permite búsquedas directas
// Usar en: celulares, teléfonos
func EncryptSecure(plaintext string) (string, error) {
	if plaintext == "" {
		return "", nil
	}
	if !cryptoReady {
		return "", errors.New("módulo de cifrado no inicializado")
	}
	nonce := make([]byte, gcmCipher.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", errors.New("error al generar nonce aleatorio")
	}
	ciphertext := gcmCipher.Seal(nonce, nonce, []byte(plaintext), nil)
	return base64.StdEncoding.EncodeToString(ciphertext), nil
}

// DecryptSecure descifra datos cifrados con EncryptSecure
func DecryptSecure(ciphertext string) (string, error) {
	if ciphertext == "" {
		return "", nil
	}
	if !cryptoReady {
		return "", errors.New("módulo de cifrado no inicializado")
	}
	data, err := base64.StdEncoding.DecodeString(ciphertext)
	if err != nil {
		return "", errors.New("error al decodificar base64")
	}
	nonceSize := gcmCipher.NonceSize()
	if len(data) < nonceSize {
		return "", errors.New("datos cifrados inválidos")
	}
	nonce, encrypted := data[:nonceSize], data[nonceSize:]
	plaintext, err := gcmCipher.Open(nil, nonce, encrypted, nil)
	if err != nil {
		return "", errors.New("error al descifrar datos")
	}
	return string(plaintext), nil
}

// === Helpers específicos por campo ===

// EncryptCorreo cifra un correo electrónico (determinístico)
func EncryptCorreo(correo string) (string, error) { return EncryptFast(correo) }

// DecryptCorreo descifra un correo electrónico
func DecryptCorreo(correo string) (string, error) { return DecryptFast(correo) }

// EncryptNumeroDocumento cifra un número de documento (determinístico)
func EncryptNumeroDocumento(doc string) (string, error) { return EncryptFast(doc) }

// DecryptNumeroDocumento descifra un número de documento
func DecryptNumeroDocumento(doc string) (string, error) { return DecryptFast(doc) }

// EncryptRUC cifra un RUC (determinístico)
func EncryptRUC(ruc string) (string, error) { return EncryptFast(ruc) }

// DecryptRUC descifra un RUC
func DecryptRUC(ruc string) (string, error) { return DecryptFast(ruc) }

// EncryptNumeroCelular cifra un número de celular (aleatorio)
func EncryptNumeroCelular(cel string) (string, error) { return EncryptSecure(cel) }

// DecryptNumeroCelular descifra un número de celular
func DecryptNumeroCelular(cel string) (string, error) { return DecryptSecure(cel) }

// EncryptTelefono cifra un teléfono (aleatorio)
func EncryptTelefono(tel string) (string, error) { return EncryptSecure(tel) }

// DecryptTelefono descifra un teléfono
func DecryptTelefono(tel string) (string, error) { return DecryptSecure(tel) }

// DatosPersonaCifrados contiene los datos personales ya cifrados
type DatosPersonaCifrados struct {
	Correo          string
	NumeroDocumento string
	NumeroCelular   string
}

// CifrarDatosPersona cifra correo, documento y celular de una persona
func CifrarDatosPersona(correo, documento, celular string) (DatosPersonaCifrados, error) {
	var datos DatosPersonaCifrados
	var err error
	if datos.Correo, err = EncryptCorreo(correo); err != nil {
		return datos, err
	}
	if datos.NumeroDocumento, err = EncryptNumeroDocumento(documento); err != nil {
		return datos, err
	}
	if datos.NumeroCelular, err = EncryptNumeroCelular(celular); err != nil {
		return datos, err
	}
	return datos, nil
}

// DescifrarDatosPersona descifra correo, documento y celular de una persona
func DescifrarDatosPersona(correo, documento, celular string) (DatosPersonaCifrados, error) {
	var datos DatosPersonaCifrados
	var err error
	if datos.Correo, err = DecryptCorreo(correo); err != nil {
		return datos, err
	}
	if datos.NumeroDocumento, err = DecryptNumeroDocumento(documento); err != nil {
		return datos, err
	}
	if datos.NumeroCelular, err = DecryptNumeroCelular(celular); err != nil {
		return datos, err
	}
	return datos, nil
}
