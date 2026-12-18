---
render_macros: true
id: 'F40'
titel: 'Felder und Ereignisse des Geräts in Audit-Log und a38 tui'
bereich: 'Audit'
lauf: '2.3'
stand: '2026-12-18'
order: 4
headless: true
status: aktiv
stufe: 6
umsetzung: teilweise
implementiert: [D119]
use_cases: [UC22, UC23, UC21, UC24]
---
# F40 — Felder und Ereignisse des Geräts in Audit-Log und a38 tui

{{ design_kopf(page) }}

Das Audit-Log speichert Ort der Entscheidung, Gerät, Fingerabdruck, Bindung, Signatur und Zeitpunkt der Mitteilung als Teil der Hash-Kette. Aufnahme und Entfernen eines Geräts und abgelehnte Entscheidungen sind eigene Ereignisse. `a38 tui` zeigt Gerät und Ort der Entscheidung und filtert nach einem Gerät.

Setzt auf: Audit-Log ({{ ref("F7") }}), `a38 tui` ({{ ref("F13") }}).

Setzt um: {{ ref("D119") }}.
