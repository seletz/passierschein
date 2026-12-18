---
render_macros: true
id: 'D107'
titel: 'Der Daemon signiert jede Anfrage für genau ein Gerät, und das Gerät signiert seine Entscheidung für genau diese Anfrage'
bereich: 'Freigabe'
lauf: '2.3'
stand: '2026-12-18'
order: 12
headless: true
status: gueltig
use_cases: [UC22, UC23]
beleg:
  notiz: zu bestätigen durch Stefan
  annahme: true
---
# D107 — Der Daemon signiert jede Anfrage für genau ein Gerät, und das Gerät signiert seine Entscheidung für genau diese Anfrage

{{ design_kopf(page) }}

**Entscheidung (Annahme):** Anfrage und Entscheidung tragen je eine Signatur.

**Anfrage an das Gerät:** Der Daemon signiert Anzeige, Frist, Einmalwert und den Fingerabdruck des Geräts. Die App zeigt nur Fakten mit gültiger Signatur. Die Nachricht enthält keinen Secret-Wert ({{ ref("D34") }}).

**Entscheidung des Geräts:** Die App signiert eine Bindung mit diesen Feldern:

| Feld | Zweck |
|---|---|
| Version | Wechsel des Formats |
| Anfrage-ID | Eine Entscheidung für eine andere Anfrage scheitert. |
| Hash der signierten Nachricht des Daemons | Eine veränderte Anzeige scheitert. |
| Entscheidung | „Ablehnen“ wird nie „Freigeben“. |
| Umfang | Der Grant umfasst nur die gezeigten und angehakten Referenzen. |
| Ablauf | Eine alte Entscheidung scheitert. |
| Einmalwert | Eine Wiederholung scheitert. |
| Fingerabdruck des Geräts | Ein anderes Gerät scheitert. |

**Prüfung im Daemon:**

1. Der Knoten gehört zum Gerät, und der Schlüssel ist bekannt und am Mac bestätigt.
2. Die Signatur passt zu den empfangenen Bytes. Der Daemon kodiert die Bindung nicht neu.
3. Der Daemon verbraucht den Einmalwert.
4. Jedes Feld passt zum eigenen Zustand des Daemons. Die Uhr des Daemons zählt.

- Eine ungültige Signatur verbraucht keinen Einmalwert. Ein fremder Knoten stört so keine Freigabe.
- Eine gültige Signatur verbraucht den Einmalwert, auch wenn eine spätere Prüfung scheitert.
- Der Daemon erkennt eine Wiederholung am Einmalwert, nie an den Bytes der Signatur. Zu jeder ECDSA-Signatur gibt es eine zweite gültige Form.
- Eine abgelehnte Entscheidung beendet die Anfrage nicht. Die Anfrage wartet bis zu ihrer Frist ({{ ref("D35") }}).
- Eine Ablehnung braucht dieselbe Signatur wie eine Freigabe.

**Begründung:** Der Spike hat diese Fälle in Go mit der Standardbibliothek gemessen, auch mit einer Signatur von CryptoKit. Swift und Go schreiben dieselbe Bindung als verschiedene Bytes. Deshalb zählen die empfangenen Bytes.

**Offen:** Ort und Schutz des Signaturschlüssels des Daemons ({{ ref("G68") }}).

**Quelle:** Bericht „App für die Freigabe auf dem Gerät“ ([Pull Request 199](https://github.com/seletz/passierschein/pull/199)), Abschnitt „Signatur“; Bericht [Freigabe auf einem eigenen Gerät](../../explanation/spikes/80-freigabe-auf-einem-geraet.md), Abschnitt „Was die Signatur trägt“.
