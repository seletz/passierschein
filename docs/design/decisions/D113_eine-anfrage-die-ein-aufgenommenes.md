---
render_macros: true
id: 'D113'
titel: 'Eine Anfrage, die ein aufgenommenes Gerät freigeben darf, läuft nach fünf Minuten ab'
bereich: 'Freigabe'
lauf: '2.3'
stand: '2026-12-18'
order: 17
headless: true
status: gueltig
use_cases: [UC22, UC23]
beleg:
  notiz: zu bestätigen durch Stefan
  annahme: true
---
# D113 — Eine Anfrage, die ein aufgenommenes Gerät freigeben darf, läuft nach fünf Minuten ab

{{ design_kopf(page) }}

**Entscheidung (Annahme):** Die Frist einer Freigabeanfrage hängt davon ab, ob ein Gerät sie freigeben darf (Frage A5).

| Fall | Frist |
|---|---|
| Kein Gerät ist aufgenommen. | zwei Minuten |
| Kein Gerät darf das Bündel freigeben ({{ ref("D115") }}). | zwei Minuten |
| Mindestens ein Gerät darf das Bündel freigeben. | fünf Minuten |

- Die Frist gilt für Mac und Gerät gleich. Sie beginnt mit dem Popup.
- Der Ablauf gilt als Ablehnung mit dem Code `timeout`.
- Es gibt weiter höchstens eine Freigabeanfrage zur gleichen Zeit. Ein wartendes Bündel wartet dadurch länger.

**Diese Entscheidung würde die Frist aus {{ ref("D30") }} ersetzen.** Der Rest von {{ ref("D30") }} gilt weiter. {{ ref("D30") }} bleibt gültig, bis Stefan entscheidet.

**Optionen:** zwei Minuten wie heute; **fünf Minuten (Vorschlag)**; zehn Minuten.

**Bedingung:** Die fünf Minuten gelten erst, wenn die Zeitgrenze der MCP-Clients geklärt ist ({{ ref("G63") }}, {{ ref("G36") }}). Bis dahin bleibt es bei zwei Minuten.

**Begründung:** Der Mensch muss unterwegs die Mitteilung sehen, die App öffnen, lesen und bestätigen.

**Quelle:** Bericht „App für die Freigabe auf dem Gerät“ ([Pull Request 199](https://github.com/seletz/passierschein/pull/199)), Abschnitt „Ergebnis“ und Entscheidungen für den Eigentümer.
