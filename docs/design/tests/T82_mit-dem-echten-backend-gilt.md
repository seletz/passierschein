---
render_macros: true
id: 'T82'
titel: 'Mit dem echten Backend gilt nur ein am Mac bestätigtes Gerät'
bereich: 'Freigabe'
lauf: '2.3'
stand: '2026-12-18'
order: 15
headless: true
status: aktiv
umsetzung: vorhanden
beweist: [F34, F35, D109]
---
# T82 — Mit dem echten Backend gilt nur ein am Mac bestätigtes Gerät

{{ design_kopf(page) }}

**Form:** Go-Test der Startprüfung mit einem Platzhalter für das echte Backend. Kein Test spricht mit 1Password.

**Schritte:**

1. Der Daemon startet mit echtem Backend, bestätigtem Gerät und `--ui auto-approve`.
2. Der Daemon startet mit echtem Backend und einem Gerät aus einer Aufnahme ohne Touch ID.
3. Der Daemon startet mit echtem Backend, `--ui app` und einem bestätigten Gerät.
4. Der Daemon startet mit dem Fake-Backend und dem Gerät aus 2.

**Erwartung:** 1 und 2 brechen den Start ab; die Meldung nennt den Grund. 3 und 4 starten.

**Scheitert, wenn:** ein Gerät ohne Bestätigung am Mac mit einem echten Backend gilt.

Belegt: {{ ref("F34") }}, {{ ref("F35") }}, {{ ref("D109") }}.
