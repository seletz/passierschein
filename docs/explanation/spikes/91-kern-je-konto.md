---
title: "Spike: Ein Kern des SDK je 1Password-Konto"
description: "Der Spike misst mit dem echten Kern des 1Password-SDK, wie ein hängendes Konto die anderen Konten aufhält, und vergleicht drei Wege dagegen."
render_macros: true
tags:
  - Spike
  - 1Password
---
# Spike: Ein Kern des SDK je 1Password-Konto

Stand: 2026-12-18. Bezug: [Issue 206](https://github.com/seletz/passierschein/issues/206), Gap {{ ref("G62") }}, Entscheidung {{ ref("D78") }}.

Der Spike nutzt den echten Kern des SDK v0.4.1. Die Methode ist die des [Spikes zur Sitzung des SDK](90-sitzung-des-sdk.md): ein gefälschter Server im selben Prozess, künstliche Tokens, kein Socket. Jedes Konto hat hier einen eigenen gefälschten Server. Der Code liegt in `spikes/sdk-sitzung/accounts.go`.

## Frage

Wie antwortet ein gesundes Konto in seiner eigenen Frist, während ein anderes Konto hängt?

## Ergebnis

- Nur ein eigener Kern je Konto erfüllt {{ ref("D78") }}. Er ist im selben Prozess möglich und kostet je Konto etwa 50 MiB.
- Die öffentliche Schnittstelle des SDK bietet keinen eigenen Kern. Der Weg braucht eine Änderung am SDK. Er ist deshalb **nicht gebaut**.
- Gebaut ist eine kleine Verbesserung: Je Client ist höchstens ein Aufruf im SDK. Ein gesundes Konto wartet dann auf einen hängenden Aufruf, nicht auf alle.
- {{ ref("G62") }} bleibt offen.

## Ursache

Gelesen im Quelltext des SDK v0.4.1:

- Die Sperre liegt im SDK, in `internal/extism_core.go`. Sie liegt nicht in der WebAssembly-Laufzeit und nicht im Code von `a38`.
- Die Variable `core` hält einen Kern für den ganzen Prozess. Jeder neue Client nutzt ihn.
- `ExtismCore.callWithCtx` hält eine Sperre während des ganzen Aufrufs. Dazu gehören die HTTP-Anfragen.
- Das Warten auf die Sperre beachtet die Zeitgrenze des Aufrufs nicht.
- `GetExtismCore` und `ReleaseCore` liegen im Paket `internal`. `a38` kann sie nicht aufrufen.

Gemessen: Auch eine hängende Anmeldung hält ein gesundes Konto auf (2,5 Sekunden bei einer Grenze von 3 Sekunden).

## Nach dem Start haben die Konten zufällig eigene Kerne

Das SDK prüft die Variable `core` ohne Sperre. Melden sich zwei Konten gleichzeitig an, lädt jedes einen Kern. Der Daemon macht das bei der Prüfung nach dem Start.

| Lage | Gesundes Konto neben einem hängenden |
|---|---|
| nach gleichzeitiger erster Anmeldung | 0 ms |
| danach, beide Konten neu angemeldet ({{ ref("D94") }}) | 2500 ms |

Das gleichzeitige Laden ist nicht abgesichert. Der Zugriff auf `core` ohne Sperre ist im Quelltext gelesen. Der Race Detector von Go meldet beim gleichzeitigen Laden ein Data Race in der WebAssembly-Laufzeit (`wazero`, `GetWazeroVersion`). `a38` darf sich auf diesen Zufall nicht verlassen. Eine Sperre um die Anmeldung verhindert das gleichzeitige Laden, aber dann teilen alle Konten ab dem Start einen Kern. Das verschlechtert {{ ref("D78") }}. Deshalb ist sie nicht gebaut.

## Wege im Vergleich

Ein Konto hängt. Das gesunde Konto startet seinen Aufruf 0,5 Sekunden später. Jede Zeile ist eine einzelne Messung auf einem Mac mit Apple Silicon.

| Weg | Gesundes Konto wartet | Speicher (RSS) | Startzeit | Anmeldungen | Aufwand |
|---|---|---|---|---|---|
| Heute: ein Kern, Grenze 3 s | 2500 ms | 170 MiB | 1,9–2,0 s für den Kern und die erste Anmeldung, 0,5 s je weitere Anmeldung | 1 je Konto | – |
| Ein Kern, Grenze 1 s | 501 ms | wie heute | wie heute | 1 je Konto, dazu mehr nach `timeout` | klein |
| **Ein Kern je Konto im Prozess** | **0 ms** | 170, 216, 256, 309 MiB bei 1 bis 4 Kernen | 1,9 s je Kern | 1 je Konto | klein im Code, aber Änderung am SDK |
| Ein Hilfsprozess je Konto | 1 ms | 14 MiB für den Elternprozess, 165 MiB je Konto | 1,9 s, nebeneinander | 1 je Konto | groß |

Der Elternprozess ist das Programm des Spikes. Der Daemon selbst braucht mehr als 14 MiB.

**Rate Limit:** Eine Anmeldung kostet 4 Anfragen. Ein Kern je Konto und ein Hilfsprozess je Konto ändern die Zahl der Anmeldungen nicht. Eine kürzere Grenze führt öfter zu `timeout`. Danach meldet sich das Backend nach {{ ref("D94") }} neu an, höchstens einmal in 30 Sekunden. Das sind höchstens 120 Anmeldungen und 480 Anfragen je Stunde und Konto. 1Password Teams erlaubt 1.000 Lesezugriffe je Stunde und Token ([Spike 1Password-Go-SDK](10-1password-sdk.md)). Ob eine Anmeldung dort zählt, ist offen.

**Kürzere Grenze:** Sie verkürzt das Warten, hebt es aber nicht auf. Für den Status hat ein Konto 3 Sekunden. Die Grenze muss also deutlich unter 3 Sekunden liegen. Das Laden des Kerns und die erste Anmeldung brauchen allein 2 Sekunden ohne Netz. Wie lange ein echter Aufruf dauert, ist hier nicht gemessen. Eine zu kurze Grenze bricht gesunde Aufrufe ab.

**Hilfsprozess:** Er braucht ein Protokoll zwischen den Prozessen, die Übergabe des Tokens und die Überwachung der Prozesse. Werte laufen dann durch eine weitere Grenze. Das ist eine neue Architektur.

## Gebaut: ein Aufruf je Client im SDK

Drei Aufrufe an das hängende Konto starten im Abstand von einer Sekunde, jeder mit der Grenze 3 Sekunden. Das gesunde Konto startet nach 2,5 Sekunden.

| | Gesundes Konto wartet |
|---|---|
| vorher: alle Aufrufe warten im SDK | 2500 ms (4 von 4 Läufen) |
| ein Aufruf je Client im SDK, der nächste folgt sofort | 500 ms in 4 von 6 Läufen, 1500 ms in 2 von 6 |
| **gebaut:** ein Aufruf je Client im SDK, nach einem Fehler folgt der nächste 10 ms später | 500 ms (6 von 6 Läufen) |

Die Sperre des SDK hält die Reihenfolge der Ankunft nicht streng ein. Ohne die Pause von 10 ms überholt der nächste Aufruf des hängenden Kontos manchmal das gesunde Konto.

Die Wartezeit endet mit dem ersten hängenden Aufruf statt mit dem letzten. Der Spike bildet die Regel nach. Im Produkt liegt sie in `internal/backend/onepassword/slot.go`, belegt durch {{ ref("T66") }}.

- Außer der Pause nach einem Fehler kostet die Regel keine Zeit, denn der Kern führt die Aufrufe eines Clients ohnehin nacheinander aus.
- Sie ändert keine Frist, keine Anmeldung und keine Regel aus {{ ref("D94") }}.
- Sie gilt je Client. Ein Aufruf, der nie endet, blockiert den nächsten Client nicht.

**Bleibt offen:** Ein einzelner hängender Aufruf hält ein gesundes Konto weiter bis zu 20 Sekunden auf. Im Status kann ein gesundes Konto weiter als `unreachable` erscheinen.

## Weiterer Befund

Endet die Frist eines gesunden Kontos, während es auf den Kern wartet, scheitert dieser Aufruf mit `deadline exceeded`. Der Client überlebt das: Der nächste Aufruf arbeitet. Gelesen im Code von `a38`: Das Backend erkennt den Grund nicht und meldet das gesunde Konto beim nächsten Aufruf nach der Wartezeit neu an. Ein hängendes Konto kostet so auch das gesunde Konto Anmeldungen.

## Empfehlung

Ein Kern je Konto im selben Prozess. Er erfüllt {{ ref("D78") }}, kostet wenig Speicher und braucht keine neue Architektur. Das SDK braucht dafür eine kleine Änderung: eine Option von `NewClient`, die einen eigenen Kern lädt.

| Weg zur Änderung | Vorteil | Nachteil |
|---|---|---|
| **1Password um die Option bitten** (empfohlen) | `a38` bleibt beim offiziellen SDK. | Der Zeitpunkt ist offen. |
| Eigener Fork des SDK | sofort möglich | Jede neue Version des SDK braucht den Nachzug. Der Fork verarbeitet Tokens und Werte. |
| `go:linkname` auf die private Variable | wenige Zeilen, so misst der Spike | Es greift in privaten Zustand ein. Eine neue Version des SDK kann es still brechen. |

**Annahme:** Für den Praxistest von `0.3.0` reicht die kleine Verbesserung. Der Eigentümer entscheidet das.

## Grenzen

- Das gefälschte Konto hat keine Schlüssel. „Antwortet“ heißt: Der Client kommt so weit wie in der Kontrolle ohne hängendes Konto.
- Der Speicher echter Konten mit vielen Items ist nicht gemessen.
- Ein echter Aufruf braucht mehr Anfragen als im Spike, weil er auch Schlüssel und Items lädt.

## Ausführen

```sh
cd spikes/sdk-sitzung
go build -o /tmp/sdk-sitzung .
/tmp/sdk-sitzung accounts shared    # ein Kern, Grenze 3 s
/tmp/sdk-sitzung accounts short     # ein Kern, Grenze 1 s
/tmp/sdk-sitzung accounts own       # ein Kern je Konto
/tmp/sdk-sitzung accounts helper    # ein Hilfsprozess je Konto
/tmp/sdk-sitzung accounts memory    # Speicher und Startzeit je Kern
/tmp/sdk-sitzung accounts parallel  # gleichzeitige erste Anmeldung
/tmp/sdk-sitzung accounts queue     # drei hängende Aufrufe, vorher
/tmp/sdk-sitzung accounts slot      # drei hängende Aufrufe, einer im SDK
/tmp/sdk-sitzung accounts handover  # wie slot, mit der Pause von 10 ms
/tmp/sdk-sitzung accounts signin    # die Anmeldung hängt
/tmp/sdk-sitzung accounts expired   # die Frist endet beim Warten
/tmp/sdk-sitzung accounts alone     # Kontrolle und Zahl der Anfragen
```
