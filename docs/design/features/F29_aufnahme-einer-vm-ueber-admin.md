---
render_macros: true
id: 'F29'
titel: 'Aufnahme einer VM über Admin-Socket und a38 tui mit Zuordnung in der Konfiguration'
bereich: 'Oberflächen'
lauf: '2.2'
stand: '2026-12-18'
order: 7
headless: true
status: aktiv
stufe: 5
umsetzung: vorhanden
implementiert: [D87, D91, D92]
use_cases: [UC19]
redaktion:
  - {datum: '2026-12-18', issue: '#183'}
---
# F29 — Aufnahme einer VM über Admin-Socket und a38 tui mit Zuordnung in der Konfiguration

{{ design_kopf(page) }}

Der Daemon merkt sich den ersten Versuch einer unbekannten VM als offene Aufnahme. Der Admin-Socket bietet Befehle zum Auflisten, Bestätigen, Ändern und Entfernen. `a38 tui` zeigt je Welt die offenen Aufnahmen und die Zuordnungen und ruft diese Befehle auf. Nach der Bestätigung steht die Zuordnung mit Name und Projekt in der Konfiguration. Das Schreiben folgt den Regeln von `a38 config`.

Setzt auf: Prüfung der Verbindung ({{ ref("F28") }}), `a38 tui` ({{ ref("F13") }}), Konfiguration ({{ ref("F15") }}).

Setzt um: {{ ref("D87") }}, {{ ref("D91") }}, {{ ref("D92") }}.
