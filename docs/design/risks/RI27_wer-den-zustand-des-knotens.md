---
render_macros: true
id: 'RI27'
titel: 'Wer den Zustand des Knotens vom Gerät kopiert, tritt im Tailnet der Freigabe als das Gerät auf'
bereich: 'Grenzen und Identität'
lauf: '2.3'
stand: '2026-12-18'
order: 8
headless: true
status: offen
wahrscheinlichkeit: niedrig
auswirkung: niedrig
behandlung: [mindern]
register:
  owner: Stefan
---
# RI27 — Wer den Zustand des Knotens vom Gerät kopiert, tritt im Tailnet der Freigabe als das Gerät auf

{{ design_kopf(page) }}

**Beschreibung:** TailscaleKit legt den Knotenschlüssel im Klartext in eine Datei mit dem Modus `0600`. Einen Weg in den Schlüsselbund des Geräts gibt es nicht. Eine Kopie der Datei macht den Dieb zum Knoten des Geräts.

**Bewertung:** Die Wahrscheinlichkeit ist niedrig: iOS trennt die Dateien der Apps. Die Auswirkung ist niedrig, wenn {{ ref("D123") }} gilt: Der Dieb erreicht den Listener, sieht aber keine Anfrage und gibt nichts frei. Ohne {{ ref("D123") }} liest er die Namen offener Anfragen.

**Auslöser:** Eine Sicherung des Geräts, Schadcode mit Zugriff auf die Dateien der App oder ein entsperrtes Gerät in fremder Hand.

**Maßnahme:** Schutzklasse `complete` und keine Sicherung ({{ ref("D104") }}). Signatur ohne Biometrie ({{ ref("D123") }}). Eigenes Tailnet, in dem der Schlüssel sonst nichts öffnet ({{ ref("D105") }}). Entfernen des Knotens in der Admin-Konsole ({{ ref("UC24") }}).

**Revisit:** nach dem Test am echten Gerät ({{ ref("G64") }}).

**Quelle:** Bericht „App für die Freigabe auf dem Gerät“ ([Pull Request 199](https://github.com/seletz/passierschein/pull/199)), Abschnitt „Ablage und Beitritt“.
