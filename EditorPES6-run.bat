@echo off
title Editor PES6 - Servidor local
cd /d "%~dp0"
powershell -NoProfile -STA -ExecutionPolicy Bypass -File "%~dp0EditorPES6-Servidor.ps1"
echo.
echo El servidor se detuvo. Pulsa una tecla para cerrar.
pause >nul
