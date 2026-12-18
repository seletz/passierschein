---
render_macros: true
id: 'T63'
titel: 'Nach 10 Fehlern je Sitzung schreibt der Daemon einen Eintrag für das Erreichen der Grenze und danach keinen mehr'
bereich: 'Grants und Auslieferung'
lauf: '2.2'
stand: '2026-12-18'
order: 15
headless: true
status: aktiv
umsetzung: zu-bauen
beweist: [F22, D96]
---
# T63 — Nach 10 Fehlern je Sitzung schreibt der Daemon einen Eintrag für das Erreichen der Grenze und danach keinen mehr

{{ design_kopf(page) }}

**Form:** Test des Brokers mit Fake-Backend und Audit-Log im Speicher.

**Schritte:**

1. Eine Sitzung sendet 10 `exec_result` ohne Auslieferung.
2. Dieselbe Sitzung sendet 5 weitere.
3. Die Sitzung endet.
4. Eine zweite Sitzung sendet ein `exec_result` ohne Auslieferung.

**Erwartung:**

- Schritt 1 schreibt 10 Einträge `error`. Jede Antwort ist `invalid_request`.
- Schritt 2 schreibt genau einen Eintrag mit dem Vermerk `exec_result_limit_reached` und sonst nichts. Jede Antwort bleibt `invalid_request`.
- Schritt 3 schreibt einen Eintrag `exec_result_suppressed` mit der Zahl 5 (die Ergebnisse 11 bis 15).
- Schritt 4 schreibt einen Eintrag `error` wie in Schritt 1.
- Die Hash-Kette ist gültig.

**Scheitert, wenn:** der Daemon mehr als 10 Fehler schreibt, die Grenze nicht nennt, nach der Grenze weiter schreibt oder die Antwort ändert.

Belegt: {{ ref("F22") }}, {{ ref("D96") }}.
