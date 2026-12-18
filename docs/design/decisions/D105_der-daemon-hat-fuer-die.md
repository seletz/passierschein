---
render_macros: true
id: 'D105'
titel: 'Der Daemon hat für die Freigabe einen eigenen Knoten in einem eigenen Tailnet des Eigentümers, getrennt von den Welten'
bereich: 'Grenzen und Identität'
lauf: '2.3'
stand: '2026-12-18'
order: 21
headless: true
status: gueltig
use_cases: [UC22, UC21]
beleg:
  notiz: zu bestätigen durch Stefan
  annahme: true
---
# D105 — Der Daemon hat für die Freigabe einen eigenen Knoten in einem eigenen Tailnet des Eigentümers, getrennt von den Welten

{{ design_kopf(page) }}

**Entscheidung (Annahme):** Der Daemon betreibt für die Freigabe einen eigenen `tsnet`-Knoten. Er hängt in einem eigenen Tailnet des Eigentümers, in dem keine VM hängt (Frage A10, noch ohne Wahl).

- Der Knoten hat einen neutralen Namen, etwa `a38-freigabe`.
- Der Listener bedient nur drei Dinge: Aufnahme, Abholen einer Anfrage, Entscheidung.
- Der Listener hat keinen Handler für Admin-Befehle ({{ ref("D44") }}) und keinen für das Agent-Protokoll ({{ ref("D85") }}).
- Der Daemon prüft jede Verbindung mit `WhoIs`. Er nimmt nur Knoten aus der Liste der Geräte an. Ein geteilter Knoten wird abgelehnt. Der Knoten allein genügt nicht: Zum Lesen und Entscheiden braucht das Gerät seine Schlüssel ({{ ref("D123") }}, {{ ref("D106") }}).
- Ein unbekannter Knoten erreicht nur die Aufnahme, und nur bei offenem Fenster ({{ ref("D108") }}).
- Beitritt und Zustand folgen den Regeln der Welten ({{ ref("D86") }}, {{ ref("G57") }}).
- Ohne Konfiguration startet der Daemon diesen Knoten nicht.

**Optionen:**

| Option | Vorteil | Nachteil |
|---|---|---|
| **TN1: eigenes Tailnet nur für die Freigabe (Vorschlag)** | nur Daemon und Geräte darin; Policy mit einer Zeile; ein gestohlener Knotenschlüssel öffnet sonst nichts | ein Tailnet und eine Anmeldung mehr, wohl ein eigenes Konto |
| TN2: vorhandenes Tailnet des Eigentümers | keine neue Anmeldung | Die Policy muss andere Knoten fernhalten. Ein Fehler dort öffnet mehr. |
| TN3: vorhandenes Tailnet einer Welt | Der Daemon ist schon dort. | Verwalter der Welt sehen und entfernen das Gerät. Endet die Welt, endet die Freigabe. |

**Verhältnis zu {{ ref("D81") }}:** Die Entscheidung ergänzt {{ ref("D81") }}. Der Knoten der Freigabe ist keine Welt. Er nimmt keine Anfrage eines Agents an.

**Begründung:** Mit dem eigenen Knoten in der App ({{ ref("D104") }}) kostet ein eigenes Tailnet im Alltag nichts. Das Gerät muss dafür nicht das Tailnet wechseln. Bei TN2 und TN3 bleiben eigener Knoten, Listener und Prüfung im Daemon gleich.

**Quelle:** Bericht [Freigabe auf einem eigenen Gerät](../../explanation/spikes/80-freigabe-auf-einem-geraet.md), Abschnitt „Wo der Knoten der Seite hängt“; Bericht „App für die Freigabe auf dem Gerät“ ([Pull Request 199](https://github.com/seletz/passierschein/pull/199)), Entscheidungen für den Eigentümer.
