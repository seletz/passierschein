---
render_macros: true
id: 'D82'
titel: 'Der Personal Assistant ist nicht Teil des Wegs: kein Hinweis, kein Relay, kein Gateway, nie ein Wert und nie eine Entscheidung'
bereich: 'Grenzen und Identität'
lauf: '2.2'
stand: '2026-12-18'
order: 13
headless: true
status: gueltig
use_cases: [UC17, UC20]
beleg:
  wer: Stefan
  datum: '2026-12-12'
  quelle: ['#181']
redaktion:
  - {datum: '2026-12-18', issue: '#183'}
---
# D82 — Der Personal Assistant ist nicht Teil des Wegs: kein Hinweis, kein Relay, kein Gateway, nie ein Wert und nie eine Entscheidung

{{ design_kopf(page) }}

**Entscheidung:** Der Personal Assistant (`pa`) ist nicht Teil des Wegs einer Anfrage.

- Der Daemon sendet `pa` keinen Hinweis auf eine Anfrage.
- `pa` leitet keine Anfrage weiter, weder als Relay noch als Gateway.
- `pa` erhält nie einen Secret-Wert, auch keinen verschlüsselten.
- `pa` erhält nie eine Entscheidung und trifft keine. Der Mensch gibt nur in der Freigabe-App frei ({{ ref("D7") }}).
- Der Knoten von `pa` in einer Welt ist für den Daemon ein fremder Knoten. Der Daemon lehnt ihn ab ({{ ref("D84") }}).

**Begründung:** Stefan hat am 2026-12-12 den Rahmen festgelegt: `pa` erhält keine erweiterten Rechte, hält nie einen Wert, gibt nie frei und kann keine Identität fälschen. Der Bericht des Spikes zeigt:

- Ein Gateway in `pa` (O4) bricht den Rahmen und {{ ref("D2") }}, {{ ref("D4") }}, {{ ref("D25") }}, {{ ref("D34") }}, {{ ref("D36") }} und {{ ref("D62") }}.
- Ein Relay in `pa` (O3) verliert die Identität aus dem Tailnet und braucht eine eigene Kryptografie.
- Ein Hinweis an `pa` (O2) ist möglich, aber nicht gewählt.

**Grenze:** `pa` läuft unter demselben macOS-Benutzer wie der Daemon. `pa` liest deshalb die Dateien des Daemons und erreicht den Admin-Socket ({{ ref("RI18") }}). Die Entscheidung regelt den Weg der Anfrage. Sie trennt `pa` nicht vom Daemon. Ob `pa` selbst `a38` nutzt, bleibt die Frage von {{ ref("G16") }}.

**Quelle:** Stefan am 2026-12-12 in [Issue 181](https://github.com/seletz/passierschein/issues/181). Bericht [Anfrage über das Tailnet](../../explanation/spikes/70-anfrage-ueber-das-tailnet.md), Abschnitte O2 bis O4.
