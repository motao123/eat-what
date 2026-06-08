@echo off
chcp 65001 >nul 2>nul
setlocal enabledelayedexpansion
cd /d "%~dp0"

echo ============================================
echo   NiniMenu Build Script (Linux amd64)
echo ============================================
echo.

REM Step 1: Build frontend
echo [1/4] Building frontend...
cd frontend
if exist package-lock.json (
    call npm ci
) else (
    call npm install
)
if !ERRORLEVEL! NEQ 0 (
    echo [ERROR] Dependency install failed!
    if not defined CI pause
    exit /b !ERRORLEVEL!
)

call npm run build
if !ERRORLEVEL! NEQ 0 (
    echo [ERROR] Frontend build failed!
    if not defined CI pause
    exit /b !ERRORLEVEL!
)
cd ..
echo [1/4] Frontend build done!
echo.

REM Step 2: Copy frontend dist to backend static
echo [2/4] Copying frontend dist to backend/static...
if exist backend\static rd /S /Q backend\static
robocopy frontend\dist backend\static /E /NFL /NDL /NJH /NJS /NC /NS >nul 2>nul
if !ERRORLEVEL! GEQ 8 (
    echo [ERROR] Failed to copy frontend dist to backend\static!
    if not defined CI pause
    exit /b !ERRORLEVEL!
)
echo [2/4] Frontend dist copied!
echo.

REM Step 3: Build Go backend for Linux
echo [3/4] Building Go backend (linux/amd64)...
if exist dist rd /S /Q dist
mkdir dist
cd backend

set CGO_ENABLED=0
set GOOS=linux
set GOARCH=amd64

go build -ldflags="-s -w" -o ../dist/ninimenu ./cmd/server
if !ERRORLEVEL! NEQ 0 (
    echo [ERROR] Go build failed!
    if not defined CI pause
    exit /b !ERRORLEVEL!
)
cd ..
echo [3/4] Go backend build done!
echo.

REM Step 4: Package distribution files
echo [4/4] Packaging distribution files...

REM Copy static directory
if exist backend\static (
    robocopy backend\static dist\static /E /NFL /NDL /NJH /NJS /NC /NS >nul 2>nul
    if !ERRORLEVEL! GEQ 8 (
        echo [ERROR] Failed to copy static files to dist\static!
        if not defined CI pause
        exit /b !ERRORLEVEL!
    )
) else (
    echo [ERROR] backend\static does not exist. Frontend build output was not copied.
    if not defined CI pause
    exit /b 1
)

REM Create runtime directories
mkdir dist\data >nul 2>nul
mkdir dist\uploads_backup >nul 2>nul

REM Copy bundled recipe images. uploads_backup is only a runtime backup directory and is not packaged with backup data.
if exist backend\uploads (
    robocopy backend\uploads dist\uploads /E /NFL /NDL /NJH /NJS /NC /NS >nul 2>nul
    if !ERRORLEVEL! GEQ 8 (
        echo [ERROR] Failed to copy bundled images to dist\uploads!
        if not defined CI pause
        exit /b !ERRORLEVEL!
    )
) else (
    mkdir dist\uploads >nul 2>nul
)

REM Copy optional env.bak template. Do not package .env automatically because it may contain secrets.
if exist env.bak (
    copy /Y env.bak dist\env.bak >nul
    if !ERRORLEVEL! NEQ 0 (
        echo [ERROR] Failed to copy env.bak!
        if not defined CI pause
        exit /b !ERRORLEVEL!
    )
)
if exist .env (
    echo [WARN] .env contains secrets and will not be packaged automatically.
    echo [WARN] Create dist\env.bak manually only for local-only packages.
)

REM Create tar.gz archive
echo Creating archive...
tar -czf ninimenu-linux-amd64.tar.gz -C dist .
if !ERRORLEVEL! NEQ 0 (
    echo [ERROR] Failed to create ninimenu-linux-amd64.tar.gz!
    if not defined CI pause
    exit /b !ERRORLEVEL!
)

echo.
echo ============================================
echo   Build complete!
echo   Output: ninimenu-linux-amd64.tar.gz
echo ============================================
echo.
echo   Deploy instructions:
echo   1. Upload ninimenu-linux-amd64.tar.gz to your Linux server
echo   2. Extract: mkdir -p /opt/ninimenu ^&^& tar -xzf ninimenu-linux-amd64.tar.gz -C /opt/ninimenu
echo   3. Create /opt/ninimenu/.env with APP_PASSWORD, ADMIN_PASSWORD, JWT_SECRET, ALLOWED_ORIGINS
echo   4. chmod +x /opt/ninimenu/ninimenu
echo   5. Run: cd /opt/ninimenu ^&^& ./ninimenu
echo   6. Open browser: http://SERVER_IP:8080
echo.
if not defined CI pause
