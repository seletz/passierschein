---
render_macros: true
id: 'T71'
titel: 'Ein fremdes, unbestätigtes oder falsches Gerät entscheidet nichts und sieht keine Anfrage'
bereich: 'Grenzen und Identität'
lauf: '2.3'
stand: '2026-12-18'
order: 9
headless: true
status: aktiv
umsetzung: teilweise
beweist: [F33, F35, D105, D107, D101]
---
# T71 — Ein fremdes, unbestätigtes oder falsches Gerät entscheidet nichts und sieht keine Anfrage

{{ design_kopf(page) }}

**Form:** Go-Test mit Fake-Backend, einem Gerät in Software (P-256-Schlüssel im Test) und einer Uhr des Tests. `WhoIs` ist eine Funktion des Tests. Ein zweiter Test nutzt einen Testserver des Tailnets im Testprozess.

**Schritte:**

1. Ein Knoten außerhalb der Liste holt eine Anfrage ab und sendet eine Entscheidung.
2. Der Knoten des Personal Assistant mit `tag:pa` tut dasselbe.
3. Ein geteilter Knoten tut dasselbe.
4. Ein eingetragenes, aber unbestätigtes Gerät sendet eine Entscheidung.
5. Das bestätigte Gerät B signiert mit dem Einmalwert des Geräts A.
6. Der Knoten des Geräts A sendet eine Entscheidung mit einem unbekannten Schlüssel.

**Erwartung:** 1 bis 3 enden vor jeder Anzeige mit einer Ablehnung. 4 bis 6 enden ohne Grant. Die Anfrage wartet in jedem Fall weiter.

**Scheitert, wenn:** ein anderes als das angesprochene, bestätigte Gerät die Anfrage sieht oder entscheidet.

Belegt: {{ ref("F33") }}, {{ ref("F35") }}, {{ ref("D105") }}, {{ ref("D107") }}, {{ ref("D101") }}.
