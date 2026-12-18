---
render_macros: true
id: 'G82'
titel: 'Ob ein fremder Knoten die Aufnahme beenden oder bemerken darf, ist offen'
bereich: 'Grenzen und Identität'
lauf: '2.3'
stand: '2026-12-18'
order: 15
headless: true
type: Gap
kind: design
status: offen
register:
  owner: Stefan
---
# G82 — Ob ein fremder Knoten die Aufnahme beenden oder bemerken darf, ist offen

{{ design_kopf(page) }}

{{ ref("D108") }} und {{ ref("T75") }} verlangen: Ein falscher HMAC schließt das Fenster der Aufnahme. Jeder Knoten im Tailnet der Freigabe kann eine solche Nachricht senden, ohne den Code zu kennen. Er beendet damit jede Aufnahme des Eigentümers. Das Schließen schützt nicht vor dem Raten, denn der Code hat 128 Bit und gilt fünf Minuten ({{ ref("D128") }}).

**Gebaut ist Option 1, abweichend von {{ ref("D108") }} und {{ ref("T75") }}:** Eine Nachricht ohne richtigen Nachweis ändert nichts. Das Fenster bleibt offen. Eine Nachricht mit richtigem Nachweis verbraucht den Code, auch wenn ihre Schlüssel ungültig sind.

Ein Knoten ohne Code erhält immer dieselbe Antwort, mit und ohne offenes Fenster, auch auf eine fehlerhafte Nachricht. Er erfährt das offene Fenster nicht aus der Antwort. Die Laufzeit der Antwort ist nicht angeglichen und nicht gemessen.

Offene Fragen für den Eigentümer:

1. Was passiert nach einem falschen Nachweis?

    | Option | Folge |
    |---|---|
    | **1. Das Fenster bleibt offen (gebaut, Vorschlag)** | Kein fremder Knoten beendet eine Aufnahme. {{ ref("D108") }} und {{ ref("T75") }} brauchen einen neuen Text. |
    | 2. Das Fenster schließt sich, wie in {{ ref("D108") }} | Der Eigentümer bemerkt den fremden Knoten sofort. Der Knoten kann aber jede Aufnahme verhindern. |
    | 3. Das Fenster bleibt offen, nach wenigen Versuchen eines Knotens antwortet der Daemon ihm nicht mehr | Mehr Zustand im Daemon, ohne mehr Schutz vor dem Raten. |

2. Darf ein fremder Knoten erfahren, dass ein Fenster offen ist?

    | Option | Folge |
    |---|---|
    | **1. Nein, eine Antwort für alles (gebaut, Vorschlag)** | Auch das eigene Gerät erfährt nicht, ob das Fenster zu oder der Code falsch ist. |
    | 2. Ja, mit eigenem Fehlercode | Die App kann den Grund nennen. Ein fremder Knoten kennt dann den Zeitpunkt einer Aufnahme. |

Die Verbindungen je Adresse und die Logzeilen sind begrenzt ({{ ref("G60") }}).

**Quelle:** [Issue 223](https://github.com/seletz/passierschein/issues/223), unabhängige Prüfung des Stapels.
