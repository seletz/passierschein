---
render_macros: true
id: 'T60'
titel: 'Beide Builds enthalten tsnet ohne Upload von Logs, und der linux-Build bleibt ohne Code für 1Password'
bereich: 'Betrieb und Release'
lauf: '2.2'
stand: '2026-12-18'
order: 7
headless: true
status: aktiv
umsetzung: teilweise
beweist: [F32, D89, D42]
redaktion:
  - {datum: '2026-12-18', issue: '#183'}
---
# T60 — Beide Builds enthalten tsnet ohne Upload von Logs, und der linux-Build bleibt ohne Code für 1Password

{{ design_kopf(page) }}

**Form:** Prüfung in der CI, neben {{ ref("T13") }}.

**Schritte:**

1. `go list -deps` für den darwin-Build und den linux-Build.
2. Suche nach der Zeichenkette `log.tailscale.com` in beiden Binaries.
3. `go list -deps` für den linux-Build: Suche nach Paketen von 1Password, `purego` und Paketen mit `keychain` oder `security` im Namen.

**Erwartung:** 1 enthält `tailscale.com/tsnet` in beiden Builds. 2 findet die Zeichenkette in keinem Binary. 3 findet keines dieser Pakete.

**Scheitert, wenn:** ein Build ohne `ts_omit_logtail` entsteht, oder der linux-Build Code für 1Password oder den Schlüsselbund enthält.

Belegt: {{ ref("F32") }}, {{ ref("D89") }}, {{ ref("D42") }}.
