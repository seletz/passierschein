---
render_macros: true
id: 'D109'
titel: 'Mit dem echten Backend entscheidet nur die Freigabe-App oder ein am Mac bestätigtes Gerät'
bereich: 'Freigabe'
lauf: '2.3'
stand: '2026-12-18'
order: 13
headless: true
status: gueltig
use_cases: [UC22, UC21, UC10]
beleg:
  notiz: zu bestätigen durch Stefan
  annahme: true
---
# D109 — Mit dem echten Backend entscheidet nur die Freigabe-App oder ein am Mac bestätigtes Gerät

{{ design_kopf(page) }}

**Entscheidung (Annahme):** Mit einem echten Backend gibt es genau zwei Quellen einer Entscheidung:

1. die Freigabe-App am Mac (`--ui app`),
2. ein aufgenommenes und am Mac bestätigtes Gerät, zusätzlich zu `--ui app`.

- Der Daemon startet mit einem echten Backend weiter nur mit `--ui app`. Das Gerät ersetzt die Freigabe-App nicht.
- Eine Aufnahme ohne Touch ID, etwa für Tests mit einem Gerät in Software, gibt es nur mit dem Fake-Backend.
- Ein Gerät aus einer solchen Aufnahme gilt mit einem echten Backend nicht. Der Daemon startet dann nicht und nennt den Eintrag.

**Diese Entscheidung würde {{ ref("D40") }} ersetzen.** {{ ref("D40") }} bleibt gültig, bis Stefan die Ersetzung bestätigt. Die Werte von `--ui` und der Abbruch beim Start bleiben.

**Option:** {{ ref("D40") }} bleibt, und diese Entscheidung ergänzt sie nur. Der Inhalt ist derselbe.

**Begründung:** Eine gefälschte Aufnahme wäre sonst eine gefälschte Freigabe auf einem Umweg.

**Quelle:** Bericht [Freigabe auf einem eigenen Gerät](../../explanation/spikes/80-freigabe-auf-einem-geraet.md) und Bericht „App für die Freigabe auf dem Gerät“ ([Pull Request 199](https://github.com/seletz/passierschein/pull/199)), jeweils Abschnitt zu den Entscheidungen, die sich ändern.
