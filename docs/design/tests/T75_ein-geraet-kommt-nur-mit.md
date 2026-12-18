---
render_macros: true
id: 'T75'
titel: 'Ein Gerät kommt nur mit Touch ID am Mac und gültigem Einmalcode in die Liste'
bereich: 'Grenzen und Identität'
lauf: '2.3'
stand: '2026-12-18'
order: 10
headless: true
status: aktiv
umsetzung: vorhanden
beweist: [F34, D108, D128]
---
# T75 — Ein Gerät kommt nur mit Touch ID am Mac und gültigem Einmalcode in die Liste

{{ design_kopf(page) }}

**Form:** Go-Test mit Fake-Backend, einem Gerät in Software (P-256-Schlüssel im Test) und einer Uhr des Tests. `WhoIs` ist eine Funktion des Tests. Ein Aufruf einer Funktion steht für Touch ID. Kein Test löst einen echten Dialog aus.

**Schritte:**

1. Der Test startet die Aufnahme über den Admin-Socket ohne Touch ID.
2. Ein Gerät meldet sich ohne offenes Fenster.
3. Ein Gerät sendet einen HMAC mit falschem Code und danach einen mit dem richtigen Code.
4. Ein Gerät sendet die gültige Nachricht zweimal.
5. Ein Gerät sendet die gültige Nachricht nach fünf Minuten.
6. Ein Gerät ist eingetragen. Der Test bestätigt es ohne Touch ID.
7. Ein Gerät durchläuft die vollständige Aufnahme.
8. Der Test ersetzt in der gültigen Nachricht je einen der beiden Schlüssel durch einen eigenen.
9. Ein Gerät sendet zweimal denselben Schlüssel.
10. Der Test sucht den Einmalcode in jeder Nachricht des Geräts.

**Erwartung:** 1 öffnet kein Fenster. 2 bis 5 tragen kein weiteres Gerät ein; der falsche HMAC schließt das Fenster. 6 lässt das Gerät unbestätigt. 7 bestätigt das Gerät mit Name und Fingerabdruck. 8 und 9 tragen kein Gerät ein. 10 findet den Code nicht.

**Scheitert, wenn:** ein Gerät ohne zweimal Touch ID am Mac eine Entscheidung treffen kann, oder ein untergeschobener Schlüssel in die Liste kommt.

Belegt: {{ ref("F34") }}, {{ ref("D108") }}, {{ ref("D128") }}.
