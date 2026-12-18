---
render_macros: true
id: 'D100'
titel: 'Das Gerät zeigt eine Mitteilung, wenn eine Anfrage auf die Freigabe wartet'
bereich: 'Freigabe'
lauf: '2.3'
stand: '2026-12-18'
order: 10
headless: true
status: gueltig
use_cases: [UC22]
beleg:
  wer: Stefan
  datum: '2026-12-18'
  quelle: ['#184']
---
# D100 — Das Gerät zeigt eine Mitteilung, wenn eine Anfrage auf die Freigabe wartet

{{ design_kopf(page) }}

**Entscheidung:** Mitteilungen sind Pflicht. Das Gerät zeigt eine Mitteilung, wenn eine Anfrage wartet, die es freigeben darf. Die App muss dafür nicht offen sein.

**Folgen:**

- Der Daemon braucht einen Push-Dienst. Auf Geräten von Apple läuft jede Mitteilung an eine geschlossene App über Apple ({{ ref("D110") }}).
- Die Mitteilung ist ein Hinweis. Sie ist keine Entscheidung und trägt keine Anfrage.
- Der Push-Dienst garantiert die Zustellung nicht. Ohne Mitteilung öffnet der Mensch die App selbst.

**Offen:** Text ({{ ref("D111") }}), Zeitpunkt ({{ ref("D112") }}) und Sicht von Apple ({{ ref("D110") }}) sind Annahmen.

**Quelle:** Stefan am 2026-12-18 in [Issue 184](https://github.com/seletz/passierschein/issues/184): „Mitteilungen (Notifications) sind Pflicht.“
