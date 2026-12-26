---
render_macros: true
id: 'D140'
titel: 'a38 mcp liest die Konfiguration vor jeder Zuordnung eines Projekts neu'
bereich: 'Oberflächen'
lauf: '2.2'
stand: '2026-12-26'
order: 12
headless: true
status: gueltig
use_cases: [UC11, UC15]
beleg:
  wer: Stefan
  datum: '2026-12-26'
  quelle: ['#266']
---
# D140 — a38 mcp liest die Konfiguration vor jeder Zuordnung eines Projekts neu

{{ design_kopf(page) }}

**Entscheidung:**

1. `a38 mcp` lädt die Konfigurationsdatei neu, bevor es einem Arbeitsverzeichnis ein Projekt zuordnet. Das gilt für jeden Aufruf von `run_with_credentials`. Eine Änderung der Projekte wirkt im nächsten Aufruf. Der Mensch verbindet den MCP-Server im Client nicht neu.
2. `a38 mcp` liest dabei immer die ganze Datei. Es vergleicht weder Änderungszeit noch Größe.
3. Fehlt die Datei oder ist sie ungültig, läuft `a38 mcp` weiter. Es gilt der letzte gültige Inhalt. Das Log nennt jeden neuen Fehler einmal. Liegt das Verzeichnis in keinem Projekt, nennt auch die Fehlermeldung diesen Zustand.
4. Beim Start bleibt eine fehlende oder ungültige Datei ein Fehler. `a38 mcp` startet dann nicht.
5. Der Pfad der Datei steht beim Start fest. Ist er ein symbolischer Link, liest `a38 mcp` bei jedem Laden das aktuelle Ziel.
6. Neu geladen werden nur die Projekte. Den Pfad des Agent-Sockets übernimmt `a38 mcp` nur beim Start.

**Die Prüfung des Daemons bleibt maßgeblich** ({{ ref("D64") }}). Der Daemon liest die Datei weiter nur beim Start ({{ ref("D49") }}). Nach `a38 config project add-path` ohne Neustart des Daemons gilt:

- `a38 mcp` kennt den neuen Pfad und sendet die Anfrage.
- Der Daemon kennt ihn nicht und antwortet `not_allowed`.
- `a38 mcp` vergleicht das Projekt aus der Datei mit dem Projekt, das der Daemon der Sitzung gab. Sind sie verschieden, ergänzt es die Meldung um den Neustart des Daemons.

Der Zusatz nennt nur, was `a38 mcp` selbst in der Datei liest. Er sagt nicht, welche Regel der Policy die Anfrage ablehnt. Der Neustart beendet alle Grants ({{ ref("D33") }}). `a38 mcp` verbindet sich danach selbst neu ({{ ref("D95") }}). Ob auch der Daemon neu lädt, ist offen ({{ ref("G87") }}).

**Begründung:**

- Das Projekt eines laufenden Agents ändert sich oft: Ein neuer Ordner für Worktrees kommt dazu. Das Neuverbinden im Client unterbricht den Agent, und keine Meldung nannte es.
- Der Inhalt entscheidet immer. Ein Vergleich von Zeit und Größe übersieht eine Änderung mit gleicher Zeit und gleicher Größe. Er braucht außerdem eigene Regeln für einen Link und für das Umbenennen einer neuen Datei.
- Ein Neuladen nur bei der Meldung „in no project“ übersieht einen entfernten Pfad.
- Die Datei ist klein, und meist wartet der Aufruf ohnehin auf den Menschen. Die Kosten fallen nicht auf.
- Beim Laden löst `a38 mcp` auch die Links in den Pfaden der Projekte neu auf.
- Ein Editor schreibt eine Datei manchmal in Teilen. Der letzte gültige Inhalt überbrückt diesen Moment. Er gibt keine Rechte: Der Daemon prüft jede Anfrage selbst.

**Verhältnis zu anderen Entscheidungen:** {{ ref("D49") }} und {{ ref("D64") }} sagen, dass `a38 mcp` die Konfiguration nicht liest. Dieser Satz gilt nicht mehr. Alle anderen Regeln beider Entscheidungen bleiben, auch „Kein Neuladen im Betrieb“ für den Daemon.

**Quelle:** [Issue 266](https://github.com/seletz/passierschein/issues/266). Der Eigentümer hat das Neuladen am 2026-12-26 entschieden. Die Form (Punkte 2 bis 6) stammt aus der Entwicklung.
