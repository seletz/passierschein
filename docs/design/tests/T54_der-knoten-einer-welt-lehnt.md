---
render_macros: true
id: 'T54'
titel: 'Der Knoten einer Welt lehnt unbekannte, ungetaggte und geteilte Knoten und den Knoten des Personal Assistant ab'
bereich: 'Grenzen und Identität'
lauf: '2.2'
stand: '2026-12-18'
order: 6
headless: true
status: aktiv
umsetzung: teilweise
beweist: [F28, D84, D82]
redaktion:
  - {datum: '2026-12-18', issue: '#183'}
---
# T54 — Der Knoten einer Welt lehnt unbekannte, ungetaggte und geteilte Knoten und den Knoten des Personal Assistant ab

{{ design_kopf(page) }}

**Form:** Go-Test mit Testserver im Testprozess wie im Spike (`TestO1TwoWorldsWhoIs`), Fake-Backend und gefälschter Freigabe. Den geteilten Knoten prüft ein Test der Prüffunktion mit einer Antwort von `WhoIs`, in der `Sharer` gesetzt ist; der Testserver kennt kein Teilen.

**Schritte:** Je ein Knoten verbindet sich mit dem Knoten von `welt-a` und fragt `datenbank-dev` aus `beispiel.app.k8s-dev` an:

1. ein Knoten ohne Tag (Gerät des Menschen),
2. ein Knoten mit `tag:pa`,
3. ein Knoten mit `tag:agent` ohne Zuordnung,
4. ein geteilter Knoten mit `tag:agent` und Zuordnung,
5. ein Knoten mit `tag:agent` und Zuordnung in `welt-a`.

**Erwartung:** 1 bis 4 enden mit der Ablehnung des Knotens. Es gibt keine Freigabeanfrage und kein Lesen aus dem Backend. 3 erzeugt eine offene Aufnahme. 5 erzeugt eine Freigabeanfrage und liefert nach der Freigabe aus.

**Scheitert, wenn:** ein Knoten aus 1 bis 4 eine Freigabeanfrage oder einen Wert erreicht.

Belegt: {{ ref("F28") }}, {{ ref("D84") }}, {{ ref("D82") }}.
