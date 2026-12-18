---
render_macros: true
id: 'G35'
titel: 'Ob der exec-Weg in der VM den Wert in die VM bringen darf, ist offen'
bereich: 'Grenzen und Identität'
lauf: '2.1'
stand: '2026-12-12'
order: 7
headless: true
type: Gap
kind: design
status: geschlossen
beleg:
  wer: Stefan
  datum: '2026-12-12'
  durch: [D88]
  quelle: ['#181']
  notiz: test und prod in der VM entschieden (D88); eine Ausführung außerhalb der Zone des Agents bleibt offen und steht als Maßnahme in RI19
redaktion:
  - {datum: '2026-12-12', issue: '#183'}
register:
  owner: Stefan
---
# G35 — Ob der exec-Weg in der VM den Wert in die VM bringen darf, ist offen

{{ design_kopf(page) }}

Der exec-Weg ({{ ref("D61") }}) startet das Kommando in `a38 mcp`. In der VM läuft `a38 mcp` in der VM. Der Wert gelangt dann in die VM, in die Umgebung eines Prozesses dort. Ein gekaperter Agent in der VM liest ihn dort, etwa über `/proc/<pid>/environ`.

Für den lokalen Einsatz ist das kein Unterschied zu heute ({{ ref("D60") }}). Für die VM ist es die Frage, ob test und prod die VM überhaupt erreichen dürfen.

Offene Fragen:

- Darf ein Wert aus test oder prod in die VM, oder nur aus dev?
- Braucht die VM eine Ausführung außerhalb der Zone des Agents, zum Beispiel unter einem eigenen Benutzer in der VM oder auf dem Mac?
- Prüft der Daemon in der VM etwas, das er lokal nicht prüfen kann, etwa Pfade im Projekt?

Der Vertrag des Werkzeugs bleibt bei jeder Antwort gleich. Nur der Ort der Ausführung ändert sich.

**Quelle:** [Issue 91](https://github.com/seletz/passierschein/issues/91), Frage 1.

**Antwort (2026-12-12, [Issue 183](https://github.com/seletz/passierschein/issues/183)):** Stefan hat in [Issue 181](https://github.com/seletz/passierschein/issues/181) entschieden ({{ ref("D88") }}):

- Eine Welt erreicht im Standard nur dev.
- test erreicht die VM nur, wenn die Welt test nennt. Der Grant hat dann die Bindung `command`.
- prod erreicht die VM nur, wenn die Konfiguration der Welt prod ausdrücklich nennt.

Der Wert erreicht in diesen Fällen die VM. Das hält {{ ref("RI19") }} fest. Eine Ausführung außerhalb der Zone des Agents ist nicht entschieden; {{ ref("RI19") }} nennt sie als mögliche Maßnahme. Das Arbeitsverzeichnis und der Pfad des Programms sind in der VM Angaben von `a38 mcp`; der Daemon prüft sie nicht gegen Pfade auf dem Mac ({{ ref("D92") }}, Annahme).
