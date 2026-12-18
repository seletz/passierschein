---
render_macros: true
id: 'G58'
titel: 'Wie a38 die Version von tailscale.com festlegt und Befunde von govulncheck darin behandelt, ist offen'
bereich: 'Betrieb und Release'
lauf: '2.2'
stand: '2026-12-18'
order: 6
headless: true
type: Gap
kind: design
status: offen
redaktion:
  - {datum: '2026-12-18', issue: '#183'}
register:
  owner: Stefan
---
# G58 — Wie a38 die Version von tailscale.com festlegt und Befunde von govulncheck darin behandelt, ist offen

{{ design_kopf(page) }}

Mit {{ ref("D89") }} liegt `tailscale.com` in beiden Builds. Der Spike hat mit `tailscale.com` v1.106.5 gemessen. Diese Version bringt `golang.org/x/net` v0.62.0 mit. `govulncheck` fand damit einen erreichbaren Befund (GO-2026-7051, IDNA in `net/http`). Mit `golang.org/x/net` v0.64.0 fand `govulncheck` keinen Befund.

Offene Fragen:

- Legt `go.mod` eine feste Version von `tailscale.com` fest, und hebt Renovate sie wie jede andere Abhängigkeit?
- Darf `a38` eine Abhängigkeit von `tailscale.com`, etwa `golang.org/x/net`, über die Version heben, die `tailscale.com` verlangt?
- Wie schnell folgt `a38` einem Release von `tailscale.com` mit einer Sicherheitskorrektur?
- Bricht ein Befund von `govulncheck` in einem Paket von `tsnet` den Release ab, wie heute jeder Befund (`mise run vuln`)?
- Braucht der Build eine Liste der Pakete von `tsnet`, die der Daemon wirklich erreicht?

**Quelle:** Bericht [Anfrage über das Tailnet](../../explanation/spikes/70-anfrage-ueber-das-tailnet.md), Abschnitt „Build“; [Issue 183](https://github.com/seletz/passierschein/issues/183).
