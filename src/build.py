#!/usr/bin/env python3
"""Arma ../PESTeamEditor.html a partir de editor.src.html, data.json y pako.min.js."""
import os
here = os.path.dirname(os.path.abspath(__file__))
def read(n):
    with open(os.path.join(here, n), encoding='utf-8') as f:
        return f.read()
html = read('editor.src.html').replace('/*I18N*/', read('i18n.js').replace('/*EN*/{}', read('en.json'))).replace('/*DATA*/null', read('data.json')).replace('/*PAKO*/', read('pako.min.js')).replace('/*ICONS*/null', read('kicons.json'))
with open(os.path.join(here, '..', 'PESTeamEditor.html'), 'w', encoding='utf-8') as f:
    f.write(html)
