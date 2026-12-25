---
render_macros: true
id: 'D117'
titel: 'Der Eigentümer signiert die App für das Gerät auf seinem Mac, und die CI baut und testet ohne Signatur'
bereich: 'Betrieb und Release'
lauf: '2.3'
stand: '2026-12-18'
order: 16
headless: true
status: gueltig
use_cases: [UC21]
beleg:
  notiz: zu bestätigen durch Stefan
  annahme: true
---
# D117 — Der Eigentümer signiert die App für das Gerät auf seinem Mac, und die CI baut und testet ohne Signatur

{{ design_kopf(page) }}

**Entscheidung (Annahme):** Die CI baut die App für iOS und führt ihre Tests ohne Signatur aus. Stefan signiert und installiert die App auf seinem Mac (Frage A13).

- Kein Zertifikat und kein Profil für iOS liegt in der CI.
- Der Bau erzeugt TailscaleKit selbst aus `libtailscale`, an einen Commit gebunden. Es gibt kein fertiges Framework.
- Kein APNs-Schlüssel liegt in der CI oder im Repository.
- Das Release enthält die App für das Gerät nicht. {{ ref("D18") }} und {{ ref("D46") }} bleiben unverändert.

**Optionen:**

- **Eigentümer auf seinem Mac (Vorschlag):** kein neues Geheimnis in der CI; Handarbeit je Build.
- CI: wiederholbarer Build; Zertifikat und Profil werden Geheimnisse der CI.

**Quelle:** Bericht „App für die Freigabe auf dem Gerät“ ([Pull Request 199](https://github.com/seletz/passierschein/pull/199)), Abschnitt „Aufwand und Betrieb“.
