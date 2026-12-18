---
render_macros: true
id: 'D91'
titel: 'Der Daemon schreibt die bestätigte Zuordnung einer VM selbst in die Konfiguration und wendet sie ohne Neustart an'
bereich: 'Betrieb und Release'
lauf: '2.2'
stand: '2026-12-18'
order: 13
headless: true
status: gueltig
use_cases: [UC19]
beleg:
  notiz: zu bestätigen durch Stefan
  annahme: true
redaktion:
  - {datum: '2026-12-18', issue: '#183'}
---
# D91 — Der Daemon schreibt die bestätigte Zuordnung einer VM selbst in die Konfiguration und wendet sie ohne Neustart an

{{ design_kopf(page) }}

**Entscheidung (Annahme):** Stefan hat entschieden, dass die Zuordnung nach seiner Bestätigung in der Konfiguration steht ({{ ref("D87") }}). Offen ist, wer schreibt und wann die Zuordnung wirkt. Diese Entscheidung schlägt vor:

1. Der Daemon schreibt die bestätigte Zuordnung selbst in die Konfiguration. Er folgt den Regeln von `a38 config` ({{ ref("D55") }}): Nur der Block der Zuordnungen der Welt ändert sich. Kommentare und Reihenfolge bleiben. Der Daemon prüft die Datei wie beim Laden, schreibt über eine temporäre Datei mit Umbenennen, nutzt die Sperrdatei und schreibt nie durch einen symbolischen Link.
2. Der Daemon wendet die neue Zuordnung sofort an. Das ist eine Ausnahme von „Kein Neuladen“ aus {{ ref("D49") }}. Die Ausnahme gilt nur für den Block der Zuordnungen und nur für eine Änderung, die der Daemon selbst nach einer Bestätigung schreibt. Jede andere Änderung wirkt weiter erst nach einem Neustart.
3. Eine Änderung in `a38 tui` (Name, Projekt, Entfernen) läuft über den Admin-Socket und denselben Weg. Das Entfernen beendet die Verbindungen und Grants der VM sofort ({{ ref("D33") }}).
4. Hat sich die Datei seit dem Start geändert, schreibt der Daemon nicht. Er meldet den Konflikt. Der Mensch startet den Daemon neu und bestätigt erneut.
5. Offene Aufnahmen liegen nur im Speicher des Daemons. Ihre Zahl je Welt hat eine feste Obergrenze. Ein Neustart verwirft sie.

**Folge für „Nur der Mensch ändert die Konfiguration“:** Die Zeile der Grenze B6 in den Security Boundaries bleibt als Schutzziel. Die Änderung entsteht nur aus einer Bestätigung des Menschen über den Admin-Socket oder `a38 tui`. Der Daemon schreibt, aber er entscheidet nicht. Die Klasse bleibt **not-provided**: Die Datei gehört dem Benutzer ({{ ref("RI5") }}, {{ ref("RI18") }}). Neu ist: Der Daemon braucht Schreibrecht auf die Datei. Ein Fehler im Daemon kann die Datei ändern ({{ ref("RI4") }}). Der [Nachtrag für das Tailnet](../52-security-boundaries-nachtrag-tailnet.md) nennt die Zeile.

**Alternative:** `a38 tui` schreibt die Datei selbst wie `a38 config` und bittet den Daemon über den Admin-Socket, die Zuordnungen neu zu lesen. Nachteil: Zwei Programme schreiben die Datei, und der Daemon liest eine Datei, die er nicht selbst geprüft hat.

**Begründung:** Der Daemon hält die offenen Aufnahmen und prüft die Konfiguration ohnehin. Ein Neustart nach jeder Aufnahme beendet alle Grants ({{ ref("D49") }}); das wäre im Alltag störend.

**Quelle:** [Issue 183](https://github.com/seletz/passierschein/issues/183), Punkt „Die Konfiguration ändert bisher nur der Mensch“. Vorschlag des Designlaufs; Stefan bestätigt ihn.
