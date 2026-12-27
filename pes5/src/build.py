#!/usr/bin/env python3
"""Arma ../PESTeamEditor_PES5.html a partir de editor.src.html, data.json y ../../src/pako.min.js."""
import os
here = os.path.dirname(os.path.abspath(__file__))
def read(*p):
    with open(os.path.join(here, *p), encoding='utf-8') as f:
        return f.read()
html = read('editor.src.html').replace('/*I18N*/', read('..', '..', 'src', 'i18n.js').replace('/*EN*/{}', read('..', '..', 'src', 'en.json'))).replace('/*DATA*/null', read('data.json')).replace('/*PAKO*/', read('..', '..', 'src', 'pako.min.js')).replace('/*ICONS*/null', read('kicons.json'))
with open(os.path.join(here, '..', 'PESTeamEditor_PES5.html'), 'w', encoding='utf-8', newline='\n') as f:
    f.write(html)
