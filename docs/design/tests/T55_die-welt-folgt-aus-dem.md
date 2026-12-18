---
render_macros: true
id: 'T55'
titel: 'Die Welt folgt aus dem annehmenden Knoten, und dieselbe Knoten-ID in zwei Welten verwechselt keine VM'
bereich: 'Grenzen und Identität'
lauf: '2.2'
stand: '2026-12-18'
order: 7
headless: true
status: aktiv
umsetzung: vorhanden
beweist: [F28, D83]
redaktion:
  - {datum: '2026-12-18', issue: '#183'}
---
# T55 — Die Welt folgt aus dem annehmenden Knoten, und dieselbe Knoten-ID in zwei Welten verwechselt keine VM

{{ design_kopf(page) }}

**Form:** Go-Test mit zwei Testservern im Testprozess, `welt-a` und `welt-b`, je einem Knoten des Daemons in einem Daemon und je einer VM. Beide Welten vergeben dieselbe Knoten-ID an ihre VM.

**Schritte:**

1. Nur `welt-a` hat eine Zuordnung für die Knoten-ID, mit Projekt `beispielprojekt`.
2. Die VM von `welt-b` fragt beim Knoten von `welt-b` an.
3. Die VM von `welt-a` wählt die Adresse des Knotens von `welt-b` und fragt an.
4. Die VM von `welt-a` nennt in ihrer Anfrage `welt-b` als Angabe.

**Erwartung:** 2 endet mit der Ablehnung des Knotens. 3 erreicht den Knoten von `welt-a`; der Daemon prüft `welt-a`. 4 ändert die geprüfte Welt nicht; die Freigabeanfrage zeigt `welt-a`.

**Scheitert, wenn:** die VM von `welt-b` die Zuordnung von `welt-a` erhält, oder eine Angabe des Agents die geprüfte Welt ändert.

Belegt: {{ ref("F28") }}, {{ ref("D83") }}.
