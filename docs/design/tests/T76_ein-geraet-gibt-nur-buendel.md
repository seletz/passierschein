---
render_macros: true
id: 'T76'
titel: 'Ein Gerät gibt nur Bündel aus dev frei'
bereich: 'Grants und Auslieferung'
lauf: '2.3'
stand: '2026-12-18'
order: 15
headless: true
status: aktiv
umsetzung: teilweise
beweist: [F36, D115]
---
# T76 — Ein Gerät gibt nur Bündel aus dev frei

{{ design_kopf(page) }}

**Form:** Go-Test mit Fake-Backend, einem Gerät in Software (P-256-Schlüssel im Test) und einer Uhr des Tests. `WhoIs` ist eine Funktion des Tests.

**Schritte:**

1. Ein Bündel enthält nur `beispiel.app.k8s-dev`.
2. Ein Bündel enthält nur `beispiel.app.k8s-test`.
3. Ein Bündel enthält beide Vaults.
4. Das Gerät sendet eine selbst gebaute, signierte Entscheidung für das Bündel aus 2.
5. Die Konfiguration nennt für das Gerät eine unbekannte Umgebung.

**Erwartung:** 1 erscheint am Mac und auf dem Gerät. 2 und 3 erscheinen nur am Mac; es gibt keine Mitteilung. 4 endet mit einer Ablehnung. 5: Der Daemon startet nicht und nennt den Wert.

**Scheitert, wenn:** ein Zugangsdatum außerhalb von dev über ein Gerät freigegeben oder auf einem Gerät angezeigt wird.

Belegt: {{ ref("F36") }}, {{ ref("D115") }}.
