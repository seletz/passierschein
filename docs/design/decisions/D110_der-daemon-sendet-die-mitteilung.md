---
render_macros: true
id: 'D110'
titel: 'Der Daemon sendet die Mitteilung selbst über den Push-Dienst von Apple, und Apple sieht Zeitpunkt und Häufigkeit'
bereich: 'Freigabe'
lauf: '2.3'
stand: '2026-12-18'
order: 14
headless: true
status: gueltig
use_cases: [UC22]
beleg:
  wer: Stefan
  datum: '2026-12-18'
---
# D110 — Der Daemon sendet die Mitteilung selbst über den Push-Dienst von Apple, und Apple sieht Zeitpunkt und Häufigkeit

{{ design_kopf(page) }}

**Entscheidung:** Es ist hinnehmbar, dass Apple Zeitpunkt, Gerät und Absender jeder Mitteilung sieht. Der Daemon sendet jede Mitteilung selbst an den Push-Dienst von Apple (APNs). Kein anderer Dienst liegt dazwischen ({{ ref("D101") }}).

- Die Adresse des Dienstes steht fest im Code. Das Gerät nennt keine Adresse.
- Der Daemon baut die Verbindung auf. Kein Dienst außerhalb des Tailnets erreicht den Daemon.
- Der APNs-Schlüssel gehört zum Konto aus {{ ref("D116") }}. Er gilt nur für diese App und eine Umgebung von APNs.
- Scheitert das Senden, läuft die Anfrage weiter. Das Popup am Mac bleibt. Der Daemon schreibt den Fehler ohne Gerätetoken in sein Log.

**Was Apple sieht:**

| Angabe | Sichtbar |
|---|---|
| Zeitpunkt und Häufigkeit | ja |
| Gerät und Entwicklerkonto | ja |
| öffentliche Adresse des Mac | ja |
| Rest der Frist | ja |
| fester Text, Zahl der wartenden Anfragen | ja ({{ ref("D111") }}) |
| Welt oder Projekt | ja, im Klartext ({{ ref("D111") }}, {{ ref("RI30") }}) |
| VM, Referenz, Kommando, Umgebung, Anfrage-ID | nein ({{ ref("D135") }}) |

**Begründung:** Mitteilungen sind Pflicht ({{ ref("D100") }}). Ein Weg ohne Apple besteht bei geschlossener App nicht.

**Offen:** Ablage des APNs-Schlüssels ({{ ref("G68") }}).

**Quelle:** Bericht „App für die Freigabe auf dem Gerät“ ([Pull Request 199](https://github.com/seletz/passierschein/pull/199)), Abschnitte „Mitteilungen“ und „Was Apple sieht“. Risiko: {{ ref("RI20") }}. Antwort von Stefan am 2026-12-18 auf der Entscheidungsseite, Frage A3.
