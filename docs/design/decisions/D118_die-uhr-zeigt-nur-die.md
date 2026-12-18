---
render_macros: true
id: 'D118'
titel: 'Die Uhr zeigt nur die Mitteilung und gibt nie frei'
bereich: 'Oberflächen'
lauf: '2.3'
stand: '2026-12-18'
order: 13
headless: true
status: gueltig
use_cases: [UC22]
beleg:
  notiz: zu bestätigen durch Stefan
  annahme: true
---
# D118 — Die Uhr zeigt nur die Mitteilung und gibt nie frei

{{ design_kopf(page) }}

**Entscheidung (Annahme):** Passierschein hat zuerst keine App für watchOS. Das System leitet die Mitteilung an die Uhr weiter (Frage A11). Stefan hat watchOS als Wunsch genannt, nicht als Pflicht.

**Optionen:**

| Stufe | Leistung | Bewertung |
|---|---|---|
| **U0 (Vorschlag)** | Die Uhr zeigt „Eine Anfrage wartet.“ | kein Code nötig |
| U1 | Die Uhr zeigt die Anfrage und lehnt ab. | eigene App; später nach Wunsch |
| U2 | Die Uhr gibt frei. | nicht vorgeschlagen |

**Begründung:** watchOS bietet keine Prüfung mit Biometrie. Eine Freigabe auf der Uhr hieße: Eine entsperrte Uhr am Handgelenk gibt frei. Das widerspricht {{ ref("D106") }}. Der Bildschirm zeigt lange Referenzen schlecht.

**Grenze:** Eine Ablehnung auf der Uhr (U1) braucht eine Signatur ({{ ref("D107") }}). U1 braucht deshalb eine eigene Aufnahme oder den Weg über das iPhone.

**Quelle:** Bericht „App für die Freigabe auf dem Gerät“ ([Pull Request 199](https://github.com/seletz/passierschein/pull/199)), Abschnitt „watchOS“.
