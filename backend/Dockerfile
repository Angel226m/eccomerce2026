# ============================================================
# Dockerfile - ShopFlow Backend
# Construccion multi-etapa para imagen minima de produccion
# ============================================================

# --- Etapa 1: Compilacion ---
# Usamos la imagen oficial de Go con Alpine para compilar el binario
FROM golang:1.26-alpine AS builder

# Instalar certificados CA y git (necesarios para descargar dependencias)
RUN apk add --no-cache ca-certificates git

# Establecer directorio de trabajo dentro del contenedor
WORKDIR /build

# Copiar archivos de dependencias primero para aprovechar cache de capas
COPY go.mod go.sum ./
RUN go mod download

# Copiar todo el codigo fuente del proyecto
COPY . .

# Compilar el binario de forma estatica (sin dependencias de C)
# -ldflags="-s -w" reduce el tamano del binario eliminando informacion de depuracion
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
    -ldflags="-s -w" \
    -o /build/shopflow \
    ./cmd

# --- Etapa 2: Imagen final ---
# Usamos Alpine minimo para la imagen de produccion
FROM alpine:3.19

# Instalar certificados CA para conexiones HTTPS salientes
RUN apk add --no-cache ca-certificates tzdata

# Crear usuario no-root por seguridad
RUN addgroup -S shopflow && adduser -S shopflow -G shopflow

# Establecer directorio de trabajo
WORKDIR /app

# Copiar el binario compilado desde la etapa de construccion
COPY --from=builder /build/shopflow .

# Asignar permisos al usuario no-root
RUN chown -R shopflow:shopflow /app

# Cambiar al usuario no-root
USER shopflow

# Exponer el puerto del servidor HTTP
EXPOSE 8080

# Comando de inicio del contenedor
CMD ["./shopflow"]
