@echo off
setlocal enabledelayedexpansion

echo ========================================================================
echo   G1 Estate Factory — One-Click Windows Launcher (G1163RT Security Labs)
echo ========================================================================

set "SCRIPT_DIR=%~dp0"
if "%SCRIPT_DIR:~-1%"=="\" set "SCRIPT_DIR=%SCRIPT_DIR:~0,-1%"
if "%ESTATE_HOST_DIR%"=="" set "ESTATE_HOST_DIR=%USERPROFILE%\.g1-estate-factory\estates"
if not exist "%ESTATE_HOST_DIR%" mkdir "%ESTATE_HOST_DIR%"
if "%G1_DISCOVERY_HOST_DIR%"=="" set "G1_DISCOVERY_HOST_DIR=%USERPROFILE%\.g1\estates"
if not exist "%G1_DISCOVERY_HOST_DIR%" mkdir "%G1_DISCOVERY_HOST_DIR%"

echo [1/3] Building custom live-tier images (tls-server + ssh-server + nginx-openssl)...
docker build -t g1-estate-factory/tls-server:local -f "%SCRIPT_DIR%\images\tls-server\Dockerfile" "%SCRIPT_DIR%"
if errorlevel 1 (
    echo [ERROR] Failed to build tls-server image. Ensure Docker Desktop is running.
    exit /b 1
)
docker build -t g1-estate-factory/ssh-server:local -f "%SCRIPT_DIR%\images\ssh-server\Dockerfile" "%SCRIPT_DIR%"
if errorlevel 1 (
    echo [ERROR] Failed to build ssh-server image. Ensure Docker Desktop is running.
    exit /b 1
)
docker build -t g1-estate-factory/nginx-openssl:local -f "%SCRIPT_DIR%\images\nginx-openssl\Dockerfile" "%SCRIPT_DIR%"
if errorlevel 1 (
    echo [ERROR] Failed to build nginx-openssl image. Ensure Docker Desktop is running.
    exit /b 1
)

echo [2/3] Starting G1 Estate Factory GUI via Docker Compose on http://localhost:8090 ...
set "ESTATE_HOST_DIR=%ESTATE_HOST_DIR:\=/%"
set "G1_DISCOVERY_HOST_DIR=%G1_DISCOVERY_HOST_DIR:\=/%"
docker compose -f "%SCRIPT_DIR%\docker-compose.yml" up -d --build
if errorlevel 1 (
    echo [ERROR] docker compose up failed.
    exit /b 1
)

echo [3/3] Polling http://localhost:8090/healthz ...
for /l %%i in (1,1,20) do (
    powershell -NoProfile -Command "try { $r = Invoke-RestMethod -Uri 'http://127.0.0.1:8090/healthz' -TimeoutSec 2; if ($r.status -eq 'ok') { exit 0 } else { exit 1 } } catch { exit 1 }"
    if not errorlevel 1 (
        echo.
        echo [READY] G1 Estate Factory Web GUI is live at: http://localhost:8090
        echo [DIR]   Estates workspace:                    %ESTATE_HOST_DIR%
        exit /b 0
    )
    timeout /t 1 /nobreak >nul
)

echo [WARN] Container started but /healthz did not respond within 20s. Check: docker logs g1-estate-factory-gui
exit /b 1
