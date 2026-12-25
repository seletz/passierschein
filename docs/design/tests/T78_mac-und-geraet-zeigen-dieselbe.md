---
render_macros: true
id: 'T78'
titel: 'Mac und Gerät zeigen dieselbe Anfrage, und nur die erste gültige Entscheidung zählt'
bereich: 'Freigabe'
lauf: '2.3'
stand: '2026-12-18'
order: 13
headless: true
status: aktiv
umsetzung: vorhanden
beweist: [F36, D114]
---
# T78 — Mac und Gerät zeigen dieselbe Anfrage, und nur die erste gültige Entscheidung zählt

{{ design_kopf(page) }}

**Form:** Go-Test mit Fake-Backend, einem Gerät in Software (P-256-Schlüssel im Test) und einer Uhr des Tests. `WhoIs` ist eine Funktion des Tests. Die Freigabe-App ist ein Fake, der ein Ende von außen meldet.

**Schritte:**

1. Das Gerät gibt frei, während das Popup offen ist.
2. Der Mac lehnt ab. Danach sendet das Gerät eine gültige Freigabe.
3. Mac und Gerät entscheiden im selben Moment.
4. Zwei Geräte entscheiden nacheinander verschieden.

**Erwartung:** 1 schließt das Popup. 2 bleibt abgelehnt; das Gerät erhält „Schon entschieden“. 3 ergibt genau eine Entscheidung und höchstens einen Grant. 4 folgt dem ersten Gerät.

**Scheitert, wenn:** zwei Entscheidungen zu einer Anfrage im Audit-Log stehen, oder eine späte Freigabe eine Ablehnung aufhebt.

Belegt: {{ ref("F36") }}, {{ ref("D114") }}.
