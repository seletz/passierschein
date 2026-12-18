---
render_macros: true
id: 'D124'
titel: 'a38 world join führt den Beitritt selbst aus und legt den Zustand unter worlds_dir an'
bereich: 'Betrieb und Release'
lauf: '2.2'
stand: '2026-12-18'
order: 14
headless: true
status: gueltig
use_cases: [UC18]
beleg:
  quelle: ['#205']
  notiz: zu bestätigen durch Stefan
  annahme: true
---
# D124 — a38 world join führt den Beitritt selbst aus und legt den Zustand unter worlds_dir an

{{ design_kopf(page) }}

**Entscheidung (Annahme):** Der Befehl heißt `a38 world join <name>`. Er führt den Beitritt selbst aus. Der Daemon ist daran nicht beteiligt.

- Die Welt steht vorher in der Konfiguration (`worlds`). Der Befehl nimmt keine andere Welt an.
- Der Zustand liegt unter `paths.worlds_dir/<name>/`. Der Standard ist `$XDG_STATE_HOME/a38/worlds`, ohne die Variable `~/.local/state/a38/worlds`.
- Verzeichnisse haben den Modus `0700`, Dateien den Modus `0600`. Hat das Verzeichnis einen anderen Modus, startet der Knoten nicht.
- Der Befehl arbeitet in einem temporären Verzeichnis neben dem Ziel. Erst nach dem Beitritt mit `tag:a38-host` benennt er es um. Ein gescheiterter Beitritt hinterlässt keinen Zustand.
- Besteht ein Zustand, bricht der Befehl ab, bevor er den Schlüssel liest.
- Eine Meldung wiederholt kein Argument. Ein Mensch kann den Schlüssel versehentlich als Argument angeben.
- Nach dem Beitritt startet der Mensch den Daemon neu. Der Daemon liest die Konfiguration nur beim Start.
- `a38 world status` zeigt den Zustand jedes Knotens. Der Daemon liefert ihn über den Admin-Socket.

**Begründung:** Der Beitrittsschlüssel läuft so durch genau einen Prozess, der danach endet. Der Admin-Socket trägt kein Geheimnis. Der Vorschlag aus {{ ref("G57") }} für den Ort gilt.

**Alternative:** Der Befehl gibt den Schlüssel über den Admin-Socket an den laufenden Daemon. Der Neustart entfällt dann. Der Schlüssel läuft aber durch das Protokoll und liegt im Speicher des Daemons.

**Offen:** {{ ref("G57") }} bleibt offen, bis Stefan Ort, Schutz und Ablauf bestätigt.

**Quelle:** [Issue 205](https://github.com/seletz/passierschein/issues/205), Umsetzung von Schritt 1.
