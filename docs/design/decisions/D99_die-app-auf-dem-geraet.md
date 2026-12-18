---
render_macros: true
id: 'D99'
titel: 'Die App auf dem Gerät und der Daemon hängen für die Freigabe in genau einem Tailnet, nicht in jeder Welt'
bereich: 'Grenzen und Identität'
lauf: '2.3'
stand: '2026-12-18'
order: 18
headless: true
status: gueltig
use_cases: [UC22, UC21]
beleg:
  wer: Stefan
  datum: '2026-12-18'
  quelle: ['#197']
---
# D99 — Die App auf dem Gerät und der Daemon hängen für die Freigabe in genau einem Tailnet, nicht in jeder Welt

{{ design_kopf(page) }}

**Entscheidung:** Die App auf dem Gerät und der Daemon treffen sich in genau einem Tailnet. Die App hängt nicht in jeder Welt.

- Der Daemon bedient alle Welten in einem Prozess ({{ ref("D81") }}). Ein Weg vom Gerät zum Daemon genügt deshalb für Anfragen aus jeder Welt.
- Der Weg der Freigabe führt nicht durch die Welt der Anfrage.
- Die Welt einer Anfrage folgt weiter aus dem Knoten, der die Anfrage annahm ({{ ref("D83") }}). Die Freigabe ändert sie nicht.

**Begründung:** Stefan arbeitet oft in einem Tailnet, während eine Anfrage aus einer anderen Welt wartet. Die App von Tailscale hat auf iOS nur ein Tailnet aktiv.

**Offen:** Welches Tailnet es ist ({{ ref("D105") }}, Annahme) und wie die App hineinkommt ({{ ref("D104") }}, Annahme).

**Quelle:** Stefan am 2026-12-18 in [Issue 197](https://github.com/seletz/passierschein/issues/197).
