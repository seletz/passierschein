---
render_macros: true
id: 'D129'
titel: 'Die App zeigt eine Anfrage auf einer einzigen Karte in der Reihenfolge der App am Mac'
bereich: 'Freigabe'
lauf: '2.3'
stand: '2026-12-18'
order: 20
headless: true
status: gueltig
use_cases: [UC22, UC23]
beleg:
  notiz: zu bestätigen durch Stefan
  annahme: true
---
# D129 — Die App zeigt eine Anfrage auf einer einzigen Karte in der Reihenfolge der App am Mac

{{ design_kopf(page) }}

**Entscheidung (Annahme):** Der Bildschirm der Freigabe folgt Vorlage A aus dem Prototyp: eine Karte zum Rollen.

- Oben stehen die geprüften Fakten, darunter die Angaben des Agents. Farbe, Rahmen und Text trennen beide ({{ ref("D4") }}).
- Das Kommando steht ungekürzt auf der Karte ({{ ref("D65") }}).
- Die Häkchen stehen am Ende der Karte. Kein Häkchen ist gesetzt.
- Ein Kommando braucht ein Häkchen für jede Variable.
- Ablehnen ist immer möglich.

**Optionen:**

| Option | Vorteil | Nachteil |
|---|---|---|
| **A: Karte (Vorschlag)** | Aufbau wie am Mac. Fakten, Kommando und Angaben stehen auf derselben Seite. | Auf dem iPhone liegt beim Kommando ein Teil unter dem Rand. Wer schnell rollt, liest nicht. |
| B: Übersicht mit Blatt | Am schnellsten erfasst. | Die Übersicht kürzt das Kommando; das widerspricht {{ ref("D65") }}. Ein geöffnetes Blatt ist kein gelesenes Blatt. |
| C: drei Schritte | Jede Seite ist kurz. | Beim Entscheiden ist das Kommando nicht mehr sichtbar. „Weiter“ wird zur Gewohnheit ({{ ref("RI3") }}). Mehr Schritte kosten Zeit aus der Frist. |

**Begründung:** Der Mensch entscheidet mit allen Fakten vor Augen. Am Mac und auf dem Gerät gilt dieselbe Regel zum Lesen.

**Offen:** Der Prototyp zeigt keine Anfrage mit vielen Zugangsdaten und keine Abweichung von einem Grant. Große Schrift und VoiceOver sind nicht geprüft. Ein langes Argument bricht am Bindestrich um; die App sollte Argumente einzeln zeigen.

**Quelle:** Bericht 83 „Prototyp der Geräte-App“ ([Pull Request 219](https://github.com/seletz/passierschein/pull/219)), Abschnitte „Gemeinsame Regeln der Vorlagen“ und „Wahl 1“.
