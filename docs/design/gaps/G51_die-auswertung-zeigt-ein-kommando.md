---
render_macros: true
id: 'G51'
titel: 'Die Auswertung zeigt ein Kommando mit einem Wert nach der Ablehnung „Wert im Kommando“'
bereich: 'Audit'
lauf: '2.0'
stand: '2026-12-02'
order: 6
headless: true
type: Gap
kind: design
status: offen
register:
  owner: Stefan
---
# G51 — Die Auswertung zeigt ein Kommando mit einem Wert nach der Ablehnung „Wert im Kommando“

{{ design_kopf(page) }}

Der Daemon schreibt die Ereignisse Anfrage, Entscheidung und Grant mit dem ganzen Kommando, bevor er die Werte liest und prüft ({{ ref("D65") }}, {{ ref("G46") }}). Setzt ein Agent einen Wert in ein Argument oder in das Arbeitsverzeichnis, steht der Wert in diesen Einträgen. Der Daemon lehnt die Auslieferung danach mit `invalid_request` ab. {{ ref("RI14") }} nennt das Speichern des Werts im Audit-Log.

Seit [Pull Request 164](https://github.com/seletz/passierschein/pull/164) zeigt die Auswertung das Kommando:

- `a38 audit list` zeigt Programm und Argumente in der Spalte `COMMAND`.
- Die Detailansicht von `a38 tui` zeigt das ganze Kommando im Abschnitt `COMMAND`.

Die Anzeige kennt den Wert nicht und kann ihn nicht maskieren. Ein Mensch, der die Ablehnung „Wert im Kommando“ untersucht, sieht den Wert deshalb auf dem Bildschirm. Ein Bildschirmfoto oder eine Ausgabe in einer Datei enthält ihn dann auch.

Offene Fragen:

- Nimmt Stefan die Anzeige des Werts als Teil von {{ ref("RI14") }} hin?
- Soll die Auswertung die Argumente der Einträge einer Anfrage mit der Ablehnung „Wert im Kommando“ verbergen und nur einen Hinweis zeigen?
- Soll der Daemon das Kommando in Anfrage, Entscheidung und Grant erst nach der Prüfung schreiben? Das berührt {{ ref("D65") }} und {{ ref("G46") }}.

**Quelle:** Review von [Pull Request 164](https://github.com/seletz/passierschein/pull/164), 2026-12-02. Die Stellen im Code: `internal/broker/exec.go` (Anfrage vor der Prüfung), `cmd/a38/audit.go` und `internal/tui/view.go` (Anzeige).
