---
title: "Spike: Sitzung des 1Password-SDK"
description: "Der Spike misst mit dem echten Kern des 1Password-SDK, wann ein Client nach einem Verlust der Verbindung tot bleibt und ob ein neuer Client hilft."
render_macros: true
tags:
  - Spike
  - 1Password
---
# Spike: Sitzung des 1Password-SDK

Stand: 2026-12-18. Bezug: [Issue 198](https://github.com/seletz/passierschein/issues/198), Entscheidung {{ ref("D94") }}.

Der Spike nutzt den echten Kern des SDK v0.4.1. Er öffnet keinen Socket. Ein gefälschter Server im selben Prozess spielt die Anmeldung. Das Token ist künstlich und gehört zu keinem Konto. Der Code liegt unter `spikes/sdk-sitzung/`.

## Frage

`a38 serve` verliert im Betrieb die Verbindung zu 1Password und erholt sich erst nach einem Neustart. Bleibt der Client des SDK tot? Hilft ein neuer Client im selben Prozess?

## Ergebnis

Ja. Ein Client bleibt tot, wenn die Verbindung **während der neuen Anmeldung** des SDK verloren geht. Ein neuer Client arbeitet.

| Verlust | Fehler dieses Aufrufs | Nächster Aufruf, derselbe Client | Nächster Aufruf, neuer Client |
|---|---|---|---|
| keiner (Kontrolle) | – | arbeitet | arbeitet |
| Netz fehlt bei einer Anfrage | `no such host` | arbeitet | arbeitet |
| Sitzung abgelaufen, Netz fehlt bei der neuen Anmeldung | `no such host` | **tot** | arbeitet |
| Sitzung abgelaufen, neue Anmeldung hängt bis zur Zeitgrenze | `deadline exceeded` | **tot** | arbeitet |
| Netz fehlt beim Laden der Schlüssel | `no such host` | **tot** | arbeitet |

„Tot“ heißt: Jeder Aufruf endet sofort mit `wasm error: unreachable`.

## Ursache

- Gelesen im Quelltext: Scheitert eine HTTP-Anfrage, bricht die Laufzeit (extism) den Kern mit einem `panic` ab. Der Kern räumt dabei nicht auf.
- Gemessen: Der Stack-Trace des toten Clients endet im Warten auf eine Sperre (`parking::Parker::park`).
- Geschlossen: Der abgebrochene Aufruf hielt die Sperre der Sitzung. Niemand gibt sie frei.
- Gelesen im Quelltext: Das SDK baut einen Client nur bei der Desktop-Integration selbst neu, nicht bei einem Service Account.

## Weitere Befunde

- Die Meldung des SDK enthält den Stack-Trace mit Namen wie `authenticate_session`. `a38` erkannte darin fälschlich ein abgelehntes Token.
- Ein hängender Aufruf endet mit seiner Zeitgrenze. Er blockiert den Kern nicht für immer.
- Alle Clients teilen einen Kern. Ein hängender Aufruf (Grenze 3 Sekunden) hielt einen anderen Client 2,5 Sekunden auf ({{ ref("G62") }}).

## Grenzen

- Das gefälschte Konto hat keine Schlüssel. „Arbeitet“ heißt: Der Client kommt so weit wie in der Kontrolle.
- Der Spike belegt nicht, dass genau dieser Fall auf dem Mac des Eigentümers eintrat. **Offen, braucht das Log des Eigentümers:** Die Zeile `the 1password backend failed` mit `class=network` und `code=backend_unavailable`, die sich bei jedem Aufruf sofort wiederholt, obwohl das Netz arbeitet. Davor steht einmal `class=authentication` oder `class=timeout`. Ab der Korrektur meldet ein toter Client `class=sdk_core`.
- Andere Zeilen sprechen für eine andere Ursache, zum Beispiel wiederholt `class=unknown` mit dem Feld `hint`.

## Ausführen

```sh
cd spikes/sdk-sitzung
go run .       # die Tabelle oben
go run . two   # zwei Clients, einer hängt
```
