---
render_macros: true
id: 'G75'
titel: 'Der Knoten einer Welt öffnet neben dem Port der Welt den Dienst PeerAPI von tsnet'
bereich: 'Grenzen und Identität'
lauf: '2.2'
stand: '2026-12-18'
order: 12
headless: true
type: Gap
kind: design
status: offen
register:
  owner: Stefan
---
# G75 — Der Knoten einer Welt öffnet neben dem Port der Welt den Dienst PeerAPI von tsnet

{{ design_kopf(page) }}

{{ ref("D85") }} sagt: Der Knoten einer Welt öffnet nur den Port der Welt. `tsnet` startet zusätzlich den Dienst PeerAPI im Tailnet. Das zeigt der Quelltext von `tailscale.com` v1.106.7 (`initPeerAPIListenerLocked` in `ipn/ipnlocal/local.go`). Der Dienst hat einen eigenen, zufälligen Port. Er bedient nicht das Agent-Protokoll und gibt keinen Wert aus `a38` aus. Er vergrößert aber die Angriffsfläche ({{ ref("RI16") }}).

Offene Fragen:

- Baut `a38` mit dem Build-Tag `ts_omit_peerapiserver`? Der Build-Tag entfernt den Dienst. Er ist nicht gemessen.
- Genügt die Policy des Tailnets? Sie erlaubt einer VM nur den Port der Welt.

**Quelle:** [Issue 205](https://github.com/seletz/passierschein/issues/205), Umsetzung von Schritt 1.
