---
render_macros: true
id: 'T53'
titel: 'Der Beitritt einer Welt liest den Schlüssel von stdin und schreibt ihn weder in den Zustand noch in ein Log noch in eine Ausgabe'
bereich: 'Grenzen und Identität'
lauf: '2.2'
stand: '2026-12-18'
order: 5
headless: true
status: aktiv
umsetzung: vorhanden
beweist: [F27, D86]
redaktion:
  - {datum: '2026-12-18', issue: '#183'}
---
# T53 — Der Beitritt einer Welt liest den Schlüssel von stdin und schreibt ihn weder in den Zustand noch in ein Log noch in eine Ausgabe

{{ design_kopf(page) }}

**Form:** Go-Test mit einem Koordinationsserver aus `tailscale.com/tstest/integration/testcontrol` und einem DERP-Server auf `127.0.0.1` im Testprozess. Der Test nutzt einen Auth-Key des Testservers, kein echtes Tailnet.

**Schritte:**

1. Der Beitritt für `welt-a` liest den Auth-Key aus einer Pipe auf stdin.
2. Der Test durchsucht alle Dateien im Zustand von `welt-a`, die Konfiguration, das Audit-Log, das Log des Daemons, stdout und stderr nach den Bytes des Schlüssels.
3. Der Test prüft die Modi: Verzeichnis `0700`, Dateien `0600`.
4. Der Test ruft den Beitritt mit dem Schlüssel als Argument und als Umgebungsvariable auf.
5. Der Test ruft den Beitritt mit einem ungültigen Schlüssel und mit leerem stdin auf.
6. Der Test ruft den Beitritt für `welt-a` ein zweites Mal auf.

**Erwartung:** 1 tritt bei; der Knoten trägt `tag:a38-host`. 2 findet den Schlüssel nirgends. 3 stimmt. 4 lehnt ab, ohne zu beitreten. 5 endet mit einer Meldung ohne den Schlüssel und ohne Zustand. 6 bricht ab und lässt den Zustand unverändert.

**Scheitert, wenn:** der Schlüssel in einer Datei, einem Log oder einer Ausgabe steht, oder ein Beitritt ohne stdin gelingt.

Belegt: {{ ref("F27") }}, {{ ref("D86") }}.
