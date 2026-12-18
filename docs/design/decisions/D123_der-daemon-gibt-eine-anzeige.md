---
render_macros: true
id: 'D123'
titel: 'Der Daemon gibt eine Anzeige nur gegen eine Signatur des bestätigten Geräts heraus'
bereich: 'Grenzen und Identität'
lauf: '2.3'
stand: '2026-12-18'
order: 24
headless: true
status: gueltig
use_cases: [UC22, UC21]
beleg:
  notiz: zu bestätigen durch Stefan
  annahme: true
---
# D123 — Der Daemon gibt eine Anzeige nur gegen eine Signatur des bestätigten Geräts heraus

{{ design_kopf(page) }}

**Entscheidung (Annahme):** Die Knoten-ID allein genügt nicht, um eine Anfrage zu lesen. Das Gerät weist sich beim Abholen mit einem zweiten Schlüssel aus.

- Der Schlüssel zum Lesen liegt in der Secure Enclave. Er verlangt keine Biometrie.
- Die App signiert damit eine frische Zufallszahl des Daemons. Eine alte Signatur scheitert.
- Der Schlüssel zum Lesen gibt nie frei und lehnt nie ab. Dafür gilt nur der Schlüssel mit Biometrie ({{ ref("D106") }}).
- Beide öffentlichen Schlüssel kommen mit der Aufnahme zum Daemon. Der Fingerabdruck am Mac deckt beide ab.

**Optionen:**

- **Zweiter Schlüssel ohne Biometrie (Vorschlag).**
- Nur die Knoten-ID: einfacher. Wer den Zustand des Knotens kopiert, liest dann Namen offener Anfragen.
- Der Schlüssel mit Biometrie auch zum Lesen: Der Mensch bestätigt dann zweimal je Anfrage. Das fördert blindes Bestätigen.

**Begründung:** Der Zustand des Knotens ist eine Datei im Klartext ({{ ref("RI27") }}).

**Quelle:** Bericht „App für die Freigabe auf dem Gerät“ ([Pull Request 199](https://github.com/seletz/passierschein/pull/199)), Abschnitt „Ablage und Beitritt“.
