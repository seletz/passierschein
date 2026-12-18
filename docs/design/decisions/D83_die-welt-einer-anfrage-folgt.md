---
render_macros: true
id: 'D83'
titel: 'Die Welt einer Anfrage folgt aus dem Knoten, der die Verbindung annimmt, und eine Knoten-ID gilt nur zusammen mit ihrer Welt'
bereich: 'Grenzen und Identität'
lauf: '2.2'
stand: '2026-12-18'
order: 14
headless: true
status: gueltig
use_cases: [UC17]
beleg:
  wer: Stefan
  datum: '2026-12-12'
  quelle: ['#181']
redaktion:
  - {datum: '2026-12-18', issue: '#183'}
---
# D83 — Die Welt einer Anfrage folgt aus dem Knoten, der die Verbindung annimmt, und eine Knoten-ID gilt nur zusammen mit ihrer Welt

{{ design_kopf(page) }}

**Entscheidung:** Der Daemon bestimmt die Welt einer Anfrage aus dem Knoten, der die Verbindung annimmt. Jede Welt hat einen eigenen Knoten mit eigenem Listener ({{ ref("D81") }}).

- Eine Angabe des Agents zur Welt ändert die geprüfte Welt nicht. Sie bleibt eine Angabe ({{ ref("D4") }}).
- Eine Knoten-ID aus `WhoIs` gilt nur zusammen mit ihrer Welt. Der Schlüssel einer VM ist das Paar aus Welt und Knoten-ID.
- Jede Zuordnung, jede offene Aufnahme, jede Sitzung und jeder Eintrag im Audit-Log nennt Welt und Knoten-ID zusammen.
- Eine Quelladresse des Tailnets gilt nie als Kennung einer VM.

**Begründung:** Der Spike hat gemessen: Zwei Welten vergeben dieselben Adressen und dieselben Knoten-IDs. Beide Knoten des Daemons hatten die Adresse `100.64.0.1`. Beide VMs hatten die Adresse `100.64.0.2` und dieselbe Knoten-ID. Eine VM in `welt-a`, die die Adresse des Knotens von `welt-b` wählt, erreicht den Knoten von `welt-a`. Nur der annehmende Knoten nennt die Welt verlässlich.

**Grenze:** Ob der echte Koordinationsserver Knoten-IDs zwischen Tailnets wiederholt, hat der Spike nicht gemessen. Die Entscheidung gilt unabhängig davon ({{ ref("RI15") }}).

**Quelle:** Stefan am 2026-12-12 in [Issue 181](https://github.com/seletz/passierschein/issues/181) und [Issue 183](https://github.com/seletz/passierschein/issues/183). Bericht [Anfrage über das Tailnet](../../explanation/spikes/70-anfrage-ueber-das-tailnet.md), Abschnitt „Mehrere Tailnets in einem Prozess“.
