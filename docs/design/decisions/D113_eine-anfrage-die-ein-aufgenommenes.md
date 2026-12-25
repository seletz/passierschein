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
  wer: Stefan
  datum: '2026-12-18'
---
# D113 — Eine Anfrage, die ein aufgenommenes Gerät freigeben darf, läuft nach fünf Minuten ab

{{ design_kopf(page) }}

**Entscheidung:** Ist ein Gerät aufgenommen, wartet eine Freigabeanfrage fünf Minuten.

| Fall | Frist |
|---|---|
| Kein Gerät ist aufgenommen. | zwei Minuten ({{ ref("D30") }}) |
| Mindestens ein bestätigtes Gerät ist aufgenommen. | fünf Minuten |

- Die Frist gilt in jeder Umgebung ({{ ref("D115") }}) und für Mac und Gerät gleich. Sie beginnt mit dem Popup.
- Der Ablauf gilt als Ablehnung mit dem Code `timeout`.
- Es gibt weiter höchstens eine Freigabeanfrage zur gleichen Zeit. Ein wartendes Bündel wartet dadurch länger.

**Verhältnis zu {{ ref("D30") }}:** Die Entscheidung ändert nur die Frist, und nur mit einem aufgenommenen Gerät. Der Rest von {{ ref("D30") }} gilt weiter.

**Beginn (Annahme, zu bestätigen durch Stefan):** Die fünf Minuten gelten erst, wenn die Zeitgrenze der MCP-Clients geklärt ist ({{ ref("G63") }}, {{ ref("G36") }}). Bis dahin bleibt es in jedem Fall bei zwei Minuten. Die Antwort nennt den Wert, nicht den Beginn. Die andere Option ist: Die fünf Minuten gelten sofort; ein MCP-Client bricht den Aufruf dann vielleicht vorher ab.

**Begründung:** Der Mensch muss unterwegs die Mitteilung sehen, die App öffnen, lesen und bestätigen.

**Verworfen:** Zwei Minuten wie heute. Zehn Minuten.

**Quelle:** Bericht „App für die Freigabe auf dem Gerät“ ([Pull Request 199](https://github.com/seletz/passierschein/pull/199)), Abschnitt „Ergebnis“ und Entscheidungen für den Eigentümer. Antwort von Stefan am 2026-12-18 auf der Entscheidungsseite, Frage A5.
