---
render_macros: true
id: 'T51'
titel: 'Die Konfiguration akzeptiert nur den einfachen Merge-Key'
bereich: 'Betrieb und Release'
lauf: '2.0'
stand: '2026-12-02'
order: 6
headless: true
status: aktiv
umsetzung: vorhanden
beweist: [D80, F15]
---
# T51 — Die Konfiguration akzeptiert nur den einfachen Merge-Key

{{ design_kopf(page) }}

**Form:** Tabellengetriebene Go-Tests über Konfigurationsdateien und über `internal/yamlstrict`. Kein Daemon, kein Schlüsselbund.

**Fälle:**

1. Ein Merge-Key `<<` in einem Abschnitt (`grant`) und im obersten Abschnitt.
2. Der Merge-Tag an einem anderen Schlüssel oder an `<<`, `<<` oder der Merge-Tag als Wert, ein leerer Schlüssel und ein Null-Schlüssel.

**Erwartung:** Fall 1 lädt, und der Wert aus dem Merge-Key gilt. Fall 2 bricht das Laden ab. Die Meldung nennt die Zeile und keinen Wert.

**Scheitert, wenn:** der einfache Merge-Key abgelehnt wird oder eine Form aus Fall 2 lädt.

Beweist {{ ref("D80") }}. Die Tests sind `TestParseYAMLAccepts`, `TestParseYAMLRejects` (`internal/config`) und `TestCheckKeys` (`internal/yamlstrict`).
