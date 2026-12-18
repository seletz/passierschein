---
render_macros: true
id: 'T57'
titel: 'Der erste Versuch einer unbekannten VM wartet auf den Menschen, und erst die Bestätigung schreibt die Zuordnung'
bereich: 'Oberflächen'
lauf: '2.2'
stand: '2026-12-18'
order: 6
headless: true
status: aktiv
umsetzung: vorhanden
beweist: [F29, D87, D91]
redaktion:
  - {datum: '2026-12-18', issue: '#183'}
---
# T57 — Der erste Versuch einer unbekannten VM wartet auf den Menschen, und erst die Bestätigung schreibt die Zuordnung

{{ design_kopf(page) }}

**Form:** Go-Test mit Testserver im Testprozess, einer Konfiguration in einem temporären Verzeichnis und dem Admin-Socket. Ein zweiter Test prüft die Ansicht in `a38 tui` mit einem Fake des Admin-Sockets.

**Schritte:**

1. Eine unbekannte VM mit `tag:agent` fragt an.
2. Der Test listet die offenen Aufnahmen über den Admin-Socket.
3. Der Test bestätigt die Aufnahme mit Name `vm-beispiel` und Projekt `beispielprojekt`.
4. Die VM fragt erneut an, ohne Neustart des Daemons.
5. Der Test ändert den Namen und entfernt danach die Zuordnung.
6. Der Test ändert die Konfigurationsdatei von Hand und bestätigt dann eine weitere Aufnahme.
7. `a38 tui` zeigt offene Aufnahmen und Zuordnungen je Welt.

**Erwartung:** 1 endet mit der Ablehnung. 2 nennt Welt, Knoten-ID, Tags und Zeitpunkt. 3 schreibt die Zuordnung in die Konfiguration; Kommentare und Modus der Datei bleiben. 4 erzeugt eine Freigabeanfrage mit `vm-beispiel`. 5 ändert die Datei; nach dem Entfernen endet die Anfrage wieder mit der Ablehnung. 6 schreibt nicht und meldet den Konflikt. 7 zeigt beide Listen.

**Scheitert, wenn:** eine Zuordnung ohne Bestätigung entsteht, oder eine Bestätigung die Konfiguration nicht ändert.

Belegt: {{ ref("F29") }}, {{ ref("D87") }}, {{ ref("D91") }}.
