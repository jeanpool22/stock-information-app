#!/bin/bash
# ============================================
# Start Script - Inicia servicios en desarrollo
# ============================================

echo "🚀 Iniciando servicios en modo desarrollo..."
docker compose up -d

if [ $? -eq 0 ]; then
    echo ""
    echo "✅ Servicios iniciados!"
    echo "   Frontend: http://localhost:5173"
    echo "   Backend:  http://localhost:8080"
    echo "   Health:   http://localhost:8080/health"
    echo ""
    echo "💡 Ver logs: ./scripts/logs.sh"
    echo "💡 Detener:  ./scripts/stop.sh"
else
    echo "❌ Error al iniciar servicios"
    exit 1
fi
