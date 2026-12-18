---
render_macros: true
id: 'F30'
titel: 'Grenze der Umgebungen je Welt'
bereich: 'Grants und Auslieferung'
lauf: '2.2'
stand: '2026-12-18'
order: 6
headless: true
status: aktiv
stufe: 5
umsetzung: vorhanden
implementiert: [D88]
use_cases: [UC17, UC15, UC16]
redaktion:
  - {datum: '2026-12-18', issue: '#183'}
---
# F30 — Grenze der Umgebungen je Welt

{{ design_kopf(page) }}

Jede Welt nennt ihre Umgebungen. Der Standard ist dev. Der Daemon lehnt eine Anfrage aus einer Welt mit `not_allowed` ab, wenn ein Zugangsdatum außerhalb dieser Umgebungen liegt. Für test aus einer Welt setzt der Daemon die Bindung `command`. prod verlangt die Nennung in der Welt und die Regeln der Umgebung prod. Die Prüfung der Konfiguration kennt den neuen Schlüssel.

Setzt auf: Auslieferungsweg, Laufzeit und Bindung ({{ ref("F22") }}), Prüfung der Verbindung ({{ ref("F28") }}).

Setzt um: {{ ref("D88") }}.
