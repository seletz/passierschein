---
render_macros: true
id: 'D90'
titel: 'Das Audit-Log nennt für eine Anfrage über das Tailnet Weg, Welt, Knoten-ID, Name der VM und Tags'
bereich: 'Audit'
lauf: '2.2'
stand: '2026-12-18'
order: 5
headless: true
status: gueltig
use_cases: [UC17, UC6]
beleg:
  wer: Stefan
  datum: '2026-12-12'
  quelle: ['#181']
redaktion:
  - {datum: '2026-12-12', issue: '#183'}
  - {datum: '2026-12-18', issue: '#183'}
---
# D90 — Das Audit-Log nennt für eine Anfrage über das Tailnet Weg, Welt, Knoten-ID, Name der VM und Tags

{{ design_kopf(page) }}

**Entscheidung:** Jedes Ereignis des Audit-Logs zu einer Anfrage über das Tailnet nennt diese Felder:

| Feld | Inhalt | Herkunft |
|---|---|---|
| `way` | `tailnet`; eine lokale Anfrage hat `unix` | Daemon |
| `world` | Name der Welt aus der Konfiguration | Knoten, der die Verbindung annahm ({{ ref("D83") }}) |
| `node_id` | Knoten-ID aus `WhoIs`; eindeutig nur mit `world` | `WhoIs` |
| `vm_name` | Name der VM aus der Zuordnung ({{ ref("D87") }}) | Konfiguration |
| `tags` | Tags des Knotens | `WhoIs` |

- Die Felder gehören zur Hash-Kette ({{ ref("D37") }}).
- Eine lokale Anfrage hat `way: unix` und keines der anderen Felder.
- Das Audit-Log speichert die Werte. Es leitet sie nicht später aus der Konfiguration ab; eine Zuordnung kann sich ändern.
- Die Freigabeanfrage zeigt Welt und Namen der VM als geprüfte Fakten ({{ ref("D4") }}).

**Begründung:** Der Mensch muss eine Freigabe auch nach dem Entfernen einer VM einer Welt und einer VM zuordnen können. Die Knoten-ID allein genügt nicht ({{ ref("D83") }}).

**Offen:** Quelladresse, Welt laut Agent und ein Ereignis für einen abgelehnten Knoten ({{ ref("G60") }}). Welche kanonische Form der Hash-Kette die Felder trägt, ist offen ({{ ref("G61") }}).

**Quelle:** Stefan am 2026-12-12 in [Issue 181](https://github.com/seletz/passierschein/issues/181) und [Issue 183](https://github.com/seletz/passierschein/issues/183). Bericht [Anfrage über das Tailnet](../../explanation/spikes/70-anfrage-ueber-das-tailnet.md), Abschnitt „Audit-Log“.
