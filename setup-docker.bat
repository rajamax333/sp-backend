@echo off
REM SP Shop Backend - Docker Setup Script (Windows)
REM This script helps you set up Docker for local development

echo.
echo 🐳 SP Shop Backend - Docker Setup
echo ==================================
echo.

REM Check if Docker is installed
docker --version >nul 2>&1
if errorlevel 1 (
    echo ❌ Docker is not installed!
    echo Please install Docker Desktop from: https://www.docker.com/products/docker-desktop
    pause
    exit /b 1
)

echo ✅ Docker is installed

REM Check if Docker is running
docker info >nul 2>&1
if errorlevel 1 (
    echo ❌ Docker is not running!
    echo Please start Docker Desktop and try again
    pause
    exit /b 1
)

echo ✅ Docker is running
echo.

REM Check if .env exists
if exist .env (
    echo ⚠️  .env file already exists
    set /p OVERWRITE="Do you want to overwrite it? (y/N): "
    if /i not "%OVERWRITE%"=="y" (
        echo Keeping existing .env file
    ) else (
        copy /y .env.docker .env >nul
        echo ✅ Created new .env file from template
    )
) else (
    copy .env.docker .env >nul
    echo ✅ Created .env file from template
)

echo.
echo 📝 Please update the following in your .env file:
echo    - JWT_SECRET (change to a strong random value)
echo    - DB_PASSWORD (change to a strong password)
echo    - ALLOWED_ORIGINS (add your frontend URL)
echo.

pause

echo.
echo 🚀 Starting Docker containers...
echo.

REM Build and start containers
docker-compose up -d

echo.
echo ⏳ Waiting for services to be ready...
timeout /t 5 /nobreak >nul

REM Check if backend is healthy
echo.
echo 🔍 Checking backend health...
curl -f http://localhost:8080/health >nul 2>&1
if errorlevel 1 (
    echo ⚠️  Backend health check failed. Checking logs...
    docker-compose logs backend
    pause
    exit /b 1
)

echo ✅ Backend is healthy!

echo.
echo 🎉 Setup complete!
echo.
echo Your backend is running at: http://localhost:8080
echo Health check: http://localhost:8080/health
echo.
echo Useful commands:
echo   docker-compose logs -f backend  # View logs
echo   docker-compose down             # Stop services
echo   docker-compose up -d            # Start services
echo.
echo 📚 See QUICK_START_DOCKER.md for more information
echo.

pause

