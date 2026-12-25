---
render_macros: true
id: 'D133'
titel: 'Ein Eintrag mit Feldern des Geräts nutzt die kanonische Form a38-audit-v5'
bereich: 'Audit'
lauf: '2.3'
stand: '2026-12-18'
order: 7
headless: true
status: gueltig
use_cases: [UC21, UC22]
beleg:
  quelle: ['#223']
  notiz: zu bestätigen durch Stefan
  annahme: true
---
# D133 — Ein Eintrag mit Feldern des Geräts nutzt die kanonische Form a38-audit-v5

{{ design_kopf(page) }}

**Entscheidung (Annahme):** Ein Eintrag mit Feldern des Geräts ({{ ref("D119") }}) nutzt eine eigene kanonische Form mit dem Versionstext `a38-audit-v5`. Der Eigentümer bestätigt sie oder wählt eine andere ({{ ref("G71") }}).

1. **Inhalt:** Die Form enthält die Felder 2 bis 26 von `a38-audit-v4` ({{ ref("D126") }}) in derselben Reihenfolge. Bei einem lokalen Eintrag ist der Weg in Feld 26 leer. Danach folgt Feld 27: der Text `device`, Ort der Freigabe, Name, Knoten-ID, Fingerabdruck, Bindung, Signatur und Zeit der Mitteilung.
2. **Andere Einträge:** Nur bei eingeschalteter Freigabe auf dem Gerät nennt auch eine Entscheidung am Mac ihren Ort. Jeder Eintrag ohne Felder des Geräts behält seine Form. Die Hashes bestehender Einträge ändern sich nicht.
3. **Bindung:** Der Eintrag trägt die ganze Bindung und die Signatur, nicht nur einen Hash. Die Signatur bleibt so prüfbar.
4. **Ablage:** Die Datei hat eine neue Spalte `device` mit einem JSON-Objekt. Der Daemon ergänzt sie in einer älteren Datei. Eine ältere Datei liest sich auch ohne die Spalte.
5. **Prüfung:** `a38 audit verify` meldet jede Änderung an den Feldern.

**Alternative:** Eine gemeinsame Form für Tailnet und Gerät mit optionalen Feldern. Das ist der Vorschlag aus {{ ref("G71") }}. Er setzt voraus, dass `a38-audit-v4` noch nicht vergeben ist. {{ ref("D126") }} vergibt sie.

**Begründung:** Der Zusatz am Ende folgt dem Muster von {{ ref("D93") }} und {{ ref("D126") }}. Die Wahl der Form steht im Code an einer Stelle.

**Quelle:** [Issue 223](https://github.com/seletz/passierschein/issues/223), {{ ref("G71") }}. Annahme aus der Entwicklung.
