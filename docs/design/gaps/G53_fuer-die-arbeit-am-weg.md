---
render_macros: true
id: 'G53'
titel: 'Für die Arbeit am Weg über das Tailnet fehlt ein eigener Teilstand des Designlaufs'
bereich: 'Arbeitsweise'
lauf: '2.1'
stand: '2026-12-12'
order: 2
headless: true
type: Gap
kind: design
status: offen
register:
  owner: Stefan
---
# G53 — Für die Arbeit am Weg über das Tailnet fehlt ein eigener Teilstand des Designlaufs

{{ design_kopf(page) }}

Der Designlauf für den Weg über das Tailnet ([Issue 183](https://github.com/seletz/passierschein/issues/183)) gehört nicht zu `0.3.0`. `docs/design/laeufe.yaml` kennt für Lauf 2 nur die Teilstände 2.0 und 2.1. Teilstand 2.1 bedeutet „`0.3.0` vor dem Praxistest“. Die Seite [Design](../index.md) legt fest: Ein neues Artefakt erhält 2.1, und Lauf 2 friert nach dem Praxistest von `0.3.0` ein.

`dg-register` setzt das Feld `lauf` aus dem letzten Teilstand des offenen Laufs. Die Artefakte dieses Laufs tragen deshalb 2.1. `dg-register` ändert das Feld `lauf` eines bestehenden Artefakts nicht ([Issue 117](https://github.com/seletz/passierschein/issues/117)). Der Designlauf hat `laeufe.yaml` nicht geändert. Die Seite [Design](../index.md) nennt die Artefakte dieses Laufs getrennt von `0.3.0`.

Offene Fragen:

- Bekommt die Arbeit einen Teilstand 2.2 in Lauf 2, oder gehört sie in einen Lauf 3 nach dem Einfrieren von Lauf 2?
- Friert Lauf 2 nach dem Praxistest von `0.3.0` mit diesen Artefakten ein, obwohl sie nicht zu `0.3.0` gehören?
- Reicht die getrennte Liste auf der Seite [Design](../index.md), solange das Feld `lauf` 2.1 nennt?

**Quelle:** [Issue 183](https://github.com/seletz/passierschein/issues/183): „Nicht Teil von 0.3.0“; Commit zum Teilstand 2.1 ([Issue 117](https://github.com/seletz/passierschein/issues/117)).
