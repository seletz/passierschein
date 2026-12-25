---
render_macros: true
id: 'D117'
titel: 'Die CI signiert die App für das Gerät'
bereich: 'Betrieb und Release'
lauf: '2.3'
stand: '2026-12-18'
order: 16
headless: true
status: gueltig
use_cases: [UC21]
beleg:
  wer: Stefan
  datum: '2026-12-18'
---
# D117 — Die CI signiert die App für das Gerät

{{ design_kopf(page) }}

**Entscheidung:** Der signierte Build der App für das Gerät entsteht in der CI, nicht auf dem Mac des Eigentümers.

- Die CI hält dafür neue Geheimnisse. Umfang und Schutz stehen in {{ ref("D137") }} (Annahme).
- Der Build aus Xcode für den Test ({{ ref("D116") }}) ist davon getrennt. Xcode signiert ihn mit einem Zertifikat für die Entwicklung.
- Der Bau erzeugt TailscaleKit selbst aus `libtailscale`, an einen Commit gebunden. Es gibt kein fertiges Framework.

**Begründung:** Jeder Build entsteht wiederholbar aus einem Commit. Die Freigabe-App am Mac entsteht schon so ({{ ref("D46") }}).

**Verworfen:** Der Eigentümer signiert auf seinem Mac.

**Quelle:** Bericht „App für die Freigabe auf dem Gerät“ ([Pull Request 199](https://github.com/seletz/passierschein/pull/199)), Abschnitt „Aufwand und Betrieb“. Antwort von Stefan am 2026-12-18 auf der Entscheidungsseite, Frage A13.
