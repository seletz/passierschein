---
render_macros: true
id: 'T68'
titel: 'Eine wiederholte Entscheidung eines Geräts scheitert'
bereich: 'Freigabe'
lauf: '2.3'
stand: '2026-12-18'
order: 7
headless: true
status: aktiv
umsetzung: vorhanden
beweist: [F35, D107]
---
# T68 — Eine wiederholte Entscheidung eines Geräts scheitert

{{ design_kopf(page) }}

**Form:** Go-Test mit Fake-Backend, einem Gerät in Software (P-256-Schlüssel im Test) und einer Uhr des Tests. `WhoIs` ist eine Funktion des Tests.

**Schritte:**

1. Das Gerät sendet eine gültige Freigabe.
2. Der Test sendet dieselben Bytes ein zweites Mal.
3. Der Test sendet dieselbe Bindung mit der zweiten gültigen Form der ECDSA-Signatur.
4. Der Test sendet die Bytes aus 1, während eine neue Anfrage mit denselben Referenzen wartet.
5. Das Gerät sendet zuerst eine ungültige und dann eine gültige Signatur für einen neuen Einmalwert.

**Erwartung:** 1 gibt frei. 2, 3 und 4 enden mit einer Ablehnung und ohne Grant. 5: Die ungültige Signatur verbraucht den Einmalwert nicht; die gültige Entscheidung gilt.

**Scheitert, wenn:** eine Wiederholung einen Grant ergibt, oder der Daemon die Wiederholung nur an den Bytes der Signatur erkennt.

Belegt: {{ ref("F35") }}, {{ ref("D107") }}.
