---
render_macros: true
id: 'F39'
titel: 'Bau und Tests der App für iOS in der CI ohne Signatur, Verteilung durch den Eigentümer'
bereich: 'Betrieb und Release'
lauf: '2.3'
stand: '2026-12-18'
order: 5
headless: true
status: aktiv
stufe: 6
umsetzung: zu-bauen
implementiert: [D116, D117]
use_cases: [UC21]
---
# F39 — Bau und Tests der App für iOS in der CI ohne Signatur, Verteilung durch den Eigentümer

{{ design_kopf(page) }}

Ein Task baut TailscaleKit ohne Upload von Logs aus einem festen Commit, baut die App für iOS und führt ihre Tests ohne Signatur aus. Die CI ruft nur diesen Task auf. Eine Anleitung beschreibt, wie Stefan die App signiert, installiert und vor dem Ablauf des Profils erneuert. Das Release enthält die App nicht.

Setzt auf: App für iPhone und iPad ({{ ref("F38") }}).

Setzt um: {{ ref("D116") }}, {{ ref("D117") }}.
