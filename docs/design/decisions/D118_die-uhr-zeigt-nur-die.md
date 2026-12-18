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
  wer: Stefan
  datum: '2026-12-18'
---
# D118 — Die Uhr zeigt nur die Mitteilung und gibt nie frei

{{ design_kopf(page) }}

**Entscheidung:** Die Uhr zeigt nur die Mitteilung des Telefons (Stufe U0). Passierschein hat keine App für watchOS. Das System leitet die Mitteilung weiter.

- Die Uhr zeigt denselben Text wie das Telefon, also auch Zahl und Welt oder Projekt ({{ ref("D111") }}).

**Begründung:** watchOS bietet keine Prüfung mit Biometrie. Eine Freigabe auf der Uhr hieße: Eine entsperrte Uhr am Handgelenk gibt frei. Das widerspricht {{ ref("D106") }}. Der Bildschirm zeigt lange Referenzen schlecht.

**Verworfen:** Anzeige und Ablehnung auf der Uhr (U1): Eine Ablehnung braucht eine Signatur ({{ ref("D123") }}) und damit eine eigene Aufnahme oder den Weg über das iPhone. Freigabe auf der Uhr (U2).

**Quelle:** Bericht „App für die Freigabe auf dem Gerät“ ([Pull Request 199](https://github.com/seletz/passierschein/pull/199)), Abschnitt „watchOS“. Antwort von Stefan am 2026-12-18 auf der Entscheidungsseite, Frage A11.
