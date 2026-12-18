---
render_macros: true
id: 'T58'
titel: 'Eine Welt erreicht nur die Umgebungen, die ihre Konfiguration erlaubt'
bereich: 'Grants und Auslieferung'
lauf: '2.2'
stand: '2026-12-18'
order: 14
headless: true
status: aktiv
umsetzung: vorhanden
beweist: [F30, D88]
redaktion:
  - {datum: '2026-12-18', issue: '#183'}
---
# T58 — Eine Welt erreicht nur die Umgebungen, die ihre Konfiguration erlaubt

{{ design_kopf(page) }}

**Form:** Tabellengetriebener Go-Test im Broker mit Fake-Backend und einer aufgenommenen VM. Die Vaults `beispiel.app.k8s-dev`, `beispiel.app.k8s-test` und `beispiel.app.k8s-prod` haben die Umgebungen dev, test und prod.

**Schritte:**

1. Die Welt nennt keine Umgebung. Die VM fragt je eine Referenz aus dev, test und prod an.
2. Die Welt nennt test; `environments.test.binding` ist `program`. Die VM startet zwei Kommandos mit demselben Programm und anderen Argumenten.
3. Die Welt nennt prod; `environments.prod.delivery` ist leer.
4. Die Welt nennt dev und test. Eine Anfrage nennt eine Referenz aus dev und eine aus prod.
5. Eine lokale Anfrage über den Unix-Socket fragt test an.

**Erwartung:** 1: dev erreicht die Freigabeanfrage; test und prod enden mit `not_allowed` ohne Freigabeanfrage. 2: Der Grant hat die Bindung `command`; das zweite Kommando braucht eine neue Freigabe. 3: `not_allowed`. 4: Die ganze Anfrage endet mit `not_allowed`. 5: Die Grenze der Welten gilt nicht; es gelten die Regeln von {{ ref("D62") }}.

**Scheitert, wenn:** eine Welt eine Umgebung erreicht, die sie nicht nennt.

Belegt: {{ ref("F30") }}, {{ ref("D88") }}.
