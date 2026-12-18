---
render_macros: true
id: 'T74'
titel: 'Der Daemon sendet höchstens eine Mitteilung je Bündel und Gerät, zum festgelegten Zeitpunkt'
bereich: 'Freigabe'
lauf: '2.3'
stand: '2026-12-18'
order: 12
headless: true
status: aktiv
umsetzung: vorhanden
beweist: [F37, D112]
---
# T74 — Der Daemon sendet höchstens eine Mitteilung je Bündel und Gerät, zum festgelegten Zeitpunkt

{{ design_kopf(page) }}

**Form:** Go-Test mit einer Uhr des Tests, einem Fake für den Zustand „gesperrt“ und dem Server aus {{ ref("T73") }}.

**Schritte:**

1. Der Mac ist gesperrt. Eine Anfrage kommt an.
2. Der Mac ist entsperrt. Der Mensch entscheidet nach 19 Sekunden am Mac.
3. Der Mac ist entsperrt. Niemand entscheidet.
4. Ein zweites Bündel wartet in der Warteschlange.
5. Der Zustand des Mac ist unbekannt.

**Erwartung:** 1 sendet sofort. 2 sendet nichts. 3 sendet einmal nach 20 Sekunden. 4 sendet für das zweite Bündel erst, wenn es an der Reihe ist. 5 verhält sich wie 3.

**Scheitert, wenn:** ein Bündel zwei Mitteilungen an ein Gerät auslöst, oder eine Mitteilung nach der Entscheidung abgeht.

Belegt: {{ ref("F37") }}, {{ ref("D112") }}.
