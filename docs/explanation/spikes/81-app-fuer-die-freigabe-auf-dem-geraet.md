---
title: "Spike: App für die Freigabe auf dem Gerät"
description: "Der Spike vergleicht eine native App, eine installierte Web-App und eine Mischform für die Freigabe auf einem eigenen Gerät (Weg W2). Er misst, was eine Mitteilung nach außen gibt, prüft in Go eine Signatur im Format der Secure Enclave und untersucht einen eigenen Tailnet-Knoten in der App."
render_macros: true
tags:
  - Spike
  - Sicherheit
  - Freigabe
---
# Spike: App für die Freigabe auf dem Gerät

Stand: 2026-12-18. Bezug: [Issue 197](https://github.com/seletz/passierschein/issues/197), Entscheidung des Eigentümers für den Weg W2 in [Issue 184](https://github.com/seletz/passierschein/issues/184). Vorberichte: [Freigabe auf einem eigenen Gerät](80-freigabe-auf-einem-geraet.md) (Wege W1 bis W5), [Anfrage über das Tailnet](70-anfrage-ueber-das-tailnet.md) (Weg O1).

Der Spike entscheidet nichts. Er vergleicht Formen der App und nennt die Entscheidungen für den Eigentümer.

Der Spike hat keinen echten Push-Dienst, kein echtes Gerät, keinen echten Passkey, kein Entwicklerkonto und kein echtes Tailnet benutzt. Der Code liegt unter `spikes/app-auf-geraet/`.

## Frage

Der Eigentümer will eine Anfrage auf einem eigenen Gerät freigeben, wenn er nicht am Mac sitzt ({{ ref("G9") }}). Er hat am 2026-12-18 den Weg W2 gewählt: eine eigene App. Offen ist die Form der App.

Der Rahmen des Eigentümers:

- Weg O1 gilt: Der Daemon hat je Welt einen eigenen `tsnet`-Knoten ({{ ref("D81") }}).
- Die App kann auch eine Web-App sein. Der Daemon liefert sie über das Tailnet aus. Der Eigentümer installiert sie auf dem Home-Bildschirm.
- Die Tendenz geht zur nativen App für iPhone und iPad.
- Mitteilungen sind Pflicht. Eine App für watchOS ist ein Wunsch.
- App und Daemon hängen in genau einem Tailnet. Die App hängt nicht in jeder Welt ([Entscheidung vom 2026-12-18](https://github.com/seletz/passierschein/issues/197)).
- Wunsch: Die App ist unabhängig von der App von Tailscale. Sie hat einen eigenen Knoten. Dieser Bericht prüft das im Abschnitt [Tailnet und Herkunft](#tailnet-und-herkunft).
- Der Personal Assistant hält nie einen Wert, gibt nie frei und liegt nie im Weg einer Freigabe ({{ ref("D82") }}).
- Der Daemon liest die Werte auf dem Mac ({{ ref("D53") }}).

Die Formen in diesem Bericht:

| Form | Kurzbeschreibung |
|---|---|
| N | Native App für iPhone und iPad in SwiftUI. Der Schlüssel liegt in der Secure Enclave. Eine App für watchOS ist möglich. |
| P | Installierte Web-App. Der Daemon liefert sie von seinem Knoten aus. Ein Passkey bestätigt. Ein Service Worker zeigt Mitteilungen. |
| H | Mischform: Der Daemon nimmt beide Arten von Schlüsseln an. P kommt zuerst, N folgt. |

## Kennzeichen der Aussagen

- **[Gemessen]** Ein Test oder ein Skript unter `spikes/app-auf-geraet/` belegt die Aussage. Umgebung: macOS 27.2, arm64, Go 1.27.5, Swift 6.4.4. Für die Web-App: Chromium ohne Fenster aus Playwright 1.66.0.
- **[Doku]** Eine Dokumentation belegt die Aussage. Die Quelle steht dabei. Der Spike hat alle Quellen am 2026-12-18 abgerufen. Das Datum der Quelle steht in der [Liste der Quellen](#quellen).
- **[Quelltext]** Der Spike hat die Stelle im Quelltext gelesen: `libtailscale` vom 2026-12-08 (Commit `6e39932`) und `tailscale.com` v1.106.3.
- **[Meldung]** Ein Nutzer berichtet es im Issue-Tracker von Tailscale. Der Spike hat es nicht nachgestellt.
- **[Bericht 80]** Der Vorbericht belegt die Aussage.
- **[Annahme]** Ableitung ohne Beleg.
- **[Offen, Test des Eigentümers]** Die Aussage braucht ein echtes Gerät, ein echtes Entwicklerkonto oder ein echtes Tailnet.

## Ergebnis

**Der Spike empfiehlt N.** Nur N erfüllt {{ ref("D31") }} auf dem Gerät: Biometrie ohne Ersatz durch den Gerätecode. Nur N bindet den Schlüssel an ein einziges Gerät. Beides ist aus der Doku belegt und braucht einen Test mit echtem Gerät.

Die wichtigsten Befunde:

- **Mitteilungen gehen in jeder Form über Apple.** N nutzt APNs direkt. P nutzt Web Push, und Web Push läuft auf Geräten von Apple ebenfalls über `*.push.apple.com`. Ein Weg ohne Apple besteht nicht, wenn die App nicht offen ist.
- **[Gemessen]** Bei Web Push ist der Inhalt verschlüsselt. Bei APNs ist der Inhalt für Apple lesbar. In beiden Formen genügt ein fester Text: „Eine Anfrage wartet.“ Kein Name verlässt dann das Tailnet.
- **[Doku]** Apple sieht trotzdem Zeitpunkt, Gerät und Absender. Die Verschlüsselung verbirgt das nicht.
- **[Gemessen]** Go prüft eine Signatur von CryptoKit mit der Standardbibliothek. Wiederholung, veränderter Hash, andere Anfrage und fremdes Gerät scheitern.
- **[Gemessen]** Swift und Go schreiben dieselbe Bindung als verschiedene Bytes. Der Daemon muss deshalb die empfangenen Bytes prüfen, nicht eine eigene Kodierung.
- **Ein eigener Knoten in der App trägt, mit einer Auflage.** **[Gemessen]** Er startet auf dem Mac in 0,4 s aus dem gespeicherten Zustand und braucht dazu rund sechs Umläufe zum Koordinationsserver. **[Meldung]** Hält iOS die App an, erholt sich der Knoten nicht von selbst. Die App muss ihn deshalb bei jedem Öffnen neu starten. Das braucht einen Test mit echtem Gerät.
- **Keine Form hilft, wenn der Mac schläft.** Der Daemon sendet dann keine Mitteilung.
- **Die Frist von zwei Minuten ({{ ref("D30") }}) ist für unterwegs kurz.** Der Mensch muss in dieser Zeit die Mitteilung sehen, die App öffnen, lesen und bestätigen.

## Vergleich

| Kriterium | N: native App | P: installierte Web-App | H: erst P, dann N |
|---|---|---|---|
| Mitteilung, Weg | APNs | Web Push über Apple | beide |
| Inhalt der Mitteilung für Apple lesbar | ja; fester Text ohne Namen (**[Gemessen]**) | nein; verschlüsselt (**[Gemessen]**) | je Form |
| Apple sieht Zeitpunkt, Gerät und Absender | ja (**[Doku]**) | ja (**[Doku]**) | ja |
| Durchbricht den Fokus | möglich mit `time-sensitive` (**[Doku]**) | nicht belegt | je Form |
| Neues Geheimnis im Daemon | APNs-Schlüssel des Entwicklerkontos, Gerätetoken | VAPID-Schlüssel (selbst erzeugt), Adresse und Schlüssel des Abonnements | alle |
| Ort des Schlüssels der Freigabe | Secure Enclave eines Geräts (**[Doku]**) | Passkey in iCloud Keychain, auch auf dem Mac (**[Bericht 80]**) | beide |
| Nur Biometrie, kein Gerätecode ({{ ref("D31") }}) | ja, mit `biometryCurrentSet` (**[Doku]**) | nein (**[Doku]**) | erst mit N |
| Anzeige | Code der App, Fakten vom Daemon signiert | Code und Fakten vom Daemon | beide |
| Dialog des Systems beim Bestätigen | eigener Text der App bei Touch ID; bei Face ID kein Text (**[Annahme]**) | Name des Knotens (**[Bericht 80]**) | je Form |
| Herkunft der App | Codesignatur und Verteilung durch Apple | Zertifikat des Knotens | beide |
| Name im öffentlichen Log | vermeidbar (**[Annahme]**) | unvermeidbar (**[Doku]**) | ja |
| Zugang zum Tailnet | eigener Knoten in der App (Wunsch des Eigentümers) oder App von Tailscale | nur App von Tailscale | je Form |
| Entwicklerkonto | nötig (**[Doku]**) | nicht nötig (**[Doku]**) | nötig |
| Ablauf der Installation | 90 Tage (TestFlight), etwa ein Jahr (Ad hoc) | keiner | je Form |
| Update | neuer Build und neue Verteilung | mit dem Daemon | beide |
| Neue Kette für Bau und CI | iOS-Ziel zum vorhandenen Swift | keine | beide |
| Neue Module in Go | keine (**[Gemessen]**) | keine für Push (**[Gemessen]**); `go-webauthn` für den Passkey (**[Bericht 80]**) | `go-webauthn` |
| iPad | dieselbe App | dieselbe Web-App | beide |
| Uhr: Mitteilung | ja, vom System weitergeleitet (**[Doku]**) | ja, vom System weitergeleitet (**[Doku]**) | ja |
| Uhr: Freigabe | möglich, ohne Biometrie | nicht möglich (**[Annahme]**) | mit N |
| Bricht {{ ref("D53") }} | ja: zweite Plattform | nein: der Daemon liefert nur Seiten aus | ja |

## Was der Spike gebaut hat

| Datei | Inhalt |
|---|---|
| `binding.go` | Signierte Anfrage des Daemons, Bindung, Prüfung der Entscheidung |
| `webpush.go` | Web Push (RFC 8291, RFC 8292) und APNs, Prüfung der Adresse des Push-Dienstes |
| `web.go`, `static/` | Eingebettete Web-App mit Manifest und Service Worker |
| `binding_test.go` | `TestDecide` (21 Fälle), `TestDeviceRefusesChangedOffer`, `TestCryptoKitSignature` |
| `webpush_test.go` | `TestRFC8291Vector`, `TestWebPushBytes`, `TestAPNSBytes`, `TestCheckEndpoint`, `TestPushErrorHidesEndpoint`, `TestAppOverHTTP` |
| `browser_check.py` | Start der Web-App in Chromium ohne Fenster |
| `swift/softsign.swift` | Signatur von CryptoKit mit einem Schlüssel in Software |
| `swift/ApprovalKey.sketch.swift` | Skizze für die Secure Enclave; **nicht gebaut, nicht ausgeführt** |
| `knoten/node_test.go` | Eigener Knoten, eigenes Go-Modul: `TestRestartFromState`, `TestRestartWithControlDelay`, `TestStateIsPlainText`, `TestTwoTailnetsInOneProcess` |

Grenzen der Testumgebung:

- Der Push-Dienst ist ein eigener Server auf `127.0.0.1`. Er speichert die Bytes nach dem Ende von TLS. Ob Apple die Nachrichten annimmt, ist **[Offen, Test des Eigentümers]**.
- Das Tailnet ist der Testserver von Tailscale im Testprozess auf `127.0.0.1`. Der Knoten läuft auf dem Mac, nicht auf iOS.
- Der Schlüssel des Geräts liegt in Software. CryptoKit gibt für die Secure Enclave denselben Typ `P256.Signing.ECDSASignature` zurück (**[Doku]**).
- Chromium ist nicht Safari. Der Lauf zeigt, dass der Code läuft. Er zeigt nicht, wie sich iOS verhält.
- Der Spike wiederholt die Freigabe mit einem Passkey nicht. Bericht 80 hat sie gemessen.

## Mitteilungen

### Der Weg je Form

| Frage | N: APNs | P: Web Push |
|---|---|---|
| Empfänger der Daten | `api.push.apple.com` | `*.push.apple.com` |
| Sender | der Daemon selbst | der Daemon selbst |
| Anmeldung des Senders | Token, signiert mit dem APNs-Schlüssel | Token, signiert mit dem VAPID-Schlüssel |
| Adresse des Geräts | Gerätetoken | Adresse des Abonnements |
| Grenze der Größe | 4 KB | 4 KB |
| Anzeige auf dem Gerät | das System | der Service Worker oder das System |

Der Daemon baut die Verbindung nach außen auf. Kein Dienst außerhalb des Tailnets erreicht den Daemon.

### Was den Daemon verlässt

**[Gemessen]** `TestWebPushBytes`: Eine Mitteilung über Web Push hat 909 Byte: 550 Byte Kopf und 359 Byte Inhalt.

```text
POST /push/geraet-token HTTP/1.1
Host: push.example.com
Content-Length: 359
Authorization: vapid t=<Token>, k=<öffentlicher Schlüssel>
Content-Encoding: aes128gcm
Content-Type: application/octet-stream
Ttl: 118
Urgency: high
Accept-Encoding: gzip
```

- **[Gemessen]** Das Token enthält `{"aud":"https://push.example.com","exp":1797073200,"sub":"https://example.invalid/"}`. Es enthält keinen Namen und keine E-Mail-Adresse.
- **[Gemessen]** Der Inhalt ist verschlüsselt. Nur der Schlüssel des Geräts öffnet ihn. Ein anderer Schlüssel scheitert.
- **[Gemessen]** Die Verschlüsselung ergibt für das Beispiel aus RFC 8291 genau dieselben Bytes.
- **[Gemessen]** Zwei verschiedene Nachrichten haben dieselbe Länge. Der Daemon füllt den Klartext auf 256 Byte auf.
- **[Gemessen]** Weder Welt, VM, Projekt, Referenz, Anfrage-ID noch der Name des Knotens stehen im Klartext.

**[Gemessen]** `TestAPNSBytes`: Eine Mitteilung über APNs hat 101 Byte Inhalt. Apple kann ihn lesen:

```json
{"aps":{"alert":{"loc-key":"REQUEST_WAITS"},"sound":"default","interruption-level":"time-sensitive"}}
```

- Der Inhalt nennt nur den Schlüssel eines Textes. Der Text liegt in der App.
- **[Gemessen]** Der Kopf nennt die Kennung der App (`apns-topic`), die Art, die Priorität und das Ende der Gültigkeit. Das Token nennt die Team-ID und die Kennung des APNs-Schlüssels.

### Was Apple sieht

| Angabe | N: APNs | P: Web Push |
|---|---|---|
| Inhalt | ja, der feste Text | nein |
| Zeitpunkt und Häufigkeit | ja | ja |
| Gerät | ja | ja |
| Absender | Team-ID und Kennung der App | VAPID-Schlüssel und `sub` |
| Öffentliche Adresse des Mac | ja | ja |
| Rest der Frist (`Ttl`, `Apns-Expiration`) | ja | ja |

- **[Doku]** Zeitpunkt und Länge lassen sich vor dem Push-Dienst nicht verbergen. Der Dienst sieht, welcher Server mit welchem Gerät spricht ([RFC 8291, Abschnitt 7](https://www.rfc-editor.org/rfc/rfc8291#section-7)).
- **[Doku]** Apple ordnet ein Gerätetoken einem Apple-Konto zu und beantwortet dazu Anfragen von Behörden ([Transparenzbericht](https://www.apple.com/legal/transparency/)).
- Apple erfährt also, wann der Eigentümer Freigaben erhält. Das gilt für N und P gleich.

### Was in der Mitteilung stehen darf

Vorschlag: nur „Eine Anfrage wartet.“, in beiden Formen, ohne Zahl, Welt, Projekt und Anfrage-ID.

- Der Sperrbildschirm zeigt den Text jedem, der das Gerät sieht. Die Verschlüsselung von Web Push hilft dort nicht.
- **[Doku]** N kann einen verschlüsselten Inhalt in einer eigenen Erweiterung auf dem Gerät öffnen ([Apple](https://developer.apple.com/documentation/usernotifications/modifying-content-in-newly-delivered-notifications)). Der Spike rät davon ab: Der Gewinn ist ein Name auf dem Sperrbildschirm.
- **[Gemessen]** Der Service Worker des Spikes ignoriert den Inhalt. Eine Nachricht mit dem Titel `geheim: datenbank-dev` zeigt trotzdem „Eine Anfrage wartet.“
- Ein Tippen öffnet die Liste der Anfragen. Eine Entscheidung direkt aus der Mitteilung gibt es nicht. Der Mensch muss die Fakten sehen.

### Regeln von iOS und iPadOS für Web Push

| Regel | Quelle und Datum |
|---|---|
| Web Push gibt es für Web-Apps auf dem Home-Bildschirm ab iOS und iPadOS 16.4. | [WebKit, 2023-02-16](https://webkit.org/blog/13878/web-push-for-web-apps-on-ios-and-ipados/); [Apple, abgerufen 2026-12-18](https://developer.apple.com/documentation/usernotifications/sending-web-push-notifications-in-web-apps-and-browsers) |
| Die Erlaubnis braucht eine Handlung des Menschen, etwa das Tippen auf eine Schaltfläche. | wie oben |
| Jede Nachricht muss sofort eine sichtbare Mitteilung zeigen. Sonst entzieht Safari der Seite die Erlaubnis. | [Apple, abgerufen 2026-12-18](https://developer.apple.com/documentation/usernotifications/sending-web-push-notifications-in-web-apps-and-browsers) |
| Der Sender braucht keine Mitgliedschaft im Apple Developer Program. | wie oben |
| Die Nachricht hat höchstens 4 KB. Apple speichert sie höchstens 30 Tage. `Ttl` verkürzt das. | wie oben |
| Das Token läuft höchstens einen Tag. Der Daemon erneuert es höchstens einmal je Stunde. | wie oben |
| Mitteilungen folgen dem Fokus und erscheinen auch auf einer gekoppelten Apple Watch. | [WebKit, 2023-02-16](https://webkit.org/blog/13878/web-push-for-web-apps-on-ios-and-ipados/) |
| Ab Safari 18.4 gibt es eine Form ohne Service Worker (Declarative Web Push). Fällt der Service Worker aus, zeigt das System den Text aus der Nachricht. | [WebKit, 2025-03-27](https://webkit.org/blog/16535/meet-declarative-web-push/) |
| Ab iOS 26 öffnet jede Seite auf dem Home-Bildschirm im Standard als Web-App. | [WebKit, Safari 26](https://webkit.org/blog/16993/news-from-wwdc25-web-technology-coming-this-fall-in-safari-26-beta/) |
| Safari 27 und 27.3 nennen keine Änderung an Web Push. | [Safari 27](https://developer.apple.com/documentation/safari-release-notes/safari-27-release-notes), [Safari 27.3](https://developer.apple.com/documentation/safari-release-notes/safari-27_3-release-notes) |

- P sollte die Form von Declarative Web Push nutzen und den Service Worker behalten. Beide zeigen denselben Text.
- **[Doku]** WebKit löscht Daten einer Seite, die der Mensch lange nicht benutzt. Eine Web-App auf dem Home-Bildschirm kann dauerhaften Speicher erhalten ([WebKit, Storage Policy](https://webkit.org/blog/14403/updates-to-storage-policy/)). Ob das Abonnement nach Wochen ohne Nutzung bleibt, ist **[Offen, Test des Eigentümers]**.

### Was der Daemon dafür halten muss

| Geheimnis | Form | Schaden bei Verlust |
|---|---|---|
| APNs-Schlüssel (`.p8`) | N | Ein Angreifer sendet Mitteilungen an die App. Er braucht dazu das Gerätetoken. |
| Gerätetoken | N | Allein wertlos. |
| VAPID-Schlüssel | P | Ein Angreifer sendet Mitteilungen. Er braucht dazu das Abonnement. |
| Abonnement (Adresse, zwei Schlüssel) | P | Die Adresse ist ein Geheimnis (**[Doku]**, [RFC 8030, Abschnitt 8.3](https://www.rfc-editor.org/rfc/rfc8030#section-8.3)). |

- Keines dieser Geheimnisse gibt eine Anfrage frei. Ein Angreifer kann den Menschen aber mit falschen Mitteilungen ermüden ({{ ref("RI3") }}).
- **[Doku]** Ein APNs-Schlüssel lässt sich auf eine App und eine Umgebung begrenzen. Er lässt sich nur einmal herunterladen ([Apple](https://developer.apple.com/help/account/keys/create-a-private-key/)). Vorschlag: genau diese Begrenzung, Ablage wie das Token des Service Accounts ([Spike 50](50-token-im-schluesselbund.md)).
- **[Gemessen]** Der Daemon nimmt nur Adressen unter `.push.apple.com` mit HTTPS an. Die Adresse kommt vom Gerät. Ohne diese Prüfung sendet der Daemon an jede Adresse, die ein Gerät nennt.
- **[Gemessen]** Eine Fehlermeldung des Daemons nennt die Adresse des Abonnements nicht.

### Wenn der Mac schläft

- Der Daemon sendet die Mitteilung. Schläft der Mac, gibt es keinen Daemon und keine Mitteilung. Das gilt für N, P und H.
- Die Anfrage erreicht den Daemon dann ebenfalls nicht ({{ ref("RI8") }}, {{ ref("G55") }}).
- Schläft der Mac nach der Mitteilung ein, öffnet der Mensch die App und sieht keine Anfrage. **[Gemessen]** Eine offene Web-App zeigt dann „Der Mac ist nicht erreichbar.“ und entfernt die Anfrage. Ein neuer Start der Web-App scheitert ganz, weil der Daemon sie ausliefert. N zeigt auch beim neuen Start eine eigene Meldung (**[Annahme]**).
- Die Gültigkeit der Mitteilung endet mit der Frist der Anfrage. Ist das Gerät bis dahin aus, verwirft Apple die Mitteilung (**[Doku]**).
- **[Annahme]** Ein gesperrter, wacher Mac sendet weiter. Das ist der Fall, den die App löst.

## N: Native App

### Aufnahme

```mermaid
sequenceDiagram
    autonumber
    actor H as Mensch
    participant F as Freigabe-App (Mac)
    participant D as Daemon
    participant G as App auf geraet-beispiel
    participant E as Secure Enclave
    participant P as APNs
    H->>F: „Gerät aufnehmen“, Beitrittsschlüssel<br/>für das Tailnet (einmalig), Touch ID
    F->>D: Fenster öffnen
    D-->>F: QR-Code: Beitrittsschlüssel, Adresse des Knotens,<br/>Code (5 min, einmal), Fingerabdruck des Schlüssels des Daemons
    H->>G: QR-Code am Mac scannen
    G->>G: eigener Knoten tritt dem Tailnet bei,<br/>Beitrittsschlüssel verwerfen
    G->>E: Schlüssel erzeugen: P-256, biometryCurrentSet
    E-->>G: öffentlicher Schlüssel
    G->>P: für Mitteilungen anmelden
    P-->>G: Gerätetoken
    G->>D: Code, öffentlicher Schlüssel, Gerätetoken
    D->>D: WhoIs, Code prüfen und verbrauchen,<br/>Schlüssel speichern, unbestätigt
    D-->>G: öffentlicher Schlüssel des Daemons
    G->>G: Fingerabdruck mit QR-Code vergleichen, Schlüssel merken
    D->>F: Fingerabdruck des Geräts
    H->>H: vergleicht Fingerabdruck auf Gerät und Mac
    H->>F: bestätigen, Touch ID
    F->>D: Gerät bestätigt
    Note over D: Audit: enrol_open, enrol_registered, enrol_confirmed
```

Die Aufnahme folgt Bericht 80. Neu ist der QR-Code. Er trägt den Fingerabdruck des Daemons auf das Gerät, ohne das Netz zu benutzen. Er trägt auch den Beitrittsschlüssel für den eigenen Knoten. Wer den QR-Code in diesem Moment abfotografiert, kann dem Tailnet beitreten. Er kann nichts freigeben, weil der Mensch das Gerät am Mac bestätigt.

### Eine Freigabe mit Mitteilung

```mermaid
sequenceDiagram
    autonumber
    participant M as a38 mcp (vm-beispiel)
    participant D as Daemon
    participant P as APNs
    participant G as App auf geraet-beispiel
    participant E as Secure Enclave
    actor H as Mensch
    M->>D: Anfrage über den Knoten von welt-a (O1)
    D->>D: WhoIs, Policy, Bündel
    Note over D: Audit: Anfrage
    D-)P: „REQUEST_WAITS“, gültig bis zur Frist
    P-)G: Mitteilung
    G-->>H: „Eine Anfrage wartet.“
    H->>G: öffnet die App
    G->>G: eigenen Knoten neu starten
    G->>D: Anfrage abholen (Tailnet)
    D-->>G: Anzeige, Frist und Einmalwert, vom Daemon signiert
    G->>G: Signatur des Daemons prüfen
    G-->>H: geprüfte Fakten, Angaben des Agents, kein Häkchen gesetzt
    H->>G: Häkchen, „Freigeben“ nach 1,5 s
    G->>E: Bindung signieren
    H->>E: Face ID oder Touch ID, kein Gerätecode
    E-->>G: Signatur
    G->>D: Bindung und Signatur
    D->>D: Schlüssel, Signatur, Einmalwert, Anfrage, Hash,<br/>Frist, Verzögerung, Umfang prüfen
    Note over D: Audit: Entscheidung, Grant
    D->>D: Wert aus dem Backend lesen
    D-->>M: Antwort wie bei B1
```

### Schlüssel

- **[Doku]** `SecureEnclave.P256.Signing.PrivateKey` gibt es ab iOS 13 und watchOS 6. Der Schlüssel nimmt eine Zugriffsregel an ([Apple](https://developer.apple.com/documentation/cryptokit/secureenclave/p256/signing/privatekey)).
- **[Doku]** `biometryCurrentSet` erlaubt nur die Biometrie, die bei der Anlage eingerichtet ist. Eine neue Einrichtung von Face ID oder ein neuer Finger macht den Schlüssel ungültig ([Apple](https://developer.apple.com/documentation/security/secaccesscontrolcreateflags/biometrycurrentset)). Der Mensch nimmt das Gerät dann neu auf.
- **[Annahme]** Wer den Gerätecode kennt, richtet zwar eine eigene Biometrie ein. Der Schlüssel ist dann aber ungültig. Ein Dieb mit Gerätecode gibt deshalb nichts frei. Mit P gibt er frei (**[Bericht 80]**).
- Der Schlüssel verlässt das Gerät nicht. Der Mac hat keine Kopie. iPhone und iPad haben je einen eigenen Schlüssel und je eine eigene Aufnahme.
- Der Daemon kann nicht prüfen, ob ein Schlüssel in einer Secure Enclave liegt. Er vertraut der Aufnahme. **[Annahme]** App Attest von Apple belegt die Echtheit der App, braucht aber einen weiteren Dienst von Apple. Der Spike schlägt es nicht vor.

### Signatur: Was sich gegenüber Bericht 80 ändert

Die Bindung behält alle Felder: Anfrage-ID, Hash der Anzeige, Entscheidung, Umfang, Ablauf, Einmalwert.

| Punkt | Bericht 80 (Passkey) | N |
|---|---|---|
| Was der Schlüssel signiert | Daten des Authenticators und Hash von `clientDataJSON` mit der Challenge | direkt `"a38-approval-v1\n"` und die Bindung |
| Wer die Bindung baut | der Daemon; die Seite wählt Entscheidung und Umfang | die App, aus der Anfrage, die sie geprüft hat |
| Was der Daemon prüft | Challenge aus eigenem Zustand | empfangene Bytes, dann jedes Feld gegen den eigenen Zustand |
| Hash der Anzeige | über die Anzeige | über die ganze signierte Nachricht des Daemons |
| Ablauf | höchstens 60 s | Frist der Anfrage; die App holt den Einmalwert schon vor dem Lesen |
| Neues Feld | – | `device`: Fingerabdruck des Schlüssels des Geräts |
| Neue Nachricht | – | Der Daemon signiert die Anzeige für genau ein Gerät |
| Schritte über das Netz | drei (Seite, `begin`, `finish`) | zwei (abholen, entscheiden) |
| Ungültige Signatur | verbraucht die Challenge | verbraucht nichts; ein Knoten ohne Schlüssel stört die Freigabe nicht |

**[Gemessen]** `TestDecide`:

| Fall | Ergebnis |
|---|---|
| gültige Freigabe, gültige Ablehnung | `approve`, `deny` |
| dieselbe Entscheidung ein zweites Mal | `no open offer for this nonce` |
| Wiederholung mit der zweiten gültigen Form der Signatur | `no open offer for this nonce` |
| zweite Anfrage-Nachricht nach einer Entscheidung | `request already decided` |
| veränderter Hash der Anzeige | `view hash does not match the offer` |
| Entscheidung für `req-1`, eingereicht für `req-2` | `binding names another request or device` |
| Bindung nennt `req-2` mit dem Einmalwert von `req-1` | `binding names another request or device` |
| „Ablehnen“ nach der Signatur in „Freigeben“ geändert | `signature does not verify` |
| Umfang außerhalb der Anfrage, Freigabe ohne Referenz | `scope is not a valid subset of the request` |
| eigener Ablauf der App, nach der Frist | `offer expired` |
| vor 1,5 s | `decision before the minimum delay` |
| nicht bestätigtes Gerät | `unknown or unconfirmed device key` |
| zweites bestätigtes Gerät mit dem Einmalwert des ersten | `binding names another request or device` |
| anderer Schlüssel, andere Domäne, Signatur ohne DER | `signature does not verify` |
| unbekanntes Feld | `payload is not a valid binding` |
| gültige Entscheidung nach einer ungültigen Signatur | `approve` |

- **[Gemessen]** Zu jeder ECDSA-Signatur gibt es eine zweite gültige Form. Der Daemon darf eine Wiederholung deshalb nie an den Bytes der Signatur erkennen. Der Einmalwert erkennt sie.
- **[Gemessen]** `TestCryptoKitSignature`: Go prüft eine Signatur, die CryptoKit in Swift erzeugt hat. Der öffentliche Schlüssel hat 65 Byte, die Signatur im Beispiel 71 Byte DER.
- **[Gemessen]** Swift ordnet die Felder anders und schreibt `\/` statt `/`. Dieselbe Bindung, in Go neu kodiert, besteht die Prüfung nicht.
- **[Gemessen]** `TestDeviceRefusesChangedOffer`: Das Gerät weist eine veränderte Anzeige, eine Anzeige für ein anderes Gerät und die Anzeige eines fremden Daemons ab.

### Anzeige

- Die App zeigt nur Fakten mit gültiger Signatur des Daemons. Ein anderer Knoten kann keine Anzeige fälschen.
- Der Code der Anzeige kommt aus der signierten App, nicht vom Daemon.
- **[Doku]** Das System zeigt beim Zugriff auf den Schlüssel einen Grund, den die App nennt ([LAContext](https://developer.apple.com/documentation/localauthentication/lacontext)). Auch dieser Text kommt von der App.
- **not-provided** bleibt: Ein kompromittiertes Gerät zeigt andere Fakten, als es signiert. Ein kompromittierter Daemon signiert falsche Fakten. Der zweite Fall ändert wenig, weil der Daemon die Werte ohnehin liest ({{ ref("RI4") }}).
- **[Annahme]** Der private Schlüssel des Daemons liegt auf dem Mac. Ein Prozess desselben Benutzers kann ihn lesen, wenn er nur in einer Datei liegt ({{ ref("RI5") }}).

### Tailnet und Herkunft

Der Eigentümer hat entschieden: App und Daemon hängen in genau einem Tailnet. Der Daemon bedient alle Welten in einem Prozess. Der Weg vom Gerät zum Daemon führt deshalb nicht durch die Welt der Anfrage.

| Weg ins Tailnet | Was nötig ist | Bewertung |
|---|---|---|
| Eigener Knoten in der App (TailscaleKit) | Framework aus `libtailscale`, Beitritt des Knotens | **Wunsch des Eigentümers**; trägt nach Quelltext und Messung auf dem Mac; Verhalten auf iOS offen |
| App von Tailscale | Die App läuft als VPN des Geräts. | Ersatz, wenn der eigene Knoten im Test scheitert |
| VPN je App | verwaltetes Gerät (MDM) | scheidet aus: **[Doku]** Apple nennt VPN je App für verwaltete Geräte; Tailscale bietet es laut App Store auf iOS nicht an |

Warum die App von Tailscale nicht genügt:

- **[Doku]** iOS erlaubt nur ein aktives VPN ([Tailscale](https://tailscale.com/kb/1105/other-vpns)). Die App von Tailscale hat immer nur ein aktives Konto ([Tailscale](https://tailscale.com/kb/1225/fast-user-switching)).
- Der Eigentümer arbeitet oft in einem anderen Tailnet als dem der Freigabe. Die Mitteilung kommt dann an, aber die App erreicht den Daemon nicht.
- **[Doku]** VPN On Demand kann Tailscale bei einem Namen unter `*.ts.net` selbst verbinden ([Tailscale](https://tailscale.com/docs/features/client/ios-vpn-on-demand)). Das wechselt nicht das Konto.

#### Eigener Knoten: Befunde

| Frage | Befund | Kennzeichen |
|---|---|---|
| Braucht er ein VPN des Geräts? | Nein. Der Knoten läuft mit einem eigenen Netzwerk-Stack im Prozess der App. `URLSession` erreicht ihn über einen SOCKS5-Proxy auf `127.0.0.1`. | **[Quelltext]** |
| Wo liegt der Schlüssel des Knotens? | In der Datei `tailscaled.state` im Verzeichnis, das die App nennt. | **[Quelltext]** |
| Ist die Datei verschlüsselt? | Nein. Schlüssel der Maschine und Schlüssel des Knotens stehen im Klartext, Rechte `0600`. | **[Gemessen]** |
| Geht der Schlüsselbund von iOS? | Nicht mit TailscaleKit. `tsnet` nimmt einen eigenen Speicher an (`Server.Store`). `libtailscale` reicht diese Option nicht durch. | **[Quelltext]** |
| Wie tritt der Knoten bei? | Mit einem Auth-Key oder mit einer Anmeldung im Browser. Die App erhält dafür eine Adresse (`BrowseToURL`). | **[Quelltext]** |
| Braucht jeder Start den Auth-Key? | Nein. Der Knoten ignoriert den Schlüssel, wenn er schon beigetreten ist. | **[Quelltext]** |
| Wie lange dauert der Start? | Auf dem Mac 0,34 bis 0,38 s bis zur ersten Antwort des Daemons, ohne Verzögerung im Netz. | **[Gemessen]** |
| Wie groß ist das Framework? | 22,9 MB für iOS arm64, ohne lokale Symbole 20,5 MB. Als ZIP 8,4 MB. | **[Gemessen]** |
| Gehen mehrere Knoten in einer App? | Ja. Jeder braucht ein eigenes Verzeichnis. Zwei Knoten in zwei Tailnets laufen in einem Prozess. | **[Quelltext]**, **[Gemessen]** |
| Ab welchem iOS? | Das gebaute Framework verlangt iOS 18.1. | **[Gemessen]** |
| Läuft er im Hintergrund weiter? | Nein. Siehe unten. | **[Doku]**, **[Meldung]** |

Mehrere Knoten braucht die App nach der Entscheidung des Eigentümers nicht.

#### Start und Dauer

`TestRestartFromState` und `TestRestartWithControlDelay`, auf dem Mac gegen den Testserver, zwei Durchgänge:

| Umlaufzeit zum Koordinationsserver | Start bis zur ersten Antwort des Daemons (Median) | Starts je Durchgang |
|---|---|---|
| 0 ms | 0,34 bis 0,38 s | 20 |
| 50 ms | 0,64 bis 0,69 s | 7 |
| 100 ms | 0,98 bis 1,00 s | 7 |
| 200 ms | 1,57 bis 1,60 s | 7 |

- **[Gemessen]** Jeder Start aus dem Zustand behält dieselbe Adresse. Das Gerät bleibt derselbe Knoten.
- **[Gemessen]** Der Start braucht rund sechs Umläufe zum Koordinationsserver.
- Die Werte sind eine untere Grenze. Es fehlen TLS zum Koordinationsserver, der Weg zum DERP-Server, die CPU des Geräts und der Wechsel zwischen WLAN und Mobilfunk.
- **[Annahme]** Unterwegs dauert es 1 bis 3 s. Das ist kurz gegen die Frist von zwei Minuten.
- **[Quelltext]** Der Client kann die Karte des Netzes auf der Platte behalten und damit schneller starten. Der Koordinationsserver schaltet das je Knoten ein (`NodeAttrCacheNetworkMaps`). Ob das für diesen Knoten gilt, ist **[Offen, Test des Eigentümers]**.
- **[Quelltext]** `up()` hat keine eigene Zeitgrenze. Die App muss selbst abbrechen und „Keine Verbindung“ zeigen.

#### Verhalten im Hintergrund

- **[Doku]** iOS hält eine App im Hintergrund an. Das System darf dann ihre Sockets entziehen. Danach scheitert jeder Zugriff auf den Socket ([TN2277](https://developer.apple.com/library/archive/technotes/tn2277/_index.html)).
- **[Meldung]** Nach etwa 30 s mit gesperrtem Gerät verliert der Knoten seine Sockets und erholt sich nicht. Ein zweiter Nutzer berichtet dasselbe mit v1.104.1 auf iOS 27: Nur ein neuer `tsnet.Server` hilft ([Issue 21353](https://github.com/tailscale/tailscale/issues/21353), offen).
- **[Quelltext]** v1.106.3, die neueste Version v1.106.7 und `main` öffnen den Socket der Netzüberwachung nur einmal (`net/netmon/netmon_darwin.go`, gelesen 2026-12-18). **[Annahme]** Der Fehler besteht also noch.
- **[Meldung]** In demselben Issue brauchte `Close` des alten Knotens nach dem Anhalten 9 min 28 s. Der neue Knoten war danach in 1,8 s bereit. **[Gemessen]** Auf dem Mac, ohne Anhalten, braucht `Close` 0,16 bis 0,19 s.
- **[Quelltext]** Auch der Proxy auf `127.0.0.1` ist nach dem Anhalten tot. TailscaleKit merkt sich seine Adresse und erneuert sie nicht.

Daraus folgt der Vorschlag für die App:

1. Die App schließt den Knoten, wenn sie in den Hintergrund geht. **[Doku]** iOS gibt ihr dafür fünf Sekunden ([Apple](https://developer.apple.com/documentation/uikit/extending-your-app-s-background-execution-time)).
2. Die App startet bei jedem Öffnen einen neuen Knoten aus dem Zustand. Sie benutzt nie einen Knoten von vor dem Anhalten.
3. Kehrt `Close` nicht zurück, wartet die App nicht darauf. Ob ein neuer Knoten neben dem alten mit demselben Zustand sauber läuft, ist **[Offen, Test des Eigentümers]**.

Der Knoten muss im Hintergrund nichts tun: Die Mitteilung kommt über APNs.

#### Ablage und Beitritt

- Ein Dieb der Datei wird zum Knoten des Geräts. Er erreicht den Knoten `a38-freigabe` und sieht ohne weitere Prüfung offene Anzeigen. Er gibt nichts frei, weil ihm der Schlüssel in der Secure Enclave fehlt.
- Vorschlag: Der Daemon gibt eine Anzeige nur gegen eine Signatur eines bestätigten Geräts heraus. **[Annahme]** Das braucht einen zweiten Schlüssel ohne Biometrie in der Secure Enclave. Sonst verlangt schon das Lesen Face ID.
- **[Doku]** Die App kann die Datei mit der Schutzklasse `complete` ablegen. Sie ist dann bei gesperrtem Gerät nicht lesbar ([Apple](https://developer.apple.com/documentation/foundation/fileprotectiontype/complete)). Sie kann das Verzeichnis auch vom Backup ausnehmen ([Apple](https://developer.apple.com/documentation/foundation/urlresourcevalues/isexcludedfrombackup)). **[Quelltext]** TailscaleKit tut beides nicht selbst.
- Vorschlag für den Beitritt: ein Auth-Key, der nur einmal gilt, mit Tag und vorab genehmigt. Er kommt mit dem QR-Code auf das Gerät. Die App verwirft ihn nach dem Beitritt.
- **[Doku]** Ein Auth-Key gilt höchstens 90 Tage. Der Schlüssel eines Knotens läuft im Standard nach 180 Tagen ab. Bei einem Knoten mit Tag ist der Ablauf abgeschaltet ([Auth keys](https://tailscale.com/kb/1085/auth-keys), [Key expiry](https://tailscale.com/kb/1028/key-expiry)). Ohne Tag muss sich der Eigentümer also etwa zweimal im Jahr neu anmelden.
- **[Doku]** Ein Knoten mit Tag trägt keine Identität eines Benutzers. `WhoIs` nennt dem Daemon dann Knoten und Tag. Das genügt: Die Freigabe hängt am Schlüssel in der Secure Enclave.

#### Was der eigene Knoten kostet

- **[Quelltext]** `tsnet` sendet im Standard Logs an `log.tailscale.com`. TailscaleKit hat keinen Schalter dagegen. **[Gemessen]** Ein eigener Bau der Go-Bibliothek für iOS mit dem Build-Tag `ts_omit_logtail` gelingt. Er enthält die Adresse nicht mehr. Vorschlag: nur dieser Bau.
- **[Gemessen]** Der Bau gelingt mit Xcode 27.3 und Go 1.27.5 ohne Signatur. Die Go-Bibliothek braucht rund 16 s.
- Es gibt kein fertiges Framework zum Laden. Der Bau der App braucht deshalb Go und den Quelltext von `libtailscale`, an einen Commit gebunden (`libtailscale` hat keine Versionen).
- Updates von `tsnet` kommen nur mit einem neuen Build der App. Bisher übernimmt das die App von Tailscale.
- **[Meldung]** Der App Store weist das Framework ab, weil die Datei `PrivacyInfo.xcprivacy` fehlt ([Issue 20992](https://github.com/tailscale/tailscale/issues/20992), offen). **[Gemessen]** Im Bau fehlt sie tatsächlich. Ad hoc und Xcode laden nichts in App Store Connect hoch. TestFlight schon.
- **[Quelltext]** Der Client für die LocalAPI ist laut README „functional, but experimental“.

#### Welches Tailnet

| Option | Vorteil | Nachteil |
|---|---|---|
| TN1: eigenes Tailnet nur für die Freigabe | Nur der Daemon und die Geräte hängen darin. Die Policy ist eine Zeile. Kein anderer Knoten erreicht `a38-freigabe`. Ein gestohlener Knotenschlüssel öffnet sonst nichts. | ein Tailnet, eine Anmeldung und ein Beitrittsschlüssel mehr |
| TN2: vorhandenes Tailnet des Eigentümers | keine neue Anmeldung | Die Policy muss das Gerät auf `a38-freigabe` begrenzen und andere Knoten fernhalten. Ein Fehler dort öffnet mehr. |
| TN3: vorhandenes Tailnet einer Welt | der Daemon ist schon dort | Verwalter der Welt sehen das Gerät und können es entfernen. Endet die Welt, endet die Freigabe. |

Vorschlag: TN1. Der eigene Knoten macht TN1 erst praktisch: Das Gerät muss das Tailnet nie in der App von Tailscale wählen.

- Der Daemon erhält dafür einen Knoten mehr. **[Gemessen]** Mehrere Knoten in einem Prozess tragen ([Bericht 70](70-anfrage-ueber-das-tailnet.md)).
- **[Doku]** Der Plan „Personal“ kostet nichts und reicht für sechs Benutzer ([Preise](https://tailscale.com/pricing)). Mehrere Tailnets in einer Organisation sind eine geschlossene Alpha und brauchen einen Vertrag ([Tailscale](https://tailscale.com/docs/features/multiple-tailnets)). **[Annahme]** TN1 braucht deshalb ein eigenes Konto zur Anmeldung.

#### Herkunft

- Die Herkunft der App steht durch die Codesignatur fest. iOS startet nur signierten Code. Die Herkunft der Anfrage steht durch die Signatur des Daemons fest.
- **[Annahme]** N braucht kein öffentliches Zertifikat. Das Tailnet verschlüsselt, und der Daemon signiert. Der Name des Knotens bleibt dann aus dem öffentlichen Log.
- **[Quelltext]** iOS verlangt für HTTP ohne TLS eine Ausnahme in der App. Das Beispiel von TailscaleKit trägt sie für `ts.net` ein (`Info_iOS.plist`). Ob sie genügt, ist **[Offen, Test des Eigentümers]**.

### Aufwand und Betrieb

| Verteilung | Voraussetzung | Ablauf | Mitteilungen | Bewertung |
|---|---|---|---|---|
| Personal Team (kostenlos) | Xcode, höchstens 3 Geräte | 7 Tage | nein | nur für einen Versuch ohne Mitteilung |
| Build aus Xcode | Mitgliedschaft, registriertes Gerät | mit dem Profil, höchstens etwa ein Jahr | ja | Vorschlag für den ersten Schritt |
| Ad hoc | Mitgliedschaft, registriertes Gerät | mit dem Profil, höchstens etwa ein Jahr | ja | ruhiger Betrieb, Installation von Hand |
| TestFlight, interne Tester | Mitgliedschaft, App Store Connect | 90 Tage je Build | ja | Updates ohne Kabel; braucht alle 90 Tage einen Build |
| App Store | Mitgliedschaft, Prüfung durch Apple | keiner | ja | nicht sinnvoll für einen Benutzer |

- **[Doku]** Personal Team: 3 Geräte, Profile laufen nach 7 Tagen ab ([Apple](https://developer.apple.com/support/compare-memberships/)). Mitteilungen gibt es nur mit einer Mitgliedschaft ([Apple](https://developer.apple.com/help/account/reference/supported-capabilities-ios/)).
- **[Doku]** Mitglieder registrieren bis zu 100 Geräte je Produktfamilie und Jahr ([Apple](https://developer.apple.com/help/account/devices/devices-overview/)).
- **[Doku]** Ein Profil gilt je nach Art typisch höchstens ein Jahr ([TN3125](https://developer.apple.com/documentation/technotes/tn3125-inside-code-signing-provisioning-profiles)).
- **[Doku]** Ein Build in TestFlight gilt 90 Tage ([Apple](https://developer.apple.com/help/app-store-connect/test-a-beta-version/testflight-overview)).
- Ein abgelaufener Build sperrt nur die Freigabe auf dem Gerät. Das Popup am Mac bleibt. `a38 doctor` sollte das Alter des Builds nennen.

Was das Repository schon hat:

- Swift ist keine neue Sprache. Die Freigabe-App liegt unter `app/`, mit Tests ohne Fenster und einer gepinnten Version.
- Das Paket `A38ApprovalCore` trennt Protokoll und Ansicht vom Fenster. **[Annahme]** Ein Teil davon läuft auch auf iOS.
- Der Release-Workflow signiert schon mit einer Developer ID. **[Annahme]** Die Mitgliedschaft besteht damit.

Was neu ist:

- ein Ziel für iOS mit Xcode-Projekt, Berechtigung für Mitteilungen und Profil;
- ein Zertifikat und ein Profil für die Verteilung, als weitere Geheimnisse der CI, oder ein Bau nur auf dem Mac des Eigentümers;
- ein Wechsel des Profils oder des Builds nach Plan;
- Tests auf einem echten Gerät, weil der Simulator keine echte Secure Enclave hat (**[Annahme]**).

Vorschlag für die CI: Sie baut die App und führt die Tests ohne Signatur aus. Der Eigentümer signiert und installiert auf seinem Mac. Dann kommt kein neues Geheimnis in die CI.

## P: Installierte Web-App

### Aufnahme

```mermaid
sequenceDiagram
    autonumber
    actor H as Mensch
    participant F as Freigabe-App (Mac)
    participant D as Daemon<br/>(Knoten a38-freigabe, HTTPS)
    participant S as Safari auf geraet-beispiel
    participant W as Web-App auf dem Home-Bildschirm
    participant A as Passkey
    participant P as Push-Dienst von Apple
    H->>S: https://a38-freigabe.…ts.net öffnen
    D-->>S: Web-App mit Manifest
    H->>S: „Zum Home-Bildschirm“
    H->>F: „Gerät aufnehmen“, Touch ID
    F-->>H: Code (5 min, einmal)
    H->>W: Web-App öffnen, Code eingeben
    W->>A: Passkey anlegen
    H->>A: Face ID oder Gerätecode
    W->>D: Code und Passkey
    H->>W: „Mitteilungen einschalten“, erlauben
    W->>D: VAPID-Schlüssel holen
    W->>P: Abonnement anlegen
    P-->>W: Adresse und Schlüssel
    W->>D: Abonnement
    D->>D: Adresse prüfen: nur *.push.apple.com
    H->>F: Fingerabdruck vergleichen, Touch ID
    F->>D: Gerät bestätigt
```

### Eine Freigabe mit Mitteilung

```mermaid
sequenceDiagram
    autonumber
    participant M as a38 mcp (vm-beispiel)
    participant D as Daemon
    participant P as Push-Dienst von Apple
    participant W as Web-App auf geraet-beispiel
    participant A as Passkey
    actor H as Mensch
    M->>D: Anfrage über den Knoten von welt-a (O1)
    D->>D: WhoIs, Policy, Bündel
    D->>D: Mitteilung für das Gerät verschlüsseln, auffüllen
    D-)P: POST an die Adresse des Abonnements, Ttl = Rest der Frist
    P-)W: verschlüsselte Nachricht
    W-->>H: Service Worker: „Eine Anfrage wartet.“
    H->>W: öffnet die Web-App
    W->>D: Seite und Anfrage laden (Tailnet)
    D-->>W: Code der Seite und Anzeige
    W-->>H: geprüfte Fakten, Angaben des Agents
    H->>W: Häkchen, „Freigeben“ nach 1,5 s
    W->>D: begin: Entscheidung, Umfang, Hash der Anzeige
    D-->>W: Challenge aus der Bindung
    W->>A: navigator.credentials.get
    H->>A: Face ID oder Gerätecode
    A-->>W: Assertion
    W->>D: finish
    D->>D: prüfen wie in Bericht 80
    D-->>M: Antwort wie bei B1
```

### Schlüssel

Zwei Arten sind möglich:

| Art | Bestätigung durch den Menschen | Ort | Bewertung |
|---|---|---|---|
| Passkey (WebAuthn) | Face ID oder Touch ID, Ersatz durch den Gerätecode | iCloud Keychain, auf allen Geräten des Kontos | nutzbar, mit der Schwäche aus Bericht 80 |
| WebCrypto-Schlüssel in IndexedDB | keine | Speicher der Web-App | **nicht geeignet** für die Freigabe |

- Ein WebCrypto-Schlüssel signiert ohne eine Handlung des Menschen. Jedes Skript der Seite kann ihn benutzen. Er ersetzt Touch ID nicht.
- **[Doku]** iOS nutzt für einen Passkey die eingerichtete Entsperrung und fällt auf den Gerätecode zurück ([passkeys.dev](https://passkeys.dev/docs/reference/ios)). Das widerspricht {{ ref("D31") }}.
- **[Bericht 80]** Ein Passkey von Apple ist synchronisiert. Er liegt auch auf dem Mac, also auf der Maschine, vor der die zweite Bestätigung schützen soll.
- Ein Sicherheitsschlüssel mit NFC vermeidet die Kopie. Der Mensch muss ihn dann bei sich haben.
- Ob ein Passkey in einer Web-App auf dem Home-Bildschirm ohne Störung arbeitet, ist **[Offen, Test des Eigentümers]**.

Die Signatur bleibt wie in Bericht 80. P ändert daran nichts.

### Anzeige und Herkunft

- Der Daemon liefert Code und Fakten. Die Herkunft steht durch das Zertifikat des Knotens fest. Der Browser führt nur Code dieses Knotens aus.
- **[Gemessen]** Die Seite sendet eine strenge `Content-Security-Policy`. Sie lädt nichts von einer anderen Herkunft. Chromium meldet dabei keinen Verstoß.
- **[Gemessen]** Der Service Worker hat keinen Speicher für Seiten. Die Web-App zeigt deshalb nie alten Code. Der Preis: Ohne Daemon startet sie nicht.
- **[Gemessen]** Ein Knoten außerhalb der Liste der Geräte erhält 403. Eine fremde Seite kann kein Abonnement eintragen.
- „Die Herkunft steht fest“ heißt: Der Code kommt vom Knoten des Daemons. Es heißt nicht: Der Mensch sieht, was er signiert. Der Dialog des Passkeys zeigt keine Fakten.
- **[Doku]** HTTPS ist für den Service Worker Pflicht. Das Zertifikat bringt den Namen des Knotens und des Tailnets in ein öffentliches Log ([Tailscale](https://tailscale.com/kb/1153/enabling-https)).
- P erreicht den Knoten nur über die App von Tailscale.

### Aufwand und Betrieb

- **[Gemessen]** Die eingebettete Web-App hat 4533 Byte in sechs Dateien. Web Push braucht nur die Standardbibliothek. `govulncheck` meldet keinen Befund.
- **[Gemessen]** Chromium liest das Manifest ohne Fehler, startet den Service Worker und zeigt die Mitteilung.
- Updates kommen mit dem Daemon. Es gibt keinen Ablauf, kein Profil und kein Entwicklerkonto.
- Der Daemon liefert eine Oberfläche aus. Er braucht dafür `go-webauthn` mit elf Modulen (**[Bericht 80]**).

## H: Mischform

Der Daemon unterscheidet die Art des Schlüssels je Gerät: `passkey` oder `enclave`. Knoten, Aufnahme, Bindung, Frist und Audit-Log sind gleich. P kommt zuerst, N folgt.

Aufnahme und Freigabe laufen je Gerät wie in P oder in N:

```mermaid
sequenceDiagram
    autonumber
    actor H as Mensch
    participant D as Daemon
    participant P as Apple (APNs oder Web Push)
    participant G as Gerät
    Note over D,G: Aufnahme
    H->>D: „Gerät aufnehmen“, Touch ID am Mac
    G->>D: Code, öffentlicher Schlüssel, Art: passkey oder enclave,<br/>Weg der Mitteilung
    H->>D: Fingerabdruck bestätigen, Touch ID am Mac
    Note over D,G: Freigabe
    D-)P: „Eine Anfrage wartet.“ auf dem Weg des Geräts
    P-)G: Mitteilung
    G->>D: Anfrage abholen
    H->>G: lesen, Häkchen, bestätigen
    G->>D: Entscheidung mit Signatur
    D->>D: prüfen nach Art des Schlüssels, Bindung gleich
```

- Vorteil: Der Eigentümer hat früher eine Freigabe unterwegs, ohne die App zu verteilen.
- Nachteil: Der Daemon braucht zwei Prüfungen, zwei Wege der Mitteilung und zwei Arten der Aufnahme. Die schwächere Art bestimmt die Sicherheit.
- H ist nur sinnvoll, wenn der Eigentümer vor N eine Zwischenlösung braucht.

Zwei andere Mischformen scheiden aus:

- **Native Hülle mit der Seite des Daemons:** Die Seite bestimmt, was die App signiert. Die App verliert damit den Vorteil der eigenen Anzeige und braucht trotzdem Konto und Verteilung.
- **Mitteilung über die Web-App, Freigabe in der nativen App:** Der Daemon braucht keinen APNs-Schlüssel. Der Mensch braucht aber zwei Apps für einen Vorgang.

## watchOS

| Stufe | Was die Uhr leistet | Was nötig ist |
|---|---|---|
| U0 | Die Uhr zeigt „Eine Anfrage wartet.“ | nichts; das System leitet die Mitteilung weiter, bei N und P |
| U1 | Die Uhr zeigt die Anfrage und lehnt ab | eigene App für watchOS |
| U2 | Die Uhr gibt frei | U1, eigener Schlüssel und eigene Aufnahme, neue Entscheidung zu {{ ref("D31") }} |

- **[Doku]** Ist das iPhone gesperrt und die Uhr entsperrt am Handgelenk, geht die Mitteilung an die Uhr ([Apple](https://developer.apple.com/documentation/watchos-apps/taking-advantage-of-notification-forwarding)). U0 braucht keinen Code.
- **[Doku]** Die Uhr hat eine Secure Enclave für P-256. Die Prüfung mit Biometrie (`deviceOwnerAuthenticationWithBiometrics`) gibt es für watchOS nicht. Es gibt den Code der Uhr und die Erkennung des Handgelenks ([LAPolicy](https://developer.apple.com/documentation/localauthentication/lapolicy)).
- U2 heißt deshalb: Eine entsperrte Uhr am Handgelenk gibt frei. Das widerspricht {{ ref("D31") }} stärker als der Gerätecode.
- **[Doku]** watchOS sperrt Verbindungen unterhalb von HTTP für gewöhnliche Apps ([TN3135](https://developer.apple.com/documentation/technotes/tn3135-low-level-networking-on-watchos)). Ein eigener Knoten in der App der Uhr scheidet damit aus (**[Annahme]**). Die Uhr erreicht den Daemon über die App auf dem iPhone.
- Der Bildschirm der Uhr zeigt Welt, Projekt, Umgebung und Zahl der Zugangsdaten. Lange Referenzen passen nicht auf einen Blick (**[Annahme]**). Das fördert blindes Bestätigen ({{ ref("RI3") }}).

Vorschlag: U0 jetzt, U1 später nach Wunsch, U2 nicht.

## Was sich im Design ändert

### Entscheidungen

| Entscheidung | N | P |
|---|---|---|
| {{ ref("D6") }} Freigabe-UI als Swift-App über stdin und stdout | ergänzt: zweite App auf iOS, über das Tailnet | ergänzt: zweite Oberfläche im Daemon |
| {{ ref("D7") }} eine Bestätigung mit Touch ID | ersetzt: Touch ID am Mac oder Biometrie auf einem aufgenommenen Gerät | ersetzt: Touch ID am Mac oder Passkey |
| {{ ref("D30") }} eine Anfrage, zwei Minuten | ergänzt: Mac und Gerät zeigen dieselbe Anfrage, die erste gültige Entscheidung gilt; Frist für unterwegs offen | wie N |
| {{ ref("D31") }} nur Touch ID, 1,5 s, kein Standard-Button | erfüllt; Text ergänzt um Face ID und die Prüfung der 1,5 s im Daemon | **Widerspruch**: Gerätecode als Ersatz |
| {{ ref("D40") }} echtes Backend nur mit `--ui app` | ergänzt: zusätzlich ein am Mac bestätigtes Gerät | wie N |
| {{ ref("D44") }} Admin-Socket | bleibt: eigener Listener ohne Admin-Befehle | wie N |
| {{ ref("D53") }} nur macOS | **ersetzt**: Daemon nur auf macOS, Freigabe auch in der App auf iOS und iPadOS | bleibt |
| {{ ref("D81") }} Knoten je Welt | ergänzt: eigener Knoten für die Freigabe, in genau einem Tailnet, unabhängig von den Welten | wie N |
| {{ ref("D82") }} Personal Assistant nicht im Weg | bleibt: Der Daemon sendet Mitteilungen selbst | wie N |
| {{ ref("D88") }} Umgebungen je Welt | ergänzt: Umgebungen, die ein Gerät freigeben darf | wie N |
| {{ ref("D90") }} Felder im Audit-Log | ergänzt: Gerät, Fingerabdruck, Bindung, Mitteilung gesendet | wie N |

### Zeilen der Security Boundaries

Z10 und B9 sind die Vorschläge aus Bericht 80. Neu ist die Grenze zum Push-Dienst. Der Name B10 ist ein Entwurf.

| Grenze | Zwischen | Transport | Was die Grenze überquert |
|---|---|---|---|
| B9 Freigabe auf dem Gerät | Z2 ↔ Z10 | Knoten `a38-freigabe` im Tailnet | Anzeige ohne Secret-Werte; Entscheidung mit Signatur |
| B10 Mitteilung (Vorschlag) | Z2 → Z7 → Z10 | HTTPS zu Apple | fester Text ohne Namen |

| Maßnahme | Klasse mit N | Klasse mit P | Nachweis |
|---|---|---|---|
| Die Mitteilung nennt keinen Namen und keinen Wert. | enforced | enforced | Spike: `TestAPNSBytes`, `TestWebPushBytes` |
| Der Push-Dienst liest den Inhalt nicht. | **not-provided**; der Inhalt ist fest | enforced | Spike: wie oben |
| Der Push-Dienst erfährt nicht, wann eine Anfrage wartet. | **not-provided** | **not-provided** | – |
| Die Mitteilung kommt an. | **not-provided** | **not-provided** | APNs arbeitet ohne Garantie (**[Doku]**) |
| Der Daemon sendet nur an Apple. | enforced | enforced | Spike: `TestCheckEndpoint` (P); feste Adresse (N) |
| Nur Biometrie bestätigt auf dem Gerät. | enforced durch iOS, also inherited | **not-provided** | offen, echtes Gerät |
| Der Schlüssel bleibt auf einem Gerät. | inherited | **not-provided** | offen, echtes Gerät |
| Die Anzeige stammt vom Daemon. | enforced | inherited: Zertifikat des Knotens | Spike: `TestDeviceRefusesChangedOffer` (N) |
| Die Entscheidung gilt nur für diese Anfrage, diesen Umfang, dieses Gerät und einmal. | enforced | enforced | Spike: `TestDecide` (N); Bericht 80 (P) |
| Der Schlüssel des Knotens auf dem Gerät ist geschützt. | inherited: Sandbox und Schutzklasse von iOS; die Datei selbst ist Klartext | inherited: App von Tailscale | Spike: `TestStateIsPlainText` |
| Der Mensch sieht, was er signiert. | **not-provided** gegen ein kompromittiertes Gerät | **not-provided** | – |

### Entwürfe für Entscheidungen

1. Die Freigabe auf dem Gerät läuft in einer nativen App für iPhone und iPad. Der Daemon bleibt auf macOS.
2. Der Schlüssel des Geräts liegt in der Secure Enclave und verlangt die aktuelle Biometrie. Ein Ersatz durch den Gerätecode besteht nicht.
3. Der Daemon signiert jede Anfrage für genau ein Gerät. Die App zeigt nur Fakten mit gültiger Signatur.
4. Das Gerät signiert die Bindung aus Bericht 80, ergänzt um den Fingerabdruck seines Schlüssels. Der Daemon prüft die empfangenen Bytes.
5. Eine ungültige Signatur verbraucht keinen Einmalwert. Eine gültige Signatur verbraucht ihn vor jeder weiteren Prüfung.
6. Der Daemon sendet Mitteilungen selbst. Die Mitteilung hat einen festen Text ohne Namen, Zahl und Kennung.
7. Die Mitteilung verliert ihre Gültigkeit mit der Frist der Anfrage.
8. Der APNs-Schlüssel gilt nur für diese App und eine Umgebung. Er liegt im Schlüsselbund.
9. Die Uhr zeigt nur die Mitteilung.
10. Die CI baut und testet die App ohne Signatur. Der Eigentümer signiert und verteilt.
11. App und Daemon hängen für die Freigabe in genau einem Tailnet. Die App hat dort einen eigenen Knoten, ohne Upload von Logs.
12. Die App startet den Knoten bei jedem Öffnen neu und schließt ihn im Hintergrund.

### Entwürfe für Gaps

- Die Frist von zwei Minuten ist für eine Freigabe unterwegs nicht geprüft ({{ ref("D30") }}, {{ ref("G36") }}).
- Der eigene Knoten erholt sich nach dem Anhalten durch iOS nicht ([Issue 21353](https://github.com/tailscale/tailscale/issues/21353)).
- TailscaleKit legt den Schlüssel des Knotens nur in einer Datei ab.
- Eine Mitteilung bleibt sichtbar, obwohl die Anfrage schon entschieden ist.
- Verlust, Wechsel und Widerruf eines Geräts sind offen.
- Der Ablauf des Builds oder des Profils sperrt die Freigabe auf dem Gerät.
- Ort und Schutz des Signaturschlüssels des Daemons sind offen (wie {{ ref("G57") }}).

### Entwürfe für Risiken

- Apple kennt Zeitpunkt und Häufigkeit der Freigabeanfragen.
- Freigaben unterwegs fördern blindes Bestätigen ({{ ref("RI3") }}).
- Ein Agent löst viele Mitteilungen aus. Abhilfe: höchstens eine Mitteilung je Bündel und eine Grenze je Zeit.
- Ein gestohlener APNs-Schlüssel erlaubt falsche Mitteilungen.
- Ein Prozess desselben Benutzers trägt ein eigenes Gerät in die Liste ein ({{ ref("RI5") }}).
- Die zweite Plattform bindet Pflege: neue Versionen von iOS, Profile, Geräte.
- TailscaleKit ist jung und hat offene Fehler für iOS. Sicherheitsupdates von `tsnet` brauchen einen neuen Build der App.

## Empfehlung

**N, die native App für iPhone und iPad.**

Gründe:

- N erfüllt {{ ref("D31") }}. P bricht diese Entscheidung, und kein Schalter in P behebt das.
- N hält den Schlüssel vom Mac fern. Der Passkey von P liegt auch auf dem Mac.
- N prüft die Herkunft der Anfrage mit einer eigenen Signatur und braucht keinen Namen im öffentlichen Log.
- N hat einen belegten Weg durch den Fokus. Mitteilungen sind Pflicht.
- Das Repository hat Swift, Tests und eine Signatur schon. Der zusätzliche Aufwand liegt bei Profilen, Verteilung und Tests am Gerät.

Was für P spricht:

- P braucht kein Konto, keine Verteilung und keinen Wechsel des Builds.
- Der Push-Dienst liest bei P nicht einmal den festen Text.
- P ist die richtige Wahl, wenn der Eigentümer den Gerätecode und den synchronisierten Passkey hinnimmt.

**Kleinster erster Schritt:** eine Test-App mit einem Bildschirm, gebaut aus Xcode, auf einem Gerät des Eigentümers, gegen den Daemon des Spikes mit erfundenen Daten. Die App enthält den eigenen Knoten. Der Eigentümer legt dafür ein Tailnet zum Test an. Sie beantwortet sieben Fragen:

1. Verlangt der Schlüssel Biometrie, ohne den Gerätecode anzubieten?
2. Prüft Go die Signatur der echten Secure Enclave?
3. Erreicht die App den Daemon über den eigenen Knoten, während die App von Tailscale in einem anderen Tailnet aktiv ist?
4. Wie lange dauert es vom Antippen der Mitteilung bis zur Anzeige der Anfrage, im WLAN und im Mobilfunk, nach einem Kaltstart und nach dem Hintergrund?
5. Startet der Knoten nach 1 min, 10 min und einer Nacht mit gesperrtem Gerät sauber neu? Kehrt `Close` zurück?
6. Bleibt der Zustand des Knotens mit der Schutzklasse `complete` nutzbar, und fehlt er im Backup?
7. Wie lange dauert es von der Anfrage bis zur Mitteilung und bis zur Entscheidung?

Scheitert Frage 3 oder 5, bleibt die App von Tailscale als Ersatz. Das Gerät muss dann im Tailnet der Freigabe aktiv sein.

Danach folgt der Teil im Daemon: Knoten, signierte Anfrage, Prüfung, Aufnahme. Ein Gerät in Software testet ihn ohne Apple. Die App und APNs kommen zuletzt.

## Entscheidungen für den Eigentümer

| Nr. | Frage | Optionen | Vorschlag |
|---|---|---|---|
| 1 | Welche Form hat die App? | N, P, H | N |
| 2 | Darf {{ ref("D53") }} fallen: Freigabe auch auf iOS und iPadOS? | ja; nein (dann nur P) | ja, nur für die App |
| 3 | Ist es hinnehmbar, dass Apple Zeitpunkt und Häufigkeit sieht? | ja; nein (dann keine Mitteilung) | ja |
| 4 | Was steht in der Mitteilung? | fester Text; dazu Zahl; dazu Welt oder Projekt | fester Text |
| 5 | Welche Frist gilt, wenn ein Gerät aufgenommen ist? | 2 min; 5 min; 10 min | 5 min, nach Klärung von {{ ref("G36") }} |
| 6 | Wann sendet der Daemon? | immer; nur bei gesperrtem Mac; nach einer Wartezeit ohne Antwort am Mac | nur bei gesperrtem Mac, sonst nach 20 s |
| 7 | Wie kommt die App auf das Gerät? | Xcode; Ad hoc; TestFlight | Xcode für den Test, dann Ad hoc |
| 8 | Welches Entwicklerkonto? | Konto der Developer ID; eigenes Konto | Konto der Developer ID |
| 9 | Wie kommt das Gerät ins Tailnet? | eigener Knoten in der App; App von Tailscale | eigener Knoten in der App: **Wunsch des Eigentümers** (2026-12-18), zu prüfen im ersten Schritt; App von Tailscale nur als Ersatz |
| 10 | Welches Tailnet: ein eigenes nur für die Freigabe oder ein vorhandenes? | TN1 eigenes nur für die Freigabe; TN2 vorhandenes des Eigentümers; TN3 vorhandenes einer Welt | TN1 |
| 11 | Was leistet die Uhr? | U0 Mitteilung; U1 Anzeige und Ablehnung; U2 Freigabe | U0 |
| 12 | Welche Umgebungen gibt ein Gerät frei? | nur dev; dev und test; alle | nur dev |
| 13 | Wer signiert die App? | Eigentümer auf seinem Mac; CI | Eigentümer |

Der Wert in Zeile 6 (20 s) ist eine Annahme. Der erste Schritt liefert dafür Messwerte.

## Offene Punkte

Diese Punkte braucht ein Test des Eigentümers:

- Schlüssel mit `biometryCurrentSet`: Dialog, Verhalten nach Fehlversuchen und nach neuer Einrichtung von Face ID.
- Signatur der echten Secure Enclave, geprüft in Go.
- Annahme der Mitteilung durch APNs und Dauer bis zur Anzeige, auch im Fokus.
- Eigener Knoten auf iOS: Dauer bis zur Verbindung, Verhalten nach dem Anhalten, `Close`, neuer Knoten neben dem alten, Betrieb neben der aktiven App von Tailscale.
- Eigener Knoten: Schutzklasse und Backup der Zustandsdatei, Speicherbedarf, Größe der fertigen App.
- Eigener Knoten: Speicher für die Karte des Netzes, ein- oder ausgeschaltet.
- Ausnahme von iOS für HTTP im Tailnet, oder Zertifikat über `ListenTLS`.
- Weiterleitung der Mitteilung auf die Uhr.
- Verhalten des Daemons bei gesperrtem Mac und nach dem Schlaf ({{ ref("G55") }}).
- Nur bei P oder H: Passkey und Web Push in der installierten Web-App, Bestand des Abonnements nach Wochen ohne Nutzung, Annahme der Nachricht durch Apple.

## Quellen

Alle Quellen hat der Spike am 2026-12-18 abgerufen. Ein Datum hinter einer Quelle ist das Datum der Quelle selbst, nicht das Datum des Abrufs. Seiten der Entwicklerdokumentation von Apple nennen meist kein eigenes Datum. Tailscale nennt auf seinen Seiten, wann es sie zuletzt geprüft hat („Last validated“).

Mitteilungen:

- [Apple: Sending web push notifications in web apps and browsers](https://developer.apple.com/documentation/usernotifications/sending-web-push-notifications-in-web-apps-and-browsers)
- [WebKit: Meet Web Push](https://webkit.org/blog/12945/meet-web-push/), 2022-06-07
- [WebKit: Web Push for Web Apps on iOS and iPadOS](https://webkit.org/blog/13878/web-push-for-web-apps-on-ios-and-ipados/), 2023-02-16
- [WebKit: Meet Declarative Web Push](https://webkit.org/blog/16535/meet-declarative-web-push/), 2025-03-27
- [WebKit: Updates to Storage Policy](https://webkit.org/blog/14403/updates-to-storage-policy/), 2023-08-10, gilt ab Safari 17
- [WebKit: News from WWDC25](https://webkit.org/blog/16993/news-from-wwdc25-web-technology-coming-this-fall-in-safari-26-beta/), 2025-06-09, Safari 26
- [Safari 27 Release Notes](https://developer.apple.com/documentation/safari-release-notes/safari-27-release-notes), [Safari 27.3 Release Notes](https://developer.apple.com/documentation/safari-release-notes/safari-27_3-release-notes)
- [Apple: Generating a remote notification](https://developer.apple.com/documentation/usernotifications/generating-a-remote-notification), [Sending notification requests to APNs](https://developer.apple.com/documentation/usernotifications/sending-notification-requests-to-apns), [Establishing a token-based connection to APNs](https://developer.apple.com/documentation/usernotifications/establishing-a-token-based-connection-to-apns)
- [Apple: Modifying content in newly delivered notifications](https://developer.apple.com/documentation/usernotifications/modifying-content-in-newly-delivered-notifications), [UNNotificationInterruptionLevel](https://developer.apple.com/documentation/usernotifications/unnotificationinterruptionlevel)
- [Apple: Transparency Report](https://www.apple.com/legal/transparency/), über ein Suchergebnis gelesen
- [RFC 8030](https://www.rfc-editor.org/rfc/rfc8030), 2016-12; [RFC 8291](https://www.rfc-editor.org/rfc/rfc8291), 2017-11; [RFC 8292](https://www.rfc-editor.org/rfc/rfc8292), 2017-11

Schlüssel und Uhr:

- [SecureEnclave.P256.Signing.PrivateKey](https://developer.apple.com/documentation/cryptokit/secureenclave/p256/signing/privatekey)
- [biometryCurrentSet](https://developer.apple.com/documentation/security/secaccesscontrolcreateflags/biometrycurrentset), [userPresence](https://developer.apple.com/documentation/security/secaccesscontrolcreateflags/userpresence)
- [LAPolicy](https://developer.apple.com/documentation/localauthentication/lapolicy), [deviceOwnerAuthenticationWithBiometrics](https://developer.apple.com/documentation/localauthentication/lapolicy/deviceownerauthenticationwithbiometrics), [LAContext](https://developer.apple.com/documentation/localauthentication/lacontext)
- [Taking advantage of notification forwarding](https://developer.apple.com/documentation/watchos-apps/taking-advantage-of-notification-forwarding)
- [TN3135: Low-level networking on watchOS](https://developer.apple.com/documentation/technotes/tn3135-low-level-networking-on-watchos), 2026-07-16
- [passkeys.dev: iOS](https://passkeys.dev/docs/reference/ios)

Verteilung:

- [Apple: Developer account overview](https://developer.apple.com/support/compare-memberships/), [Supported capabilities (iOS)](https://developer.apple.com/help/account/reference/supported-capabilities-ios/), [Devices overview](https://developer.apple.com/help/account/devices/devices-overview/)
- [Apple: TestFlight overview](https://developer.apple.com/help/app-store-connect/test-a-beta-version/testflight-overview), [Create a private key](https://developer.apple.com/help/account/keys/create-a-private-key/)
- [TN3125: Inside Code Signing: Provisioning Profiles](https://developer.apple.com/documentation/technotes/tn3125-inside-code-signing-provisioning-profiles), 2024-02-06

Hintergrund und Ablage auf iOS:

- [TN2277: Networking and Multitasking](https://developer.apple.com/library/archive/technotes/tn2277/_index.html), Archiv
- [Extending your app’s background execution time](https://developer.apple.com/documentation/uikit/extending-your-app-s-background-execution-time)
- [FileProtectionType.complete](https://developer.apple.com/documentation/foundation/fileprotectiontype/complete), [isExcludedFromBackup](https://developer.apple.com/documentation/foundation/urlresourcevalues/isexcludedfrombackup)

Tailscale:

- [Using VPN On Demand](https://tailscale.com/docs/features/client/ios-vpn-on-demand), von Tailscale zuletzt geprüft 2026-01-05
- [Enabling HTTPS](https://tailscale.com/kb/1153/enabling-https), von Tailscale zuletzt geprüft 2025-12-10
- [Fast user switching](https://tailscale.com/kb/1225/fast-user-switching), von Tailscale zuletzt geprüft 2025-12-04
- [Other VPNs](https://tailscale.com/kb/1105/other-vpns), von Tailscale zuletzt geprüft 2026-01-12
- [Auth keys](https://tailscale.com/kb/1085/auth-keys), von Tailscale zuletzt geprüft 2026-06-30
- [Key expiry](https://tailscale.com/kb/1028/key-expiry), von Tailscale zuletzt geprüft 2026-01-05
- [Manage multiple tailnets](https://tailscale.com/docs/features/multiple-tailnets), von Tailscale zuletzt geprüft 2026-11-13; [Preise](https://tailscale.com/pricing)
- [TailscaleKit in libtailscale](https://github.com/tailscale/libtailscale/tree/6e39932dde8ba75d13a79281cb0792d78e74e79f/swift), Commit vom 2026-12-08: `TailscaleNode.swift`, `URLSession+Tailscale.swift`, `tailscale.go`, `tailscale.h`
- `tailscale.com` v1.106.3: `tsnet/tsnet.go`, `ipn/store/stores.go`, `ipn/ipnlocal/diskcache.go`, `net/netmon/netmon_darwin.go`
- [Issue 21353: App wird angehalten](https://github.com/tailscale/tailscale/issues/21353), 2026-09-17, offen; [Issue 20992: App Store](https://github.com/tailscale/tailscale/issues/20992), 2026-08-26, offen
- [Tailscale im App Store](https://apps.apple.com/app/id1470499037) und [Apple: VPN für verwaltete Geräte](https://support.apple.com/guide/deployment/depae3d361d0), über ein Suchergebnis gelesen

Projekt:

- [Spike 80: Freigabe auf einem eigenen Gerät](80-freigabe-auf-einem-geraet.md)
- [Spike 70: Anfrage über das Tailnet](70-anfrage-ueber-das-tailnet.md)
- [Spike 50: Token im Schlüsselbund](50-token-im-schluesselbund.md)
