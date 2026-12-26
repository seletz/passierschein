---
render_macros: true
id: 'T92'
titel: 'a38 mcp nennt bei einem Verzeichnis ohne Projekt den Pfad und die Abhilfe'
bereich: 'Oberflächen'
lauf: '2.2'
stand: '2026-12-26'
order: 9
headless: true
status: aktiv
umsetzung: vorhanden
beweist: [F9, D140]
---
# T92 — a38 mcp nennt bei einem Verzeichnis ohne Projekt den Pfad und die Abhilfe

{{ design_kopf(page) }}

**Form:** Integrationstest von `a38 mcp` mit einem nachgebildeten Daemon; dazu ein Durchlauf mit den echten Prozessen `a38 serve` und `a38 mcp`.

**Schritte:**

1. Das Arbeitsverzeichnis von `a38 mcp` liegt in keinem Projekt. `run_with_credentials` folgt ohne `cwd` und mit verschiedenen `cwd`.
2. Wie 1, die Konfigurationsdatei ist ungültig.
3. Die Datei ordnet das Verzeichnis einem Projekt zu, der laufende Daemon noch nicht. Der Daemon antwortet `not_allowed`.
4. Datei und Daemon nennen dasselbe Projekt. Der Daemon antwortet `not_allowed`.

**Erwartung:**

- In 1 nennt die Meldung den geprüften Pfad, den Befehl `a38 config project add-path` für die benutzte Datei und den Neustart des Daemons. Sie sagt, dass ein anderes `cwd` nicht hilft. Der Daemon erhält keine Anfrage.
- In 2 nennt sie zusätzlich `a38 config validate`.
- In 3 nennt sie den Neustart des Daemons. Nach dem Neustart gelingt derselbe Aufruf ohne neues `a38 mcp`.
- In 4 bleibt der Text des Daemons unverändert.
- Der Skill beschreibt den Fall.

**Scheitert, wenn:** die Meldung keinen nächsten Schritt nennt oder der Agent mit `cwd` weitersucht, weil sie es nahelegt.

Belegt: {{ ref("F9") }}, {{ ref("D140") }}.
