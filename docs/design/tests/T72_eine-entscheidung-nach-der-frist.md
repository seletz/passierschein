---
render_macros: true
id: 'T72'
titel: 'Eine Entscheidung nach der Frist oder vor der Mindestzeit scheitert'
bereich: 'Freigabe'
lauf: '2.3'
stand: '2026-12-18'
order: 10
headless: true
status: aktiv
umsetzung: vorhanden
beweist: [F36, F35, D113, D106]
---
# T72 — Eine Entscheidung nach der Frist oder vor der Mindestzeit scheitert

{{ design_kopf(page) }}

**Form:** Go-Test mit Fake-Backend, einem Gerät in Software (P-256-Schlüssel im Test) und einer Uhr des Tests. `WhoIs` ist eine Funktion des Tests.

**Schritte:**

1. Das Gerät sendet eine gültig signierte Freigabe 1,4 Sekunden nach dem Abholen.
2. Das Gerät entscheidet eine Sekunde nach der Frist.
3. Das Gerät nennt in der Bindung einen späteren Ablauf als der Daemon.
4. Die Uhr des Tests springt während einer offenen Anfrage über die Frist, wie nach einem Schlaf des Mac.
5. Der Test misst die Frist ohne Gerät, mit Gerät bei einem Bündel aus dev und mit Gerät bei einem Bündel aus test.

**Erwartung:** 1 bis 3 enden ohne Grant. Bei 2 und 4 erhält der Agent `timeout`. 5: zwei Minuten ohne Gerät, mit Gerät in beiden Umgebungen fünf Minuten. Bis die Bedingung aus {{ ref("D113") }} erfüllt ist, erwartet der Test auch mit Gerät zwei Minuten.

**Scheitert, wenn:** die Uhr oder eine Angabe des Geräts die Frist verlängert.

Belegt: {{ ref("F36") }}, {{ ref("F35") }}, {{ ref("D113") }}, {{ ref("D106") }}.
