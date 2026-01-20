# ============================================
# Setup Script - Stock Information App
# ============================================
# Script de configuración inicial para Windows (PowerShell)

# Configurar colores
$host.UI.RawUI.ForegroundColor = "White"

function Write-Success {
    param($Message)
    Write-Host "✓ $Message" -ForegroundColor Green
}

function Write-Error {
    param($Message)
    Write-Host "✗ $Message" -ForegroundColor Red
}

function Write-Warning {
    param($Message)
    Write-Host "⚠ $Message" -ForegroundColor Yellow
}

function Write-Info {
    param($Message)
    Write-Host "ℹ $Message" -ForegroundColor Cyan
}

Write-Host "================================================" -ForegroundColor Cyan
Write-Host "  Stock Information App - Setup Inicial" -ForegroundColor Cyan
Write-Host "================================================" -ForegroundColor Cyan
Write-Host ""

# Verificar que estamos en el directorio correcto
if (-not (Test-Path "docker-compose.yml")) {
    Write-Error "No se encuentra docker-compose.yml"
    Write-Error "Asegúrate de ejecutar este script desde la raíz del proyecto"
    exit 1
}

Write-Success "Directorio correcto encontrado"

# Verificar Docker
Write-Host ""
Write-Host "1. Verificando Docker..." -ForegroundColor Cyan
try {
    $dockerVersion = docker --version
    Write-Success "Docker instalado: $dockerVersion"
} catch {
    Write-Error "Docker no está instalado"
    Write-Info "Instala Docker Desktop desde: https://docs.docker.com/desktop/install/windows-install/"
    exit 1
}

# Verificar Docker Compose
try {
    $composeVersion = docker compose version
    Write-Success "Docker Compose instalado: $composeVersion"
} catch {
    Write-Error "Docker Compose no está disponible"
    Write-Info "Actualiza Docker Desktop a la última versión"
    exit 1
}

# Verificar que Docker está ejecutándose
try {
    docker ps | Out-Null
    Write-Success "Docker daemon está ejecutándose"
} catch {
    Write-Error "Docker daemon no está ejecutándose"
    Write-Info "Inicia Docker Desktop"
    exit 1
}

# Crear archivo .env si no existe
Write-Host ""
Write-Host "2. Configurando variables de entorno..." -ForegroundColor Cyan
if (-not (Test-Path ".env")) {
    Write-Info "Creando .env desde .env.example..."
    Copy-Item ".env.example" ".env"
    Write-Success "Archivo .env creado"
    Write-Warning "IMPORTANTE: Debes editar .env con tus credenciales reales"

    # Preguntar si quiere editar ahora
    $response = Read-Host "¿Quieres editar .env ahora? (s/n)"
    if ($response -eq "s" -or $response -eq "S") {
        notepad .env
    }
} else {
    Write-Success "Archivo .env ya existe"
}

# Construir imágenes
Write-Host ""
Write-Host "3. Construyendo imágenes Docker..." -ForegroundColor Cyan
$response = Read-Host "¿Quieres construir las imágenes ahora? (s/n)"
if ($response -eq "s" -or $response -eq "S") {
    Write-Info "Construyendo imágenes (esto puede tardar varios minutos)..."
    docker compose build
    if ($LASTEXITCODE -eq 0) {
        Write-Success "Imágenes construidas exitosamente"
    } else {
        Write-Error "Error al construir las imágenes"
        exit 1
    }
}

# Resumen final
Write-Host ""
Write-Host "================================================" -ForegroundColor Green
Write-Host "  ✅ Setup Completado!" -ForegroundColor Green
Write-Host "================================================" -ForegroundColor Green
Write-Host ""
Write-Host "📝 Próximos pasos:" -ForegroundColor Cyan
Write-Host ""
Write-Host "  1. Edita .env con tus credenciales:"
Write-Host "     notepad .env"
Write-Host ""
Write-Host "  2. Inicia los servicios:"
Write-Host "     docker compose up -d"
Write-Host ""
Write-Host "  3. Accede a la aplicación:"
Write-Host "     Frontend: http://localhost:5173" -ForegroundColor Yellow
Write-Host "     Backend:  http://localhost:8080" -ForegroundColor Yellow
Write-Host "     Health:   http://localhost:8080/health" -ForegroundColor Yellow
Write-Host ""
Write-Host "  4. Ver logs:"
Write-Host "     docker compose logs -f"
Write-Host ""
Write-Host "  5. Detener servicios:"
Write-Host "     docker compose down"
Write-Host ""
