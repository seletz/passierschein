---
render_macros: true
id: 'G70'
titel: 'Eine Freigabe ohne laufenden Mac braucht einen Daemon an einem anderen Ort und ist nicht entworfen'
bereich: 'Freigabe'
lauf: '2.3'
stand: '2026-12-18'
order: 9
headless: true
type: Gap
kind: design
status: offen
register:
  owner: Stefan
---
# G70 — Eine Freigabe ohne laufenden Mac braucht einen Daemon an einem anderen Ort und ist nicht entworfen

{{ design_kopf(page) }}

Die App auf dem Gerät beantwortet {{ ref("G9") }} nur für einen wachen Mac ({{ ref("UC25") }}). Ist der Mac aus, gibt es keinen Daemon, keine Mitteilung und keine Auslieferung. {{ ref("D103") }} lässt den Daemon auf macOS.

Ein eigener Spike prüft einen Daemon unter Linux in einer eigenen VM ([Issue 204](https://github.com/seletz/passierschein/issues/204)). Dieser Designlauf entwirft ihn nicht.

Offene Fragen, die den Entwurf der App berühren:

- Wie nimmt der Mensch ein Gerät auf, wenn es keinen Mac mit Touch ID gibt? {{ ref("D108") }} verlangt den Mac.
- Spricht die App mit zwei Daemons, und wie zeigt sie, welcher fragt?
- Hat jeder Daemon eine eigene Liste der Geräte und einen eigenen Signaturschlüssel?
- Bleibt die Regel „erste gültige Entscheidung“ ({{ ref("D114") }}) je Daemon?

**Quelle:** [Issue 207](https://github.com/seletz/passierschein/issues/207); [Issue 204](https://github.com/seletz/passierschein/issues/204).
