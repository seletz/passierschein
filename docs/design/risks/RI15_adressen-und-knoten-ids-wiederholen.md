---
render_macros: true
id: 'RI15'
titel: 'Adressen und Knoten-IDs wiederholen sich zwischen den Welten, und eine Zuordnung ohne Welt verwechselt VMs'
bereich: 'Grenzen und Identität'
lauf: '2.2'
stand: '2026-12-18'
order: 3
headless: true
status: offen
wahrscheinlichkeit: mittel
auswirkung: hoch
behandlung: [vermeiden]
redaktion:
  - {datum: '2026-12-18', issue: '#183'}
register:
  owner: Stefan
---
# RI15 — Adressen und Knoten-IDs wiederholen sich zwischen den Welten, und eine Zuordnung ohne Welt verwechselt VMs

{{ design_kopf(page) }}

**Beschreibung:** Zwei Welten vergeben dieselben Adressen. Im Testserver vergeben sie auch dieselben Knoten-IDs. Eine Zuordnung, ein Grant oder ein Eintrag mit Knoten-ID ohne Welt verwechselt dann die VM einer Welt mit der VM einer anderen. Eine VM aus einer Welt erhielte so die Rechte einer VM aus einer anderen Welt.

**Bewertung:** Die Wahrscheinlichkeit ist mittel: Der Fehler entsteht leicht in Code, der Knoten-IDs als Schlüssel nutzt. Die Auswirkung ist hoch: Eine VM erreicht Projekte und Vaults einer fremden Welt.

**Auslöser:** Eine Zuordnung, eine Sitzung oder eine Tabelle im Daemon nutzt die Knoten-ID oder die Adresse allein als Schlüssel.

**Maßnahme:** Welt und Knoten-ID sind immer ein Paar ({{ ref("D83") }}). Die Welt folgt nur aus dem annehmenden Knoten. {{ ref("T55") }} prüft zwei Welten mit derselben Knoten-ID.

**Revisit:** mit der Umsetzung von {{ ref("F28") }} und nach dem Test im echten Tailnet ({{ ref("G59") }}).

**Quelle:** Bericht [Anfrage über das Tailnet](../../explanation/spikes/70-anfrage-ueber-das-tailnet.md), Risiken (Entwürfe).
