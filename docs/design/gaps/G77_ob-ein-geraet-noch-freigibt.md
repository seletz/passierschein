---
render_macros: true
id: 'G77'
titel: 'Ob ein Gerät noch freigibt, wenn das Popup am Mac scheitert, ist offen'
bereich: 'Freigabe'
lauf: '2.3'
stand: '2026-12-18'
order: 11
headless: true
type: Gap
kind: design
status: offen
register:
  owner: Stefan
---
# G77 — Ob ein Gerät noch freigibt, wenn das Popup am Mac scheitert, ist offen

{{ design_kopf(page) }}

{{ ref("D114") }} regelt, welche Entscheidung gilt. Die Entscheidung sagt nichts zu einem Popup, das nicht startet, abstürzt oder eine ungültige Antwort gibt. {{ ref("UC22") }} nennt den Fall auch nicht.

**Gebaut ist die strengere Lesart:** Ein Fehler des Popups beendet die Anfrage mit `ui_failed`, wie ohne Gerät. Das gilt auch, wenn ein Gerät die Anfrage gerade zeigt. Das Gerät erhält danach „Abgelaufen“.

Offene Fragen:

- Wartet die Anfrage nach einem Fehler am Mac weiter auf ein Gerät? Das hilft unterwegs, wenn die Freigabe-App am Mac nicht arbeitet. Der Mensch am Mac sieht dann aber nicht, dass eine Anfrage offen ist.
- Was tut die Freigabe-App bei gesperrtem Mac? Meldet sie einen Fehler, gibt ein Gerät in genau dem wichtigsten Fall nichts frei. Kein Test prüft das bisher.

**Vorschlag:** Erst das Verhalten bei gesperrtem Mac messen, dann entscheiden.

**Quelle:** [Issue 223](https://github.com/seletz/passierschein/issues/223), Schritt 4.
