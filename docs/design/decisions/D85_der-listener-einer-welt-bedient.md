---
render_macros: true
id: 'D85'
titel: 'Der Listener einer Welt bedient nur das Agent-Protokoll, Admin-Befehle bleiben auf dem Admin-Socket'
bereich: 'Grenzen und Identität'
lauf: '2.2'
stand: '2026-12-18'
order: 16
headless: true
status: gueltig
use_cases: [UC17, UC19]
beleg:
  wer: Stefan
  datum: '2026-12-12'
  quelle: ['#181']
redaktion:
  - {datum: '2026-12-18', issue: '#183'}
---
# D85 — Der Listener einer Welt bedient nur das Agent-Protokoll, Admin-Befehle bleiben auf dem Admin-Socket

{{ design_kopf(page) }}

**Entscheidung:** Der Listener des Knotens einer Welt bedient nur das Agent-Protokoll ({{ ref("D26") }}) über TCP.

- Der Listener hat keinen Handler für Admin-Befehle. Ein Admin-Befehl dort endet mit `invalid_request`.
- Der Admin-Socket bleibt ein Unix-Socket auf dem Mac ({{ ref("D44") }}). Kein Knoten und kein Port öffnet ihn zu einem Tailnet.
- Die Bestätigung einer Aufnahme läuft nur über den Admin-Socket oder `a38 tui` ({{ ref("D87") }}). Eine VM bestätigt ihre eigene Aufnahme nicht.
- Der Knoten einer Welt öffnet nur den Port der Welt. Er öffnet keinen Listener des Betriebssystems.

**Begründung:** Die Entscheidung bestätigt {{ ref("D44") }} für den Weg über das Tailnet. Der Spike hat gemessen: Der Befehl `admin_list_grants` über den Knoten einer Welt endet mit `invalid_request`. `tsnet` lauscht nur im Tailnet.

**Quelle:** [Issue 183](https://github.com/seletz/passierschein/issues/183), Bestätigung von {{ ref("D44") }}; Stefan am 2026-12-12 in [Issue 181](https://github.com/seletz/passierschein/issues/181). Bericht [Anfrage über das Tailnet](../../explanation/spikes/70-anfrage-ueber-das-tailnet.md), Abschnitt „Admin-Socket“.
