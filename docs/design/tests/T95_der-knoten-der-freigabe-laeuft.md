---
render_macros: true
id: 'T95'
titel: 'Der Knoten der Freigabe läuft ohne Tag als Gerät des Nutzers'
bereich: 'Grenzen und Identität'
lauf: '2.3'
stand: '2026-12-28'
order: 14
headless: true
status: aktiv
umsetzung: vorhanden
beweist: [F33, D141, D105, D101]
---
# T95 — Der Knoten der Freigabe läuft ohne Tag als Gerät des Nutzers

{{ design_kopf(page) }}

**Form:** Go-Test mit Fake-Backend und Testserver des Tailnets im Testprozess.

**Schritte:**

1. Die Konfiguration nennt `node_owner` nicht, mit `tag`, mit `user`, mit einem anderen Wert und in einer Welt.
2. Der Knoten tritt mit `node_owner: user` bei, startet und nimmt eine Nachricht eines Geräts der Liste an.
3. Ein Knoten ohne Tag, der nicht in der Liste steht, und ein Knoten mit `tag:pa` rufen Aufnahme, Abholen und Entscheidung auf.
4. Der Knoten erhält ein Tag: beim Beitritt und im Betrieb. Ein beigetretener Knoten startet mit der anderen Betriebsart.
5. Der Mensch liest `a38 device join`, `a38 device status`, `a38 doctor`, `a38 config validate` und `a38 config show`.
6. Ein Knoten einer Welt tritt bei und startet, während der Aufruf den Betrieb ohne Tag verlangt.

**Erwartung:** 1 ergibt `tag`, `tag`, `user` und zweimal einen Fehler. 2 gelingt ohne Tag. 3 endet immer mit einer Ablehnung. 4 endet mit einem Fehler, der das Tag oder den neuen Beitritt nennt. 5 nennt die Betriebsart und den passenden Auth-Key. 6 behält `tag:a38-host`.

**Scheitert, wenn:** der Knoten der Freigabe unbemerkt mit einem Tag läuft, ein Knoten außerhalb der Liste mehr als eine Ablehnung erhält, oder ein Knoten einer Welt sein Tag verliert.

Belegt: {{ ref("F33") }}, {{ ref("D141") }}, {{ ref("D105") }}, {{ ref("D101") }}.
