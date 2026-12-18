---
render_macros: true
id: 'D114'
titel: 'Mac und Gerät zeigen dieselbe Anfrage, und die erste gültige Entscheidung gilt'
bereich: 'Freigabe'
lauf: '2.3'
stand: '2026-12-18'
order: 18
headless: true
status: gueltig
use_cases: [UC22, UC23]
beleg:
  notiz: zu bestätigen durch Stefan
  annahme: true
---
# D114 — Mac und Gerät zeigen dieselbe Anfrage, und die erste gültige Entscheidung gilt

{{ design_kopf(page) }}

**Entscheidung (Annahme):** Der Daemon bietet eine Freigabeanfrage am Mac und auf jedem aufgenommenen Gerät an. Die erste gültige Entscheidung gilt, ob Freigabe oder Ablehnung.

- Der Daemon nimmt die Entscheidung in einem Schritt an. Zwei Entscheidungen zur gleichen Zeit ergeben nie zwei Grants.
- Danach schließt der Daemon das Popup am Mac, auch wenn Touch ID gerade wartet.
- Jeder offene Einmalwert der Anfrage wird ungültig. Eine spätere Entscheidung endet mit „Schon entschieden“.
- Die App zeigt den Ausgang, wenn sie offen ist. Eine sichtbare Mitteilung kann stehen bleiben ({{ ref("G65") }}).

**Verhältnis zu {{ ref("D30") }}:** Die Entscheidung ergänzt {{ ref("D30") }}. Es bleibt eine Freigabeanfrage zur gleichen Zeit; sie hat nur mehrere Anzeigen.

**Option:** Das Gerät übernimmt, und das Popup am Mac verschwindet mit der Mitteilung. Nachteil: Der Mensch am Mac verliert die Anfrage.

**Quelle:** Bericht [Freigabe auf einem eigenen Gerät](../../explanation/spikes/80-freigabe-auf-einem-geraet.md), Abschnitt „Wie der Daemon prüft“; Bericht „App für die Freigabe auf dem Gerät“ ([Pull Request 199](https://github.com/seletz/passierschein/pull/199)), Abschnitt „Was sich im Design ändert“.
