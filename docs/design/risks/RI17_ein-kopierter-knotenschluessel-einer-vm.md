---
render_macros: true
id: 'RI17'
titel: 'Ein kopierter Knotenschlüssel einer VM wirkt weiter, bis der Mensch die VM entfernt'
bereich: 'Grenzen und Identität'
lauf: '2.2'
stand: '2026-12-18'
order: 4
headless: true
status: offen
wahrscheinlichkeit: niedrig
auswirkung: mittel
behandlung: [mindern]
redaktion:
  - {datum: '2026-12-18', issue: '#183'}
register:
  owner: Stefan
---
# RI17 — Ein kopierter Knotenschlüssel einer VM wirkt weiter, bis der Mensch die VM entfernt

{{ design_kopf(page) }}

**Beschreibung:** Ein Agent mit Root-Recht in der VM kopiert den Zustand von `tailscaled` mit dem Knotenschlüssel. Mit der Kopie tritt er an einem anderen Ort als dieselbe VM auf. Der Daemon sieht dieselbe Welt und dieselbe Knoten-ID. Er tritt nie als andere VM auf ([Spike 40](../../explanation/spikes/40-tailscale-vm-zugang.md)).

**Bewertung:** Die Wahrscheinlichkeit ist niedrig: Ein Agent tut das nicht aus Versehen. Die Auswirkung ist mittel: Die Kopie hat nur die Rechte der VM. Ein Grant gilt je Verbindung; eine neue Verbindung braucht eine neue Freigabe, und die Freigabeanfrage zeigt die VM.

**Auslöser:** Ein gekaperter Agent mit Root-Recht in der VM.

**Maßnahme:** Der Mensch entfernt die VM in `a38 tui` und den Knoten in der Admin-Konsole ({{ ref("UC19") }}). Das Audit-Log zeigt jede Anfrage mit Welt und Knoten-ID ({{ ref("D90") }}). Wie der Mensch eine Kopie erkennt, ist offen ({{ ref("G54") }}).

**Revisit:** mit der Antwort auf {{ ref("G54") }}.

**Quelle:** Bericht [Anfrage über das Tailnet](../../explanation/spikes/70-anfrage-ueber-das-tailnet.md), Abschnitt „Identität“.
