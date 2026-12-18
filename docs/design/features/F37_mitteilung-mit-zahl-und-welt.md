---
render_macros: true
id: 'F37'
titel: 'Mitteilung mit Zahl und Welt oder Projekt über den Push-Dienst von Apple'
bereich: 'Freigabe'
lauf: '2.3'
stand: '2026-12-18'
order: 6
headless: true
status: aktiv
stufe: 6
umsetzung: teilweise
implementiert: [D100, D110, D111, D135, D112]
use_cases: [UC22, UC25]
---
# F37 — Mitteilung mit Zahl und Welt oder Projekt über den Push-Dienst von Apple

{{ design_kopf(page) }}

Der Daemon sendet die Mitteilung selbst an APNs. Er signiert das Token des Absenders mit dem APNs-Schlüssel. Er erkennt, ob der Mac gesperrt ist, und wählt den Zeitpunkt. Die Nachricht trägt den Schlüssel des Textes, die Zahl der wartenden Bündel, Welt oder Projekt und das Ende der Gültigkeit. Ein Fehler beim Senden ändert die Anfrage nicht.

Setzt auf: Angebot am Mac und auf dem Gerät ({{ ref("F36") }}).

Setzt um: {{ ref("D100") }}, {{ ref("D110") }}, {{ ref("D111") }}, {{ ref("D135") }}, {{ ref("D112") }}.
