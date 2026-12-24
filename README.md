# PES Team Editor

Editor de la base de datos de **Pro Evolution Soccer 6 para PC**, en un solo HTML con un pequeño servidor local en PowerShell.

## Qué edita

- Jugadores (datos, habilidades y apariencia, con vista 3D de cara y peinado).
- Equipos: plantillas (con orden por arrastre), formaciones, tácticas, estadios, colores, banners y cánticos.
- Kits (vista 2D y 3D), ligas, salarios y nombres del archivo de licencia.
- Árbitros y presidentes, con exportación para Referee Server y Trophy Server.
- Exportación e importación en CSV.

Trabaja sobre `pes6.exe` y `dat\0_text.afs`. El Option File es opcional.

## Cómo usarlo

1. Copiar `PESTeamEditor.html`, `PESTeamEditor-run.bat`, `PESTeamEditor-Servidor.ps1` y `FAQ.html` a una carpeta `PESTeamEditor` dentro de la carpeta del juego.
2. Ejecutar `PESTeamEditor-run.bat`. Se abre en el navegador (`http://localhost:8791`) y carga los archivos.
3. Cerrar el juego antes de guardar.

Necesita Windows con PowerShell. No instala ni compila nada.

### Como programa (.exe)

Opcional: con Go 1.26 o posterior, ejecutar `desktop\build.bat`. Genera `PESTeamEditor.exe` en la carpeta principal
(usa WebView2). Ver [`desktop/LEEME.txt`](desktop/LEEME.txt).

## Antes de guardar

**Haz una copia de tus archivos.** El editor crea `archivo.editor.bak` la primera vez, pero varias funciones todavía no se
probaron dentro del juego.

Preguntas y errores: [tema en Foro PES Retro](https://foro.pesretro.net/thread-11364.html).

## Armar desde el código

```
python src/build.py   # genera PESTeamEditor.html
python src/faq.py     # genera FAQ.html
```

## Licencia

Copyright (C) 2026 Pato_Lucas18. GPL-3.0-or-later (ver [`LICENSE`](LICENSE)). Sin ninguna garantía.
Créditos y licencias de terceros en [`THIRD-PARTY.md`](THIRD-PARTY.md).
