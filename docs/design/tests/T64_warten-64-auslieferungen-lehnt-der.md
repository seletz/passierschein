---
render_macros: true
id: 'T64'
titel: 'Warten 64 Auslieferungen, lehnt der Daemon ein weiteres request_exec ab und verwirft keine Auslieferung'
bereich: 'Grants und Auslieferung'
lauf: '2.2'
stand: '2026-12-18'
order: 16
headless: true
status: aktiv
umsetzung: zu-bauen
beweist: [F22, D97]
---
# T64 — Warten 64 Auslieferungen, lehnt der Daemon ein weiteres request_exec ab und verwirft keine Auslieferung

{{ design_kopf(page) }}

**Form:** Test des Brokers mit Fake-Backend und Audit-Log im Speicher.

**Schritte:**

1. Eine Sitzung hat 64 Auslieferungen, die auf ihr `exec_result` warten.
2. Dieselbe Sitzung sendet ein weiteres `request_exec`.
3. Die Sitzung sendet `exec_result` für die älteste Auslieferung.

**Erwartung:**

- Schritt 2 endet mit `invalid_request` und dem Text „too many commands wait for their result“, ohne Freigabeanfrage. Das Audit-Log zeigt ein Ereignis `denial`.
- Schritt 3 schreibt ein Ereignis `execution` für die älteste Auslieferung. Der Daemon hat sie nicht verworfen.
- Füllen parallele Anfragen die Warteschlange während der Freigabe, liefert der Daemon nichts aus.

**Scheitert, wenn:** der Daemon die älteste Auslieferung verwirft oder das 65. Kommando freigeben lässt.

Belegt: {{ ref("F22") }}, {{ ref("D97") }}.
