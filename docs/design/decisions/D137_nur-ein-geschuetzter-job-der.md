---
render_macros: true
id: 'D137'
titel: 'Nur ein geschützter Job der CI erhält die Geheimnisse für die Signatur der App, und jeder andere Bau läuft ohne sie'
bereich: 'Betrieb und Release'
lauf: '2.3'
stand: '2026-12-18'
order: 17
headless: true
status: gueltig
use_cases: [UC21]
beleg:
  notiz: zu bestätigen durch Stefan
  annahme: true
---
# D137 — Nur ein geschützter Job der CI erhält die Geheimnisse für die Signatur der App, und jeder andere Bau läuft ohne sie

{{ design_kopf(page) }}

**Entscheidung (Annahme):** Die CI trennt Bau und Signatur der App für das Gerät.

| Geheimnis der CI | Zweck | Nötig |
|---|---|---|
| Zertifikat für die Verteilung mit Schlüssel, dazu sein Passwort | signiert den Build | ja |
| Ad-hoc-Profil | nennt App, Zertifikat und registrierte Geräte | ja |
| Schlüssel für App Store Connect | holt Profile oder lädt einen Build zu TestFlight | nur für diese zwei Aufgaben |

- Ein Pull Request baut und testet die App ohne Signatur. Er erhält kein Geheimnis.
- Nur ein eigener Job signiert. Er läuft nur für einen Tag oder von Hand auf `develop`, in einer geschützten Umgebung mit Freigabe durch Stefan.
- Der Job legt das Zertifikat in einen eigenen Schlüsselbund auf dem Runner und löscht ihn am Ende.
- Kein Geheimnis steht im Log oder im Repository. Der APNs-Schlüssel gehört nie in die CI; nur der Daemon hält ihn ({{ ref("G68") }}).
- Das Release enthält die App nicht. {{ ref("D18") }} und {{ ref("D46") }} bleiben unverändert.

**Optionen:**

| Option | Folge |
|---|---|
| **Profil als Geheimnis der CI (Vorschlag)** | Ein neues Gerät braucht ein neues Profil von Hand. Die CI braucht keinen Schlüssel für App Store Connect. |
| Profil über App Store Connect | Die CI erneuert das Profil selbst. Sie hält dafür einen Schlüssel mit Rechten im Entwicklerkonto. |

**Offen:** Wer die Geheimnisse anlegt und wo der signierte Build liegt ({{ ref("G80") }}).

**Quelle:** Vorschlag des Designlaufs zu Frage A13.
