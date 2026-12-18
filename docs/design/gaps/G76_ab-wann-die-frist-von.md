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

**Gebaut ist die strengere Lesart:** zwei Minuten in jedem Fall. Der Wert steht an einer Stelle im Code (`approval.DeviceTimeout`). Schritt 5 von {{ ref("T72") }} ist deshalb nicht erfüllt.

Offene Fragen:

- Gelten die fünf Minuten erst nach {{ ref("G63") }} und {{ ref("G36") }}? Vorschlag: ja. Dann bekommt {{ ref("T72") }} bis dahin eine Ausnahme.
- Oder gelten sie sofort? Dann bricht ein MCP-Client den Aufruf vielleicht vor der Entscheidung ab.

**Quelle:** [Issue 223](https://github.com/seletz/passierschein/issues/223), Schritt 4.
