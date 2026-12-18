---
render_macros: true
id: 'D88'
titel: 'Eine Welt erreicht im Standard nur dev, test nur mit der Bindung command und prod nur auf ausdrückliche Nennung'
bereich: 'Grants und Auslieferung'
lauf: '2.2'
stand: '2026-12-18'
order: 15
headless: true
status: gueltig
use_cases: [UC17, UC15, UC16]
beleg:
  wer: Stefan
  datum: '2026-12-12'
  quelle: ['#181']
redaktion:
  - {datum: '2026-12-18', issue: '#183'}
---
# D88 — Eine Welt erreicht im Standard nur dev, test nur mit der Bindung command und prod nur auf ausdrückliche Nennung

{{ design_kopf(page) }}

**Entscheidung:** Jede Welt nennt in der Konfiguration die Umgebungen, die eine Anfrage aus ihr erreicht. Die Umgebung eines Zugangsdatums folgt weiter dem Vault ({{ ref("D47") }}). Die Welt begrenzt nur.

| Umgebung | Standard einer Welt | Bedingung |
|---|---|---|
| dev | erlaubt | keine |
| test | aus | Die Welt nennt test. Ein Grant aus der Welt hat dann die Bindung `command` ({{ ref("D63") }}), auch wenn `environments.test.binding` `program` sagt. |
| prod | aus | Die Welt nennt prod ausdrücklich. Zusätzlich gelten {{ ref("D62") }}, {{ ref("D63") }} und {{ ref("D66") }}: nur exec-Weg, Freigabe je Kommando, Laufzeit `0s`, und `environments.prod.delivery` enthält `exec`. |

- Eine Anfrage mit einem Zugangsdatum außerhalb der Grenze der Welt endet mit `not_allowed`. Es gibt keine Freigabeanfrage. Eine gemischte Anfrage folgt der strengsten Umgebung ({{ ref("D62") }}).
- Ein Vault aus test oder prod in der Policy eines Projekts öffnet eine Welt nicht. Nur die Nennung in der Welt öffnet sie.
- Eine lokale Anfrage über den Unix-Socket hat keine Welt. Für sie gilt die Grenze nicht.

**Begründung:** Beim exec-Weg erreicht der Wert die VM ({{ ref("G35") }}, {{ ref("RI19") }}). In der VM ist der Pfad des Programms eine Angabe von `a38 mcp`. Ein Agent mit Root-Recht ersetzt jedes Programm ({{ ref("G48") }}). Die Bindung `program` schützt in der VM deshalb wenig. Die Bindung `command` zeigt dem Menschen jedes neue Kommando. Eine fehlende Angabe führt nie zu test oder prod; das folgt dem Gedanken aus {{ ref("D47") }} und {{ ref("D66") }}.

**Quelle:** Stefan am 2026-12-12 in [Issue 181](https://github.com/seletz/passierschein/issues/181). Bericht [Anfrage über das Tailnet](../../explanation/spikes/70-anfrage-ueber-das-tailnet.md), Abschnitt „exec-Weg in der VM“.
