#!/bin/bash
# Script de backup de PostgreSQL hacia Backblaze B2
# ShopFlow SaaS — ejecutar con cron o manualmente
# Uso: ./backup-postgres-to-b2.sh

set -e

# Variables de entorno requeridas
# B2_KEY_ID, B2_APP_KEY, B2_BUCKET, DB_HOST, DB_PORT, DB_NAME, DB_USER, DB_PASSWORD

FECHA=$(date +%Y%m%d_%H%M%S)
ARCHIVO_BACKUP="shopflow_backup_${FECHA}.sql.gz"
DIR_TEMPORAL="/tmp/shopflow_backups"
RETENCION_DIAS=7

echo "[BACKUP] Iniciando backup de PostgreSQL..."

# Crear directorio temporal
mkdir -p "$DIR_TEMPORAL"

# Generar dump comprimido
PGPASSWORD="$DB_PASSWORD" pg_dump \
    -h "$DB_HOST" \
    -p "$DB_PORT" \
    -U "$DB_USER" \
    -d "$DB_NAME" \
    --no-owner \
    --no-privileges \
    | gzip > "$DIR_TEMPORAL/$ARCHIVO_BACKUP"

echo "[BACKUP] Dump generado: $ARCHIVO_BACKUP"

# Subir a Backblaze B2
b2 authorize-account "$B2_KEY_ID" "$B2_APP_KEY"
b2 upload-file "$B2_BUCKET" "$DIR_TEMPORAL/$ARCHIVO_BACKUP" "backups/$ARCHIVO_BACKUP"

echo "[BACKUP] Archivo subido a B2 exitosamente"

# Limpiar archivos temporales locales
rm -f "$DIR_TEMPORAL/$ARCHIVO_BACKUP"

# Eliminar backups antiguos en B2 (retención de 7 días)
FECHA_LIMITE=$(date -d "-${RETENCION_DIAS} days" +%Y%m%d 2>/dev/null || date -v-${RETENCION_DIAS}d +%Y%m%d)
echo "[BACKUP] Eliminando backups anteriores a $FECHA_LIMITE..."

b2 ls "$B2_BUCKET" backups/ | while read -r archivo; do
    FECHA_ARCHIVO=$(echo "$archivo" | grep -oP '\d{8}' | head -1)
    if [ -n "$FECHA_ARCHIVO" ] && [ "$FECHA_ARCHIVO" -lt "$FECHA_LIMITE" ]; then
        echo "[BACKUP] Eliminando archivo antiguo: $archivo"
        b2 delete-file-version "$archivo" 2>/dev/null || true
    fi
done

echo "[BACKUP] Backup completado exitosamente"
