@echo off
title PES Team Editor - Servidor local
cd /d "%~dp0"
powershell -NoProfile -STA -ExecutionPolicy Bypass -File "%~dp0PESTeamEditor-Servidor.ps1"
echo.
echo El servidor se detuvo / Server stopped. Pulsa una tecla / Press any key.
pause >nul
