---
render_macros: true
id: 'T69'
titel: 'Eine Entscheidung mit verändertem Hash der Anzeige oder veränderten Bytes scheitert'
bereich: 'Freigabe'
lauf: '2.3'
stand: '2026-12-18'
order: 8
headless: true
status: aktiv
umsetzung: vorhanden
beweist: [F35, D107]
---
# T69 — Eine Entscheidung mit verändertem Hash der Anzeige oder veränderten Bytes scheitert

{{ design_kopf(page) }}

**Form:** Go-Test mit Fake-Backend, einem Gerät in Software (P-256-Schlüssel im Test) und einer Uhr des Tests. `WhoIs` ist eine Funktion des Tests.

**Schritte:**

1. Das Gerät signiert eine Bindung mit einem anderen Hash der Anzeige.
2. Der Test ändert nach der Signatur „Ablehnen“ in „Freigeben“.
3. Der Test kodiert eine gültige Bindung neu, mit anderer Reihenfolge der Felder.
4. Das Gerät sendet eine Bindung mit einem unbekannten Feld.

**Erwartung:** Jeder Schritt endet mit einer Ablehnung und ohne Grant. Die Anfrage wartet weiter. Das Audit-Log nennt den Grund.

**Scheitert, wenn:** der Daemon eine Entscheidung zu einer anderen Anzeige oder zu anderen Bytes annimmt.

Belegt: {{ ref("F35") }}, {{ ref("D107") }}.
