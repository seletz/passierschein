---
title: Protokoll des Geräts
description: "Nachrichten zwischen der App auf dem Gerät und dem Daemon: Aufrufe, Signaturen, Aufnahme, Abholen, Entscheidung, Prüfungen und Fehler."
render_macros: true
tags:
  - Thema/Freigabe
---
# Protokoll des Geräts

Die App auf dem Gerät spricht mit dem Knoten der Freigabe ({{ ref("D105") }}).
Das Format ist eine Annahme ({{ ref("D134") }}).
Der Weg ist HTTP mit JSON im Tailnet. Der Standardport ist `8439`.

| Aufruf | Antwort |
|---|---|
| `POST /v1/enrol` | signierte Quittung |
| `POST /v1/challenge` | `{"challenge": "…"}` |
| `POST /v1/pending` | signierte Anfrage, oder `204` ohne wartende Anfrage |
| `POST /v1/requests/<id>/decision` | `{"decision": "approve", "credentials": 1, "lifetime_seconds": 900}` |

Der Daemon erkennt das Gerät an der Knoten-ID aus `WhoIs`. Der Pfad nennt kein Gerät.
Jede Nachricht ist höchstens 64 KiB groß. Ein unbekanntes Feld ist ein Fehler.
Eine Adresse hat höchstens 16 Verbindungen. Der Daemon schließt eine Verbindung nach zehn Sekunden ohne vollständige Nachricht und nach einer Minute ohne neue Nachricht.

## Signaturen

Eine signierte Nachricht hat die Form `{"payload": "<base64>", "signature": "<base64>"}`.
`payload` ist der JSON-Text. Keine Seite kodiert ihn neu.
Die Signatur ist ECDSA P-256 mit SHA-256 in der Form ASN.1 DER.
Sie deckt die Kennung und danach die Bytes von `payload` ab.

| Kennung | Schlüssel | Verwendung |
|---|---|---|
| `a38-enrol-v1\n` | Daemon | Quittung der Aufnahme |
| `a38-offer-v1\n` | Daemon | Anfrage für genau ein Gerät |
| `a38-fetch-v1\n` | Gerät, ohne Biometrie | Abholen |
| `a38-reject-v1\n` | Gerät, ohne Biometrie | Ablehnung |
| `a38-approval-v1\n` | Gerät, mit Biometrie | Freigabe |

Ein öffentlicher Schlüssel hat die Form X9.63 mit 65 Bytes.
Ein Fingerabdruck sind die ersten 16 Bytes des SHA-256, als Hex-Text.
Der Fingerabdruck des Geräts deckt beide Schlüssel ab: erst den Schlüssel der Freigabe, dann den Schlüssel ohne Biometrie.

## Aufnahme

Der QR-Code enthält `v`, `url`, `auth_key`, `code` und `fingerprint` (Daemon).
Der Code sind 16 Bytes in Base32 ohne Füllzeichen.
Das Gerät sendet `key`, `plain_key`, `proof` und bei Bedarf `push_token`.
`push_token` ist das Gerätetoken von Apple als Hex-Text mit 8 bis 400 Zeichen. Ein anderes Token verwirft der Daemon; die Aufnahme gelingt trotzdem.
Der Daemon nimmt das Token nur bei der Aufnahme an ({{ ref("G78") }}).
`proof` ist HMAC-SHA-256 mit dem Code über `a38-enrol-v1\n`, `key` und `plain_key`.
Die Quittung enthält `v`, `daemon_key`, `key`, `plain_key` und `device`; die letzten drei sind Fingerabdrücke.
Die App vergleicht den Fingerabdruck von `daemon_key` mit dem QR-Code. Danach prüft sie die Signatur.

## Abholen

1. Das Gerät holt eine Zufallszahl. Sie gilt eine Minute und einmal.
2. Es signiert `{"v": 1, "device": "<fingerabdruck>", "challenge": "…"}`.
3. Der Daemon antwortet mit der signierten Anfrage.

| Feld der Anfrage | Inhalt |
|---|---|
| `v`, `device`, `request_id` | Version, Gerät und Anfrage |
| `facts` | geprüfte Fakten: `world`, `vm_name`, `node_id`, `tags`, `process`, `cwd`, `project`, `environment`, `session_id`, `credentials`, `command`, `lifetimes`, `existing_grant` |
| `claims` | Angaben des Agents: `session_name`, `agent`, `task`, `reason` |
| `issued_at`, `expires_at` | Zeit des Abrufs und Frist, in ganzen Sekunden seit 1970, beide abgerundet |
| `nonce` | gilt für eine Entscheidung |

Ein Eintrag in `credentials` hat `id`, `account`, `vault`, `title`, `field`, `environment`, `variables` und `deviation`.
`command` hat `program`, `args`, `directory` und `binding`.
`lifetimes` nennt die angebotenen Laufzeiten in Sekunden. Eine leere Liste heißt: nur für dieses Kommando. Bei prod ist sie immer leer. Der Daemon lehnt dann jede andere Laufzeit als `0` ab.

### Felder, die fehlen dürfen

| Ort | Darf fehlen | Immer da |
|---|---|---|
| `facts` | `node_id`, `tags`, `process`, `cwd`, `command`, `existing_grant` | `project`, `environment`, `session_id`, `credentials`, `lifetimes`, `world`, `vm_name` |
| Eintrag in `credentials` | `account`, `variables`, `deviation` | `id`, `vault`, `title`, `field`, `environment` |
| `command` | – | `program`, `args`, `directory`, `binding` |
| `claims` | – | `session_name`, `agent`, `task`, `reason` |

- `project`, `environment` und `session_id` sind nie leer. Eine Anfrage ohne Projekt lehnt der Daemon vor der Freigabe ab ({{ ref("D28") }}).
- `world`, `vm_name` und die Felder von `claims` können ein leerer Text sein.
- `lifetimes` und `args` sind immer eine Liste, nie `null`. Beide können leer sein. `credentials` hat mindestens einen Eintrag.

### Umgebung eines gemischten Bündels

- Jeder Eintrag in `credentials` nennt die Umgebung seines Vaults.
- `facts.environment` ist die strengste davon: prod vor test vor dev ({{ ref("D136") }}).
- Die Regeln der strengsten Umgebung gelten für die ganze Anfrage. `lifetimes` und `binding` gelten deshalb für jeden Eintrag.
- Ein Bündel ohne `command` enthält nur dev ({{ ref("D62") }}).

### Frist

- `issued_at` ist immer kleiner als `expires_at`.
- In der Sekunde der Frist antwortet der Daemon auf das Abholen mit `204`. Das ist weniger als eine Sekunde vor der Frist.
- `expires_at - issued_at` weicht um weniger als eine Sekunde von der echten Restzeit ab. Beim Wert 1 kann die Restzeit fast null sein.
- Eine Mindestrestzeit gibt es nicht. Bei weniger als 1,5 Sekunden Restzeit nimmt der Daemon zu diesem `nonce` nur noch eine Ablehnung an ({{ ref("D106") }}).
- Eine Entscheidung zu einem früheren Abruf gilt bis zur genauen Frist. Es zählt die Uhr des Daemons.

## Entscheidung

Das Gerät signiert diese Bindung:

| Feld | Regel |
|---|---|
| `v` | `1` |
| `request_id` | wie in der Anfrage und im Pfad |
| `view_hash` | SHA-256 über die empfangenen Bytes von `payload`, als Hex-Text |
| `decision` | `approve` oder `deny` |
| `scope` | IDs der freigegebenen Einträge, leer bei `deny`; ein Kommando braucht jeden Eintrag |
| `lifetime_seconds` | eine angebotene Laufzeit; `0` bei `deny` und ohne Angebot |
| `expires_at`, `nonce`, `device` | wie in der Anfrage |

Der Daemon prüft in dieser Reihenfolge: Gerät, Signatur, `nonce`, jedes Feld, Frist, Mindestzeit von 1,5 Sekunden, Regeln der Umgebung, Umfang, Laufzeit ({{ ref("D107") }}, {{ ref("D106") }}, {{ ref("D136") }}).
Eine ungültige Signatur verbraucht `nonce` nicht. Eine gültige verbraucht ihn immer.
Eine abgelehnte Nachricht beendet die Anfrage nicht. Das Gerät holt die Anfrage dann neu ab.
Je Gerät sind höchstens 16 Einmalwerte offen. Der älteste entfällt zuerst.

## Mitteilung

Die Mitteilung trägt den Schlüssel des Textes, die Zahl der wartenden Anfragen und einen Namen ({{ ref("D111") }}, {{ ref("D135") }}):

```json
{"aps":{"alert":{"loc-key":"REQUESTS_WAIT","loc-args":["2","beispielprojekt"]}}}
```

| `loc-key` | Wann | Text in der App |
|---|---|---|
| `REQUEST_WAITS` | Zahl ist 1 | „Eine Anfrage wartet.“, darunter der Name |
| `REQUESTS_WAIT` | Zahl ist größer als 1 | „2 Anfragen warten.“, darunter der Name |

`loc-args` hat bei beiden Schlüsseln dieselben zwei Texte: zuerst die Zahl, dann den Namen.
Im Text der App sind das `%1$@` und `%2$@`. `REQUEST_WAITS` nutzt nur `%2$@`.
iOS wählt den Satz in der Sprache des Geräts. Der Daemon kennt die Sprache nicht. Ob die App dieselbe Sprache hat, ist offen ({{ ref("G85") }}).

- **Zahl:** die offene Anfrage und jede Anfrage in der Warteschlange, beim Senden gezählt. Eine spätere Anfrage ändert die Mitteilung nicht.
- **Name:** die Welt bei einer Anfrage aus einer VM, sonst das Projekt. Er hat 1 bis 64 Zeichen und keine Steuerzeichen. Er ist nie leer: Die Konfiguration verbietet einen leeren Namen, und der Daemon lehnt eine Anfrage ohne Projekt oder mit unbekannter Welt vor der Freigabe ab. Ein Schlüssel ohne Namen ist deshalb nicht nötig.
- **Nie enthalten:** VM, Referenz, Vault, Kommando, Umgebung, Grund, Sitzung, Anfrage-ID.

Apple liest Zahl und Name, und der Sperrbildschirm zeigt sie ({{ ref("RI30") }}).
Die App holt die wartende Anfrage nach dem Öffnen ab.

## Fehler

Eine Fehlerantwort hat die Form `{"error": "<code>"}`. Sie nennt keinen Namen und keinen genauen Grund.
Der Grund steht im Log und bei einer Entscheidung im Audit-Log.

| Code | Status | Bedeutung |
|---|---|---|
| `rejected` | 403 | Der Daemon nimmt Knoten, Signatur oder Bindung nicht an. Bei der Aufnahme auch: falscher Code, fehlerhafte Nachricht oder kein offenes Fenster ({{ ref("G82") }}). Der Daemon schließt die Verbindung. |
| `invalid_request` | 400 | Die Nachricht hat nicht das Format. |
| `not_found` | 404 | Den Aufruf gibt es nicht. |
| `decided` | 409 | Schon entschieden ({{ ref("D114") }}). |
| `expired` | 409 | Die Frist ist abgelaufen. |
| `unavailable` | 503 | Der Daemon kann gerade nicht antworten. |

Ein nicht bestätigtes und ein entferntes Gerät erhalten beide `rejected`. Der Daemon verrät einem fremden Knoten den Unterschied nicht.

Ein bestätigtes Gerät erhält `rejected` auch für eine falsche Signatur oder Bindung. `POST /v1/challenge` trennt die Fälle, denn der Aufruf hat keine Signatur:

| Antwort auf `POST /v1/challenge` nach `rejected` | Bedeutung |
|---|---|
| `200` | Der Daemon kennt das Gerät noch. Er hat Signatur, Zufallszahl oder Bindung abgelehnt. |
| `rejected` | Der Daemon nimmt den Knoten nicht als bestätigtes Gerät an. Meist ist das Gerät entfernt. |

Der Aufruf braucht eine neue Verbindung. Den genauen Grund nennt nur das Log ({{ ref("D134") }}).
Die Antwort ist nicht signiert und beweist die Entfernung nicht ({{ ref("G84") }}).

Nur `expired` und `decided` sagen etwas über eine Anfrage. Beide kommen nur als Antwort auf eine Entscheidung.

## Antworten auf die Annahmen der Geräte-App

Die Geräte-App nennt neun Annahmen zum Format (Pull Request 228). Diese Tabelle sagt, was der Daemon tut. Sie gilt vor der App und vor dem Stub.

| Nr. | Thema | Verhalten des Daemons |
|---|---|---|
| 1 | Abruf | Der Daemon verlangt eine Zufallszahl aus `POST /v1/challenge`. Sie gilt eine Minute und einmal. Die Zeit des Geräts zählt nie. |
| 2 | Fingerabdruck | Er deckt beide Schlüssel ab: SHA-256 über `key` und danach `plain_key`, davon die ersten 16 Bytes als Hex-Text. |
| 3 | Fehler | Jeder Fehler hat einen festen Code in `error`. Ein Satz steht nicht in der Antwort. |
| 4 | Signierte Antworten | Nur Quittung und Anfrage sind signiert. Die Antwort auf eine Entscheidung, `204` und ein Fehler sind nicht signiert. Die Anfrage nennt die Zufallszahl nicht. Ob das so bleibt, ist offen ({{ ref("G84") }}). |
| 5 | Nachfragen | Ein Abruf alle 2 s ist erlaubt. Jeder Abruf braucht eine neue Zufallszahl und liefert einen neuen `nonce`. Die letzten 16 bleiben gültig. `204` heißt nur: Keine Anfrage wartet. |
| 6 | Freiwillige Felder | `account` fehlt ohne Konto, `auth_key` fehlt ohne Schlüssel. `control_url` sendet der Daemon nie. Ein leeres `vm_name` heißt: lokaler Prozess; dann stehen `process` und `cwd` in `facts`. |
| 7 | Ablehnung | Sie braucht keine Wartezeit. Nur eine Freigabe braucht 1,5 s Abstand zum Abruf ihres `nonce`. |
| 8 | Unbekannte Felder | Der Daemon lehnt ein unbekanntes Feld mit `invalid_request` oder `rejected` ab. Die App tut das Gleiche. Ein neues Feld erhöht nach der ersten Ausgabe `v`. |
| 9 | Abweichung und Mitteilung | `deviation` je Eintrag und `existing_grant` in `facts` gibt es. `push_token` steht in der Nachricht der Aufnahme. |

Folgen für die App:

- **Nachfragen und Freigabe:** Bei einem Abruf alle 2 s verliert ein `nonce` nach etwa 32 s seine Gültigkeit. Die App signiert deshalb nicht die erste Antwort. Sie nimmt die neueste Antwort, deren Abruf mindestens 1,5 s her ist. `view_hash` und `nonce` kommen aus derselben Antwort.
- **Gleiche Anzeige:** Zwei Antworten zur selben `request_id` unterscheiden sich nur in `issued_at` und `nonce`. Weicht `facts` oder `claims` ab, baut die App die Karte neu und verlangt ein neues Halten.
- **Ende ohne Entscheidung:** Nach `204` nennt die App keinen Grund. Ein eigener Aufruf für den Status fehlt. {{ ref("UC22") }} verlangt einen Grund; die Wahl ist offen ({{ ref("G83") }}).

`deviation` hat die Werte `new_item`, `new_vault` oder fehlt.
`existing_grant` hat `item_count`, `vaults` und `expires_at`. Der Grant kann ablaufen, während die Anfrage wartet. `expires_at` kann deshalb vor `issued_at` liegen.

## Unterschiede zum Prototyp

Der Prototyp aus Bericht 83 weicht in diesen Punkten ab:

- Der Pfad nennt das Gerät nicht mehr.
- Das Abholen signiert eine Zufallszahl des Daemons statt der Uhrzeit ({{ ref("D123") }}).
- Der Fingerabdruck des Geräts deckt beide Schlüssel ab ({{ ref("D123") }}).
- Die Nachricht der Aufnahme hat kein Feld `name`. Den Namen vergibt der Mensch am Mac ({{ ref("UC21") }}).
- Ein Zugangsdatum nennt `variables` als Liste, weil mehrere Variablen denselben Wert erhalten können.
- `node_id`, `tags`, `process`, `cwd`, `deviation` und `existing_grant` sind neu. Mac und Gerät zeigen dieselbe Anfrage ({{ ref("D114") }}).
- Fehler haben feste Codes statt eines Satzes.
