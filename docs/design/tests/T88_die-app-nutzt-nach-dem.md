---
render_macros: true
id: 'T88'
titel: 'Die App nutzt nach dem Hintergrund einen neuen Knoten und bricht ohne Verbindung ab'
bereich: 'Oberflächen'
lauf: '2.3'
stand: '2026-12-18'
order: 10
headless: true
status: aktiv
umsetzung: zu-bauen
beweist: [F38, D122]
---
# T88 — Die App nutzt nach dem Hintergrund einen neuen Knoten und bricht ohne Verbindung ab

{{ design_kopf(page) }}

**Form:** Swift-Test der App-Logik mit einem Fake des Knotens und einer Uhr des Tests.

**Schritte:**

1. Die App geht in den Hintergrund und kommt zurück.
2. Das Schließen des alten Knotens kehrt nicht zurück.
3. Der neue Knoten verbindet sich nicht.

**Erwartung:** 1 schließt den alten Knoten und startet einen neuen aus demselben Zustand. 2 startet den neuen Knoten trotzdem. 3 zeigt nach der Zeitgrenze „Keine Verbindung“ und keine alte Anfrage.

**Scheitert, wenn:** die App einen Knoten von vor dem Hintergrund nutzt oder ohne Ende wartet.

Belegt: {{ ref("F38") }}, {{ ref("D122") }}.
