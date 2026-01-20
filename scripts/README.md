# Scripts de Automatización

## Descripcion

Esta carpeta contiene scripts para facilitar el uso de Docker en diferentes sistemas operativos.

## Windows

### Opcion 1: PowerShell (Recomendado)

```powershell
# Setup inicial
.\scripts\setup.ps1

# Editar variables de entorno
notepad .env

# Usar Docker Compose
docker compose up -d          # Iniciar servicios
docker compose logs -f        # Ver logs
docker compose down           # Detener servicios
```

### Opcion 2: Git Bash

```bash
# Setup inicial
./scripts/setup.sh

# Usar Docker Compose
docker compose up -d
docker compose logs -f
docker compose down
```

## Linux / macOS

```bash
# Setup inicial
./scripts/setup.sh

# Usar scripts directos
./scripts/start.sh    # Iniciar servicios
./scripts/logs.sh     # Ver logs
./scripts/stop.sh     # Detener servicios
```

## Scripts Disponibles

### `setup.sh` / `setup.ps1`
Script de configuracion inicial que:
- Verifica que Docker este instalado y ejecutandose
- Crea el archivo `.env` desde `.env.example`
- Opcionalmente construye las imagenes Docker
- Muestra instrucciones de proximos pasos

### `start.sh`
Inicia todos los servicios en modo desarrollo con un solo comando.

### `stop.sh`
Detiene todos los servicios.

### `logs.sh`
Muestra logs en tiempo real de todos los servicios.

## Permisos (Linux/macOS)

Los scripts `.sh` ya tienen permisos de ejecucion. Si necesitas ajustarlos:

```bash
chmod +x scripts/*.sh
```

## Comandos Docker Compose

| Accion | Comando |
|--------|---------|
| Iniciar servicios | `docker compose up -d` |
| Detener servicios | `docker compose down` |
| Ver logs | `docker compose logs -f` |
| Ver logs del backend | `docker compose logs -f backend` |
| Ver logs del frontend | `docker compose logs -f frontend` |
| Construir imagenes | `docker compose build` |
| Rebuild completo | `docker compose build --no-cache && docker compose up -d` |
| Ver estado | `docker compose ps` |
| Limpiar todo | `docker compose down -v` |

### Alias utiles para Bash/Zsh

Agrega a tu `~/.bashrc` o `~/.zshrc`:

```bash
alias dcu='docker compose up -d'
alias dcd='docker compose down'
alias dcl='docker compose logs -f'
alias dcp='docker compose ps'
alias dcb='docker compose build'
```

## Problemas Comunes

### PowerShell: "cannot be loaded because running scripts is disabled"

**Solucion**: Habilitar ejecucion de scripts:
```powershell
Set-ExecutionPolicy -ExecutionPolicy RemoteSigned -Scope CurrentUser
```

### Linux: "Permission denied"

**Solucion**: Dar permisos de ejecucion:
```bash
chmod +x scripts/*.sh
```

## Mas Informacion

- Ver [docs/DOCKER.md](../docs/DOCKER.md) para documentacion completa
- Ver [docker-compose.yml](../docker-compose.yml) para configuracion de servicios
