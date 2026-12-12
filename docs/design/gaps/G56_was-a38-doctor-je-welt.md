---
render_macros: true
id: 'G56'
titel: 'Was a38 doctor je Welt zeigt, ist offen'
bereich: 'Oberflächen'
lauf: '2.1'
stand: '2026-12-12'
order: 4
headless: true
type: Gap
kind: design
status: offen
register:
  owner: Stefan
---
# G56 — Was a38 doctor je Welt zeigt, ist offen

{{ design_kopf(page) }}

`a38 doctor` hilft bei der Fehlersuche ({{ ref("F20") }}). Mit Welten braucht der Mensch je Welt einen Befund. Was `a38 doctor` dafür zeigt, ist nicht festgelegt.

Mögliche Inhalte je Welt:

- Zustand des Knotens: gestartet, angemeldet, Tag `tag:a38-host`.
- Port und Tag der VMs.
- Zahl der Zuordnungen und der offenen Aufnahmen.
- Erlaubte Umgebungen und Projekte ({{ ref("D88") }}, {{ ref("D92") }}).
- Ob der Upload von Logs abgeschaltet ist ({{ ref("D89") }}).
- Version von `tailscale.com` im Binary ({{ ref("G58") }}).
- Ort und Modus des Zustands ({{ ref("G57") }}).

Offene Fragen:

- Fragt `a38 doctor` den laufenden Daemon über den Admin-Socket, oder liest es selbst Konfiguration und Zustand?
- Darf `a38 doctor` den Zustand öffnen? Der Zustand enthält den privaten Knotenschlüssel. Die Ausgabe darf ihn nie zeigen.
- Prüft `a38 doctor` die Policy des Tailnets? `a38` hat keinen Zugang zur Verwaltung des Tailnets.

**Quelle:** [Issue 183](https://github.com/seletz/passierschein/issues/183), Punkt „was a38 doctor je Welt zeigt“.
