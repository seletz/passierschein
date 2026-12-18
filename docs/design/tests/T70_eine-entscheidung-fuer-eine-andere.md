---
render_macros: true
id: 'T70'
titel: 'Eine Entscheidung für eine andere Anfrage scheitert'
bereich: 'Freigabe'
lauf: '2.3'
stand: '2026-12-18'
order: 9
headless: true
status: aktiv
umsetzung: vorhanden
beweist: [F35, D107]
---
# T70 — Eine Entscheidung für eine andere Anfrage scheitert

{{ design_kopf(page) }}

**Form:** Go-Test mit Fake-Backend, einem Gerät in Software (P-256-Schlüssel im Test) und einer Uhr des Tests. `WhoIs` ist eine Funktion des Tests.

**Schritte:**

1. Das Gerät signiert eine Freigabe für die Anfrage `req-1`. Der Test reicht sie für `req-2` ein.
2. Das Gerät signiert eine Bindung, die `req-2` mit dem Einmalwert von `req-1` nennt.

**Erwartung:** Beide Schritte enden mit einer Ablehnung. Weder `req-1` noch `req-2` erhält einen Grant.

**Scheitert, wenn:** eine Entscheidung eine andere Anfrage freigibt oder ablehnt.

Belegt: {{ ref("F35") }}, {{ ref("D107") }}.
