---
render_macros: true
id: 'RI20'
titel: 'Apple kennt Zeitpunkt und Häufigkeit der Freigabeanfragen'
bereich: 'Freigabe'
lauf: '2.3'
stand: '2026-12-18'
order: 4
headless: true
status: offen
wahrscheinlichkeit: hoch
auswirkung: niedrig
behandlung: [mindern]
register:
  owner: Stefan
---
# RI20 — Apple kennt Zeitpunkt und Häufigkeit der Freigabeanfragen

{{ design_kopf(page) }}

**Beschreibung:** Jede Mitteilung läuft über Apple. Apple sieht Zeitpunkt, Gerät, Entwicklerkonto und die öffentliche Adresse des Mac. Daraus folgt ein Bild der Arbeitszeiten. Apple beantwortet Anfragen von Behörden zu Gerätetokens.

**Bewertung:** Das Ereignis tritt mit jeder Mitteilung ein. Die Auswirkung ist niedrig: Kein Name und kein Wert verlässt das Tailnet.

**Auslöser:** Der Daemon sendet eine Mitteilung ({{ ref("D110") }}).

**Maßnahme:** Fester Text ohne Namen ({{ ref("D111") }}). Höchstens eine Mitteilung je Bündel und keine, wenn der Mensch am Mac schnell entscheidet ({{ ref("D112") }}).

**Offen:** Ob Stefan das Risiko akzeptiert (Frage A3).

**Revisit:** mit der Bestätigung von {{ ref("D110") }}.

**Quelle:** Bericht „App für die Freigabe auf dem Gerät“ ([Pull Request 199](https://github.com/seletz/passierschein/pull/199)), Abschnitt „Was Apple sieht“.
