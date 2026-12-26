---
render_macros: true
id: 'G87'
titel: 'Der Daemon übernimmt eine Änderung der Projekte erst nach einem Neustart'
bereich: 'Betrieb und Release'
lauf: '2.2'
stand: '2026-12-26'
order: 7
headless: true
type: Gap
kind: design
status: offen
register:
  owner: Stefan
---
# G87 — Der Daemon übernimmt eine Änderung der Projekte erst nach einem Neustart

{{ design_kopf(page) }}

`a38 mcp` liest die Konfiguration vor jeder Zuordnung eines Projekts neu ({{ ref("D140") }}). Der Daemon liest sie nur beim Start ({{ ref("D49") }}). Er ordnet einer Sitzung das Projekt beim Verbinden zu und prüft das Arbeitsverzeichnis jedes Kommandos selbst ({{ ref("D64") }}).

**Folge:** Nach `a38 config project add-path` antwortet der Daemon bis zu seinem Neustart mit `not_allowed`. Der Neustart beendet alle Grants aller Sitzungen ({{ ref("D33") }}). Der Mensch gibt danach neu frei, auch für Projekte ohne Änderung.

Offene Fragen:

- Soll der Daemon die Datei im Betrieb neu laden? Wenn ja: von selbst oder nur auf einen Befehl des Menschen? {{ ref("D49") }} will, dass der Daemon sein Verhalten nie ohne Zutun des Menschen ändert.
- Welche Teile der Datei gelten sofort, und welche brauchen einen Neustart (Sockets, Audit-Datei, Konten)?
- Was geschieht mit einem Grant, wenn sein Projekt, sein Vault oder die Laufzeit sich ändert?
- Erhält eine bestehende Sitzung ein neues Projekt, oder muss sie sich neu verbinden?
- Was gilt, wenn die neue Datei ungültig ist?

**Quelle:** [Issue 266](https://github.com/seletz/passierschein/issues/266), Entwicklung, 2026-12-26.
