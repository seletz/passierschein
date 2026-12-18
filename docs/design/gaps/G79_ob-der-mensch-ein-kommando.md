---
render_macros: true
id: 'G79'
titel: 'Ob der Mensch ein Kommando für test und prod auf dem kleinen Bildschirm sicher prüft, ist nicht geprüft'
bereich: 'Freigabe'
lauf: '2.3'
stand: '2026-12-18'
order: 10
headless: true
type: Gap
kind: design
status: offen
redaktion:
  - {datum: '2026-12-18', issue: '#224'}
register:
  owner: Stefan
---
# G79 — Ob der Mensch ein Kommando für test und prod auf dem kleinen Bildschirm sicher prüft, ist nicht geprüft

{{ design_kopf(page) }}

{{ ref("D115") }} öffnet test und prod auf dem Gerät. Der Mensch gibt dort ein Kommando frei, nicht nur ein Zugangsdatum ({{ ref("D65") }}). Ein Kommando hat bis zu 256 Argumente und 16 KiB ({{ ref("D64") }}). Der Prototyp zeigt nur kurze Kommandos und kein prod.

Offene Fragen:

- Beginnt das Halten erst, wenn die Karte bis zum Ende gerollt ist? Vorschlag: ja für test und prod, nach einem Test am Gerät.
- Zeigt die App jedes Argument in einer eigenen Zeile? Vorschlag: ja.
- Gibt es eine Länge, ab der nur der Mac freigibt? Das schränkt {{ ref("D115") }} ein und braucht Stefan.
- Braucht prod eine längere Geste oder eine längere Wartezeit?

Beobachtung aus dem Bau der App ([Pull Request 228](https://github.com/seletz/passierschein/pull/228), Simulator iPhone, 2026-12-18): Die Karte zeigt ein Kommando für prod mit fünf Argumenten (längstes rund 200 Zeichen) und zwei Variablen.

| Schriftgröße | Länge der Karte bis zum letzten Häkchen |
|---|---|
| Standard | 1,9 Bildschirme |
| größte Stufe | 15,2 Bildschirme |

- Jedes Argument steht in einer eigenen Zeile. Nichts ist gekürzt.
- Die Umgebung steht bei test und prod auch fest über den Knöpfen, weil das Banner beim Rollen verschwindet.
- Die Häkchen stehen am Ende der Karte, und ein Kommando braucht jedes Häkchen. Der Mensch rollt deshalb vor dem Halten bis zu den Häkchen. Ob er dabei liest, zeigt der Simulator nicht.
- Ein Kommando an der Grenze von 16 KiB ist nicht gemessen.

**Quelle:** Bericht 83 „Prototyp der Geräte-App“ ([Pull Request 219](https://github.com/seletz/passierschein/pull/219)), Abschnitte „Vergleich“ und „Offene Punkte“; Frage A12.
