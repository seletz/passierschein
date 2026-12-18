---
render_macros: true
id: 'D97'
titel: 'Der Daemon lehnt ein request_exec ab, wenn 64 Auslieferungen warten, und schließt jede wartende Auslieferung beim Ende der Sitzung ab'
bereich: 'Grants und Auslieferung'
lauf: '2.2'
stand: '2026-12-18'
order: 17
headless: true
status: gueltig
use_cases: [UC15]
beleg:
  wer: Koordinator
  quelle: ['#158']
  notiz: zu bestätigen durch Stefan
  annahme: true
---
# D97 — Der Daemon lehnt ein request_exec ab, wenn 64 Auslieferungen warten, und schließt jede wartende Auslieferung beim Ende der Sitzung ab

{{ design_kopf(page) }}

**Entscheidung:** Der Daemon verwirft nie eine wartende Auslieferung und schreibt für jede wartende Auslieferung einen Abschluss. Die Entscheidung ergänzt {{ ref("D65") }} und {{ ref("D77") }}. Sie schließt den zweiten Teil von {{ ref("G49") }}.

1. **Ablehnung:** Eine Sitzung hält höchstens 64 Auslieferungen, die auf ihr `exec_result` warten. Warten 64, lehnt der Daemon ein weiteres `request_exec` ab, bevor er die Freigabeanfrage zeigt: `invalid_request` mit dem Text „too many commands wait for their result“. Das Audit-Log zeigt die Ablehnung als Ereignis `denial`. Der Daemon verwirft keine wartende Auslieferung.
2. **Prüfung vor der Auslieferung:** Der Daemon prüft die Grenze noch einmal, bevor er die Auslieferung schreibt. Füllten parallele Anfragen die Warteschlange während der Freigabe, liefert er nichts aus.
3. **Ende der Sitzung:** Endet eine Sitzung mit wartenden Auslieferungen, schreibt der Daemon je Auslieferung ein Ereignis `execution` ohne Ergebnis. Es hat den Vermerk `no_result`, das Kommando und den Grant der Auslieferung. Es hat keine Felder des Ergebnisses. Das Werkzeug `a38 audit` und `a38 tui` zeigen es als „no result“.
4. **Form des Eintrags:** Die Form der Einträge und die Hash-Kette ändern sich nicht. Das Ereignis `execution` ohne Ergebnis gehört zur bekannten Form v2 mit dem Kommando und ohne Ergebnis. Ältere Ketten bleiben prüfbar.

**Begründung:** Die Auslieferung ohne Ausführung und ohne Grund ließ das Audit-Log offen: Der Leser sieht nicht, ob das Kommando lief. Der Abschluss „kein Ergebnis“ trennt „lief nicht“ und „Ergebnis fehlt“ ({{ ref("D36") }}).

**Annahme:** Stefan hat die Ablehnung statt des Verwerfens und den Abschluss „kein Ergebnis“ noch nicht bestätigt. Die Alternative zum Abschluss ist: Die Auslieferung ohne Ausführung genügt. Dann entfällt Punkt 3. Der Daemon schreibt den Abschluss nur beim Ende der Sitzung, nicht beim Stopp des Daemons: Das Ende des Daemons beendet die Verbindungen und damit die Sitzungen.

**Quelle:** Unabhängiges Review von [Pull Request 115](https://github.com/seletz/passierschein/pull/115), Befund 4. [Issue 158](https://github.com/seletz/passierschein/issues/158).
