---
render_macros: true
id: 'G68'
titel: 'Ort und Schutz von Signaturschlüssel, APNs-Schlüssel und Liste der Geräte sind offen'
bereich: 'Grenzen und Identität'
lauf: '2.3'
stand: '2026-12-18'
order: 14
headless: true
type: Gap
kind: design
status: offen
register:
  owner: Stefan
---
# G68 — Ort und Schutz von Signaturschlüssel, APNs-Schlüssel und Liste der Geräte sind offen

{{ design_kopf(page) }}

Der Daemon hält für die Freigabe auf dem Gerät vier neue Dinge:

| Inhalt | Schaden bei Verlust oder Änderung | Vorschlag |
|---|---|---|
| privater Signaturschlüssel des Daemons | Ein Angreifer zeigt dem Gerät falsche Fakten. | Schlüsselbund, wie das Token ({{ ref("D72") }}) |
| APNs-Schlüssel | Ein Angreifer sendet falsche Mitteilungen ({{ ref("RI23") }}). | Schlüsselbund; Eingabe einmal über stdin |
| Liste der Geräte mit öffentlichem Schlüssel | Ein Prozess trägt ein eigenes Gerät ein ({{ ref("RI24") }}). | Konfiguration, geschrieben wie in {{ ref("D91") }} |
| Gerätetoken | allein wertlos; ändert sich | Zustand des Daemons, nicht die Konfiguration |

Offene Fragen:

- Trägt der Schlüsselbund gegen Prozesse desselben Benutzers mehr als eine Datei mit `0600`? {{ ref("G57") }} stellt dieselbe Frage für die Knoten.
- Gehört die Liste der Geräte in die Konfiguration, wenn {{ ref("D91") }} nicht bestätigt wird?
- Signiert der Daemon die Liste, damit er eine fremde Änderung erkennt? Oder gilt nur ein Gerät, dessen Aufnahme im Audit-Log steht?
- Wie erneuert der Mensch den Signaturschlüssel? Jedes Gerät braucht danach eine neue Aufnahme.

**Quelle:** Bericht „App für die Freigabe auf dem Gerät“ ([Pull Request 199](https://github.com/seletz/passierschein/pull/199)), Abschnitt „Was der Daemon dafür halten muss“ und Gaps (Entwürfe).
