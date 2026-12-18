---
render_macros: true
id: 'G76'
titel: 'Ab wann die Frist von fünf Minuten für ein Gerät gilt, widerspricht sich'
bereich: 'Freigabe'
lauf: '2.3'
stand: '2026-12-18'
order: 10
headless: true
type: Gap
kind: design
status: geschlossen
beleg:
  datum: '2026-12-18'
  durch: [D113]
  quelle: ['#214']
register:
  owner: Stefan
---
# G76 — Ab wann die Frist von fünf Minuten für ein Gerät gilt, widerspricht sich

{{ design_kopf(page) }}

{{ ref("D113") }} nannte in der Tabelle fünf Minuten, sobald ein Gerät das Bündel freigeben darf. Die Bedingung am Ende sagte: Bis {{ ref("G63") }} und {{ ref("G36") }} geklärt sind, bleibt es bei zwei Minuten. {{ ref("T72") }} erwartete in Schritt 5 schon fünf Minuten.

**Ergebnis:** {{ ref("D113") }} trägt jetzt die Antwort von Stefan (Frage A5, 2026-12-18) und nennt den Beginn als Annahme: Bis zur Klärung gelten auch mit Gerät zwei Minuten. {{ ref("T72") }} sagt dasselbe. Der Code folgt dem Text; der Wert steht an einer Stelle (`approval.DeviceTimeout`).

Offen bleibt nur die Zeitgrenze der MCP-Clients ({{ ref("G63") }}, {{ ref("G36") }}).

**Quelle:** [Issue 223](https://github.com/seletz/passierschein/issues/223), Schritt 4.
