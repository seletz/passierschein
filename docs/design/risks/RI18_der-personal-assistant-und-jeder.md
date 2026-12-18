---
render_macros: true
id: 'RI18'
titel: 'Der Personal Assistant und jeder Prozess desselben macOS-Benutzers lesen die Dateien des Daemons und den Zustand seiner Knoten'
bereich: 'Grenzen und Identität'
lauf: '2.2'
stand: '2026-12-18'
order: 5
headless: true
status: akzeptiert
wahrscheinlichkeit: niedrig
auswirkung: hoch
behandlung: [akzeptieren]
beleg:
  wer: Stefan
  datum: '2026-12-18'
  quelle: ['#183']
redaktion:
  - {datum: '2026-12-18', issue: '#183'}
register:
  owner: Stefan
---
# RI18 — Der Personal Assistant und jeder Prozess desselben macOS-Benutzers lesen die Dateien des Daemons und den Zustand seiner Knoten

{{ design_kopf(page) }}

**Beschreibung:** Der Personal Assistant läuft unter demselben macOS-Benutzer wie der Daemon. Er und jeder andere Prozess dieses Benutzers lesen die Dateien des Daemons: Konfiguration, Audit-Log, Zustand der Knoten je Welt und eine Datei mit einem Token ({{ ref("G3") }}). Sie erreichen den Admin-Socket und können eine Aufnahme bestätigen oder eine Zuordnung ändern ({{ ref("D87") }}, {{ ref("D91") }}). Mit einer Kopie des Zustands eines Knotens tritt ein Prozess in der Welt als Knoten des Daemons auf. Er nimmt dann Anfragen der VMs an und kann gefälschte Werte zurückgeben.

**Bewertung:** Die Wahrscheinlichkeit ist niedrig: Der Personal Assistant tut das nicht aus Versehen. Die Auswirkung ist hoch: Eine gefälschte Aufnahme öffnet eine Welt für einen fremden Knoten; ein falscher Knoten des Daemons täuscht die Agents. Das ist der Fall von {{ ref("RI5") }} für die Welten.

**Auslöser:** Ein veränderter oder gekaperter Personal Assistant, oder ein anderer Prozess desselben Benutzers.

**Maßnahme:** Der Personal Assistant ist nicht Teil des Wegs ({{ ref("D82") }}). Jede Freigabe braucht Touch ID in der Freigabe-App ({{ ref("D7") }}). Ein eigener macOS-Benutzer für den Personal Assistant oder für den Daemon würde die Dateien trennen. Stefan hat am 2026-12-12 entschieden: vorerst nicht. Der Schutz des Zustands ist offen ({{ ref("G57") }}).

**Revisit:** wenn der Personal Assistant Zugang zu weiteren Systemen erhält, oder mit der Antwort auf {{ ref("G57") }}.

**Quelle:** Stefan am 2026-12-12 in [Issue 181](https://github.com/seletz/passierschein/issues/181): eigener macOS-Benutzer vorerst nicht, als Risiko festhalten. Bericht [Anfrage über das Tailnet](../../explanation/spikes/70-anfrage-ueber-das-tailnet.md), Abschnitt „Was kein Weg löst“.
