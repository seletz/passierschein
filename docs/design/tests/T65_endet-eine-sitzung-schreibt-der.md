---
render_macros: true
id: 'T65'
titel: 'Endet eine Sitzung, schreibt der Daemon je wartender Auslieferung ein Ereignis Ausführung ohne Ergebnis und ein Eintrag nennt die Zahl der unterdrückten Fehler'
bereich: 'Grants und Auslieferung'
lauf: '2.2'
stand: '2026-12-18'
order: 17
headless: true
status: aktiv
umsetzung: zu-bauen
beweist: [F22, D97]
---
# T65 — Endet eine Sitzung, schreibt der Daemon je wartender Auslieferung ein Ereignis Ausführung ohne Ergebnis und ein Eintrag nennt die Zahl der unterdrückten Fehler

{{ design_kopf(page) }}

**Form:** Test des Brokers mit Fake-Backend und Audit-Log im Speicher.

**Schritte:**

1. Eine Sitzung hat drei Auslieferungen, die auf ihr `exec_result` warten. Eine Auslieferung hat `exec_result` erhalten.
2. Die Sitzung endet.

**Erwartung:**

- Das Audit-Log hat für jede der zwei wartenden Auslieferungen ein Ereignis `execution` mit dem Vermerk `no_result`, dem Kommando und ohne Felder des Ergebnisses. Es hat keines für die dritte Auslieferung.
- `a38 audit list` zeigt die Einträge. Die Hash-Kette ist gültig. Eine Kette ohne diese Einträge bleibt gültig.

**Scheitert, wenn:** eine wartende Auslieferung ohne Abschluss bleibt oder die Kette bricht.

Belegt: {{ ref("F22") }}, {{ ref("D97") }}.
