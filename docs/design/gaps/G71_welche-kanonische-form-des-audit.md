---
render_macros: true
id: 'G71'
titel: 'Welche kanonische Form des Audit-Logs die Felder des Geräts trägt, ist offen'
bereich: 'Audit'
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
# G71 — Welche kanonische Form des Audit-Logs die Felder des Geräts trägt, ist offen

{{ design_kopf(page) }}

{{ ref("D119") }} nimmt neue Felder und Ereignisse in die Hash-Kette auf. Die Form `a38-audit-v3` ist für das Konto vergeben ({{ ref("D93") }}). Die Form für die Felder des Tailnets ist offen ({{ ref("G61") }}).

Offene Fragen:

- Teilen sich Tailnet und Gerät eine neue Form, oder hat jedes seine eigene? Vorschlag: eine gemeinsame Form mit optionalen Feldern, zusammen mit {{ ref("G61") }} entschieden.
- Trägt ein Eintrag die ganze Bindung oder nur ihren Hash? Mit der ganzen Bindung bleibt die Signatur prüfbar.
- Behält jeder Eintrag ohne Gerät seine heutige Form? Das ist die Bedingung für bestehende Ketten.

**Quelle:** {{ ref("G61") }}; Vorschlag des Designlaufs.
