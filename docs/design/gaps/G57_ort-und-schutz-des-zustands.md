---
render_macros: true
id: 'G57'
titel: 'Ort und Schutz des Zustands der Knoten je Welt sind offen'
bereich: 'Grenzen und Identität'
lauf: '2.2'
stand: '2026-12-18'
order: 10
headless: true
type: Gap
kind: design
status: offen
redaktion:
  - {datum: '2026-12-18', issue: '#183'}
register:
  owner: Stefan
---
# G57 — Ort und Schutz des Zustands der Knoten je Welt sind offen

{{ design_kopf(page) }}

Jeder Knoten einer Welt hat einen Zustand. Der Zustand enthält den privaten Knotenschlüssel. Der Spike hat gemessen: Die Datei hat den Modus `0600` und enthält den Beitrittsschlüssel nicht. Wer den Zustand kopiert, tritt in der Welt als Knoten des Daemons mit `tag:a38-host` auf. Er nimmt dann Anfragen der VMs an: Referenzen und Namen der Sitzungen. Er kann gefälschte Werte zurückgeben ({{ ref("RI18") }}).

Vorschlag: Der Zustand liegt unter `$XDG_STATE_HOME/a38/worlds/<welt>/`, ohne die Variable unter `~/.local/state/a38/worlds/<welt>/`. Das Verzeichnis hat den Modus `0700`.

Offene Fragen:

- Genügt eine Datei mit `0600`? Ein Prozess desselben Benutzers liest sie ({{ ref("RI5") }}).
- Hält ein eigener `ipn.StateStore` den Knotenschlüssel im Schlüsselbund? [Spike 50](../../explanation/spikes/50-token-im-schluesselbund.md) zeigt die Grenzen des Schlüsselbunds gegenüber Prozessen desselben Benutzers.
- Schließt `a38` das Verzeichnis von Sicherungen wie Time Machine aus?
- Wer führt den Beitritt aus: der Befehl selbst, der den Zustand anlegt und endet, oder der laufende Daemon, dem der Befehl den Schlüssel über den Admin-Socket gibt ({{ ref("D86") }})?
- Wie erkennt der Mensch, dass ein Zustand kopiert wurde?

**Quelle:** Bericht [Anfrage über das Tailnet](../../explanation/spikes/70-anfrage-ueber-das-tailnet.md), Abschnitt „Beitrittsschlüssel je Welt“; [Issue 183](https://github.com/seletz/passierschein/issues/183).
