---
render_macros: true
id: 'D120'
titel: 'Das Entfernen eines Geräts wirkt sofort und beendet die Grants, die das Gerät freigab'
bereich: 'Grants und Auslieferung'
lauf: '2.3'
stand: '2026-12-18'
order: 17
headless: true
status: gueltig
use_cases: [UC24]
beleg:
  notiz: zu bestätigen durch Stefan
  annahme: true
---
# D120 — Das Entfernen eines Geräts wirkt sofort und beendet die Grants, die das Gerät freigab

{{ design_kopf(page) }}

**Entscheidung (Annahme):** Der Mensch entfernt ein Gerät in `a38 tui` oder über den Admin-Socket ({{ ref("D44") }}).

- Das Entfernen wirkt ohne Neustart des Daemons.
- Der Daemon löscht Schlüssel und Gerätetoken und verwirft jeden offenen Einmalwert des Geräts.
- Der Daemon beendet jeden Grant, den das Gerät freigab. Grants vom Mac bleiben.
- Das Entfernen braucht kein Touch ID. Es nimmt nur Rechte weg.
- Ein Gerät entfernt weder sich selbst noch ein anderes Gerät über das Tailnet.

**Optionen für die Grants:**

- **Grants des Geräts enden (Vorschlag):** sicher bei Verlust; Agents fragen neu an.
- Grants bleiben bis zu ihrer Laufzeit: ruhiger beim Wechsel eines Geräts.

**Grenze:** Ein ausgelieferter Wert bleibt beim Agent ({{ ref("RI11") }}). Unterwegs hilft nur das Entfernen des Knotens in der Admin-Konsole des Tailnets ({{ ref("G66") }}).

**Quelle:** Vorschlag des Designlaufs zu den Gaps „Verlust, Wechsel und Widerruf“ aus Bericht „App für die Freigabe auf dem Gerät“ ([Pull Request 199](https://github.com/seletz/passierschein/pull/199)).
