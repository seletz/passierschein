---
title: "Security Boundaries, Nachtrag Gerät"
description: "Nachtrag zu den Security Boundaries: die Grenzen B9 und B10 für die Freigabe auf einem eigenen Gerät des Eigentümers (Weg W2)."
render_macros: true
weight: 8
tags:
  - Thema/Sicherheit
---
# Security Boundaries, Nachtrag Gerät

Diese Seite ergänzt [Security Boundaries](50-security-boundaries.md), den
[Nachtrag Lauf 2](51-security-boundaries-nachtrag-lauf-2.md) und den
[Nachtrag Tailnet](52-security-boundaries-nachtrag-tailnet.md). Die Seite aus
Designlauf 1 ist eingefroren. Ihr Text ändert sich nicht. Dieser Nachtrag gilt
an den genannten Stellen vor ihr, sobald Stefan die Annahmen bestätigt. Er
trägt keine eigene Nummer. Die Klassen sind dieselben: **enforced**,
**inherited**, **not-provided**.

**Stand:** Designlauf 2, Teilstand 2.3,
[Issue 207](https://github.com/seletz/passierschein/issues/207). Stefan hat
am 2026-12-18 {{ ref("D98") }} bis {{ ref("D103") }}, {{ ref("D110") }} bis {{ ref("D113") }} und
{{ ref("D115") }} bis {{ ref("D118") }} entschieden. Die übrigen Entscheidungen zum Gerät sind Annahmen. Die
Testfälle {{ ref("T67") }} bis {{ ref("T90") }} sind zu bauen. Eine Klasse **enforced** gilt erst, wenn ihr
Testfall grün ist.

## Was dieser Nachtrag ersetzt

| Stelle | Neue Aussage |
|---|---|
| Schutzgut „Freigabe des Menschen“: Nur der Mensch gibt frei, mit Touch ID. | Nur der Mensch gibt frei, mit Touch ID am Mac oder mit der Biometrie eines aufgenommenen Geräts ({{ ref("D106") }}, Annahme). |
| B2: „Nur Touch ID bestätigt eine Freigabe.“ | Gilt weiter für das Popup am Mac. Für das Gerät gilt die Tabelle [B9 Freigabe auf dem Gerät](#b9-freigabe-auf-dem-gerat). |
| B2: „Eine gefälschte Freigabe ist mit dem echten Backend unmöglich.“ | Bleibt **enforced**. Zusätzlich gilt nur ein am Mac bestätigtes Gerät ({{ ref("D109") }}, Annahme). |
| B5: Admin-Socket für Widerruf und Liste | Zusätzlich: Geräte auflisten und entfernen, Aufnahme starten. Das Starten allein nimmt kein Gerät auf ({{ ref("D108") }}, Annahme). |
| Nachtrag Tailnet, „Was offen bleibt“: Eine Freigabe ohne Mac bleibt vertagt. | Bleibt offen. Das Gerät hilft nur bei wachem Mac ({{ ref("UC25") }}, {{ ref("G70") }}). |

## Zonen

| Zone | Inhalt | Vertrauen |
|---|---|---|
| Z10 Gerät des Eigentümers | iPhone oder iPad mit der App, dem Schlüssel in der Secure Enclave und dem Knoten der App | vertraut für die Entscheidung; erhält keine Secrets |

- Die Nummern Z8 und Z9 nennt der Bericht
  [Anfrage über das Tailnet](../explanation/spikes/70-anfrage-ueber-das-tailnet.md)
  als Entwürfe. Das Design-Set nutzt sie nicht.
- Der Push-Dienst von Apple gehört zur Zone Z7 Außenwelt. Er liegt außerhalb
  der Kontrolle.
- Das Tailnet der Freigabe ist ein externer Dienst wie das Tailnet einer Welt.
  In ihm hängt keine VM ({{ ref("D105") }}, Annahme).
- Der Personal Assistant ist keine Zone von `a38` und nicht im Weg
  ({{ ref("D101") }}).

## Neue Schutzgüter

| Schutzgut | Schutzziel |
|---|---|
| Liste der Geräte | Integrität: Nur der Mensch nimmt am Mac ein Gerät auf. |
| Signaturschlüssel des Daemons | Vertraulichkeit: Nur der Daemon signiert eine Anfrage für ein Gerät. |
| APNs-Schlüssel und Gerätetoken | Vertraulichkeit: Nur der Daemon sendet Mitteilungen. |
| Schlüssel des Geräts | Vertraulichkeit: Beide Schlüssel bleiben in der Secure Enclave eines Geräts. |
| Zustand des Knotens der App | Vertraulichkeit: Nur die App tritt mit diesem Knoten auf. |

## Grenzen

| Grenze | Zwischen | Transport | Was die Grenze überquert |
|---|---|---|---|
| B9 Freigabe auf dem Gerät | Z2 ↔ Z10 | Knoten der Freigabe im Tailnet des Eigentümers ({{ ref("D99") }}, {{ ref("D105") }}) | Anzeige ohne Secret-Werte, vom Daemon signiert; Entscheidung, vom Gerät signiert |
| B10 Mitteilung | Z2 → Z7 → Z10 | HTTPS zum Push-Dienst von Apple ({{ ref("D110") }}) | fester Text, Zahl, Welt oder Projekt im Klartext, Ende der Gültigkeit, Gerätetoken |

## B9 Freigabe auf dem Gerät

| Maßnahme | Klasse | Mechanismus | Nachweis |
|---|---|---|---|
| Das Gerät erhält keinen Secret-Wert. | enforced | Die Anzeige hat kein Feld für einen Wert ({{ ref("D34") }}, {{ ref("D107") }}). | {{ ref("T67") }} |
| Nur ein aufgenommenes Gerät erreicht eine Anfrage. | inherited und enforced | Policy des Tailnets; im Daemon `WhoIs` gegen die Liste der Geräte ({{ ref("D105") }}) | {{ ref("T71") }} |
| Die Knoten-ID allein genügt nicht zum Lesen einer Anfrage. | enforced | Signatur mit dem Schlüssel ohne Biometrie ({{ ref("D123") }}) | {{ ref("T86") }} |
| Ein Gerät kommt nur am Mac mit Touch ID in die Liste. | enforced | zweimal Touch ID, Einmalcode, verglichener Fingerabdruck ({{ ref("D108") }}) | {{ ref("T75") }} |
| Ein Knoten in der Mitte schiebt bei der Aufnahme keinen eigenen Schlüssel unter. | enforced | HMAC mit dem Einmalcode über beide Schlüssel ({{ ref("D128") }}) | {{ ref("T75") }} |
| Der Auth-Key für das Gerät bleibt nicht zurück. | enforced | einmal, verworfen nach dem Beitritt ({{ ref("D121") }}) | {{ ref("T87") }} |
| Der Knoten der App sendet keine Logs an Tailscale. | enforced | eigener Bau mit `ts_omit_logtail` ({{ ref("D104") }}) | {{ ref("T85") }} |
| Eine Entscheidung gilt nur für diese Anfrage, diese Anzeige, diesen Umfang, diese Laufzeit und dieses Gerät. | enforced | signierte Bindung, Prüfung der empfangenen Bytes ({{ ref("D107") }}) | {{ ref("T67") }}, {{ ref("T69") }}, {{ ref("T70") }}, {{ ref("T71") }} |
| Eine Entscheidung gilt nur einmal. | enforced | Einmalwert ({{ ref("D107") }}) | {{ ref("T68") }} |
| Eine Entscheidung nach der Frist gilt nicht. | enforced | Uhr des Daemons ({{ ref("D113") }}) | {{ ref("T72") }} |
| Eine Freigabe vor 1,5 Sekunden gilt nicht. | enforced | Uhr des Daemons ab dem Abruf ({{ ref("D106") }}) | {{ ref("T72") }} |
| Der Schlüssel ohne Biometrie gibt nie frei. | enforced | getrennte Schlüssel und Kennungen ({{ ref("D123") }}) | {{ ref("T86") }} |
| Zu einer Anfrage gibt es nur eine Entscheidung. | enforced | erste gültige Entscheidung, in einem Schritt ({{ ref("D114") }}) | {{ ref("T78") }} |
| Eine Ablehnung liefert nichts aus und wird nie zur Freigabe. | enforced | Entscheidung in der Bindung ({{ ref("D107") }}) | {{ ref("T79") }}, {{ ref("T69") }} |
| Ein Gerät lockert keine Regel für test und prod. | enforced | Auslieferungsweg, Laufzeit und Bindung im Daemon ({{ ref("D115") }}, {{ ref("D136") }}) | {{ ref("T76") }} |
| Eine Freigabe für prod gilt für genau ein Kommando. | enforced | Laufzeit 0, Hash der Anzeige in der Bindung ({{ ref("D136") }}) | {{ ref("T76") }}, {{ ref("T69") }} |
| Die Anzeige stammt vom Daemon. | enforced | Signatur des Daemons, geprüft in der App ({{ ref("D107") }}) | {{ ref("T83") }} |
| Mit dem echten Backend gilt nur ein am Mac bestätigtes Gerät. | enforced | Prüfung beim Start ({{ ref("D109") }}) | {{ ref("T82") }} |
| Das Gerät erreicht weder Admin-Befehle noch das Agent-Protokoll. | enforced | eigener Listener ({{ ref("D105") }}, {{ ref("D44") }}) | {{ ref("T77") }} |
| Ein entferntes Gerät entscheidet nichts mehr. | enforced | sofortige Wirkung, Ende seiner Grants ({{ ref("D120") }}) | {{ ref("T80") }} |
| Jede Entscheidung nennt ihren Ort und ihr Gerät. | enforced | Felder in der Hash-Kette ({{ ref("D119") }}) | {{ ref("T81") }} |
| Nur Biometrie bestätigt auf dem Gerät, ohne Gerätecode. | inherited | iOS und Secure Enclave ({{ ref("D106") }}); nur aus der Dokumentation belegt ({{ ref("G72") }}) | {{ ref("T84") }} |
| Der Schlüssel bleibt auf einem Gerät. | inherited | Secure Enclave ({{ ref("D106") }}) | {{ ref("T84") }} |
| Der Zustand des Knotens der App ist vor anderen Apps geschützt. | inherited | Trennung der Apps und Schutzklasse von iOS; die Datei selbst ist Klartext ({{ ref("D104") }}, {{ ref("RI27") }}) | {{ ref("T84") }} |
| Keine VM erreicht den Knoten der Freigabe. | inherited | eigenes Tailnet ohne VM ({{ ref("D105") }}) | {{ ref("T77") }} für den Daemon; Tailnet: – |
| Der Daemon erkennt, ob der Mensch die Geste ausgeführt hat. | **not-provided** | Nur die App prüft das Halten ({{ ref("D127") }}, {{ ref("T89") }}). | – |
| Eine Ablehnung stammt sicher vom Eigentümer. | **not-provided** | Wer das entsperrte Gerät hält, lehnt ab ({{ ref("D123") }}). Das liefert nichts aus. | – |
| Der Daemon erkennt, ob ein Schlüssel in einer Secure Enclave liegt. | **not-provided** | Der Daemon vertraut der Aufnahme ({{ ref("D106") }}). | – |
| Der Mensch liest ein langes Kommando für test oder prod ganz. | **not-provided** | Die App kürzt nichts ({{ ref("T90") }}). Ob der Mensch liest, prüft niemand ({{ ref("RI21") }}, {{ ref("G79") }}). | – |
| Der Mensch sieht, was er signiert. | **not-provided** gegen ein kompromittiertes Gerät | Schadcode auf dem Gerät zeigt andere Fakten ({{ ref("RI25") }}). | – |
| Der QR-Code der Aufnahme ist vor fremden Blicken geschützt. | **not-provided** | Er trägt den Auth-Key und den Einmalcode. Er nimmt allein kein Gerät auf ({{ ref("RI28") }}). | – |
| Nur der Mensch ändert die Liste der Geräte. | **not-provided** | Ein Prozess desselben Benutzers ändert die Datei ({{ ref("RI24") }}, {{ ref("RI5") }}). | – |
| Signaturschlüssel und APNs-Schlüssel sind vor Prozessen desselben Benutzers geschützt. | **not-provided** | Ort und Schutz sind offen ({{ ref("G68") }}). | – |
| Der Mensch sperrt ein verlorenes Gerät unterwegs in `a38`. | **not-provided** | Er entfernt den Knoten im Tailnet ({{ ref("UC24") }}, {{ ref("G66") }}). | – |
| Eine Freigabe gelingt, wenn der Mac schläft oder aus ist. | **not-provided** | Der Daemon läuft auf dem Mac ({{ ref("UC25") }}, {{ ref("G70") }}). | – |

## B10 Mitteilung

| Maßnahme | Klasse | Mechanismus | Nachweis |
|---|---|---|---|
| Die Mitteilung nennt nur festen Text, Zahl und Welt oder Projekt, nie einen Wert, eine Referenz oder ein Kommando. | enforced | feste Felder im Daemon ({{ ref("D111") }}, {{ ref("D135") }}) | {{ ref("T73") }} |
| Der Daemon sendet nur an den Push-Dienst von Apple. | enforced | feste Adresse im Code ({{ ref("D110") }}) | {{ ref("T73") }} |
| Die Mitteilung entscheidet nichts. | enforced | kein Knopf, keine Kennung der Anfrage ({{ ref("D111") }}) | {{ ref("T73") }} |
| Ein Bündel löst höchstens eine Mitteilung je Gerät aus. | enforced | Zähler im Daemon ({{ ref("D112") }}) | {{ ref("T74") }} |
| Das Log nennt weder Gerätetoken noch APNs-Schlüssel. | enforced | Fehlermeldung ohne Adresse ({{ ref("D110") }}) | {{ ref("T73") }}, {{ ref("T81") }} |
| Apple erfährt nicht, wann eine Anfrage wartet. | **not-provided** | Jede Mitteilung läuft über Apple. Stefan akzeptiert das Risiko ({{ ref("RI20") }}). | – |
| Apple und ein Betrachter des Sperrbildschirms lesen Zahl und Namen nicht. | **not-provided** | APNs überträgt beides lesbar ({{ ref("D111") }}). Stefan akzeptiert das Risiko ({{ ref("RI30") }}). | – |
| Die Mitteilung kommt an. | **not-provided** | Der Push-Dienst garantiert es nicht ({{ ref("D100") }}). | – |
| Eine falsche Mitteilung ist unmöglich. | **not-provided** | Ein gestohlener APNs-Schlüssel genügt dafür ({{ ref("RI23") }}). Sie gibt nichts frei. | – |

## Was offen bleibt

- Der eigene Knoten der App am echten Gerät ({{ ref("G64") }}) und nach dem
  Anhalten durch iOS ({{ ref("G73") }}, {{ ref("RI29") }}).
- Ablage der Schlüssel und der Liste der Geräte ({{ ref("G68") }}).
- Frist und Zeitgrenze der MCP-Clients ({{ ref("G63") }}, {{ ref("G36") }}).
- Sperre und Schlaf des Mac ({{ ref("G69") }}, {{ ref("G55") }}).
- Ein Daemon an einem anderen Ort ({{ ref("G70") }},
  [Issue 204](https://github.com/seletz/passierschein/issues/204)).
- Ein Kommando für test und prod auf dem kleinen Bildschirm ({{ ref("G79") }}).
- Geheimnisse der CI für die App und Ort des signierten Builds ({{ ref("G80") }}).
- Eine öffentliche Verteilung über TestFlight ({{ ref("G81") }}).
- Tests am echten Gerät ({{ ref("G72") }}, {{ ref("T84") }}).

**Quelle:** [Issue 207](https://github.com/seletz/passierschein/issues/207),
[Issue 184](https://github.com/seletz/passierschein/issues/184),
[Issue 197](https://github.com/seletz/passierschein/issues/197); Bericht
[Freigabe auf einem eigenen Gerät](../explanation/spikes/80-freigabe-auf-einem-geraet.md);
Bericht „App für die Freigabe auf dem Gerät“
([Pull Request 199](https://github.com/seletz/passierschein/pull/199)); Bericht
„Prototyp der Geräte-App“
([Pull Request 219](https://github.com/seletz/passierschein/pull/219)).
