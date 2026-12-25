---
render_macros: true
id: 'G83'
titel: 'Ob die App nach dem Ende einer Anfrage den Ausgang nennt, ist offen'
bereich: 'Freigabe'
lauf: '2.3'
stand: '2026-12-19'
order: 13
headless: true
type: Gap
kind: design
status: offen
register:
  owner: Stefan
---
# G83 — Ob die App nach dem Ende einer Anfrage den Ausgang nennt, ist offen

{{ design_kopf(page) }}

{{ ref("UC22") }} verlangt: Die App zeigt „Schon entschieden“, wenn der Mac entschieden hat, und „Abgelaufen“ nach der Frist. {{ ref("D114") }} verlangt, dass eine offene App den Ausgang zeigt. Das Abholen liefert nach dem Ende einer Anfrage nur `204`: Keine Anfrage wartet. Der Grund fehlt. Nur eine späte Entscheidung erhält `decided` oder `expired`.

**Gebaut ist die strengere Lesart:** Die App behauptet keinen Ausgang, den der Daemon nicht nennt. Sie zeigt nur, dass die Anfrage nicht mehr wartet. {{ ref("UC22") }} und {{ ref("D114") }} sind damit nicht ganz erfüllt.

Offene Frage für den Eigentümer: Nennt die App den Ausgang?

| Option | Folge |
|---|---|
| **1. Ein eigener, signierter Aufruf nennt den Ausgang der letzten Anfrage (Vorschlag)** | {{ ref("UC22") }} und {{ ref("D114") }} sind erfüllt. Das Protokoll erhält einen Aufruf. Nur das bestätigte Gerät erhält die Antwort. |
| 2. Die App schließt aus der Frist auf „Abgelaufen“ | Kein neuer Aufruf. Die Aussage kann falsch sein: Der Mac kann kurz vor der Frist entschieden haben. |
| 3. Es bleibt bei „wartet nicht mehr“ (gebaut) | Kein Aufwand. {{ ref("UC22") }} und {{ ref("D114") }} brauchen einen neuen Text. |

Ob die Antwort des Aufrufs eine Signatur trägt, hängt an {{ ref("G84") }}.

**Quelle:** [Issue 223](https://github.com/seletz/passierschein/issues/223); Pull Request 228, Abschnitt „Unklar im Format“, Punkt 2.
