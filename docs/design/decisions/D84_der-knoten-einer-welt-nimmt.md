---
render_macros: true
id: 'D84'
titel: 'Der Knoten einer Welt nimmt nur aufgenommene VMs mit dem Tag der VMs an'
bereich: 'Grenzen und Identität'
lauf: '2.2'
stand: '2026-12-18'
order: 15
headless: true
status: gueltig
use_cases: [UC17, UC19, UC20]
beleg:
  wer: Stefan
  datum: '2026-12-12'
  quelle: ['#181']
redaktion:
  - {datum: '2026-12-18', issue: '#183'}
---
# D84 — Der Knoten einer Welt nimmt nur aufgenommene VMs mit dem Tag der VMs an

{{ design_kopf(page) }}

**Entscheidung:** Der Knoten einer Welt prüft jede Verbindung, bevor der Daemon eine Nachricht liest. Jede Prüfung, die scheitert, beendet die Verbindung mit einer Ablehnung.

1. `WhoIs` auf die Quelladresse liefert den Knoten. Ohne Antwort lehnt der Daemon ab.
2. Der Knoten trägt den Tag der VMs dieser Welt. Der Standard ist `tag:agent`. Ein Knoten ohne Tag, etwa ein Gerät des Menschen, und ein Knoten mit anderem Tag, etwa `tag:pa`, werden abgelehnt.
3. Der Knoten ist nicht aus einem anderen Tailnet geteilt. Ein Knoten mit gesetztem `Sharer` wird abgelehnt.
4. Das Paar aus Welt und Knoten-ID steht in der Zuordnung der Welt ({{ ref("D83") }}). Fehlt es, lehnt der Daemon ab und merkt sich den Versuch als offene Aufnahme ({{ ref("D87") }}).

Eine Ablehnung erzeugt keine Freigabeanfrage. Der Daemon liest dann nichts aus dem Backend. Der Agent erhält einen Fehler mit einem stabilen Code ({{ ref("D35") }}, {{ ref("UC20") }}).

**Name der VM:** Der Daemon nimmt den Namen der VM aus der Zuordnung. Den Namen des Knotens aus `WhoIs` setzt der Knoten selbst. Er bleibt eine Angabe.

**Zwei Sperren:** Die Policy jeder Welt erlaubt nur `tag:agent` → `tag:a38-host:<port>`. Die Prüfung im Daemon gilt zusätzlich. Eine zu weite Policy öffnet den Endpunkt deshalb nicht für fremde Knoten.

**Begründung:** Der Spike hat gemessen: Der Daemon lehnt den Knoten von `pa`, einen Knoten ohne Tag und einen Knoten mit Tag ohne Aufnahme ab. Er nimmt nur einen aufgenommenen Knoten mit dem Tag der VMs an. Ein Knoten mit Tag hat keine Benutzeridentität und kann die Tags seines Auth-Keys nicht selbst entfernen.

**Quelle:** Stefan am 2026-12-12 in [Issue 181](https://github.com/seletz/passierschein/issues/181): Weg O1 mit `tag:a38-host` und `tag:agent`, Aufnahme durch den Menschen. Bericht [Anfrage über das Tailnet](../../explanation/spikes/70-anfrage-ueber-das-tailnet.md), Abschnitte „Identität“ und „Zonen und Grenzen“ von O1.
