---
render_macros: true
id: 'D103'
titel: 'Die Freigabe läuft auch in der App auf iOS und iPadOS, der Daemon bleibt auf macOS'
bereich: 'Betrieb und Release'
lauf: '2.3'
stand: '2026-12-18'
order: 14
headless: true
status: gueltig
use_cases: [UC22, UC25]
beleg:
  notiz: zu bestätigen durch Stefan
  annahme: true
---
# D103 — Die Freigabe läuft auch in der App auf iOS und iPadOS, der Daemon bleibt auf macOS

{{ design_kopf(page) }}

**Entscheidung (Annahme):** Passierschein hat drei Zielplattformen mit festen Rollen (Frage A2):

| Plattform | Rolle |
|---|---|
| macOS | Daemon und Freigabe-App am Mac |
| iOS und iPadOS | nur die App für die Freigabe auf dem Gerät |
| Linux | nur der Client `a38 mcp` |

**Diese Entscheidung würde {{ ref("D53") }} ersetzen.** {{ ref("D53") }} legt Daemon und Freigabe-App auf macOS fest. {{ ref("D53") }} bleibt gültig, bis Stefan die Ersetzung bestätigt. Aus {{ ref("D53") }} gelten dann weiter: Der Daemon läuft nur auf macOS. Linux startet `a38 serve` nur mit dem Fake-Backend.

**Optionen:**

- **Ja, nur für die App (Vorschlag).**
- Nein: Dann bleibt nur die installierte Web-App, die der Daemon ausliefert ({{ ref("D102") }}).

**Grenze:** Diese Entscheidung sagt nichts über einen Daemon unter Linux. Das prüft ein eigener Spike ({{ ref("G70") }}).

**Quelle:** Bericht „App für die Freigabe auf dem Gerät“ ([Pull Request 199](https://github.com/seletz/passierschein/pull/199)), Abschnitt „Was sich im Design ändert“.
