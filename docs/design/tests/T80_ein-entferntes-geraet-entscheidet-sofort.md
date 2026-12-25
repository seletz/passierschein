---
render_macros: true
id: 'T80'
titel: 'Ein entferntes Gerät entscheidet sofort nichts mehr, und seine Grants enden'
bereich: 'Grants und Auslieferung'
lauf: '2.3'
stand: '2026-12-18'
order: 16
headless: true
status: aktiv
umsetzung: vorhanden
beweist: [F34, D120]
---
# T80 — Ein entferntes Gerät entscheidet sofort nichts mehr, und seine Grants enden

{{ design_kopf(page) }}

**Form:** Go-Test mit Fake-Backend, einem Gerät in Software (P-256-Schlüssel im Test) und einer Uhr des Tests. `WhoIs` ist eine Funktion des Tests.

**Schritte:**

1. Gerät A gibt ein Bündel frei, der Mac ein anderes.
2. Das Gerät A holt eine weitere Anfrage ab.
3. Der Test entfernt Gerät A über den Admin-Socket.
4. Gerät A sendet die signierte Entscheidung zur Anfrage aus 2.
5. Eine neue Anfrage kommt an.

**Erwartung:** 3 beendet nur den Grant von Gerät A. 4 endet mit einer Ablehnung. 5 sendet keine Mitteilung an Gerät A. Nichts davon braucht einen Neustart. Die früheren Entscheidungen im Audit-Log nennen Gerät A weiter.

**Scheitert, wenn:** ein entferntes Gerät noch eine Anfrage sieht oder entscheidet.

Belegt: {{ ref("F34") }}, {{ ref("D120") }}.
