---
render_macros: true
id: 'G54'
titel: 'Wie der Mensch eine VM entfernt und was ein Abbild einer VM mit der Zuordnung macht, ist offen'
bereich: 'Grenzen und Identität'
lauf: '2.2'
stand: '2026-12-18'
order: 9
headless: true
type: Gap
kind: design
status: offen
redaktion:
  - {datum: '2026-12-18', issue: '#183'}
register:
  owner: Stefan
---
# G54 — Wie der Mensch eine VM entfernt und was ein Abbild einer VM mit der Zuordnung macht, ist offen

{{ design_kopf(page) }}

{{ ref("D87") }} legt die Aufnahme fest und sagt, dass `a38 tui` eine Zuordnung ändert und entfernt. Offen bleibt, was das Entfernen umfasst und wie Abbilder einer VM wirken.

- **Entfernen:** Die Zuordnung verschwindet aus der Konfiguration. Der Knoten bleibt im Tailnet, bis der Mensch ihn in der Admin-Konsole entfernt. `a38` hat keinen Zugang zur Verwaltung des Tailnets und soll keinen bekommen.
- **Abbild und Klon:** Ein Abbild einer VM enthält den Zustand von `tailscaled` mit dem Knotenschlüssel. Ein Klon tritt mit demselben Knoten auf. Zwei laufende Kopien sind für den Daemon eine VM. Ein Abbild nach dem Entfernen bringt den Knoten zurück, wenn der Knoten im Tailnet noch existiert.
- **Neuer Beitritt:** Nach [Spike 40](../../explanation/spikes/40-tailscale-vm-zugang.md) ändert ein neuer Beitritt der VM die Knoten-ID (Annahme). Die VM braucht dann eine neue Aufnahme.

Offene Fragen:

- Erinnert `a38 tui` beim Entfernen daran, den Knoten im Tailnet zu entfernen?
- Wie erkennt der Mensch zwei Kopien einer VM?
- Läuft eine Zuordnung nach einer Frist ab?
- Löst der erste Versuch einer unbekannten VM eine Meldung außerhalb von `a38 tui` aus, etwa ein Popup?
- Gilt eine Zuordnung nach dem Zurücksetzen einer VM auf ein Abbild weiter?

**Quelle:** [Issue 183](https://github.com/seletz/passierschein/issues/183); Bericht [Anfrage über das Tailnet](../../explanation/spikes/70-anfrage-ueber-das-tailnet.md), Gaps (Entwürfe).
