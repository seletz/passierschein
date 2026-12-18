---
render_macros: true
id: 'RI19'
titel: 'Ein Wert aus test oder prod liegt beim exec-Weg in der VM in der Umgebung eines Prozesses'
bereich: 'Grants und Auslieferung'
lauf: '2.2'
stand: '2026-12-18'
order: 5
headless: true
status: offen
wahrscheinlichkeit: mittel
auswirkung: hoch
behandlung: [mindern]
redaktion:
  - {datum: '2026-12-18', issue: '#183'}
register:
  owner: Stefan
---
# RI19 — Ein Wert aus test oder prod liegt beim exec-Weg in der VM in der Umgebung eines Prozesses

{{ design_kopf(page) }}

**Beschreibung:** Der exec-Weg startet das Kommando in `a38 mcp` ({{ ref("D61") }}). In der VM läuft das Kommando in der VM. Der Wert steht dort in der Umgebung eines Prozesses. Ein Agent mit Root-Recht liest ihn, etwa über `/proc/<pid>/environ`. Das gilt für test und, wenn eine Welt prod nennt, für prod.

**Bewertung:** Die Wahrscheinlichkeit ist mittel: Ein gekaperter Agent in der VM hat oft Root-Recht. Die Auswirkung ist hoch für prod und mittel für test.

**Auslöser:** Eine Welt nennt test oder prod ({{ ref("D88") }}).

**Maßnahme:** Eine Welt erreicht im Standard nur dev. test braucht die Nennung in der Welt und hat die Bindung `command`; jedes neue Kommando braucht eine Freigabe. prod braucht die ausdrückliche Nennung, eine Freigabe je Kommando und die Laufzeit `0s` ({{ ref("D88") }}, {{ ref("D63") }}). `a38 mcp` maskiert den exakten Wert in der Ausgabe ({{ ref("D64") }}). Eine Ausführung außerhalb der Zone des Agents, etwa unter einem eigenen Benutzer in der VM, ist nicht entschieden.

**Revisit:** bevor eine Welt test oder prod nennt.

**Quelle:** {{ ref("G35") }}; Bericht [Anfrage über das Tailnet](../../explanation/spikes/70-anfrage-ueber-das-tailnet.md), Abschnitt „exec-Weg in der VM“.
