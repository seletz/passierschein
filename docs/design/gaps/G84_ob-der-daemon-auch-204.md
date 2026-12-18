---
render_macros: true
id: 'G84'
titel: 'Ob der Daemon auch 204, Fehler und die Antwort auf eine Entscheidung signiert, ist offen'
bereich: 'Grenzen und Identität'
lauf: '2.3'
stand: '2026-12-19'
order: 16
headless: true
type: Gap
kind: design
status: offen
register:
  owner: Stefan
---
# G84 — Ob der Daemon auch 204, Fehler und die Antwort auf eine Entscheidung signiert, ist offen

{{ design_kopf(page) }}

{{ ref("D107") }} verlangt eine Signatur des Daemons nur für die Anfrage. Auch die Quittung der Aufnahme ist signiert. `204`, jeder Fehler und die Antwort auf eine Entscheidung sind nicht signiert. Die signierte Anfrage wiederholt die Zufallszahl des Abholens nicht.

Der Weg im Tailnet ist verschlüsselt. Eine falsche Antwort braucht deshalb einen Knoten, der unter der Adresse des Daemons antwortet. Ein solcher Knoten kann:

- eine wartende Anfrage mit `204` verbergen,
- mit `rejected` ein entferntes Gerät vortäuschen,
- eine Freigabe oder Ablehnung bestätigen, die den Daemon nie erreicht,
- eine früher empfangene, signierte Anfrage noch einmal zeigen.

Er kann keine neue Anfrage erfinden und keinen Grant erzeugen. Die Entscheidung zu einer wiederholten Anfrage nimmt der Daemon nicht an, wenn die Anfrage beendet ist.

**Gebaut ist der Wortlaut von {{ ref("D107") }}:** Nur Quittung und Anfrage sind signiert.

Offene Frage für den Eigentümer: Welche Antworten signiert der Daemon?

| Option | Folge |
|---|---|
| 1. Nur Quittung und Anfrage (gebaut) | Kein Aufwand. Die vier Fälle oben bleiben möglich. |
| **2. Zusätzlich die Antwort auf eine Entscheidung (Vorschlag)** | Das Gerät kann eine Bestätigung prüfen, vor allem die einer Ablehnung. `204` und Fehler bleiben ohne Signatur. |
| 3. Jede Antwort an ein bestätigtes Gerät, mit der Zufallszahl des Aufrufs | Alle vier Fälle fallen auf. Daemon und App ändern das ganze Format. |

Ein Fehler an einen fremden Knoten bleibt in jeder Option ohne Signatur.

**Quelle:** [Issue 223](https://github.com/seletz/passierschein/issues/223); Pull Request 228, Abschnitt „Unklar im Format“, Punkt 6.
