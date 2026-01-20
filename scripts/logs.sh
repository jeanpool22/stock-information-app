#!/bin/bash
# ============================================
# Logs Script - Muestra logs en tiempo real
# ============================================

echo "📋 Mostrando logs en tiempo real..."
echo "    (Presiona Ctrl+C para salir)"
echo ""
docker compose logs -f
