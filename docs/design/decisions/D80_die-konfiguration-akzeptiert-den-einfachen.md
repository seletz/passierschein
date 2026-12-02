---
render_macros: true
id: 'D80'
titel: 'Die Konfiguration akzeptiert den einfachen Merge-Key "<<" vorerst'
bereich: 'Betrieb und Release'
lauf: '2.0'
stand: '2026-12-02'
order: 9
headless: true
status: gueltig
use_cases: [UC11]
beleg:
  wer: Stefan
  datum: '2026-12-02'
---
# D80 — Die Konfiguration akzeptiert den einfachen Merge-Key "<<" vorerst

{{ design_kopf(page) }}

**Entscheidung:** Die Konfiguration akzeptiert den einfachen Merge-Key `<<` als Schlüssel. Das gilt im obersten Abschnitt und in jedem Abschnitt. `internal/yamlstrict` lehnt alle anderen Formen ab:

1. den Merge-Tag (`!!merge`, auch ausführlich oder über eine TAG-Direktive) an jedem anderen Schlüssel, auch an `<<`,
2. `<<` oder den Merge-Tag als Wert,
3. einen leeren Schlüssel und einen Null-Schlüssel (`~`, `null`, `!!null`).

Die Wahl gilt „vorerst“. Eine strengere Wahl braucht eine neue Entscheidung. Sie ersetzt diese Entscheidung.

**Gewählt aus zwei Wegen:**

| Weg | Vorteil | Nachteil |
|---|---|---|
| **Einfachen Merge-Key erlauben** (gewählt) | Eine Datei, die `go.yaml.in/yaml/v3` las, lädt weiter. Der Parser kennt die Form. | Ein Merge-Key im obersten Abschnitt setzt Schlüssel anderer Abschnitte. Die Datei ist schwerer zu lesen. |
| Jeden Merge-Key ablehnen | Eine Datei hat genau eine Lesart. | Eine bestehende Datei bricht beim Start ab. |

**Begründung:** Der Merge-Key ändert keinen Wert, den der Daemon nicht auch aus der Datei liest. Die Prüfung der Schlüssel bleibt streng, wo der Parser eine Form still ignoriert oder nicht mit den bekannten Feldern vergleicht ({{ ref("D49") }}: der Daemon lehnt ungültige Dateien ab).

**Quelle:** [Issue 151](https://github.com/seletz/passierschein/issues/151). Stefan hat die Wahl am 2026-12-02 getroffen. Den Test nennt {{ ref("T51") }}.
