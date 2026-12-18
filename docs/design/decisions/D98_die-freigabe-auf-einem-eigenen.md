---
render_macros: true
id: 'D98'
titel: 'Die Freigabe auf einem eigenen Gerät läuft in einer eigenen App von Passierschein'
bereich: 'Freigabe'
lauf: '2.3'
stand: '2026-12-18'
order: 9
headless: true
status: gueltig
use_cases: [UC22, UC21]
beleg:
  wer: Stefan
  datum: '2026-12-18'
  quelle: ['#184']
---
# D98 — Die Freigabe auf einem eigenen Gerät läuft in einer eigenen App von Passierschein

{{ design_kopf(page) }}

**Entscheidung:** Der Mensch gibt eine Anfrage auf einem eigenen Gerät in einer eigenen App frei. Der Bericht nennt diesen Weg W2.

- Die App zeigt die Anfrage, nimmt die Entscheidung an und signiert sie auf dem Gerät.
- Der Daemon prüft jede Entscheidung selbst.
- Das Popup am Mac bleibt ({{ ref("D6") }}). Die App ist ein zweiter Weg zur selben Entscheidung.
- Die App erhält nie einen Secret-Wert ({{ ref("D34") }}).

**Folge für {{ ref("G9") }}:** Die Entscheidung beantwortet die Frage nach der Freigabe auf dem Handy für einen wachen Mac. Die Frage nach dem Ort des Daemons bleibt offen ({{ ref("G70") }}).

**Verworfen:** Eine Seite des Daemons mit Passkey im Browser (W1). Ein Hinweis mit längerer Wartezeit ohne Freigabe auf dem Gerät (W3).

**Offen:** Die Form der App. {{ ref("D102") }} hält die Tendenz als Annahme fest.

**Quelle:** Stefan am 2026-12-18 in [Issue 184](https://github.com/seletz/passierschein/issues/184): Weg W2. Bericht [Freigabe auf einem eigenen Gerät](../../explanation/spikes/80-freigabe-auf-einem-geraet.md), Abschnitt W2.
