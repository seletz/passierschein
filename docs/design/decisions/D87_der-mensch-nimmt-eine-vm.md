---
render_macros: true
id: 'D87'
titel: 'Der Mensch nimmt eine VM nach ihrem ersten Verbindungsversuch auf, und die Zuordnung steht danach in der Konfiguration'
bereich: 'Betrieb und Release'
lauf: '2.2'
stand: '2026-12-18'
order: 11
headless: true
status: gueltig
use_cases: [UC19]
beleg:
  wer: Stefan
  datum: '2026-12-12'
  quelle: ['#181']
redaktion:
  - {datum: '2026-12-18', issue: '#183'}
---
# D87 — Der Mensch nimmt eine VM nach ihrem ersten Verbindungsversuch auf, und die Zuordnung steht danach in der Konfiguration

{{ design_kopf(page) }}

**Entscheidung:** Der Mensch nimmt eine VM nach ihrem ersten Verbindungsversuch in eine Welt auf.

1. Ein Knoten mit dem Tag der VMs verbindet sich. Das Paar aus Welt und Knoten-ID fehlt in der Zuordnung. Der Daemon lehnt die Anfrage ab ({{ ref("D84") }}) und merkt sich den Versuch als offene Aufnahme.
2. Eine offene Aufnahme nennt Welt, Knoten-ID, Tags, den Namen des Knotens als Angabe und den Zeitpunkt.
3. Der Mensch sieht die offenen Aufnahmen in `a38 tui` und über einen Befehl auf dem Admin-Socket.
4. Der Mensch bestätigt eine offene Aufnahme in `a38 tui` oder über den Admin-Socket. Dabei vergibt er den Namen der VM und das Projekt ({{ ref("D92") }}).
5. Nach der Bestätigung steht die Zuordnung in der Konfiguration ({{ ref("D91") }}).
6. `a38 tui` zeigt die Zuordnungen je Welt. Der Mensch ändert dort Name und Projekt und entfernt eine Zuordnung.

Ohne Bestätigung nimmt der Daemon keine Anfrage der VM an. Eine VM bestätigt ihre eigene Aufnahme nicht ({{ ref("D85") }}).

**Begründung:** Der Mensch sieht so den echten Knoten, bevor er ihn aufnimmt. Er muss die Knoten-ID nicht von Hand abschreiben. Die Zuordnung ist eine Policy des Menschen. Sie gehört deshalb in die Konfiguration ({{ ref("D49") }}) und bleibt sichtbar und änderbar.

**Grenze:** Die Angabe des Namens im Versuch kommt vom Knoten selbst. Der Mensch prüft die Knoten-ID, zum Beispiel in der Admin-Konsole des Tailnets. Lokal erreicht ein Agent desselben Benutzers den Admin-Socket und kann eine Aufnahme bestätigen ({{ ref("RI5") }}, {{ ref("RI18") }}). Das Entfernen und die Abbilder einer VM sind offen ({{ ref("G54") }}).

**Quelle:** Stefan am 2026-12-12 in [Issue 181](https://github.com/seletz/passierschein/issues/181): „Zuordnung muss in die config abgelegt werden nachdem ich bestätigt habe. Muss in tui sichtbar und änderbar sein“.
