---
render_macros: true
id: 'T77'
titel: 'Der Listener der Freigabe kennt weder Admin-Befehle noch das Agent-Protokoll'
bereich: 'Grenzen und Identität'
lauf: '2.3'
stand: '2026-12-18'
order: 11
headless: true
status: aktiv
umsetzung: vorhanden
beweist: [F33, D105, D99]
---
# T77 — Der Listener der Freigabe kennt weder Admin-Befehle noch das Agent-Protokoll

{{ design_kopf(page) }}

**Form:** Go-Test mit Testserver des Tailnets im Testprozess, zwei Welten und einem eigenen Tailnet für die Freigabe.

**Schritte:**

1. Ein bestätigtes Gerät sendet den Befehl zum Auflisten aller Grants.
2. Ein bestätigtes Gerät sendet `request_credentials`.
3. Ein bestätigtes Gerät versucht, ein anderes Gerät aufzunehmen oder zu entfernen.
4. Eine VM aus `welt-a` sucht den Listener der Freigabe über den Knoten ihrer Welt.
5. Anfragen aus `welt-a` und `welt-b` warten nacheinander. Das Gerät entscheidet beide.
6. Die Konfiguration nennt keinen Knoten der Freigabe.

**Erwartung:** 1 bis 3 enden mit einer Ablehnung. 4 erreicht nichts. 5 gelingt über einen Knoten. 6 startet keinen Knoten der Freigabe.

**Scheitert, wenn:** das Gerät mehr kann als abholen und entscheiden, oder eine VM den Listener erreicht.

Belegt: {{ ref("F33") }}, {{ ref("D105") }}, {{ ref("D99") }}.
