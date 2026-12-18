---
render_macros: true
id: 'G52'
titel: 'Das Design nennt keine kanonische Form für das Konto im Audit-Log'
bereich: 'Audit'
lauf: '2.1'
stand: '2026-12-18'
order: 7
headless: true
type: Gap
kind: design
status: geschlossen
beleg:
  wer: Stefan
  datum: '2026-12-18'
  durch: [D93]
  quelle: ['#118']
register:
  owner: Stefan
---
# G52 — Das Design nennt keine kanonische Form für das Konto im Audit-Log

{{ design_kopf(page) }}

{{ ref("D74") }} verlangt das Konto in jedem Ereignis mit einem Vault. Das Feld gehört zur Hash-Kette ({{ ref("D37") }}). Ein Ereignis aus der Zeit vor den Konten hat kein Konto. {{ ref("D36") }} nennt die kanonische Form, legt aber ihre Felder und ihre Version nicht fest.

Der Code kennt zwei Formen. Die Form `a38-audit-v1` gilt für Einträge ohne Kommando. Die Form `a38-audit-v2` gilt für Einträge mit Kommando oder Ausführung ({{ ref("D65") }}). Die Form `a38-audit-v2` entstand in der Umsetzung des exec-Wegs, nicht in einer Entscheidung.

Ein neues Feld ändert den Hash. Die Hashes der älteren Einträge müssen gültig bleiben. Das Design sagt nicht, wie die Form das Konto aufnimmt.

**Vorschlag aus der Entwicklung (zu bestätigen durch den Eigentümer):**

- Das Konto gehört zur Referenz. Jede Referenz eines Eintrags trägt ihr Konto. Ein Bündel nennt so zwei Konten.
- Eine Variable des exec-Wegs trägt das Konto ihrer Referenz.
- Ein Eintrag mit mindestens einem Konto nutzt die neue Form `a38-audit-v3`. Diese Form enthält alle Felder von `a38-audit-v2` und je Referenz und je Variable das Konto nach dem Feld.
- Ein Eintrag ohne Konto behält seine Form `a38-audit-v1` oder `a38-audit-v2`. Das gilt für alte Einträge und für das Fake-Backend.
- `a38 audit verify` erkennt die Form an der Version.

Offene Fragen:

- Gehört das Konto zur Referenz oder einmal zum Eintrag?
- Braucht die Form mit Konto eine neue Version `a38-audit-v3`, oder wächst die Form `a38-audit-v2`?
- Trägt ein Eintrag des Fake-Backends ohne Konto weiter die alte Form?

**Annahme:** {{ ref("D93") }} setzt den Vorschlag als Annahme um. Der Gap bleibt offen, bis der Eigentümer die Annahme bestätigt oder die Erweiterung von `a38-audit-v2` wählt.

**Quelle:** [Issue 118](https://github.com/seletz/passierschein/issues/118), Umsetzung von {{ ref("F26") }}.
