---
render_macros: true
id: 'D81'
titel: 'Der Daemon hat in jeder konfigurierten Welt einen eigenen tsnet-Knoten, und ein Agent in der VM fragt ihn direkt an'
bereich: 'Grenzen und Identität'
lauf: '2.2'
stand: '2026-12-18'
order: 12
headless: true
status: gueltig
use_cases: [UC17, UC18, UC13]
beleg:
  wer: Stefan
  datum: '2026-12-12'
  quelle: ['#181']
redaktion:
  - {datum: '2026-12-18', issue: '#183'}
---
# D81 — Der Daemon hat in jeder konfigurierten Welt einen eigenen tsnet-Knoten, und ein Agent in der VM fragt ihn direkt an

{{ design_kopf(page) }}

**Entscheidung:** Der Daemon `a38 serve` betreibt in jeder Welt der Konfiguration einen eigenen `tsnet`-Knoten mit dem Tag `tag:a38-host`. Eine Welt ist ein Tailnet, in dem VMs mit Agents hängen. Ein Agent in einer VM mit dem Tag `tag:agent` verbindet sich über das Tailnet seiner Welt direkt mit diesem Knoten. Der Bericht des Spikes nennt diesen Weg O1.

- `a38 mcp` in der VM nutzt den Tailscale-Client der VM und eine TCP-Adresse mit Port. `a38 mcp` hat keinen eigenen Knoten.
- Jede Welt hat einen eigenen Knoten mit eigenem Zustand, eigenem Port und eigenem Listener.
- Nennt die Konfiguration keine Welt, startet der Daemon keinen Knoten.
- Der Unix-Socket für den lokalen Agent bleibt ({{ ref("D3") }}).
- Das Protokoll über das Tailnet ist das Agent-Protokoll ({{ ref("D26") }}) über TCP ({{ ref("D85") }}).

**Verhältnis zu anderen Entscheidungen:** Die Entscheidung füllt den offenen Teil von {{ ref("D3") }}, den Transport in die VM. {{ ref("D3") }} bleibt für den lokalen Agent gültig. Die Entscheidung beantwortet den Transport und die Kennung der VM aus {{ ref("G1") }}.

**Sitzung in der VM:** Der Daemon vergibt je Verbindung eine Kennung der Sitzung ({{ ref("D25") }}). Tailscale kennt keinen Prozess. Der Daemon unterscheidet deshalb zwei Agents in derselben VM nicht. Die VM ist die Sitzung, soweit es um die Identität geht. Der Name der Sitzung bleibt eine Angabe von `a38 mcp`.

**Was offen bleibt:** Ein Agent mit Root-Recht in der VM unterscheidet sich nicht von einem anderen Agent in derselben VM. Eine Trennung von Sitzungen innerhalb einer VM leistet dieser Weg nicht. Die Grenzen stehen im [Nachtrag zu den Security Boundaries für das Tailnet](../52-security-boundaries-nachtrag-tailnet.md).

**Begründung:**

- Der Daemon fragt die Identität der VM selbst ab (`WhoIs`). Weder der Agent noch ein anderer Prozess liefert sie.
- Tailscale verschlüsselt und authentifiziert die Knoten. Der Weg braucht keine eigene Kryptografie.
- Ein Knoten je Welt kostet je Welt einen einmaligen Beitrittsschlüssel und eine Regel der Policy.
- Der Spike hat zwei Welten mit je einem Knoten des Daemons in einem Prozess gemessen.

**Quelle:** Stefan am 2026-12-12 in [Issue 181](https://github.com/seletz/passierschein/issues/181): Weg O1. Bericht [Anfrage über das Tailnet](../../explanation/spikes/70-anfrage-ueber-das-tailnet.md), Abschnitt O1; [Spike 40](../../explanation/spikes/40-tailscale-vm-zugang.md).
