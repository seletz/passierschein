---
render_macros: true
id: 'D96'
titel: 'Je Sitzung schreibt der Daemon höchstens 10 Fehler für exec_result ohne Auslieferung'
bereich: 'Grants und Auslieferung'
lauf: '2.2'
stand: '2026-12-18'
order: 16
headless: true
status: gueltig
use_cases: [UC15]
beleg:
  wer: Koordinator
  quelle: ['#158']
  notiz: zu bestätigen durch Stefan
  annahme: true
---
# D96 — Je Sitzung schreibt der Daemon höchstens 10 Fehler für exec_result ohne Auslieferung

{{ design_kopf(page) }}

**Entscheidung:** Der Daemon begrenzt die Einträge für ein `exec_result` ohne Auslieferung je Sitzung. Die Entscheidung ergänzt {{ ref("D65") }} und {{ ref("D77") }}. Sie schließt den ersten Teil von {{ ref("G49") }}.

1. **Grenze:** Je Sitzung schreibt der Daemon höchstens 10 Fehler für ein `exec_result` ohne Auslieferung (Ereignis `error`, Code `invalid_request`).
2. **Eintrag der Grenze:** Beim 11. solchen `exec_result` schreibt der Daemon einen Eintrag mit dem Vermerk `exec_result_limit_reached`. Danach schreibt er für diese Sitzung nichts mehr für ein `exec_result` ohne Auslieferung. Er zählt nur.
3. **Eintrag beim Ende der Sitzung:** Hat der Daemon Fehler nicht geschrieben, schreibt er beim Ende der Sitzung einen Eintrag mit der Zahl der nicht geschriebenen Fehler (`exec_result_suppressed`). Sonst schreibt er keinen Eintrag.
4. **Antwort:** Die Antwort an den Client bleibt `invalid_request` mit einem Text, der nennt, dass keine Auslieferung auf dieses Ergebnis wartet. Nach der Grenze nennt der Text zusätzlich, dass der Daemon den Fehler nicht mehr in das Audit-Log schreibt.
5. **Zähler:** Der Zähler gilt je Sitzung und lebt im Speicher. Eine neue Sitzung beginnt bei 0. Die Hash-Kette und die Form der Einträge ändern sich nicht ({{ ref("D37") }}). Ältere Ketten bleiben prüfbar.

**Begründung:** Ein fehlerhafter oder bösartiger Client füllt sonst das Audit-Log und den Speicherplatz. Das Audit-Log braucht trotzdem einen Beleg, dass der Client es versucht hat. Der Eintrag der Grenze und der Eintrag am Ende der Sitzung liefern ihn mit zwei Einträgen.

**Annahme:** Die Werte 10 und der zweite Eintrag am Ende der Sitzung sind die Werte aus dem Vorschlag von {{ ref("G49") }}. Stefan hat sie noch nicht bestätigt. Die Zahl steht als Konstante im Daemon (`maxExecResultErrors`), nicht in der Konfiguration. Wählt Stefan einen anderen Wert, ändert sich nur die Konstante und der Text dieser Entscheidung.

**Quelle:** Unabhängiges Review von [Pull Request 115](https://github.com/seletz/passierschein/pull/115), Befund 4. [Issue 158](https://github.com/seletz/passierschein/issues/158).
