---
render_macros: true
id: 'G69'
titel: 'Wie der Daemon einen gesperrten Mac erkennt und was der Schlaf mit einer offenen Anfrage macht, ist offen'
bereich: 'Betrieb und Release'
lauf: '2.3'
stand: '2026-12-18'
order: 8
headless: true
type: Gap
kind: design
status: offen
register:
  owner: Stefan
---
# G69 — Wie der Daemon einen gesperrten Mac erkennt und was der Schlaf mit einer offenen Anfrage macht, ist offen

{{ design_kopf(page) }}

{{ ref("D112") }} braucht den Zustand „gesperrt“. {{ ref("UC25") }} beschreibt den Schlaf. Beides hat kein Spike gemessen.

Offene Fragen:

- Erkennt der Daemon die Sperre ohne cgo, oder meldet die Freigabe-App sie?
- Arbeitet die Freigabe-App bei gesperrtem Bildschirm, und schließt sie sich von außen?
- Laufen Daemon, Knoten und Anfragen aus einer VM bei gesperrtem Bildschirm weiter?
- Hält der Daemon den Mac wach, solange eine Anfrage wartet? Vorschlag: ja, höchstens bis zur Frist.
- Hält der Betrieb am Netzteil den Mac dauerhaft wach? Das ist eine Einstellung von Stefan, keine Aufgabe von `a38`.
- Wie lange braucht der Knoten der Freigabe nach dem Aufwachen ({{ ref("G55") }})?

**Quelle:** Bericht [Freigabe auf einem eigenen Gerät](../../explanation/spikes/80-freigabe-auf-einem-geraet.md), Abschnitt „Was ungelöst bleibt, wenn der Mac schläft“; Bericht „App für die Freigabe auf dem Gerät“ ([Pull Request 199](https://github.com/seletz/passierschein/pull/199)), Offene Punkte.
