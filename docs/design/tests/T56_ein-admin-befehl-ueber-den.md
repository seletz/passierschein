---
render_macros: true
id: 'T56'
titel: 'Ein Admin-Befehl über den Listener einer Welt endet mit invalid_request'
bereich: 'Grenzen und Identität'
lauf: '2.2'
stand: '2026-12-18'
order: 8
headless: true
status: aktiv
umsetzung: teilweise
beweist: [F28, D85]
redaktion:
  - {datum: '2026-12-18', issue: '#183'}
---
# T56 — Ein Admin-Befehl über den Listener einer Welt endet mit invalid_request

{{ design_kopf(page) }}

**Form:** Go-Test mit Testserver im Testprozess und einer aufgenommenen VM.

**Schritte:**

1. Die VM sendet über den Knoten der Welt jeden Admin-Befehl: Liste der Grants, Widerruf, Liste der offenen Aufnahmen, Bestätigung einer Aufnahme.
2. Der Test bindet auf dem Mac einen Listener des Betriebssystems an den Port der Welt.

**Erwartung:** 1 endet je Befehl mit `invalid_request`. Kein Grant ändert sich, und keine Aufnahme wird bestätigt. 2 gelingt; der Knoten belegt keinen Port des Betriebssystems.

**Scheitert, wenn:** ein Admin-Befehl über das Tailnet wirkt.

Belegt: {{ ref("F28") }}, {{ ref("D85") }}.
