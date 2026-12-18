---
render_macros: true
id: 'G55'
titel: 'Wie sich die Knoten des Daemons nach dem Schlaf des Mac und ohne Internet verhalten, ist offen'
bereich: 'Betrieb und Release'
lauf: '2.2'
stand: '2026-12-18'
order: 5
headless: true
type: Gap
kind: design
status: offen
redaktion:
  - {datum: '2026-12-18', issue: '#183'}
register:
  owner: Stefan
---
# G55 — Wie sich die Knoten des Daemons nach dem Schlaf des Mac und ohne Internet verhalten, ist offen

{{ design_kopf(page) }}

Der Daemon läuft auf dem Mac ({{ ref("D53") }}). Schläft der Mac, schlafen auch die Knoten der Welten. {{ ref("RI8") }} beschreibt die Folge für die Agents. Für die Knoten im Daemon fehlen Messungen.

Offene Fragen:

- Wie lange braucht ein Knoten nach dem Aufwachen, bis eine VM ihn wieder erreicht?
- Was sieht `a38 mcp` in dieser Zeit: `daemon_unavailable`, eine Zeitüberschreitung oder eine hängende Verbindung?
- Endet eine offene Verbindung über den Schlaf? Mit ihr enden Sitzung und Grants ({{ ref("D33") }}).
- Liefert `WhoIs` ohne Internet aus der zuletzt bekannten Netzkarte? Nimmt der Daemon dann an oder lehnt er ab?
- Arbeiten die anderen Welten weiter, wenn der Knoten einer Welt ausfällt? Der Bericht nimmt es an, hat es aber nicht gemessen.

Nur ein Test im echten Tailnet beantwortet die Fragen ({{ ref("G59") }}). {{ ref("G9") }} bleibt vertagt; dieser Gap fragt nicht nach einer Freigabe ohne Mac.

**Quelle:** Bericht [Anfrage über das Tailnet](../../explanation/spikes/70-anfrage-ueber-das-tailnet.md), Offene Punkte.
