---
render_macros: true
id: 'D126'
titel: 'Ein Eintrag aus einer VM nutzt die kanonische Form a38-audit-v4'
bereich: 'Audit'
lauf: '2.2'
stand: '2026-12-18'
order: 6
headless: true
status: gueltig
use_cases: [UC17, UC6]
beleg:
  quelle: ['#205']
  notiz: zu bestätigen durch Stefan
  annahme: true
---
# D126 — Ein Eintrag aus einer VM nutzt die kanonische Form a38-audit-v4

{{ design_kopf(page) }}

**Entscheidung (Annahme):** Ein Eintrag mit Feldern des Tailnet-Wegs ({{ ref("D90") }}) nutzt eine eigene kanonische Form mit dem Versionstext `a38-audit-v4`. Das ist die erste Option aus {{ ref("G61") }}. Der Eigentümer bestätigt sie oder wählt eine andere.

1. **Inhalt:** Die Form enthält die Felder 2 bis 25 von `a38-audit-v3` ({{ ref("D93") }}) in derselben Reihenfolge, auch ohne Konto und ohne Kommando. Danach folgt Feld 26: der Text `tailnet`, Welt, Knoten-ID, Name der VM, Zahl der Tags und jeder Tag.
2. **Lokale Einträge:** Ein lokaler Eintrag behält `a38-audit-v1`, `a38-audit-v2` oder `a38-audit-v3`. Die Hashes bestehender Einträge ändern sich nicht.
3. **Weg einer lokalen Anfrage:** `way: unix` steht nicht in der kanonischen Form. Die Form enthält die Herkunft `local`. `a38 audit list --json` leitet `way: unix` daraus ab.
4. **Ablage:** Die Datei hat eine neue Spalte `tailnet` mit einem JSON-Objekt. Bei einem lokalen Eintrag ist sie leer. Der Daemon ergänzt die Spalte in einer älteren Datei. Eine ältere Datei liest sich auch ohne die Spalte.
5. **Vollständigkeit:** Der Daemon schreibt keinen Eintrag einer VM, in dem Welt, Knoten-ID, Name oder Tags fehlen. Ein lokaler Eintrag mit einem dieser Felder ist ein Fehler.
6. **Prüfung:** `a38 audit verify` meldet jede Änderung an den Feldern. Das gilt auch, wenn jemand die Spalte leert.

**Alternative:** Eine gemeinsame Form mit optionalen Feldern. Sie braucht ebenfalls einen neuen Versionstext, weil `a38-audit-v3` vergeben ist. Ein fehlendes Feld braucht dann eine eigene Kennzeichnung in der Form.

**Begründung:** Der Zusatz am Ende folgt dem Muster von {{ ref("D93") }}. Eine bestehende Kette bleibt gültig. Ein neuer Versionstext trennt die Einträge einer VM eindeutig von lokalen Einträgen.

**Quelle:** [Issue 205](https://github.com/seletz/passierschein/issues/205), {{ ref("G61") }}. Annahme aus der Entwicklung.
