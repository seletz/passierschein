---
render_macros: true
id: 'G66'
titel: 'Wie der Mensch ein verlorenes Gerät ohne Mac sperrt, ist offen'
bereich: 'Grenzen und Identität'
lauf: '2.3'
stand: '2026-12-18'
order: 13
headless: true
type: Gap
kind: design
status: offen
register:
  owner: Stefan
---
# G66 — Wie der Mensch ein verlorenes Gerät ohne Mac sperrt, ist offen

{{ design_kopf(page) }}

{{ ref("D120") }} entfernt ein Gerät am Mac. Verliert der Mensch das Gerät unterwegs, sitzt er meist nicht am Mac. {{ ref("UC24") }} nennt einen Weg: Er entfernt den Knoten der App in der Admin-Konsole des Tailnets.

Offene Fragen:

- Genügt dieser Weg? Er braucht einen anderen Rechner und die Anmeldung beim Tailnet.
- Darf ein zweites aufgenommenes Gerät ein anderes sperren? {{ ref("D120") }} verbietet es heute.
- Läuft eine Aufnahme nach einer Zeit ohne Nutzung ab?
- Trägt der Rückfall mit der App von Tailscale ({{ ref("D104") }}) denselben Weg? Der Mensch sperrt dann das ganze Gerät im Tailnet.
- Wie zieht der Mensch auf ein neues Gerät um?

**Quelle:** Bericht „App für die Freigabe auf dem Gerät“ ([Pull Request 199](https://github.com/seletz/passierschein/pull/199)), Gaps (Entwürfe); Vorschlag des Designlaufs.
