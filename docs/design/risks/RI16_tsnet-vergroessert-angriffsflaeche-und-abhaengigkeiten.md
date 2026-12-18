---
render_macros: true
id: 'RI16'
titel: 'tsnet vergrößert Angriffsfläche und Abhängigkeiten in beiden Builds'
bereich: 'Betrieb und Release'
lauf: '2.2'
stand: '2026-12-18'
order: 1
headless: true
status: offen
wahrscheinlichkeit: mittel
auswirkung: hoch
behandlung: [mindern]
redaktion:
  - {datum: '2026-12-18', issue: '#183'}
register:
  owner: Stefan
---
# RI16 — tsnet vergrößert Angriffsfläche und Abhängigkeiten in beiden Builds

{{ design_kopf(page) }}

**Beschreibung:** `tsnet` bringt einen eigenen Netzwerkstapel, WireGuard und 37 Go-Module in das Binary ({{ ref("D89") }}). Der Code läuft im Daemon, dem einzigen Prozess mit Zugriff auf 1Password ({{ ref("D1") }}). Eine Lücke in diesem Code ist aus dem Tailnet erreichbar. Mit beiden Builds wächst auch der linux-Build um rund 16 MB.

**Bewertung:** Die Wahrscheinlichkeit ist mittel: Der Spike fand mit der gemessenen Version schon einen erreichbaren Befund von `govulncheck`. Die Auswirkung ist hoch: Ein Angriff auf den Daemon erreicht 1Password ({{ ref("RI4") }}).

**Auslöser:** Ein Befund in `tailscale.com` oder einer seiner Abhängigkeiten; eine Version von `tailscale.com`, die hinter den Korrekturen zurückbleibt.

**Maßnahme:** Der Listener einer Welt bedient nur das Agent-Protokoll ({{ ref("D85") }}). Nur aufgenommene VMs erreichen ihn ({{ ref("D84") }}). Der Upload von Logs ist abgeschaltet ({{ ref("D89") }}). `govulncheck` läuft in der CI. Wie die Version festgelegt und gehoben wird, ist offen ({{ ref("G58") }}).

**Revisit:** mit der Antwort auf {{ ref("G58") }} und bei jedem Befund von `govulncheck` in `tailscale.com`.

**Quelle:** Bericht [Anfrage über das Tailnet](../../explanation/spikes/70-anfrage-ueber-das-tailnet.md), Abschnitt „Build“.
