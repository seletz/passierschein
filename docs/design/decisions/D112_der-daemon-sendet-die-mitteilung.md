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
  notiz: zu bestätigen durch Stefan
  annahme: true
---
# D112 — Der Daemon sendet die Mitteilung sofort bei gesperrtem Mac, sonst nach 20 Sekunden ohne Antwort

{{ design_kopf(page) }}

**Entscheidung (Annahme):** Der Daemon sendet höchstens eine Mitteilung je Bündel und Gerät (Frage A6).

| Zustand des Mac | Zeitpunkt |
|---|---|
| gesperrt | sofort |
| entsperrt | 20 Sekunden nach dem Popup, wenn noch keine Entscheidung vorliegt |

- Jedes aufgenommene Gerät erhält die Mitteilung.
- Die Mitteilung gilt bis zur Frist der Anfrage. Danach verwirft der Push-Dienst sie.
- Kann der Daemon den Zustand nicht bestimmen, behandelt er den Mac als entsperrt.
- Wartet ein Bündel noch in der Warteschlange ({{ ref("D30") }}), sendet der Daemon nichts. Er sendet erst, wenn das Bündel an der Reihe ist.

**Optionen:**

- **Gesperrt sofort, sonst nach 20 Sekunden (Vorschlag).**
- Immer sofort: einfach, aber das Gerät meldet sich auch, wenn der Mensch am Mac sitzt.
- Nur bei gesperrtem Mac: ruhig, aber ohne Hinweis, wenn der Mensch den Mac offen verlässt.

**Grenze:** Die 20 Sekunden sind nicht gemessen. Wie der Daemon die Sperre erkennt, ist offen ({{ ref("G69") }}).

**Quelle:** Bericht „App für die Freigabe auf dem Gerät“ ([Pull Request 199](https://github.com/seletz/passierschein/pull/199)), Entscheidungen für den Eigentümer.
