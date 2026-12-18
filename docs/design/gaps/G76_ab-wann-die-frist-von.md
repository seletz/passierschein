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
status: offen
register:
  owner: Stefan
---
# G76 — Ab wann die Frist von fünf Minuten für ein Gerät gilt, widerspricht sich

{{ design_kopf(page) }}

{{ ref("D113") }} nennt in der Tabelle fünf Minuten, sobald ein Gerät das Bündel freigeben darf. Die Bedingung am Ende sagt: Bis {{ ref("G63") }} und {{ ref("G36") }} geklärt sind, bleibt es bei zwei Minuten. {{ ref("T72") }} erwartet in Schritt 5 schon fünf Minuten.

**Antwort von Stefan, 2026-12-18 (Frage A5, über den Koordinator):** Mit einem aufgenommenen Gerät gilt eine Frist von fünf Minuten. Das ist gebaut (`approval.DeviceTimeout`). Ohne ein aufgenommenes Gerät bleiben es zwei Minuten.

Offen bleibt die Bedingung aus {{ ref("D113") }}: Niemand hat gemessen, ob ein MCP-Client fünf Minuten wartet ({{ ref("G63") }}, {{ ref("G36") }}). Bricht er früher ab, erhält der Agent keine Antwort. Das Gap schließt, wenn {{ ref("D113") }} die Antwort trägt.

**Quelle:** [Issue 223](https://github.com/seletz/passierschein/issues/223), Schritt 4.
