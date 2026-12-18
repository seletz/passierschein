---
render_macros: true
id: 'F32'
titel: 'Build mit tsnet ohne Upload von Logs'
bereich: 'Betrieb und Release'
lauf: '2.2'
stand: '2026-12-18'
order: 4
headless: true
status: aktiv
stufe: 5
umsetzung: vorhanden
implementiert: [D89]
use_cases: [UC18]
redaktion:
  - {datum: '2026-12-18', issue: '#183'}
---
# F32 — Build mit tsnet ohne Upload von Logs

{{ design_kopf(page) }}

Der darwin-Build und der linux-Build enthalten `tsnet` und bauen mit dem Build-Tag `ts_omit_logtail`. Die CI prüft, dass kein Binary die Adresse `log.tailscale.com` enthält und dass der linux-Build weiter keinen Code für 1Password und den Schlüsselbund enthält. `govulncheck` prüft die neuen Module.

Setzt auf: Release ({{ ref("F19") }}).

Setzt um: {{ ref("D89") }}.
