@echo off
REM DevDumbieWall Build Script for Windows
REM Automates the build process for the application

echo ======================================
echo DevDumbieWall Build Script
echo ======================================
echo.

REM Check if Wails is installed
where wails >nul 2>nul
if %ERRORLEVEL% NEQ 0 (
    echo Error: Wails is not installed!
    echo Install it with: go install github.com/wailsapp/wails/v2/cmd/wails@latest
    exit /b 1
)

REM Check if npm is installed
where npm >nul 2>nul
if %ERRORLEVEL% NEQ 0 (
    echo Error: npm is not installed!
    echo Please install Node.js from https://nodejs.org/
    exit /b 1
)

echo Step 1: Installing Go dependencies...
go mod download
echo [32m✓ Go dependencies installed[0m
echo.

echo Step 2: Installing frontend dependencies...
cd frontend
call npm install
cd ..
echo [32m✓ Frontend dependencies installed[0m
echo.

echo Step 3: Running Wails doctor...
wails doctor
echo.

echo ======================================
echo Setup Complete!
echo ======================================
echo.
echo To run in development mode:
echo   wails dev
echo.
echo To build for production:
echo   wails build
echo.

pause
