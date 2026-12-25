---
render_macros: true
id: 'G73'
titel: 'Ob der Knoten der App nach dem Anhalten durch iOS sauber neu startet, ist offen'
bereich: 'Oberflächen'
lauf: '2.3'
stand: '2026-12-18'
order: 6
headless: true
type: Gap
kind: design
status: offen
register:
  owner: Stefan
---
# G73 — Ob der Knoten der App nach dem Anhalten durch iOS sauber neu startet, ist offen

{{ design_kopf(page) }}

iOS hält die App im Hintergrund an. Nutzer melden, dass ein Knoten nach etwa 30 Sekunden mit gesperrtem Gerät seine Sockets verliert und sich nicht erholt ([Tailscale Issue 21353](https://github.com/tailscale/tailscale/issues/21353), offen). Der Spike hat das nicht nachgestellt. {{ ref("D122") }} umgeht den Fehler mit einem neuen Knoten je Öffnen.

Offene Fragen:

- Kehrt das Schließen des alten Knotens zurück? Eine Meldung nennt mehr als neun Minuten.
- Läuft ein neuer Knoten neben dem alten mit demselben Zustand sauber?
- Reicht die Zeit, die iOS der App vor dem Anhalten gibt, zum Schließen?
- Genügt notfalls ein Ende des Prozesses, damit die App beim nächsten Öffnen neu beginnt?
- Ändert eine Korrektur in Tailscale die Entscheidung?

Nur ein Test am echten Gerät beantwortet die Fragen ({{ ref("T84") }}).

**Quelle:** Bericht „App für die Freigabe auf dem Gerät“ ([Pull Request 199](https://github.com/seletz/passierschein/pull/199)), Abschnitt „Verhalten im Hintergrund“.
