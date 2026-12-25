---
render_macros: true
id: 'D119'
titel: 'Das Audit-Log nennt den Ort der Entscheidung, das Gerät und die signierte Bindung'
bereich: 'Audit'
lauf: '2.3'
stand: '2026-12-18'
order: 6
headless: true
status: gueltig
use_cases: [UC22, UC23, UC21, UC24, UC6]
beleg:
  notiz: zu bestätigen durch Stefan
  annahme: true
---
# D119 — Das Audit-Log nennt den Ort der Entscheidung, das Gerät und die signierte Bindung

{{ design_kopf(page) }}

**Entscheidung (Annahme):** Das Audit-Log nennt für jede Entscheidung, wo sie entstand. Die Namen der Felder sind Vorschläge.

| Feld | Inhalt |
|---|---|
| `decided_via` | `mac` oder `device` |
| `device` | Name des Geräts aus der Liste |
| `device_key_fp` | Fingerabdruck des Schlüssels |
| `binding` | die signierte Bindung, ohne Secret-Wert |
| `signature` | die Signatur des Geräts |
| `notice_sent_at` | Zeitpunkt der Mitteilung, falls gesendet |

Neue Ereignisse:

- Aufnahme geöffnet, Gerät eingetragen, Gerät bestätigt, Gerät entfernt;
- Entscheidung abgelehnt, mit Grund. Der Daemon fasst viele gleiche Versuche eines Knotens zusammen.

Regeln:

- Die Felder gehören zur Hash-Kette ({{ ref("D37") }}). Das Feld `way` aus {{ ref("D90") }} nennt weiter den Weg der Anfrage, nicht den der Entscheidung.
- Das Gerätetoken und der APNs-Schlüssel stehen nie im Audit-Log oder in einem Log.
- `a38 tui` zeigt Gerät und Ort der Entscheidung.

**Begründung:** Nach einem Verlust muss der Mensch jede Entscheidung des Geräts finden ({{ ref("UC24") }}). Mit Bindung und Signatur ist sie später prüfbar.

**Offen:** Die kanonische Form der Einträge ({{ ref("G71") }}).

**Quelle:** Bericht [Freigabe auf einem eigenen Gerät](../../explanation/spikes/80-freigabe-auf-einem-geraet.md) und Bericht „App für die Freigabe auf dem Gerät“ ([Pull Request 199](https://github.com/seletz/passierschein/pull/199)), jeweils Zeile zu {{ ref("D36") }} oder {{ ref("D90") }}.
