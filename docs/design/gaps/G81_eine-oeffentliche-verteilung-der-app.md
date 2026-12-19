---
render_macros: true
id: 'G81'
titel: 'Eine öffentliche Verteilung der App über TestFlight ist nicht entworfen und scheitert heute an TailscaleKit'
bereich: 'Betrieb und Release'
lauf: '2.3'
stand: '2026-12-18'
order: 10
headless: true
type: Gap
kind: design
status: offen
register:
  owner: Stefan
---
# G81 — Eine öffentliche Verteilung der App über TestFlight ist nicht entworfen und scheitert heute an TailscaleKit

{{ design_kopf(page) }}

{{ ref("D116") }} nennt TestFlight für den Fall, dass Stefan die App veröffentlicht. Nach Bericht 81 weist App Store Connect TailscaleKit heute ab.

Offene Fragen:

- Wie besteht der eigene Bau von TailscaleKit die Prüfung von App Store Connect?
- Was verlangt die Prüfung von Apple für öffentliche Tester?
- Wie nutzt ein fremder Tester die App? Er braucht einen eigenen Daemon und ein eigenes Tailnet. Den APNs-Schlüssel dieser App darf er nicht erhalten. Ohne ihn sendet sein Daemon keine Mitteilung ({{ ref("D110") }}).
- Wer baut alle 90 Tage neu?

**Quelle:** Bericht „App für die Freigabe auf dem Gerät“ ([Pull Request 199](https://github.com/seletz/passierschein/pull/199)), Abschnitt „Aufwand und Betrieb“; Anmerkung von Stefan zu Frage A7.
