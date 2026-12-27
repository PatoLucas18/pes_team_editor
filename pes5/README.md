# PES Team Editor — PES5 / WE9

El mismo editor que el de PES6 (menús, temas, pestañas y vistas), adaptado a PES5 / Winning Eleven 9. Va aparte para no tocar el de PES6.

**Uso:** copia esta carpeta dentro de la carpeta del juego y abre `PESTeamEditor_PES5-run.bat`. Se abre en `http://localhost:8801` y carga solo `we9.exe` / `pes5.exe` y `dat/0_text.afs`; el Option File de Documentos se carga desde el menú Archivo. Antes del primer guardado crea un respaldo `.editor.bak`.

**Edita:** jugadores, plantillas y dorsales, formaciones y táctica, datos de equipos (nombre, hinchada, estadio, banner, cántico), colores y valores de kits, estadios; importación del Option File a la base de datos, cambios por lotes y CSV.

**Falta respecto del de PES6:** vista 2D y 3D de camisetas, vista 3D de cara y peinado, salario de Liga Master, ligas y árbitros. Los nombres de las opciones de kits son los de PES6 y en PES5 no están confirmados.

**Como programa (.exe):** con Go 1.26 o posterior, ejecuta `desktop\build.bat`; genera `PESTeamEditor_PES5.exe` en esta carpeta (usa WebView2). Ver [`desktop/LEEME.txt`](desktop/LEEME.txt).

Para regenerar el HTML: `python src/build.py` (usa `../src/pako.min.js`).

## Créditos

Desarrollado por Pato_Lucas18 con la ayuda de [Claude](https://claude.ai) (Anthropic).

Campos de jugador y claves del Option File: [PES5_WE9_LE_OF_Team_Editor](https://github.com/moth1995/PES5_WE9_LE_OF_Team_Editor) de moth1995.

```
MIT License

Copyright (c) 2022 moth1995

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.

```

## Memory card de PCSX2 (PlayStation 2)

Con la versión PlayStation 2, «Abrir memory card / Option File» abre una `.ps2` de PCSX2 (normalmente en `Documentos\PCSX2\memcards`), deja elegir el Option File y al guardar cambia solo esa partida. Cierra PCSX2 antes de guardar. También abre `.psu`, `.xps` y los datos sueltos.

## English

The interface is available in Spanish and English: **View → Idioma / Language**. The first time it follows the browser (or Windows) language. CSV files are the same in both languages.
