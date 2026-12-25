---
render_macros: true
id: 'T87'
titel: 'Der Auth-Key für das Gerät bleibt nach der Aufnahme nirgends zurück'
bereich: 'Grenzen und Identität'
lauf: '2.3'
stand: '2026-12-18'
order: 13
headless: true
status: aktiv
umsetzung: teilweise
beweist: [F34, D121]
---
# T87 — Der Auth-Key für das Gerät bleibt nach der Aufnahme nirgends zurück

{{ design_kopf(page) }}

**Form:** Go-Test mit Testserver des Tailnets im Testprozess und einem erfundenen Auth-Key. Ein Swift-Test prüft die Seite der App.

**Schritte:**

1. Eine Aufnahme läuft vollständig durch.
2. Eine Aufnahme endet durch das Ende des Fensters.
3. Der Beitritt scheitert, weil der Auth-Key verbraucht ist.
4. Der Test sucht den Auth-Key in Konfiguration, Zustand, Log, Audit-Log, Fehlermeldungen und im Zustand der App.
5. Der Knoten der App startet ohne Auth-Key neu.
6. Ein Knoten tritt mit dem Auth-Key bei, hat aber keinen gültigen Einmalcode.

**Erwartung:** 3 nennt den Grund ohne den Schlüssel. 4 findet nichts. 5 gelingt mit derselben Knoten-ID. 6 erreicht weder eine Anfrage noch eine Aufnahme.

**Scheitert, wenn:** der Auth-Key nach der Aufnahme lesbar ist, oder er allein ein Gerät aufnimmt.

Belegt: {{ ref("F34") }}, {{ ref("D121") }}.
