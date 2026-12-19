---
render_macros: true
id: 'D127'
titel: 'Die Freigabe auf dem Gerät verlangt eine Sekunde Halten vor der Biometrie'
bereich: 'Freigabe'
lauf: '2.3'
stand: '2026-12-18'
order: 19
headless: true
status: gueltig
use_cases: [UC22]
beleg:
  notiz: zu bestätigen durch Stefan
  annahme: true
---
# D127 — Die Freigabe auf dem Gerät verlangt eine Sekunde Halten vor der Biometrie

{{ design_kopf(page) }}

**Entscheidung (Annahme):** Der Mensch hält „Freigeben“ eine Sekunde. Erst danach fragt die App nach Face ID oder Touch ID.

- Die Fläche füllt sich sichtbar. Loslassen bricht ab. Ein Tippen gibt nichts frei.
- Das Halten beginnt frühestens 1,5 Sekunden nach der Anzeige ({{ ref("D106") }}).
- Die Geste gilt für Geräte mit Face ID und mit Touch ID gleich.
- Ablehnen braucht kein Halten.

**Optionen:**

| Option | Vorteil | Nachteil |
|---|---|---|
| GS1: Schaltfläche | wie am Mac | Ein Tippen genügt; Face ID sieht den Menschen ohnehin an. |
| GS2: Schieben | Ein Tippen gibt nichts frei. | braucht für VoiceOver einen eigenen Weg |
| **GS3: eine Sekunde halten (Vorschlag)** | Ein Tippen gibt nichts frei; braucht wenig Platz. | weniger bekannt; die Beschriftung muss sie erklären |

**Begründung:** Bei Touch ID legt der Mensch den Finger bewusst auf. Bei Face ID genügt der Blick, den er zum Lesen ohnehin braucht. Die Geste trägt deshalb die Absicht ({{ ref("RI6") }}, {{ ref("RI21") }}).

**Grenze:** Nur die App prüft die Geste. Der Daemon kann sie nicht prüfen. Er prüft die 1,5 Sekunden selbst. VoiceOver ist nicht geprüft.

**Quelle:** Bericht 83 „Prototyp der Geräte-App“ ([Pull Request 219](https://github.com/seletz/passierschein/pull/219)), Abschnitt „Wahl 2“.
