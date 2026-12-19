---
render_macros: true
id: 'D101'
titel: 'Der Personal Assistant ist auch bei der Freigabe auf dem Gerät nicht im Weg, hält nie einen Wert und gibt nie frei'
bereich: 'Grenzen und Identität'
lauf: '2.3'
stand: '2026-12-18'
order: 19
headless: true
status: gueltig
use_cases: [UC22, UC25]
beleg:
  wer: Stefan
  datum: '2026-12-18'
  quelle: ['#184']
---
# D101 — Der Personal Assistant ist auch bei der Freigabe auf dem Gerät nicht im Weg, hält nie einen Wert und gibt nie frei

{{ design_kopf(page) }}

**Entscheidung:** {{ ref("D82") }} gilt auch für die Freigabe auf dem Gerät.

- Der Personal Assistant hält nie einen Secret-Wert.
- Er gibt nie frei und lehnt nie ab.
- Er liegt nicht im Weg: Er sendet keine Mitteilung, leitet keine Anfrage weiter und trägt keine Entscheidung.
- Der Daemon sendet die Mitteilung selbst ({{ ref("D110") }}). Das Gerät spricht direkt mit dem Daemon.
- Der Knoten des Personal Assistant ist für den Knoten der Freigabe ein fremder Knoten. Der Daemon lehnt ihn ab ({{ ref("D105") }}).

**Ergänzung zu {{ ref("D82") }}:** {{ ref("D82") }} nennt die Freigabe-App am Mac als einzigen Ort der Freigabe. Mit {{ ref("D98") }} kommt die App auf dem Gerät dazu. Für den Personal Assistant ändert sich nichts.

**Grenze:** Der Personal Assistant läuft unter demselben macOS-Benutzer wie der Daemon. Er liest dessen Dateien ({{ ref("RI18") }}).

**Quelle:** Stefan am 2026-12-18 in [Issue 184](https://github.com/seletz/passierschein/issues/184); Rahmen aus [Issue 181](https://github.com/seletz/passierschein/issues/181).
