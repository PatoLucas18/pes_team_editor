# Código, datos e información de terceros

PES Team Editor se publica bajo **GPL-3.0-or-later** (ver `LICENSE`) porque parte de PES Editor, que usa esa licencia.

## Código o datos incluidos

| Origen | Qué se usa | Licencia |
|---|---|---|
| PES Editor / PESFan Editor, © 2008-9 Compulsion | Claves y cifrado del Option File, disposición de bloques, campos y tablas de nombres | GPL-3.0-or-later |
| [pako](https://github.com/nodeca/pako) 2.1.0, © 2014-2017 Vitaly Puzrin y Andrei Tuputcyn; zlib © 1995-2013 Jean-loup Gailly y Mark Adler | Compresión zlib, incluida dentro del HTML | MIT y Zlib (`licenses/`) |
| [PES5_WE9_LE_KitDecrypt](https://github.com/moth1995/PES5_WE9_LE_KitDecrypt), moth1995 | Descifrado de las texturas de kits | MIT (`licenses/`) |
| [PES5_WE9_LE_OF_Team_Editor](https://github.com/moth1995/PES5_WE9_LE_OF_Team_Editor), © 2022 moth1995 | Nombres de columnas y valores del CSV de jugadores, para compatibilidad | MIT (`licenses/`) |
| [wepes3d](https://github.com/FVitor7/wepes3d), © 2026 Fábio Vitor | Lectura de los modelos 3D de PS2 (portada a JavaScript) | MIT (`licenses/wepes3d-MIT.txt`) |

Solo para compilar el `.exe` (se descargan al compilar, no están en este repositorio):
[go-webview2](https://github.com/jchv/go-webview2) (MIT), [go-winloader](https://github.com/jchv/go-winloader) (ISC) y
[golang.org/x/sys](https://pkg.go.dev/golang.org/x/sys) (BSD-3-Clause).

## Información y referencias (sin código copiado)

- [PES5WE9LE-model-importer](https://github.com/moth1995/PES5WE9LE-model-importer), moth1995 (GPL-3.0): formato de modelos.
- `pes_face_modifier.py`, PES Indie Team / Suat CAGDAS: comprobación de los grupos de vértices de caras y peinados.
- Tutorial de edición hexadecimal de PES6, nghiaben (Evo-Web): posiciones de datos en `0_text.afs`.
- Plantillas 010 Editor de Pato_Lucas18: estructura de jugadores, formaciones y licencias.
- Hoja de salarios de PES6: comprobación de la fórmula del salario.
- Análisis propio de `pes6.exe` con Ghidra.

## Marcas y archivos del juego

Pro Evolution Soccer es una marca de Konami. Este proyecto no está afiliado a Konami ni cuenta con su aprobación.
No incluye archivos del juego. El programa contiene algunas tablas pequeñas de datos tomadas del ejecutable,
necesarias para leer y mostrar los archivos del usuario. Cada usuario necesita su propia copia del juego.

## Miniaturas del editor de kits

`src/kicons.json` contiene recortes de gráficos de Pro Evolution Soccer 6 (© Konami), usados solo para identificar
las opciones de cada parte del kit. `pes5/src/kicons.json` hace lo mismo con gráficos de Pro Evolution Soccer 5 / Winning Eleven 9 (© Konami).
No están cubiertos por la licencia GPL de este proyecto.
