---
render_macros: true
id: 'G86'
titel: 'D68 verlangt für eine Shell je Kommando eine Freigabe, in test gilt der Grant für dasselbe Kommando weiter'
bereich: 'Oberflächen'
lauf: '3.0'
stand: '2026-12-22'
order: 5
headless: true
type: Gap
kind: design
status: offen
register:
  owner: Stefan
---
# G86 — D68 verlangt für eine Shell je Kommando eine Freigabe, in test gilt der Grant für dasselbe Kommando weiter

{{ design_kopf(page) }}

{{ ref("D68") }} legt den Text des Skills fest. Für eine Shell steht dort: „Then each command needs its own approval.“ Der Satz stimmt nur für prod.

{{ ref("D63") }} legt das Verhalten fest, und der Daemon hält es ein:

| Umgebung | Bindung bei einer Shell | Neue Freigabe |
|---|---|---|
| dev | `none` | nicht nötig, solange der Grant gilt |
| test | `command` statt `program` | nur bei einem anderen Kommando; dasselbe Kommando läuft ohne neue Freigabe, solange der Grant gilt |
| prod | `command`, Laufzeit 0 | bei jedem Kommando |

Dasselbe Kommando heißt: derselbe Pfad, dieselben Argumente, dasselbe Arbeitsverzeichnis und dieselben Namen der Variablen.

**Folge:** Der Text in {{ ref("D68") }} und das Verhalten widersprechen sich. Der Praxistest von `0.3.0` hat das gezeigt. [Pull Request 248](https://github.com/seletz/passierschein/pull/248) hat den Skill korrigiert. {{ ref("D68") }} ist eingefroren, sein Text bleibt gleich. Der Skill weicht deshalb von {{ ref("D68") }} ab. Das Verhalten ist nicht betroffen: {{ ref("D63") }} gilt.

Offene Fragen:

- Ersetzt eine neue Entscheidung {{ ref("D68") }} mit dem korrigierten Text des Skills?
- Oder genügt dieses Gap als Vermerk, und der Skill ist die Quelle für seinen Text?

**Quelle:** [Issue 250](https://github.com/seletz/passierschein/issues/250); Befund aus dem Praxistest von `0.3.0` ([Issue 246](https://github.com/seletz/passierschein/issues/246)), 2026-12-22.
