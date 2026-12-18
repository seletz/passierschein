---
render_macros: true
id: 'T62'
titel: 'Der erste Aufruf von a38 mcp nach einem Neustart des Daemons gelingt'
bereich: 'Oberflächen'
lauf: '2.2'
stand: '2026-12-18'
order: 7
headless: true
status: aktiv
umsetzung: vorhanden
beweist: [F9, D95]
---
# T62 — Der erste Aufruf von a38 mcp nach einem Neustart des Daemons gelingt

{{ design_kopf(page) }}

**Form:** Integrationstest mit echtem Daemon und echtem Socket im Prozess des Tests.

**Schritte:**

1. Ein Werkzeug von `a38 mcp` antwortet.
2. Der Daemon endet und startet neu. `a38 mcp` läuft weiter.
3. Dasselbe Werkzeug folgt einmal.

Der Test läuft für `request_credentials` und für `grant_status`.

**Erwartung:** Schon der erste Aufruf in 3 gelingt. Die Sitzung hat eine neue Kennung.

**Scheitert, wenn:** der erste Aufruf nach dem Neustart mit `daemon_unavailable` endet, obwohl der Daemon läuft.

Belegt: {{ ref("F9") }}, {{ ref("D95") }}.
