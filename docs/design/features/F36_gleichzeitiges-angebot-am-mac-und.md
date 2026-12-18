---
render_macros: true
id: 'F36'
titel: 'Gleichzeitiges Angebot am Mac und auf dem Gerät mit Frist und Grenze der Umgebungen'
bereich: 'Freigabe'
lauf: '2.3'
stand: '2026-12-18'
order: 5
headless: true
status: aktiv
stufe: 6
umsetzung: teilweise
implementiert: [D114, D113, D115]
use_cases: [UC22, UC23, UC25]
---
# F36 — Gleichzeitiges Angebot am Mac und auf dem Gerät mit Frist und Grenze der Umgebungen

{{ design_kopf(page) }}

Der Daemon bietet ein Bündel am Mac und auf jedem erlaubten Gerät an. Er prüft die Grenze der Umgebungen vor dem Angebot und bei der Entscheidung. Er wählt die Frist, nimmt die erste gültige Entscheidung in einem Schritt an und schließt das Popup am Mac. Die Nachricht an die Freigabe-App braucht dafür ein Ende von außen.

Setzt auf: Bündelung ({{ ref("F2") }}), Freigabe-App ({{ ref("F11") }}), Prüfung der Entscheidung ({{ ref("F35") }}).

Setzt um: {{ ref("D114") }}, {{ ref("D113") }}, {{ ref("D115") }}.
