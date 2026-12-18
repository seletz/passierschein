---
render_macros: true
id: 'RI21'
titel: 'Freigaben unterwegs fördern blindes Bestätigen'
bereich: 'Freigabe'
lauf: '2.3'
stand: '2026-12-18'
order: 5
headless: true
status: offen
wahrscheinlichkeit: hoch
auswirkung: hoch
behandlung: [mindern]
register:
  owner: Stefan
---
# RI21 — Freigaben unterwegs fördern blindes Bestätigen

{{ design_kopf(page) }}

**Beschreibung:** Unterwegs liest der Mensch auf einem kleinen Bildschirm und ist abgelenkt. Face ID bestätigt fast ohne Handgriff. {{ ref("RI3") }} wächst dadurch.

**Bewertung:** Die Wahrscheinlichkeit ist hoch. Die Auswirkung ist hoch: Ein Gerät gibt auch test und prod frei ({{ ref("D115") }}). Ein überlesenes Argument trifft dort echte Daten.

**Auslöser:** Viele Mitteilungen in kurzer Zeit oder lange Referenzen auf dem Bildschirm.

**Maßnahme:** Dieselben Regeln wie am Mac: prod nur nach Einschalten und nur für ein Kommando ({{ ref("D136") }}). Umgebung hervorgehoben, Kommando ungekürzt ({{ ref("D129") }}). Kein Häkchen vorab und 1,5 Sekunden Verzögerung ({{ ref("D106") }}). Eine Sekunde Halten vor der Biometrie ({{ ref("D127") }}). Ablehnen ohne Biometrie ({{ ref("D123") }}). Kein Knopf in der Mitteilung ({{ ref("D111") }}). Keine Freigabe auf der Uhr ({{ ref("D118") }}). Das Audit-Log zeigt Entscheidungen je Ort ({{ ref("D119") }}). Eine weitere Hürde für test und prod ist offen ({{ ref("G79") }}).

**Revisit:** nach dem ersten Test am Gerät und nach vier Wochen Betrieb mit dem Vergleich von Mac und Gerät im Audit-Log.

**Quelle:** Bericht [Freigabe auf einem eigenen Gerät](../../explanation/spikes/80-freigabe-auf-einem-geraet.md) und Bericht „App für die Freigabe auf dem Gerät“ ([Pull Request 199](https://github.com/seletz/passierschein/pull/199)), Risiken (Entwürfe).
