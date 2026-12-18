---
render_macros: true
id: 'F27'
titel: 'Knoten je Welt im Daemon mit Beitritt über stdin'
bereich: 'Grenzen und Identität'
lauf: '2.2'
stand: '2026-12-18'
order: 3
headless: true
status: aktiv
stufe: 5
umsetzung: vorhanden
implementiert: [D81, D86]
use_cases: [UC18, UC17]
redaktion:
  - {datum: '2026-12-18', issue: '#183'}
---
# F27 — Knoten je Welt im Daemon mit Beitritt über stdin

{{ design_kopf(page) }}

Der Daemon liest die Welten aus der Konfiguration und startet je Welt einen `tsnet`-Knoten mit eigenem Zustand, eigenem Port und dem Tag `tag:a38-host`. Ohne Welt startet er keinen Knoten. Ein Befehl für den Menschen tritt einer Welt bei. Er liest den Beitrittsschlüssel einmal von stdin, ohne Echo, und verwirft ihn nach der Übergabe an `tsnet`. Er nimmt keinen Schlüssel aus Argumenten oder Umgebungsvariablen an. Er überschreibt keinen bestehenden Zustand.

Setzt auf: Sockets und Sitzungen ({{ ref("F1") }}), Konfiguration ({{ ref("F15") }}), Build mit `tsnet` ({{ ref("F32") }}).

Setzt um: {{ ref("D81") }}, {{ ref("D86") }}.
