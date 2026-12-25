---
render_macros: true
id: 'RI23'
titel: 'Ein gestohlener APNs-Schlüssel erlaubt falsche Mitteilungen'
bereich: 'Freigabe'
lauf: '2.3'
stand: '2026-12-18'
order: 6
headless: true
status: offen
wahrscheinlichkeit: niedrig
auswirkung: niedrig
behandlung: [mindern]
register:
  owner: Stefan
---
# RI23 — Ein gestohlener APNs-Schlüssel erlaubt falsche Mitteilungen

{{ design_kopf(page) }}

**Beschreibung:** Wer APNs-Schlüssel und Gerätetoken hat, sendet dem Gerät Mitteilungen. Er kann eigenen Text senden und den Menschen zu einer Handlung außerhalb der App verleiten.

**Bewertung:** Die Auswirkung ist niedrig: Der Schlüssel gibt keine Anfrage frei. Die App zeigt nur Anfragen mit der Signatur des Daemons ({{ ref("D107") }}).

**Auslöser:** Ein Prozess desselben Benutzers liest Schlüssel und Gerätetoken ({{ ref("RI5") }}).

**Maßnahme:** Der Schlüssel gilt nur für diese App und eine Umgebung ({{ ref("D110") }}). Ablage im Schlüsselbund ({{ ref("G68") }}). Bei Verdacht widerruft Stefan den Schlüssel im Entwicklerkonto.

**Revisit:** mit der Umsetzung von {{ ref("F37") }}.

**Quelle:** Bericht „App für die Freigabe auf dem Gerät“ ([Pull Request 199](https://github.com/seletz/passierschein/pull/199)), Abschnitt „Was der Daemon dafür halten muss“.
