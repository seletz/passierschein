---
render_macros: true
id: 'T59'
titel: 'Freigabeanfrage und Audit-Log nennen Weg, Welt, Knoten-ID, Name der VM und Tags'
bereich: 'Audit'
lauf: '2.2'
stand: '2026-12-18'
order: 3
headless: true
status: aktiv
umsetzung: vorhanden
beweist: [F31, D90]
redaktion:
  - {datum: '2026-12-18', issue: '#183'}
---
# T59 — Freigabeanfrage und Audit-Log nennen Weg, Welt, Knoten-ID, Name der VM und Tags

{{ design_kopf(page) }}

**Form:** Go-Test im Broker mit Testserver im Testprozess, Fake-Backend und gefälschter Freigabe. Ein Test der Nachricht an die Freigabe-App prüft die geprüften Fakten.

**Schritte:**

1. Eine aufgenommene VM in `welt-a` fragt an. Der Mensch gibt frei.
2. Eine lokale Anfrage über den Unix-Socket läuft.
3. Der Test entfernt die Zuordnung der VM und liest das Audit-Log.
4. Der Test ändert im Audit-Log das Feld `world` eines Ereignisses und ruft `a38 audit verify` auf.

**Erwartung:** 1: Anfrage, Entscheidung, Grant und Auslieferung nennen `way: tailnet`, `world: welt-a`, die Knoten-ID, `vm_name` und `tags`. Die Freigabeanfrage zeigt `welt-a` und `vm-beispiel` als geprüfte Fakten. 2: Die Ereignisse nennen `way: unix` und keines der anderen Felder. 3: Die Ereignisse nennen weiter `vm-beispiel`. 4: `a38 audit verify` meldet den Bruch der Kette.

**Scheitert, wenn:** ein Feld fehlt, aus der Konfiguration nachgeladen wird oder außerhalb der Hash-Kette liegt.

Belegt: {{ ref("F31") }}, {{ ref("D90") }}.
