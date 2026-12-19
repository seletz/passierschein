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
  wer: Stefan
  datum: '2026-12-18'
---
# D103 — Die Freigabe läuft auch in der App auf iOS und iPadOS, der Daemon bleibt auf macOS

{{ design_kopf(page) }}

**Entscheidung:** Passierschein hat drei Zielplattformen mit festen Rollen:

| Plattform | Rolle |
|---|---|
| macOS | Daemon und Freigabe-App am Mac |
| iOS und iPadOS | nur die App für die Freigabe auf dem Gerät |
| Linux | nur der Client `a38 mcp` |

**Verhältnis zu {{ ref("D53") }}:** Die Entscheidung öffnet {{ ref("D53") }} in genau einem Punkt: Die Freigabe läuft auch in der App auf dem Gerät. Der Rest von {{ ref("D53") }} gilt weiter. Der Daemon läuft nur auf macOS. Linux startet `a38 serve` nur mit dem Fake-Backend.

**Grenze:** Diese Entscheidung sagt nichts über einen Daemon unter Linux. Das prüft ein eigener Spike ({{ ref("G70") }}).

**Quelle:** Bericht „App für die Freigabe auf dem Gerät“ ([Pull Request 199](https://github.com/seletz/passierschein/pull/199)), Abschnitt „Was sich im Design ändert“. Antwort von Stefan am 2026-12-18 auf der Entscheidungsseite, Frage A2.
