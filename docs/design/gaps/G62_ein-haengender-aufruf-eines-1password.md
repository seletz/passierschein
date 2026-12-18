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
redaktion:
  - {datum: '2026-12-18', issue: '#206'}
register:
  owner: Stefan
---
# G62 — Ein hängender Aufruf eines 1Password-Kontos hält die Aufrufe der anderen Konten auf

{{ design_kopf(page) }}

{{ ref("D78") }} sagt: Ein hängendes Konto ändert den Zustand eines anderen Kontos nicht. Das 1Password-SDK hält das nicht ein.

Das SDK hat einen Kern je Prozess. Alle Clients teilen ihn, und er führt einen Aufruf nach dem anderen aus (Quelltext des SDK v0.4.1). Gemessen: Ein Aufruf hängt bis zu seiner Grenze von 3 Sekunden. Ein Aufruf eines anderen Clients beginnt 0,5 Sekunden später und wartet 2,5 Sekunden ([Spike: Sitzung des SDK](../../explanation/spikes/90-sitzung-des-sdk.md)).

**Folge:** Antwortet 1Password für ein Konto nicht, wartet jedes andere Konto bis zu 20 Sekunden. Das ist die Zeitgrenze eines Aufrufs. Im Status hat jedes Konto 3 Sekunden. Ein gesundes Konto kann dort als `unreachable` erscheinen. Für immer blockiert kein Konto.

**Gemessen in Issue 206** ([Spike: Ein Kern des SDK je 1Password-Konto](../../explanation/spikes/91-kern-je-konto.md)):

| Weg | Gesundes Konto wartet | Kosten |
|---|---|---|
| ein Kern, Grenze 3 Sekunden (heute) | 2,5 Sekunden | – |
| ein Kern, Grenze 1 Sekunde | 0,5 Sekunden | gesunde Aufrufe können scheitern |
| ein Kern je Konto im Prozess | 0 Sekunden | etwa 50 MiB je Konto; braucht eine Änderung am SDK |
| ein Hilfsprozess je Konto | 0 Sekunden | 165 MiB je Konto; neue Architektur |

- Eine kürzere Zeitgrenze reicht nicht. Sie verkürzt das Warten nur.
- Ein eigener Prozess je Konto ist nicht nötig. Ein eigener Kern je Konto genügt.
- Die öffentliche Schnittstelle des SDK v0.4.1 bietet keinen eigenen Kern.
- Nach dem Start haben die Konten oft zufällig eigene Kerne. Nach einer neuen Anmeldung teilen sie einen Kern.

**Gebaut:** Je Client ist höchstens ein Aufruf im SDK ({{ ref("T66") }}). Ein gesundes Konto wartet auf einen hängenden Aufruf, nicht auf alle. Die Grenze von 20 Sekunden bleibt, und der Gap bleibt offen.

Offene Fragen an Stefan:

- Wie erhält jedes Konto einen eigenen Kern: Bitte an 1Password um eine Option (empfohlen), eigener Fork des SDK oder Hilfsprozess?
- Muss das vor dem Praxistest von `0.3.0` gelöst sein? Annahme bis zur Antwort: nein.

**Quelle:** [Issue 198](https://github.com/seletz/passierschein/issues/198), Entwicklung, 2026-12-18.
