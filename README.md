# PES Team Editor

Editor de la base de datos y del Option File de **Pro Evolution Soccer 6 (PC y PlayStation 2)**, en un solo HTML con un pequeño servidor local en PowerShell.

Para **PES5 / Winning Eleven 9** está el mismo editor adaptado en [`pes5/`](pes5/README.md).

## Qué edita

- Jugadores (datos, habilidades y apariencia, con vista 3D de cara y peinado).
- Equipos: plantillas (con orden por arrastre), formaciones, tácticas, estadios, colores, banners y cánticos.
- Kits (vista 2D y 3D), ligas, salarios y nombres del archivo de licencia.
- Árbitros y presidentes, con exportación para Referee Server y Trophy Server.
- Exportación e importación en CSV.

En PC trabaja sobre `pes6.exe` y `dat\0_text.afs`; en PS2, sobre el SLES, `0_TEXT.AFS` y `OVER.AFS` extraídos. El Option File es opcional.

## Cómo usarlo

1. Copiar `PESTeamEditor.html`, `PESTeamEditor-run.bat`, `PESTeamEditor-Servidor.ps1`, `FAQ.html` y `FAQ_en.html` a una carpeta `PESTeamEditor` dentro de la carpeta del juego.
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
python src/faq.py     # genera FAQ.html y FAQ_en.html
```

## Autoría

Desarrollado por Pato_Lucas18 con la ayuda de [Claude](https://claude.ai) (Anthropic).

## Licencia

Copyright (C) 2026 Pato_Lucas18. GPL-3.0-or-later (ver [`LICENSE`](LICENSE)). Sin ninguna garantía.
Créditos y licencias de terceros en [`THIRD-PARTY.md`](THIRD-PARTY.md).

## Memory card de PCSX2 (PlayStation 2)

Con la versión PlayStation 2, «Abrir memory card / Option File» abre una `.ps2` de PCSX2 (normalmente en `Documentos\PCSX2\memcards`), deja elegir el Option File y al guardar cambia solo esa partida. Cierra PCSX2 antes de guardar. También abre `.psu`, `.xps` y los datos sueltos.

## English

The interface is available in Spanish and English: **View → Idioma / Language**. The first time it follows the browser (or Windows) language. CSV files are the same in both languages.

Translations live in `src/en.json` (key = Spanish text) and `src/i18n.js`, shared by both editors.
