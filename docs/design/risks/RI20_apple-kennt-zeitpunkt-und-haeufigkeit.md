---
render_macros: true
id: 'RI20'
titel: 'Apple kennt Zeitpunkt und Häufigkeit der Freigabeanfragen'
bereich: 'Freigabe'
lauf: '2.3'
stand: '2026-12-18'
order: 4
headless: true
status: akzeptiert
wahrscheinlichkeit: hoch
auswirkung: niedrig
behandlung: [mindern, akzeptieren]
beleg:
  wer: Stefan
  datum: '2026-12-18'
  notiz: Antwort auf Frage A3
register:
  owner: Stefan
---
# RI20 — Apple kennt Zeitpunkt und Häufigkeit der Freigabeanfragen

{{ design_kopf(page) }}

**Beschreibung:** Jede Mitteilung läuft über Apple. Apple sieht Zeitpunkt, Gerät, Entwicklerkonto und die öffentliche Adresse des Mac. Daraus folgt ein Bild der Arbeitszeiten. Apple beantwortet Anfragen von Behörden zu Gerätetokens.

**Bewertung:** Das Ereignis tritt mit jeder Mitteilung ein. Die Auswirkung ist niedrig: Kein Secret-Wert verlässt das Tailnet. Den Namen in der Mitteilung bewertet {{ ref("RI30") }}.

**Auslöser:** Der Daemon sendet eine Mitteilung ({{ ref("D110") }}).

**Maßnahme:** Höchstens eine Mitteilung je Bündel und keine, wenn der Mensch am Mac schnell entscheidet ({{ ref("D112") }}).

**Akzeptiert:** Stefan am 2026-12-18 auf der Entscheidungsseite, Frage A3: „Ja, das ist hinnehmbar.“

**Quelle:** Bericht „App für die Freigabe auf dem Gerät“ ([Pull Request 199](https://github.com/seletz/passierschein/pull/199)), Abschnitt „Was Apple sieht“.
