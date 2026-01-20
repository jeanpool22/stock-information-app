#!/bin/bash
# ============================================
# Setup Script - Stock Information App
# ============================================
# Script de configuración inicial para Unix/Linux/macOS

set -e

echo "================================================"
echo "  Stock Information App - Setup Inicial"
echo "================================================"
echo ""

# Colores para output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Función para imprimir mensajes
print_success() {
    echo -e "${GREEN}✓${NC} $1"
}

print_error() {
    echo -e "${RED}✗${NC} $1"
}

print_warning() {
    echo -e "${YELLOW}⚠${NC} $1"
}

print_info() {
    echo -e "${BLUE}ℹ${NC} $1"
}

# Verificar que estamos en el directorio correcto
if [ ! -f "docker-compose.yml" ]; then
    print_error "No se encuentra docker-compose.yml"
    print_error "Asegúrate de ejecutar este script desde la raíz del proyecto"
    exit 1
fi

print_success "Directorio correcto encontrado"

# Verificar Docker
echo ""
echo "1. Verificando Docker..."
if ! command -v docker &> /dev/null; then
    print_error "Docker no está instalado"
    print_info "Instala Docker desde: https://docs.docker.com/get-docker/"
    exit 1
fi
print_success "Docker instalado: $(docker --version)"

# Verificar Docker Compose
if ! command -v docker compose &> /dev/null; then
    print_error "Docker Compose no está instalado"
    print_info "Instala Docker Compose desde: https://docs.docker.com/compose/install/"
    exit 1
fi
print_success "Docker Compose instalado: $(docker compose version)"

# Verificar que Docker está ejecutándose
if ! docker ps &> /dev/null; then
    print_error "Docker daemon no está ejecutándose"
    print_info "Inicia Docker Desktop o el servicio de Docker"
    exit 1
fi
print_success "Docker daemon está ejecutándose"

# Crear archivo .env si no existe
echo ""
echo "2. Configurando variables de entorno..."
if [ ! -f ".env" ]; then
    print_info "Creando .env desde .env.example..."
    cp .env.example .env
    print_success "Archivo .env creado"
    print_warning "IMPORTANTE: Debes editar .env con tus credenciales reales"

    # Preguntar si quiere editar ahora
    read -p "¿Quieres editar .env ahora? (s/n) " -n 1 -r
    echo
    if [[ $REPLY =~ ^[Ss]$ ]]; then
        ${EDITOR:-nano} .env
    fi
else
    print_success "Archivo .env ya existe"
fi

# Construir imágenes
echo ""
echo "3. Construyendo imágenes Docker..."
read -p "¿Quieres construir las imágenes ahora? (s/n) " -n 1 -r
echo
if [[ $REPLY =~ ^[Ss]$ ]]; then
    print_info "Construyendo imágenes (esto puede tardar varios minutos)..."
    docker compose build
    print_success "Imágenes construidas exitosamente"
fi

# Resumen final
echo ""
echo "================================================"
echo "  ✅ Setup Completado!"
echo "================================================"
echo ""
echo "📝 Próximos pasos:"
echo ""
echo "  1. Edita .env con tus credenciales:"
echo "     ${EDITOR:-nano} .env"
echo ""
echo "  2. Inicia los servicios:"
echo "     docker compose up -d"
echo ""
echo "  3. Accede a la aplicación:"
echo "     Frontend: http://localhost:5173"
echo "     Backend:  http://localhost:8080"
echo "     Health:   http://localhost:8080/health"
echo ""
echo "  4. Ver logs:"
echo "     docker compose logs -f"
echo ""
echo "  5. Detener servicios:"
echo "     docker compose down"
echo ""
