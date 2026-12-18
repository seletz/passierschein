---
render_macros: true
id: 'D89'
titel: 'tsnet liegt im darwin-Build und im linux-Build, ohne Upload von Logs an Tailscale'
bereich: 'Betrieb und Release'
lauf: '2.2'
stand: '2026-12-18'
order: 12
headless: true
status: gueltig
use_cases: [UC18]
beleg:
  wer: Stefan
  datum: '2026-12-12'
  quelle: ['#181']
redaktion:
  - {datum: '2026-12-18', issue: '#183'}
---
# D89 — tsnet liegt im darwin-Build und im linux-Build, ohne Upload von Logs an Tailscale

{{ design_kopf(page) }}

**Entscheidung:** Der darwin-Build und der linux-Build von `a38` enthalten `tsnet`. Beide Builds schalten den Upload von Logs durch `tsnet` ab. Das Mittel ist der Build-Tag `ts_omit_logtail`. `tsnet` sendet damit keine Logs an `log.tailscale.com`.

**Folgen für {{ ref("D42") }}:** {{ ref("D42") }} gilt weiter. Der linux-Build enthält kein 1Password-Backend, kein SDK von 1Password und keinen Code für den Schlüsselbund. Der Spike hat gemessen: Die Abhängigkeiten von `tsnet` enthalten unter darwin und linux kein Paket von 1Password, kein `purego` und kein Paket mit `keychain` oder `security` im Namen. {{ ref("T13") }} prüft weiter; {{ ref("T60") }} ergänzt die Prüfung.

**Folgen für {{ ref("D53") }}:** {{ ref("D53") }} gilt weiter. `a38 serve` unter Linux startet nur mit dem Fake-Backend und dient nur Entwicklung und CI. Mit `tsnet` im linux-Build kann ein Test einen Knoten unter Linux starten, zum Beispiel gegen einen Testserver im Testprozess. Ein Daemon unter Linux in einer echten Welt ist kein unterstützter Betrieb.

**Folgen für `a38 mcp`:** `a38 mcp` in der VM nutzt `tsnet` nicht ({{ ref("D81") }}). Der Code liegt trotzdem im Binary.

**Kosten:** Der Spike hat gemessen: `tsnet` kostet rund 15 MB (darwin) und 16 MB (linux) und bringt 37 Go-Module. Die Angriffsfläche und der Aufwand für `govulncheck` wachsen in beiden Builds ({{ ref("RI16") }}, {{ ref("G58") }}).

**Begründung:** Stefan hat beide Builds gewählt. Der Bericht empfahl `tsnet` nur im darwin-Build. Logs an Tailscale verlassen den Mac ohne Zutun des Menschen; das passt nicht zu einem Credential-Broker.

**Quelle:** Stefan am 2026-12-12 in [Issue 181](https://github.com/seletz/passierschein/issues/181). Bericht [Anfrage über das Tailnet](../../explanation/spikes/70-anfrage-ueber-das-tailnet.md), Abschnitt „Build“.
