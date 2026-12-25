---
render_macros: true
id: 'D106'
titel: 'Touch ID am Mac oder die Biometrie eines aufgenommenen Geräts bestätigt ein Bündel einmal, ohne Ersatz durch einen Code'
bereich: 'Freigabe'
lauf: '2.3'
stand: '2026-12-18'
order: 11
headless: true
status: gueltig
use_cases: [UC22, UC23]
beleg:
  notiz: zu bestätigen durch Stefan
  annahme: true
---
# D106 — Touch ID am Mac oder die Biometrie eines aufgenommenen Geräts bestätigt ein Bündel einmal, ohne Ersatz durch einen Code

{{ design_kopf(page) }}

**Entscheidung (Annahme):** Ein Bündel braucht genau eine Bestätigung. Zwei Wege sind erlaubt:

1. Touch ID in der Freigabe-App am Mac, wie bisher.
2. Face ID oder Touch ID in der App auf einem aufgenommenen Gerät.

Für das Gerät gilt:

- Der Schlüssel der Freigabe entsteht in der Secure Enclave des Geräts. Er verlässt das Gerät nicht.
- Der Schlüssel verlangt die aktuelle Biometrie (`biometryCurrentSet`). Der Gerätecode ist kein Ersatz.
- Ändert sich die Biometrie des Geräts, wird der Schlüssel ungültig. Der Mensch nimmt das Gerät neu auf.
- Kein Häkchen ist vorab gesetzt. „Freigeben“ ist erst 1,5 Sekunden nach der Anzeige aktiv. Der Daemon prüft die 1,5 Sekunden selbst, ab dem Abruf und mit seiner Uhr. Eine frühere Freigabe scheitert.
- Vor der Biometrie steht eine bewusste Geste ({{ ref("D127") }}).
- Eine Ablehnung braucht weder Biometrie noch Wartezeit ({{ ref("D123") }}). Am Mac braucht sie auch kein Touch ID.
- Ein Häkchen je Zugangsdatum bleibt.

**Diese Entscheidung würde {{ ref("D7") }} und {{ ref("D31") }} ersetzen.** {{ ref("D7") }} und {{ ref("D31") }} nennen nur Touch ID. Beide bleiben gültig, bis Stefan die Ersetzung bestätigt. Die Regeln von {{ ref("D31") }} für das Fenster am Mac gelten dann unverändert weiter.

**Optionen:**

- **Nur Biometrie (Vorschlag).**
- Gerätecode als Ersatz erlaubt: bequemer, aber ein Dieb mit Gerätecode gibt frei.

**Grenze:** Der Daemon kann nicht prüfen, ob ein Schlüssel in einer Secure Enclave liegt. Er vertraut der Aufnahme ({{ ref("D108") }}). Das Verhalten ist nur aus der Dokumentation belegt ({{ ref("G72") }}).

**Quelle:** Bericht „App für die Freigabe auf dem Gerät“ ([Pull Request 199](https://github.com/seletz/passierschein/pull/199)), Abschnitt „Schlüssel“; Bericht [Freigabe auf einem eigenen Gerät](../../explanation/spikes/80-freigabe-auf-einem-geraet.md), Abschnitt W2.
