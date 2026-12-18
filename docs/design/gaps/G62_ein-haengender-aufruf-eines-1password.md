---
render_macros: true
id: 'G62'
titel: 'Ein hängender Aufruf eines 1Password-Kontos hält die Aufrufe der anderen Konten auf'
bereich: 'Backends'
lauf: '2.2'
stand: '2026-12-18'
order: 6
headless: true
type: Gap
kind: design
status: offen
register:
  owner: Stefan
---
# G62 — Ein hängender Aufruf eines 1Password-Kontos hält die Aufrufe der anderen Konten auf

{{ design_kopf(page) }}

{{ ref("D78") }} sagt: Ein hängendes Konto ändert den Zustand eines anderen Kontos nicht. Das 1Password-SDK hält das nicht ein.

Das SDK hat einen Kern je Prozess. Alle Clients teilen ihn, und er führt einen Aufruf nach dem anderen aus (Quelltext des SDK v0.4.1). Gemessen: Ein Aufruf hängt bis zu seiner Grenze von 3 Sekunden. Ein Aufruf eines anderen Clients beginnt 0,5 Sekunden später und wartet 2,5 Sekunden ([Spike: Sitzung des SDK](../../explanation/spikes/90-sitzung-des-sdk.md)).

**Folge:** Antwortet 1Password für ein Konto nicht, wartet jedes andere Konto bis zu 20 Sekunden. Das ist die Zeitgrenze eines Aufrufs. Im Status hat jedes Konto 3 Sekunden. Ein gesundes Konto kann dort als `unreachable` erscheinen. Für immer blockiert kein Konto.

Offene Fragen:

- Reicht eine kürzere Zeitgrenze je Aufruf?
- Braucht jedes Konto einen eigenen Prozess?

**Quelle:** [Issue 198](https://github.com/seletz/passierschein/issues/198), Entwicklung, 2026-12-18.
