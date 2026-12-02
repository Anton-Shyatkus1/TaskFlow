@echo off
chcp 65001 >nul
title TaskFlow launcher

echo ==========================================
echo             TASKFLOW LAUNCHER
echo ==========================================
where go >nul 2>nul
if errorlevel 1 (
  echo [ERROR] Go is not installed or is not in PATH.
  echo Install Go from https://go.dev/dl/
  pause
  exit /b 1
)
where npm >nul 2>nul
if errorlevel 1 (
  echo [ERROR] Node.js/npm is not installed or is not in PATH.
  echo Install Node.js LTS from https://nodejs.org/
  pause
  exit /b 1
)

echo Starting Go backend...
start "TaskFlow Backend" cmd /k "cd /d %~dp0backend && go run ."

echo Preparing React frontend...
cd /d "%~dp0frontend"
if not exist node_modules (
  echo Installing frontend dependencies. This may take a few minutes...
  call npm install
  if errorlevel 1 (
    echo [ERROR] Could not install frontend dependencies.
    pause
    exit /b 1
  )
)
echo Starting frontend...
call npm run dev
pause
