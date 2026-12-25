---
render_macros: true
id: 'D115'
titel: 'Ein Gerät gibt nur Zugangsdaten aus dev frei'
bereich: 'Grants und Auslieferung'
lauf: '2.3'
stand: '2026-12-18'
order: 16
headless: true
status: gueltig
use_cases: [UC22]
beleg:
  notiz: zu bestätigen durch Stefan
  annahme: true
---
# D115 — Ein Gerät gibt nur Zugangsdaten aus dev frei

{{ design_kopf(page) }}

**Entscheidung (Annahme):** Ein Gerät gibt nur Bündel frei, deren Zugangsdaten alle in dev liegen (Frage A12).

- Die Umgebung folgt dem Vault ({{ ref("D47") }}). Das Gerät nennt sie nicht.
- Enthält ein Bündel ein Zugangsdatum aus test oder prod, bietet der Daemon das ganze Bündel nur am Mac an. Er sendet keine Mitteilung.
- Der Daemon prüft die Grenze zweimal: vor dem Angebot und bei der Entscheidung.
- Die Grenze gilt zusätzlich zur Grenze der Welt ({{ ref("D88") }}).
- Die Grenze ist kein Schalter der App. Nur die Konfiguration auf dem Mac nennt sie.

**Optionen:** **nur dev (Vorschlag)**; dev und test; alle Umgebungen.

**Begründung:** Auf dem kleinen Bildschirm liest der Mensch schlechter ({{ ref("RI21") }}). Der Weg ist neu und nicht am echten Gerät geprüft. Eine spätere Öffnung braucht nur die Konfiguration und eine neue Entscheidung.

**Quelle:** Bericht [Freigabe auf einem eigenen Gerät](../../explanation/spikes/80-freigabe-auf-einem-geraet.md), Abschnitt „Empfehlung“; Bericht „App für die Freigabe auf dem Gerät“ ([Pull Request 199](https://github.com/seletz/passierschein/pull/199)), Entscheidungen für den Eigentümer.
