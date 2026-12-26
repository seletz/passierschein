---
render_macros: true
id: 'T91'
titel: 'a38 mcp übernimmt eine Änderung der Projekte ohne Neuverbinden'
bereich: 'Oberflächen'
lauf: '2.2'
stand: '2026-12-26'
order: 8
headless: true
status: aktiv
umsetzung: vorhanden
beweist: [F9, D140]
---
# T91 — a38 mcp übernimmt eine Änderung der Projekte ohne Neuverbinden

{{ design_kopf(page) }}

**Form:** Integrationstest mit echtem Daemon und echtem Socket im Prozess des Tests; dazu ein Durchlauf mit den echten Prozessen `a38 serve` und `a38 mcp`.

**Schritte:** `a38 mcp` läuft. Die Konfigurationsdatei ändert sich. Dann folgt ein Aufruf von `run_with_credentials`. Die Fälle:

1. Ein Pfad kommt dazu, von Hand und mit `a38 config project add-path`.
2. Ein Pfad fällt weg.
3. Der neue Inhalt hat dieselbe Größe und dieselbe Änderungszeit.
4. Die Datei ist ein symbolischer Link: Das Ziel ändert sich, oder der Link zeigt auf eine andere Datei.
5. Die Datei ist ungültig oder fehlt. Danach ist sie wieder gültig.

**Erwartung:** In 1 bis 4 gilt der neue Inhalt schon im nächsten Aufruf. In 5 läuft `a38 mcp` weiter, und der letzte gültige Inhalt gilt. Eine wieder gültige Datei gilt im nächsten Aufruf.

**Scheitert, wenn:** eine Änderung erst nach einem Neustart von `a38 mcp` wirkt oder eine ungültige Datei `a38 mcp` beendet.

Belegt: {{ ref("F9") }}, {{ ref("D140") }}.
