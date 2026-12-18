---
render_macros: true
id: 'G60'
titel: 'Ob das Audit-Log Quelladresse, Welt laut Agent und abgelehnte Knoten nennt, ist offen'
bereich: 'Audit'
lauf: '2.2'
stand: '2026-12-18'
order: 6
headless: true
type: Gap
kind: design
status: offen
redaktion:
  - {datum: '2026-12-18', issue: '#183'}
register:
  owner: Stefan
---
# G60 — Ob das Audit-Log Quelladresse, Welt laut Agent und abgelehnte Knoten nennt, ist offen

{{ design_kopf(page) }}

{{ ref("D90") }} legt fünf Felder fest: Weg, Welt, Knoten-ID, Name der VM und Tags. Der Bericht schlägt mehr vor:

| Vorschlag | Inhalt | Frage |
|---|---|---|
| `tailnet_addr` | Quelladresse mit Port | Die Adresse wiederholt sich zwischen Welten ({{ ref("D83") }}). Bringt sie mehr als die Knoten-ID? |
| `claimed_world` | Welt laut Agent ({{ ref("D4") }}) | Das Agent-Protokoll hat kein Feld für eine Welt. Ein neues Feld ändert das Schema ({{ ref("D26") }}). |
| Ereignis „Knoten abgelehnt“ | Welt, Knoten-ID, Tags, Grund | Gehört es in das Audit-Log mit Hash-Kette oder in das Log des Daemons? |

Offene Fragen:

- Füllt ein Knoten mit vielen Versuchen das Audit-Log? Braucht das Ereignis eine Grenze je Knoten und Zeit?
- Schreibt der Daemon die Bestätigung und das Entfernen einer Zuordnung ({{ ref("D87") }}) als Ereignis?

**Quelle:** Bericht [Anfrage über das Tailnet](../../explanation/spikes/70-anfrage-ueber-das-tailnet.md), Abschnitt „Audit-Log“.
