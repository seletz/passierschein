---
render_macros: true
id: 'F33'
titel: 'Knoten der Freigabe im Daemon mit eigenem Listener'
bereich: 'Grenzen und Identität'
lauf: '2.3'
stand: '2026-12-18'
order: 5
headless: true
status: aktiv
stufe: 6
umsetzung: vorhanden
implementiert: [D99, D105, D101]
use_cases: [UC22, UC25]
---
# F33 — Knoten der Freigabe im Daemon mit eigenem Listener

{{ design_kopf(page) }}

Der Daemon startet einen eigenen `tsnet`-Knoten für die Freigabe, wenn die Konfiguration ihn nennt. Beitritt und Zustand nutzen den Code der Welten. Der Listener bedient Aufnahme, Abholen und Entscheidung. Er prüft jede Verbindung mit `WhoIs` gegen die Liste der Geräte. Ein Admin-Befehl, eine Nachricht des Agent-Protokolls und jeder unbekannte Knoten enden mit einer Ablehnung.

Setzt auf: Knoten je Welt ({{ ref("F27") }}), Prüfung von Knoten ({{ ref("F28") }}).

Setzt um: {{ ref("D99") }}, {{ ref("D105") }}, {{ ref("D101") }}.
