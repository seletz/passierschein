---
render_macros: true
id: 'T76'
titel: 'Ein Gerät gibt Bündel aus jeder Umgebung frei, nach den Regeln der Umgebung'
bereich: 'Grants und Auslieferung'
lauf: '2.3'
stand: '2026-12-18'
order: 15
headless: true
status: aktiv
umsetzung: vorhanden
beweist: [F36, D115, D136]
---
# T76 — Ein Gerät gibt Bündel aus jeder Umgebung frei, nach den Regeln der Umgebung

{{ design_kopf(page) }}

**Form:** Go-Test mit Fake-Backend, einem Gerät in Software (P-256-Schlüssel im Test) und einer Uhr des Tests. `WhoIs` ist eine Funktion des Tests.

**Schritte:**

1. Ein Bündel enthält nur `beispiel.app.k8s-dev`. Das Gerät gibt es frei.
2. Ein Kommando braucht `beispiel.app.k8s-test`. Das Gerät gibt es frei.
3. Die Konfiguration schaltet prod ein. Ein Kommando braucht `beispiel.app.k8s-prod`. Das Gerät gibt es frei. Der Agent sendet dasselbe Kommando erneut.
4. Das Gerät signiert für das Kommando aus 3 eine Laufzeit von 30 Minuten.
5. prod ist nicht eingeschaltet. Ein Kommando braucht `beispiel.app.k8s-prod`.
6. Ein Kommando braucht dev und prod zugleich.
7. Ein Kommando aus einer Welt ohne test braucht `beispiel.app.k8s-test`.
8. `request_credentials` fragt nach `beispiel.app.k8s-test`.

**Erwartung:** 1 vergibt einen Grant wie am Mac. 2 vergibt einen Grant mit der Bindung und Laufzeit von test. 3 liefert einmal aus; das zweite Kommando braucht eine neue Freigabe. 4 endet ohne Grant. 5 und 7 enden mit `not_allowed`, 8 mit `exec_required`; kein Gerät sieht eine Anfrage oder Mitteilung. 6 folgt den Regeln von prod. Die Anzeige nennt in 2, 3 und 6 Umgebung und ganzes Kommando.

**Scheitert, wenn:** ein Gerät eine Regel der Umgebung lockert, oder eine Freigabe für prod mehr als ein Kommando trägt.

Belegt: {{ ref("F36") }}, {{ ref("D115") }}, {{ ref("D136") }}.
