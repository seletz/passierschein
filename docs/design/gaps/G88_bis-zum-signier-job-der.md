---
render_macros: true
id: 'G88'
titel: 'Bis zum Signier-Job der CI signiert der Eigentümer die App für die ersten Tests auf seinem Mac'
bereich: 'Betrieb und Release'
lauf: '2.3'
stand: '2026-12-27'
order: 11
headless: true
type: Gap
kind: design
status: offen
register:
  owner: Stefan
---
# G88 — Bis zum Signier-Job der CI signiert der Eigentümer die App für die ersten Tests auf seinem Mac

{{ design_kopf(page) }}

{{ ref("D117") }} legt die Signatur der App in die CI, {{ ref("D137") }} regelt den Job dafür. Beide bleiben das Ziel. Der Job ist noch nicht gebaut.

Für die ersten Tests auf iPhone und iPad signiert Stefan die App vorläufig auf seinem Mac, mit Zertifikat „Apple Distribution“ und Ad-hoc-Profil. Der Task `device-app:adhoc` baut dafür eine `.ipa` und lädt nichts hoch. {{ ref("D116") }} nennt für den Test noch den Weg über Xcode.

Laufen die ersten Tests, kommt der volle Build aus der CI. Der lokale Weg endet dann.

Es fehlt:

- der geschützte Job, der die App signiert ({{ ref("T85") }}, Schritt 3),
- die Klärung, wer seine Geheimnisse anlegt und wo der signierte Build liegt ({{ ref("G80") }}).

Der Gap schließt, wenn der Job einen signierten Build liefert.

**Quelle:** Issue [#224](https://github.com/seletz/passierschein/issues/224); Klarstellung von Stefan am 2026-12-27, übermittelt vom Koordinator.
