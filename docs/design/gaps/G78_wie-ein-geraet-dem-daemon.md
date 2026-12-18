---
render_macros: true
id: 'G78'
titel: 'Wie ein Gerät dem Daemon ein neues Gerätetoken meldet, ist offen'
bereich: 'Freigabe'
lauf: '2.3'
stand: '2026-12-18'
order: 12
headless: true
type: Gap
kind: design
status: offen
register:
  owner: Stefan
---
# G78 — Wie ein Gerät dem Daemon ein neues Gerätetoken meldet, ist offen

{{ design_kopf(page) }}

{{ ref("G68") }} nennt das Gerätetoken veränderlich. {{ ref("UC21") }} sendet es nur bei der Aufnahme. Kein Ablauf beschreibt, wie die App später ein neues Token meldet.

**Gebaut ist die strengere Lesart:** Der Daemon nimmt ein Gerätetoken nur bei der Aufnahme an. Ändert Apple das Token, erhält das Gerät keine Mitteilung mehr. Es kann weiter abholen und entscheiden. Eine neue Aufnahme behebt das.

Offene Fragen:

- Meldet die App ein neues Token mit einer signierten Nachricht? Vorschlag: ja, mit dem Schlüssel ohne Biometrie und der Zufallszahl des Abholens.
- Löscht der Daemon ein Token, das der Push-Dienst als ungültig meldet? Vorschlag: ja. Heute schreibt er nur den Status in sein Log.
- Trägt die Mitteilung einen Ton? {{ ref("D111") }} nennt nur den Text. Gebaut ist: kein Ton.

**Quelle:** [Issue 223](https://github.com/seletz/passierschein/issues/223), Schritt 5.
