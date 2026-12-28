---
render_macros: true
id: 'D142'
titel: 'Die Geräte-App trägt das Motiv des Mac-Icons mit eigenem Hintergrund'
bereich: 'Oberflächen'
lauf: '2.3'
stand: '2026-12-28'
order: 15
headless: true
status: gueltig
use_cases: [UC21, UC22, UC23]
beleg:
  wer: Stefan
  datum: '2026-12-28'
  quelle: ['#228']
  notiz: Abnahme auf einem iPad, Build 457
---
# D142 — Die Geräte-App trägt das Motiv des Mac-Icons mit eigenem Hintergrund

{{ design_kopf(page) }}

**Entscheidung:** Die App für iPhone und iPad trägt das Motiv aus {{ ref("D69") }}: den stilisierten Reisepass. Der Hintergrund ist eigen. Er füllt das ganze Quadrat, ohne Schatten und ohne runde Ecken. Das Icon hat drei Varianten:

| Variante | Hintergrund |
|---|---|
| hell | sandfarben wie am Mac |
| dunkel | dunkelbraun |
| getönt | schwarz, das Bild in Graustufen |

Ein Programm im Repo zeichnet alle drei aus der Quelle des Mac-Icons (`app/Icon/render-icon.swift`). Eine Prüfung vergleicht die Bilder im Repo mit dieser Quelle.

{{ ref("D69") }} gilt unverändert für `Passierschein.app`.

**Begründung:** Dasselbe Motiv zeigt, dass beide Apps zusammengehören. iOS rundet die Ecken selbst und verlangt ein volles Quadrat; der abgerundete Hintergrund des Mac-Icons passt dort nicht. Eine gemeinsame Quelle hält beide Icons gleich. Stefan hat das Icon auf dem Home-Bildschirm eines iPads gesehen und am 2026-12-28 abgenommen (Build 457).

**Quelle:** Issue [#224](https://github.com/seletz/passierschein/issues/224), Bilder in [Pull Request 228](https://github.com/seletz/passierschein/pull/228); Abnahme am Gerät durch Stefan am 2026-12-28, übermittelt vom Koordinator.
