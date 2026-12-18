---
render_macros: true
id: 'D112'
titel: 'Der Daemon sendet die Mitteilung sofort bei gesperrtem Mac, sonst nach 20 Sekunden ohne Antwort'
bereich: 'Freigabe'
lauf: '2.3'
stand: '2026-12-18'
order: 16
headless: true
status: gueltig
use_cases: [UC22]
beleg:
  wer: Stefan
  datum: '2026-12-18'
---
# D112 — Der Daemon sendet die Mitteilung sofort bei gesperrtem Mac, sonst nach 20 Sekunden ohne Antwort

{{ design_kopf(page) }}

**Entscheidung:** Bei gesperrtem Mac sendet der Daemon die Mitteilung sofort. Sonst sendet er sie nach einer Wartezeit ohne Antwort am Mac.

| Zustand des Mac | Zeitpunkt |
|---|---|
| gesperrt | sofort |
| entsperrt | 20 Sekunden nach dem Popup, wenn noch keine Entscheidung vorliegt |

**Wartezeit:** Die 20 Sekunden sind der Startwert aus dem Vorschlag, kein Messwert. Der erste Test mit einem Gerät legt den Wert fest ({{ ref("T84") }}).

**Einzelheiten (Annahme, zu bestätigen durch Stefan):**

- Der Daemon sendet höchstens eine Mitteilung je Bündel und Gerät. Jedes aufgenommene Gerät erhält sie.
- Die Mitteilung gilt bis zur Frist der Anfrage. Danach verwirft der Push-Dienst sie.
- Kann der Daemon den Zustand nicht bestimmen, behandelt er den Mac als entsperrt.
- Wartet ein Bündel noch in der Warteschlange ({{ ref("D30") }}), löst es keine Mitteilung aus. Der Daemon sendet erst, wenn das Bündel an der Reihe ist.

**Verworfen:** Immer sofort: Das Gerät meldet sich auch, wenn der Mensch am Mac sitzt. Nur bei gesperrtem Mac: Der Hinweis fehlt, wenn der Mensch den Mac offen verlässt.

**Offen:** Wie der Daemon die Sperre erkennt ({{ ref("G69") }}).

**Quelle:** Bericht „App für die Freigabe auf dem Gerät“ ([Pull Request 199](https://github.com/seletz/passierschein/pull/199)), Entscheidungen für den Eigentümer. Antwort von Stefan am 2026-12-18 auf der Entscheidungsseite, Frage A6.
