---
render_macros: true
id: 'D115'
titel: 'Ein Gerät gibt Zugangsdaten aus allen Umgebungen frei'
bereich: 'Grants und Auslieferung'
lauf: '2.3'
stand: '2026-12-18'
order: 16
headless: true
status: gueltig
use_cases: [UC22]
beleg:
  wer: Stefan
  datum: '2026-12-18'
---
# D115 — Ein Gerät gibt Zugangsdaten aus allen Umgebungen frei

{{ design_kopf(page) }}

**Entscheidung:** Ein Gerät gibt Bündel aus dev, test und prod frei, wie die Freigabe-App am Mac.

- Die Umgebung folgt dem Vault ({{ ref("D47") }}). Das Gerät nennt sie nicht.
- Das Gerät hat keine eigene Grenze der Umgebungen. Der Daemon bietet jedes Bündel am Mac und auf jedem aufgenommenen Gerät an.
- Die Grenzen vor der Freigabe bleiben: Auslieferungsweg ({{ ref("D62") }}), Einschalten von prod ({{ ref("D66") }}) und Grenze der Welt ({{ ref("D88") }}). Was sie ablehnen, erscheint auf keinem Gerät.
- Die Regeln für test und prod auf dem Gerät stehen in {{ ref("D136") }} (Annahme).

**Folge:** Eine Freigabe unterwegs öffnet auch prod. Das erhöht die Auswirkung von {{ ref("RI21") }}, {{ ref("RI24") }} und {{ ref("RI25") }}. Ob der kleine Bildschirm dafür reicht, ist nicht geprüft ({{ ref("G79") }}).

**Verworfen:** Nur dev. Nur dev und test.

**Quelle:** Bericht „App für die Freigabe auf dem Gerät“ ([Pull Request 199](https://github.com/seletz/passierschein/pull/199)), Entscheidungen für den Eigentümer. Antwort von Stefan am 2026-12-18 auf der Entscheidungsseite, Frage A12.
