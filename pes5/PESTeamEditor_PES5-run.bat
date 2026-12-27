@echo off
title PES Team Editor PES5/WE9 - Servidor local
cd /d "%~dp0"
powershell -NoProfile -STA -ExecutionPolicy Bypass -File "%~dp0PESTeamEditor_PES5-Servidor.ps1"
echo.
echo El servidor se detuvo / Server stopped. Pulsa una tecla / Press any key.
pause >nul
