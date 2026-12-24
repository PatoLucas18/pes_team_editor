@echo off
setlocal
cd /d "%~dp0"
where go >nul 2>&1
if errorlevel 1 (
  echo No encuentro Go en PATH. Instala Go 1.26 o posterior.
  pause
  exit /b 1
)
rem Copia la pagina y la ayuda de la carpeta de arriba (el programa las incrusta al compilar).
copy /y "..\EditorPES6.html" "." >nul
copy /y "..\FAQ.html" "." >nul
go mod tidy
if errorlevel 1 (
  echo Fallo la descarga o preparacion de dependencias.
  pause
  exit /b 1
)
go build -trimpath -ldflags="-H=windowsgui -s -w" -o "..\EditorPES6.exe" .
if errorlevel 1 (
  echo No se pudo compilar EditorPES6.exe.
  pause
  exit /b 1
)
echo Compilado: ..\EditorPES6.exe
pause
