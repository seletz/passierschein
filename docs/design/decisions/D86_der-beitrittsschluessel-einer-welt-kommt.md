---
render_macros: true
id: 'D86'
titel: 'Der Beitrittsschlüssel einer Welt kommt einmal über stdin und wird nie gespeichert und nie angezeigt'
bereich: 'Betrieb und Release'
lauf: '2.2'
stand: '2026-12-18'
order: 10
headless: true
status: gueltig
use_cases: [UC18]
beleg:
  wer: Stefan
  datum: '2026-12-12'
  quelle: ['#181']
redaktion:
  - {datum: '2026-12-18', issue: '#183'}
---
# D86 — Der Beitrittsschlüssel einer Welt kommt einmal über stdin und wird nie gespeichert und nie angezeigt

{{ design_kopf(page) }}

**Entscheidung:** Der Mensch tritt einer Welt mit einem Befehl von `a38` bei. Der Befehl liest den Beitrittsschlüssel einmal von stdin.

- Der Beitrittsschlüssel ist ein Auth-Key des Tailnets mit dem Tag `tag:a38-host`.
- Liest der Befehl von einem Terminal, schaltet er das Echo ab.
- `a38` übergibt den Schlüssel an `tsnet` und verwirft ihn danach.
- `a38` speichert den Schlüssel nie: nicht in der Konfiguration, nicht im Zustand des Knotens, nicht im Schlüsselbund, nicht im Audit-Log.
- `a38` zeigt den Schlüssel nie: nicht in einer Ausgabe, nicht in einem Log, nicht in einer Fehlermeldung ({{ ref("D34") }}).
- `a38` nimmt den Schlüssel nie als Argument und nie aus einer Umgebungsvariable an. Argumente stehen in der Prozessliste.

Nach dem Beitritt startet der Knoten aus seinem Zustand ohne Schlüssel. Der Name des Befehls ist offen; die Umsetzung in {{ ref("F27") }} legt ihn fest.

**Begründung:** `tsnet` nutzt den Schlüssel nur für den ersten Beitritt. Danach hat der Schlüssel keinen Zweck mehr. Ein gespeicherter Schlüssel wäre ein Geheimnis ohne Nutzen. Die Anmelde-URL ohne Schlüssel ist die Alternative; Stefan hat den Schlüssel über stdin gewählt.

**Grenze:** Der Spike konnte den Neustart ohne Schlüssel nicht messen; der Testserver verlangt den Schlüssel bei jeder Anmeldung. Den Test im echten Tailnet führt Stefan aus ({{ ref("G59") }}). Wo der Zustand liegt und wer den Beitritt ausführt, ist offen ({{ ref("G57") }}).

**Quelle:** Stefan am 2026-12-12 in [Issue 181](https://github.com/seletz/passierschein/issues/181). Bericht [Anfrage über das Tailnet](../../explanation/spikes/70-anfrage-ueber-das-tailnet.md), Abschnitt „Beitrittsschlüssel je Welt“.
