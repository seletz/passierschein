---
render_macros: true
id: 'G63'
titel: 'Ob die MCP-Clients eine Freigabe von fünf Minuten abwarten, ist nicht geprüft'
bereich: 'Anfrage und Bündelung'
lauf: '2.3'
stand: '2026-12-18'
order: 6
headless: true
type: Gap
kind: design
status: offen
register:
  owner: Stefan
---
# G63 — Ob die MCP-Clients eine Freigabe von fünf Minuten abwarten, ist nicht geprüft

{{ design_kopf(page) }}

{{ ref("D113") }} verlängert die Frist auf fünf Minuten, wenn ein Gerät freigeben darf. Der Agent wartet dann länger auf die Antwort eines Werkzeugs. {{ ref("G36") }} fragt schon für zwei Minuten nach der Zeitgrenze der MCP-Clients.

Offene Fragen:

- Bricht ein MCP-Client den Aufruf vor fünf Minuten ab?
- Was geschieht mit der Anfrage, wenn der Client abbricht und der Mensch danach freigibt? Vorschlag: Der Daemon zieht die Anfrage zurück; die App zeigt „Zurückgezogen“.
- Braucht das Protokoll eine Antwort „wartet“, mit der der Agent später erneut fragt?
- Warten andere Bündel zu lange, weil nur eine Freigabeanfrage zur gleichen Zeit offen ist ({{ ref("D30") }})?
- Reichen fünf Minuten unterwegs? Der Test am Gerät liefert Messwerte ({{ ref("T84") }}).

**Quelle:** Bericht „App für die Freigabe auf dem Gerät“ ([Pull Request 199](https://github.com/seletz/passierschein/pull/199)), Gaps (Entwürfe).
