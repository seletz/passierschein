---
render_macros: true
id: 'T79'
titel: 'Eine Ablehnung auf dem Gerät braucht eine gültige Signatur und liefert nichts aus'
bereich: 'Freigabe'
lauf: '2.3'
stand: '2026-12-18'
order: 14
headless: true
status: aktiv
umsetzung: vorhanden
beweist: [F35, D107, D123]
---
# T79 — Eine Ablehnung auf dem Gerät braucht eine gültige Signatur und liefert nichts aus

{{ design_kopf(page) }}

**Form:** Go-Test mit Fake-Backend, einem Gerät in Software (P-256-Schlüssel im Test) und einer Uhr des Tests. `WhoIs` ist eine Funktion des Tests.

**Schritte:**

1. Das Gerät signiert eine Ablehnung mit dem Schlüssel ohne Biometrie, sofort nach dem Abholen.
2. Ein Gerät sendet eine Ablehnung ohne Signatur.
3. Das Gerät holt die Anfrage ab und trennt die Verbindung.
4. Der Test reicht die Signatur vom Abholen als Ablehnung ein.

**Erwartung:** 1 endet für den Agent mit `denied`; das Backend liest keinen Wert. 2 ändert nichts; die Anfrage wartet. 3 ist keine Entscheidung; die Anfrage läuft zur Frist ab. 4 endet mit einer Ablehnung der Nachricht; die Anfrage wartet.

**Scheitert, wenn:** eine Ablehnung ohne Signatur die Anfrage beendet, oder eine Ablehnung einen Wert ausliefert.

Belegt: {{ ref("F35") }}, {{ ref("D107") }}, {{ ref("D123") }}.
