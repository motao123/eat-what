@echo off
chcp 65001 >nul 2>nul
setlocal enabledelayedexpansion
cd /d "%~dp0"

echo ============================================
echo   NiniMenu Build Script (Windows amd64)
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

REM Step 3: Build Go backend for Windows
echo [3/4] Building Go backend (windows/amd64)...
if not exist dist-win mkdir dist-win
if exist dist-win\ninimenu.exe del /F /Q dist-win\ninimenu.exe
if exist dist-win\static rd /S /Q dist-win\static
cd backend

set CGO_ENABLED=0
set GOOS=windows
set GOARCH=amd64

go build -ldflags="-s -w" -o ../dist-win/ninimenu.exe ./cmd/server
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
    robocopy backend\static dist-win\static /E /NFL /NDL /NJH /NJS /NC /NS >nul 2>nul
    if !ERRORLEVEL! GEQ 8 (
        echo [ERROR] Failed to copy static files to dist-win\static!
        if not defined CI pause
        exit /b !ERRORLEVEL!
    )
) else (
    echo [ERROR] backend\static does not exist. Frontend build output was not copied.
    if not defined CI pause
    exit /b 1
)

REM Create runtime directories
mkdir dist-win\data >nul 2>nul
mkdir dist-win\uploads_backup >nul 2>nul

REM Copy bundled recipe images. uploads_backup is only a runtime backup directory and is not packaged with backup data.
if exist backend\uploads (
    robocopy backend\uploads dist-win\uploads /E /NFL /NDL /NJH /NJS /NC /NS >nul 2>nul
    if !ERRORLEVEL! GEQ 8 (
        echo [ERROR] Failed to copy bundled images to dist-win\uploads!
        if not defined CI pause
        exit /b !ERRORLEVEL!
    )
) else (
    mkdir dist-win\uploads >nul 2>nul
)

REM Copy optional env.bak template. Do not package .env automatically because it may contain secrets.
if exist env.bak (
    copy /Y env.bak dist-win\env.bak >nul
    if !ERRORLEVEL! NEQ 0 (
        echo [ERROR] Failed to copy env.bak!
        if not defined CI pause
        exit /b !ERRORLEVEL!
    )
)
if exist .env (
    echo [WARN] .env contains secrets and will not be packaged automatically.
    echo [WARN] Create dist-win\env.bak manually only for local-only packages.
)

echo.
echo ============================================
echo   Build complete!
echo   Output directory: dist-win\
echo ============================================
echo.
echo   Before first run, create dist-win\.env or dist-win\env.bak with:
echo   APP_PASSWORD, ADMIN_PASSWORD, JWT_SECRET, ALLOWED_ORIGINS
echo.
echo   Run: dist-win\ninimenu.exe
echo   Open browser: http://localhost:8080
echo.
if not defined CI pause
