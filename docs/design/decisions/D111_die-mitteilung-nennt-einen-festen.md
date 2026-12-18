---
render_macros: true
id: 'D111'
titel: 'Die Mitteilung nennt einen festen Text, die Zahl der wartenden Anfragen und Welt oder Projekt'
bereich: 'Freigabe'
lauf: '2.3'
stand: '2026-12-18'
order: 15
headless: true
status: gueltig
use_cases: [UC22]
beleg:
  wer: Stefan
  datum: '2026-12-18'
---
# D111 — Die Mitteilung nennt einen festen Text, die Zahl der wartenden Anfragen und Welt oder Projekt

{{ design_kopf(page) }}

**Entscheidung:** Die Mitteilung trägt drei Angaben: einen festen Text, die Zahl der wartenden Anfragen und die Welt oder das Projekt. Welche Angabe wann gilt, steht in {{ ref("D135") }} (Annahme).

- Ein Tippen öffnet die App. Die App holt die wartende Anfrage beim Daemon ab.
- Die Mitteilung hat keinen Knopf zum Freigeben oder Ablehnen. Der Mensch sieht zuerst die Fakten.
- Die Mitteilung entscheidet nichts und trägt keinen Secret-Wert ({{ ref("D34") }}).

**Folge:** Zahl und Name gehen im Klartext an Apple und stehen auf dem Sperrbildschirm ({{ ref("RI30") }}). Die Frage nannte diese Folge.

**Verworfen:** Nur der feste Text. Fester Text und Zahl ohne Namen.

**Quelle:** Bericht „App für die Freigabe auf dem Gerät“ ([Pull Request 199](https://github.com/seletz/passierschein/pull/199)), Abschnitt „Was in der Mitteilung stehen darf“. Antwort von Stefan am 2026-12-18 auf der Entscheidungsseite, Frage A4: „Fester Text, Zahl und Welt oder Projekt.“.
