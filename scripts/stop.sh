#!/bin/bash
# ============================================
# Stop Script - Detiene todos los servicios
# ============================================

echo "🛑 Deteniendo servicios..."
docker compose down

if [ $? -eq 0 ]; then
    echo "✅ Servicios detenidos!"
else
    echo "❌ Error al detener servicios"
    exit 1
fi
