---
render_macros: true
id: 'F39'
titel: 'Bau, Tests und Signatur der App für iOS in der CI, Verteilung mit Ad-hoc-Profil'
bereich: 'Betrieb und Release'
lauf: '2.3'
stand: '2026-12-18'
order: 5
headless: true
status: aktiv
stufe: 6
umsetzung: zu-bauen
implementiert: [D116, D117, D137]
use_cases: [UC21]
---
# F39 — Bau, Tests und Signatur der App für iOS in der CI, Verteilung mit Ad-hoc-Profil

{{ design_kopf(page) }}

Ein Task baut TailscaleKit ohne Upload von Logs aus einem festen Commit, baut die App für iOS und führt ihre Tests ohne Signatur aus. Ein zweiter Task signiert den Build mit Zertifikat und Profil der CI. Nur ein geschützter Job ruft ihn auf. Eine Anleitung beschreibt, wie Stefan die Geheimnisse anlegt, den signierten Build installiert und das Profil vor dem Ablauf erneuert. Das Release enthält die App nicht.

Setzt auf: App für iPhone und iPad ({{ ref("F38") }}).

Setzt um: {{ ref("D116") }}, {{ ref("D117") }}, {{ ref("D137") }}.
