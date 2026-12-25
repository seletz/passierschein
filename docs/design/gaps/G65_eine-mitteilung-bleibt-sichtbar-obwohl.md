---
render_macros: true
id: 'G65'
titel: 'Eine Mitteilung bleibt sichtbar, obwohl die Anfrage schon entschieden ist'
bereich: 'Freigabe'
lauf: '2.3'
stand: '2026-12-18'
order: 8
headless: true
type: Gap
kind: design
status: offen
register:
  owner: Stefan
---
# G65 — Eine Mitteilung bleibt sichtbar, obwohl die Anfrage schon entschieden ist

{{ design_kopf(page) }}

Nach einer Entscheidung am Mac oder nach der Frist zeigt das Gerät die Mitteilung weiter. Der Mensch öffnet die App und findet keine Anfrage.

Offene Fragen:

- Sendet der Daemon eine zweite, stille Nachricht, damit die App die Mitteilung entfernt? Apple sieht dann auch den Zeitpunkt der Entscheidung ({{ ref("RI20") }}).
- Liefert iOS eine stille Nachricht zuverlässig?
- Genügt es, wenn die nächste Mitteilung die vorige ersetzt?

Vorschlag: keine zweite Nachricht. Die App zeigt beim Öffnen „Keine Anfrage wartet.“ und entfernt alte Mitteilungen.

**Quelle:** Bericht „App für die Freigabe auf dem Gerät“ ([Pull Request 199](https://github.com/seletz/passierschein/pull/199)), Gaps (Entwürfe).
