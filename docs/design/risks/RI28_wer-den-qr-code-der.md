---
render_macros: true
id: 'RI28'
titel: 'Wer den QR-Code der Aufnahme abfotografiert, tritt dem Tailnet der Freigabe bei'
bereich: 'Grenzen und Identität'
lauf: '2.3'
stand: '2026-12-18'
order: 9
headless: true
status: offen
wahrscheinlichkeit: niedrig
auswirkung: niedrig
behandlung: [mindern]
register:
  owner: Stefan
---
# RI28 — Wer den QR-Code der Aufnahme abfotografiert, tritt dem Tailnet der Freigabe bei

{{ design_kopf(page) }}

**Beschreibung:** Der QR-Code trägt Auth-Key und Einmalcode. Wer ihn zuerst nutzt, hängt mit einem eigenen Knoten im Tailnet der Freigabe und trägt ein unbestätigtes Gerät ein. Auch eine Aufnahme des Bildschirms genügt.

**Bewertung:** Die Auswirkung ist niedrig: Ohne den Vergleich des Fingerabdrucks und ohne Touch ID gibt das fremde Gerät nichts frei. Der Mensch bemerkt es, weil sein eigenes Gerät scheitert.

**Auslöser:** Eine Aufnahme vor fremden Augen, in einer Bildschirmfreigabe oder neben einem Agent mit Zugriff auf den Bildschirm.

**Maßnahme:** Auth-Key und Code gelten einmal und kurz ({{ ref("D121") }}, {{ ref("D108") }}). Zweites Touch ID nach dem Vergleich. Die Ansicht schließt sich mit dem ersten Beitritt. Scheitert eine Aufnahme, prüft der Mensch die Knoten im Tailnet.

**Revisit:** mit der Umsetzung von {{ ref("F34") }}.

**Quelle:** Bericht „App für die Freigabe auf dem Gerät“ ([Pull Request 199](https://github.com/seletz/passierschein/pull/199)), Abschnitt „Aufnahme“.
