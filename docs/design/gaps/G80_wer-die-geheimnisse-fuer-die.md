---
render_macros: true
id: 'G80'
titel: 'Wer die Geheimnisse für die Signatur der App anlegt und wo der signierte Build liegt, ist offen'
bereich: 'Betrieb und Release'
lauf: '2.3'
stand: '2026-12-18'
order: 9
headless: true
type: Gap
kind: design
status: offen
register:
  owner: Stefan
---
# G80 — Wer die Geheimnisse für die Signatur der App anlegt und wo der signierte Build liegt, ist offen

{{ design_kopf(page) }}

{{ ref("D117") }} legt die Signatur in die CI. Die CI hat bisher fünf Geheimnisse für macOS ({{ ref("D46") }}), aber keines für iOS.

Offene Fragen:

- Wer legt das Zertifikat für die Verteilung, die App-ID und das Ad-hoc-Profil an? Das ändert das Entwicklerkonto und braucht Stefan.
- Wo liegt der signierte Build? Das Repository ist öffentlich. Ein Artefakt eines Workflows kann dort jeder angemeldete Benutzer von GitHub laden. Ein Ad-hoc-Profil nennt die Kennungen der registrierten Geräte. Vorschlag: den Build vor dem Hochladen verschlüsseln.
- Genügt der vorhandene Schlüssel für die Notarisierung auch für Profile in App Store Connect, oder braucht es einen eigenen mit anderen Rechten?
- Wie kommt der Build aus der CI auf das Gerät?
- Wer erneuert Zertifikat und Profil vor dem Ablauf ({{ ref("G67") }})?
- Was geschieht bei Verdacht auf ein gestohlenes Zertifikat? Vorschlag: Stefan widerruft es im Entwicklerkonto.

**Quelle:** Frage A13; Vorschlag des Designlaufs.
