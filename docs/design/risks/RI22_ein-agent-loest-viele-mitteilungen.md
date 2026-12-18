---
render_macros: true
id: 'RI22'
titel: 'Ein Agent löst viele Mitteilungen aus und ermüdet den Menschen'
bereich: 'Anfrage und Bündelung'
lauf: '2.3'
stand: '2026-12-18'
order: 3
headless: true
status: offen
wahrscheinlichkeit: mittel
auswirkung: mittel
behandlung: [mindern]
register:
  owner: Stefan
---
# RI22 — Ein Agent löst viele Mitteilungen aus und ermüdet den Menschen

{{ design_kopf(page) }}

**Beschreibung:** Ein fehlerhafter oder gekaperter Agent fragt immer wieder an. Jede Anfrage löst eine Mitteilung aus. Der Mensch gibt frei, damit Ruhe ist, oder schaltet die Mitteilungen aus.

**Bewertung:** Am Mac begrenzt das eine Popup die Störung. Auf dem Gerät folgt die Störung dem Menschen überallhin.

**Auslöser:** Viele Bündel nacheinander, auch nach Ablehnungen.

**Maßnahme:** Höchstens eine Mitteilung je Bündel und eine Freigabeanfrage zur gleichen Zeit ({{ ref("D112") }}, {{ ref("D30") }}). Offen ist eine Grenze je Zeit. Vorschlag: höchstens eine Mitteilung in zwei Minuten je Gerät und eine Pause nach zwei Ablehnungen derselben Sitzung. Die Anfrage selbst erscheint weiter am Mac.

**Revisit:** mit der Umsetzung von {{ ref("F37") }}.

**Quelle:** Bericht „App für die Freigabe auf dem Gerät“ ([Pull Request 199](https://github.com/seletz/passierschein/pull/199)), Risiken (Entwürfe).
