---
render_macros: true
id: 'F28'
titel: 'Prüfung von Welt und Knoten je Verbindung über das Tailnet'
bereich: 'Grenzen und Identität'
lauf: '2.2'
stand: '2026-12-18'
order: 4
headless: true
status: aktiv
stufe: 5
umsetzung: vorhanden
implementiert: [D82, D83, D84, D85]
use_cases: [UC17, UC20]
redaktion:
  - {datum: '2026-12-18', issue: '#183'}
---
# F28 — Prüfung von Welt und Knoten je Verbindung über das Tailnet

{{ design_kopf(page) }}

Der Listener jeder Welt nimmt Verbindungen an und prüft sie, bevor der Daemon eine Nachricht liest: `WhoIs`, Tag der VMs, kein Sharer, Paar aus Welt und Knoten-ID in der Zuordnung. Die Welt ist der annehmende Knoten. Der Listener spricht nur das Agent-Protokoll über TCP und hat keinen Handler für Admin-Befehle. Eine Ablehnung endet ohne Freigabeanfrage mit einem stabilen Code; das Feature legt den Code und seine Meldung fest ({{ ref("UC20") }}). Der Daemon vergibt je Verbindung die Kennung der Sitzung und nimmt Projekt und Namen der VM aus der Zuordnung.

Setzt auf: Knoten je Welt ({{ ref("F27") }}), Agent-Socket und Sitzungen ({{ ref("F1") }}), Policy ({{ ref("F3") }}).

Setzt um: {{ ref("D82") }}, {{ ref("D83") }}, {{ ref("D84") }}, {{ ref("D85") }}.
