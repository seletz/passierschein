---
render_macros: true
id: 'F34'
titel: 'Aufnahme und Entfernen eines Geräts in Freigabe-App, Daemon und a38 tui'
bereich: 'Oberflächen'
lauf: '2.3'
stand: '2026-12-18'
order: 8
headless: true
status: aktiv
stufe: 6
umsetzung: teilweise
implementiert: [D108, D128, D121, D120, D109]
use_cases: [UC21, UC24]
---
# F34 — Aufnahme und Entfernen eines Geräts in Freigabe-App, Daemon und a38 tui

{{ design_kopf(page) }}

Die Freigabe-App am Mac erhält eine Ansicht für die Aufnahme: verdeckte Eingabe des Auth-Keys, Touch ID, QR-Code, Vergleich des Fingerabdrucks, Name, zweites Touch ID. Der Daemon verwaltet Fenster, Einmalcode und Liste der Geräte. Der Admin-Socket bietet Befehle zum Starten der Aufnahme, zum Auflisten und zum Entfernen. `a38 tui` zeigt die Geräte mit Name, Fingerabdruck und letzter Entscheidung.

Setzt auf: Freigabe-App ({{ ref("F11") }}), Knoten der Freigabe ({{ ref("F33") }}), `a38 tui` ({{ ref("F13") }}).

Setzt um: {{ ref("D108") }}, {{ ref("D128") }}, {{ ref("D121") }}, {{ ref("D120") }}, {{ ref("D109") }}.
