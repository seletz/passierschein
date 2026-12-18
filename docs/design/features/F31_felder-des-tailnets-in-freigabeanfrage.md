---
render_macros: true
id: 'F31'
titel: 'Felder des Tailnets in Freigabeanfrage, Audit-Log und a38 tui'
bereich: 'Audit'
lauf: '2.2'
stand: '2026-12-18'
order: 3
headless: true
status: aktiv
stufe: 5
umsetzung: vorhanden
implementiert: [D90]
use_cases: [UC17, UC6]
redaktion:
  - {datum: '2026-12-18', issue: '#183'}
---
# F31 — Felder des Tailnets in Freigabeanfrage, Audit-Log und a38 tui

{{ design_kopf(page) }}

Das Audit-Log speichert in jedem Ereignis einer Anfrage über das Tailnet die Felder `way`, `world`, `node_id`, `vm_name` und `tags` als Teil der Hash-Kette. Die Freigabeanfrage zeigt Welt und Namen der VM als geprüfte Fakten. `a38 tui` zeigt Welt und VM in den Listen der Freigaben und der Ereignisse. Das braucht ein neues Feld in der Nachricht an die Freigabe-App, eine Änderung der Swift-App und neue Felder im Schema des Audit-Logs.

Setzt auf: Audit-Log ({{ ref("F7") }}), Freigabe-App ({{ ref("F11") }}), `a38 tui` ({{ ref("F13") }}).

Setzt um: {{ ref("D90") }}.
