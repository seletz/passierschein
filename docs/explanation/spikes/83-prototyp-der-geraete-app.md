---
title: "Spike: Prototyp der Geräte-App"
description: "Der Spike baut eine Test-App für iPhone und iPad und den Teil des Daemons dazu. Er zeigt drei Vorlagen für den Bildschirm der Freigabe, bindet einen eigenen Tailnet-Knoten ein und beschreibt den Test mit einem echten Gerät."
render_macros: true
tags:
  - Spike
  - Sicherheit
  - Freigabe
---
# Spike: Prototyp der Geräte-App

Stand: 2026-12-18. Bezug: [Issue 208](https://github.com/seletz/passierschein/issues/208), Entscheidung des Eigentümers in [Issue 197](https://github.com/seletz/passierschein/issues/197). Vorberichte: [Freigabe auf einem eigenen Gerät](80-freigabe-auf-einem-geraet.md), Bericht 81 „App für die Freigabe auf dem Gerät“ ([Pull Request 199](https://github.com/seletz/passierschein/pull/199)), [Freigabe-UI](20-freigabe-ui.md).

Der Spike entscheidet nichts. Er zeigt Varianten und empfiehlt je Wahl genau eine. Die Wahl trifft der Eigentümer. Der Spike ändert kein Artefakt des Designs.

Der Spike hat auf keinem echten Gerät etwas installiert. Er hat den Zustand eines iPads nur gelesen. Er hat keine echte Secure Enclave, kein Entwicklerkonto, kein APNs und kein echtes Tailnet benutzt. Der Code liegt unter `spikes/geraete-app/`.

## Frage

1. Trägt der Ablauf aus Bericht 81 als laufender Code: Aufnahme, signierte Anfrage, Entscheidung, Prüfung?
2. Wie sieht der Bildschirm der Freigabe auf iPhone und iPad aus, und wie verhindert er ein Versehen?
3. Bindet sich ein eigener Tailnet-Knoten (TailscaleKit) in die App ein?
4. Wie prüft der Eigentümer den Rest mit einem echten Gerät?

## Kennzeichen der Aussagen

- **[Gemessen]** Ein Test oder ein Lauf des Spikes belegt die Aussage. Umgebung: macOS 27.2, arm64, Go 1.27.5, Xcode 27.3, Simulator mit iOS 27.0 (iPhone 18 Pro, iPad Pro 11 Zoll).
- **[Bericht 81]** Der Vorbericht belegt die Aussage.
- **[Annahme]** Ableitung ohne Beleg, zu bestätigen durch Stefan.
- **[Offen, Test des Eigentümers]** Die Aussage braucht ein echtes Gerät oder ein echtes Tailnet.

## Ergebnis

- **[Gemessen]** Der ganze Ablauf läuft im Simulator auf iPhone und iPad: Die App nimmt sich auf, holt die signierte Anfrage, zeigt sie, signiert die Entscheidung und sendet sie. Der Stub in Go prüft und protokolliert sie.
- **[Gemessen]** Wiederholung, veränderter Hash, andere Anfrage, fremdes Gerät und abgelaufene Anfrage scheitern.
- **[Gemessen]** TailscaleKit bindet sich in die App ein. Die App nimmt sich über ihren eigenen Knoten auf und gibt eine Anfrage frei, in einem erfundenen Tailnet auf `127.0.0.1`.
- **Empfehlung: Vorlage A mit der Geste „Halten“.**
- **Face ID ist keine bewusste Handlung.** Bei Touch ID legt der Mensch den Finger auf, am Mac und am iPad Air 4. Bei Face ID genügt der Blick auf das Gerät, den er zum Lesen ohnehin braucht (**[Annahme]**). Die Geste vor Face ID trägt deshalb die Absicht.
- **Der Test auf dem iPad des Eigentümers ist vorbereitet, aber nicht gelaufen.** Das iPad war gesperrt, und auf dem Mac fehlt ein Zertifikat „Apple Development“. Im Apple-Konto ist nichts angelegt.
- **Die Bindung aus Bericht 81 hat eine Lücke:** Sie trägt die gewählte Laufzeit nicht. Der Mensch darf aber eine kürzere Laufzeit wählen ({{ ref("D63") }}). Der Prototyp ergänzt das Feld `lifetime_seconds`.

## Was der Spike gebaut hat

| Teil | Inhalt | Nachweis |
|---|---|---|
| Stub (`signing.go`, `broker.go`, `enrol.go`, `http.go`) | Aufnahme, signierte Anfrage, Prüfung der Entscheidung; nur Standardbibliothek; Loopback, nur für den Test mit dem iPad im lokalen Netz | `TestEnrol` (7 Fälle), `TestDecide` (23 Fälle), `TestPending`, `TestDeviceRefusesForeignDaemon`, `TestHTTP` |
| App (`ios/`) | SwiftUI für iPhone und iPad, drei Vorlagen, drei Gesten; Bau nur mit `xcodebuild` | `testTemplateAButton`, `testTemplateAHold`, `testTemplateBSlide`, `testTemplateCHoldAndReject` |
| Eigener Knoten (`ios/App/Node.swift`, `tailnet/`) | TailscaleKit in der App, Knoten `a38-freigabe` vor dem Stub | `roundtrip.sh … node` |

Das Schema der Signatur und die Prüfung stammen aus `spikes/app-auf-geraet` (Bericht 81).

### Ablauf

```mermaid
sequenceDiagram
    autonumber
    actor H as Mensch
    participant M as Mac (Stub)
    participant G as App
    Note over M,G: Aufnahme
    M-->>H: Zeile mit Adresse, Code (5 min, einmal),<br/>Fingerabdruck des Daemons
    H->>G: Zeile einfügen
    G->>G: zwei Schlüssel erzeugen
    G->>M: beide öffentlichen Schlüssel, HMAC mit dem Code
    M-->>G: Schlüssel des Daemons, signierte Quittung
    G->>G: Fingerabdruck und Signatur prüfen
    H->>M: Fingerabdruck des Geräts vergleichen, bestätigen
    Note over M,G: Freigabe
    G->>M: Abruf, signiert mit dem Schlüssel ohne Biometrie
    M-->>G: Anfrage-ID, Fakten, Angaben, Frist, Einmalwert, signiert
    G->>G: Signatur des Daemons prüfen
    G-->>H: geprüfte Fakten, getrennt von den Angaben
    H->>G: auswählen, Geste
    G->>G: Bindung signieren (auf dem Gerät: Face ID)
    G->>M: Bindung und Signatur
    M->>M: Signatur, Einmalwert, Anfrage, Gerät, Hash,<br/>Frist, 1,5 s, Umfang, Laufzeit prüfen
    M-->>G: Ergebnis
```

### Was sich gegenüber Bericht 81 ändert

| Punkt | Prototyp | Grund |
|---|---|---|
| Laufzeit | neues Feld `lifetime_seconds` in der Bindung | Ohne das Feld ist die Wahl des Menschen nicht signiert ({{ ref("D63") }}). |
| Code der Aufnahme | Der Code geht nie über das Netz. Die App sendet HMAC-SHA-256 über beide öffentlichen Schlüssel. | **[Gemessen]** Ein Knoten in der Mitte kann keinen eigenen Schlüssel unterschieben. |
| Zweiter Schlüssel ohne Biometrie | signiert Ablehnung und Abruf, mit eigener Domäne; er kann nicht freigeben (**[Gemessen]**) | Am Mac braucht eine Ablehnung kein Touch ID. Mit nur einem Schlüssel verlangt jede Ablehnung und jeder Abruf Face ID. Bericht 81 schlägt den zweiten Schlüssel für den Abruf vor. |

### Was der Stub prüft

**[Gemessen]** `TestDecide`, Auszug:

| Fall | Ergebnis |
|---|---|
| gültige Freigabe, gültige Ablehnung, Freigabe eines Kommandos | angenommen |
| dieselbe Entscheidung ein zweites Mal | `no open offer for this nonce` |
| veränderter Hash der Fakten | `view hash does not match the offer` |
| Entscheidung für eine andere Anfrage | `binding names another request or device` |
| fremdes Gerät, nicht aufgenommen | `unknown or unconfirmed device key` |
| fremdes Gerät signiert unter dem Namen des aufgenommenen | `signature does not verify` |
| abgelaufene Anfrage | `offer expired` |
| Freigabe mit dem Schlüssel ohne Biometrie | `the plain key cannot approve` |
| Laufzeit, die der Daemon nicht angeboten hat | `lifetime is not one of the offered values` |
| Entscheidung vor 1,5 s | `decision before the minimum delay` |

## Simulator und echtes Gerät

| Punkt | Simulator | Echtes Gerät |
|---|---|---|
| Schlüssel der Freigabe | `P256.Signing.PrivateKey` in Software | `SecureEnclave.P256.Signing.PrivateKey` |
| Ablage | privater Schlüssel in einer Datei der App, lesbar für den Mac | verschlüsselter Block; nur diese Secure Enclave öffnet ihn |
| Bestätigung | keine: Die Geste genügt. Kein Dialog erscheint. Die Texte nennen immer „Face ID“. | `biometryCurrentSet`: Face ID oder Touch ID bei jeder Freigabe |
| Gerätecode als Ersatz | nicht prüfbar | nicht angeboten; Bericht 81 belegt es nur aus der Doku |
| Neue Biometrie | keine Wirkung | macht den Schlüssel ungültig; neue Aufnahme nötig |
| Format der Signatur | P-256, SHA-256, DER | dasselbe Format nach Doku; offen bis zum Test |

- Der Code für die Secure Enclave steht in `ios/App/DeviceKey.swift`. **[Gemessen]** Er baut für iOS ohne Signatur der App. Er ist nie gelaufen.
- Der Bau für den Simulator enthält keinen Aufruf von `LocalAuthentication` und keinen Aufruf des Schlüsselbunds.
- Eine grüne Prüfung im Simulator belegt Ablauf und Format. Sie belegt keinen Schutz des Schlüssels.

## Gemeinsame Regeln der Vorlagen

- Grün mit Schild: vom Daemon geprüft. Orange mit gestricheltem Rahmen: Angaben des Agents, „NOT verified“. Das entspricht der App am Mac.
- Blau, Orange und Rot stehen für dev, test und prod.
- Kein Häkchen ist gesetzt. Ohne Auswahl bleibt die Freigabe gesperrt. Ein Kommando braucht jede Variable.
- Die Freigabe öffnet frühestens nach 1,5 s ({{ ref("D31") }}). Der Daemon prüft das selbst.
- Die Ablehnung ist immer möglich und braucht keine Verzögerung.
- Die Texte sind englisch, wie am Mac.

Die Bilder zeigen zwei Anfragen: `request_credentials` in dev und ein Kommando mit `run_with_credentials` in test.

## Wahl 1: Vorlage

### iPhone, Kommando

![iPhone, Kommando, hell: A oben und am Ende, B mit Blatt, C in drei Schritten](../../assets/spikes/83-iphone-command-light.png)

![iPhone, Kommando, dunkel: A oben und am Ende, B mit Blatt, C in drei Schritten](../../assets/spikes/83-iphone-command-dark.png)

Von links: A am Anfang, A am Ende, B, B mit Details, C Schritt 1 bis 3.

### iPhone, Zugangsdaten

![iPhone, Zugangsdaten, hell](../../assets/spikes/83-iphone-credentials-light.png)

![iPhone, Zugangsdaten, dunkel](../../assets/spikes/83-iphone-credentials-dark.png)

### iPad

![iPad, Kommando, hell: A, B, C](../../assets/spikes/83-ipad-command-light.png)

![iPad, Kommando, dunkel: A, B, C](../../assets/spikes/83-ipad-command-dark.png)

![iPad, Zugangsdaten, hell: A, B, C](../../assets/spikes/83-ipad-credentials-light.png)

![iPad, Zugangsdaten, dunkel: A, B, C](../../assets/spikes/83-ipad-credentials-dark.png)

Von links: A, B, C Schritt 2, C Schritt 3.

### Vergleich

| Vorlage | Aufbau | Stärken | Schwächen |
|---|---|---|---|
| **A** Karte | Eine Karte zum Rollen, Reihenfolge wie am Mac. Die Häkchen stehen am Ende. | Der Mensch kennt den Aufbau. Alle Fakten und das ganze Kommando stehen auf einer Seite. Auf dem iPhone führt der Weg zum Häkchen beim Kommando an Fakten und Angaben vorbei. Auf dem iPad passt alles ohne Rollen. | Auf dem iPhone liegt beim Kommando ein Teil unter dem Rand. Wer schnell rollt, liest nicht. Der untere Teil der Karte ist dicht. |
| **B** Übersicht mit Blatt | Ein Satz, die Häkchen, ein Schieber. Details und Angaben liegen in einem Blatt, auf dem iPad rechts daneben. | Am schnellsten erfasst. Gut bei kleinen Anfragen in dev. | Die Übersicht kürzt das Kommando. Das widerspricht {{ ref("D65") }}. Der Prototyp sperrt deshalb den Schieber, bis das Blatt offen war. Ein geöffnetes Blatt ist kein gelesenes Blatt. Die Laufzeit steht auf dem iPhone nur im Blatt. Bei Zugangsdaten sieht der Mensch die Angaben des Agents nicht, wenn er das Blatt nicht öffnet. |
| **C** Schritte | Drei Seiten: Wer fragt? Was erhält er? Entscheiden. Die Freigabe gibt es nur auf der letzten Seite. | Jede Seite ist kurz. Die Freigabe ist am weitesten vom Öffnen der App entfernt. | Beim Entscheiden ist das Kommando nicht mehr sichtbar. Zweimal „Next“ wird zur Gewohnheit ({{ ref("RI3") }}). Mehr Schritte kosten Zeit aus der Frist von zwei Minuten ({{ ref("D30") }}). |

Handlungen bis zur Freigabe eines Zugangsdatums, ohne Rollen und ohne Face ID (gezählt am Prototyp):

| Vorlage | Zugangsdaten | Kommando auf dem iPhone |
|---|---|---|
| A | 2: Häkchen, Geste | 2: Häkchen, Geste; dazu Rollen |
| B | 2: Häkchen, Geste | 4: Blatt öffnen, schließen, Häkchen, Geste |
| C | 4: „Next“, Häkchen, „Next“, Geste | 4 |

**Empfehlung: A.** Beim Entscheiden stehen die Fakten, das ungekürzte Kommando und die Angaben auf derselben Seite. Der Aufbau ist derselbe wie am Mac, und es gibt nur eine Regel zu lernen.

## Wahl 2: Geste der Freigabe

| Geste | Vorlage im Bild | Stärken | Schwächen |
|---|---|---|---|
| **GS1** Schaltfläche | A | wie am Mac | Ein Tippen genügt. Danach sieht Face ID den Menschen ohnehin an. Mit Touch ID ist diese Schwäche kleiner. |
| **GS2** Schieben | B | Ein Tippen und ein kurzes Schieben geben nichts frei (**[Gemessen]**). | braucht für VoiceOver einen eigenen Weg; der Prototyp hat ihn nicht |
| **GS3** Halten, 1 s | C, A empfohlen | Ein Tippen gibt nichts frei (**[Gemessen]**). Die Fläche füllt sich sichtbar. Loslassen bricht ab. | Die Geste ist weniger bekannt. Die Beschriftung „Hold:“ muss sie erklären. |

![A mit Halten, iPhone hell und dunkel, Kommando und Zugangsdaten](../../assets/spikes/83-empfehlung-a-halten.png)

**Empfehlung: GS3.** Eine Sekunde Halten ist eine bewusste Handlung, braucht wenig Platz und passt in die Fußzeile von A. Sie gilt für Geräte mit Face ID und mit Touch ID gleich. `testTemplateAHold` prüft die Kombination.

## Wahl 3: Ablehnen mit oder ohne Face ID

| Option | Wirkung |
|---|---|
| **R1** ein Schlüssel für alles | Jede Ablehnung und jeder Abruf verlangt Face ID. Der Daemon kennt einen Schlüssel je Gerät. |
| **R2** zweiter Schlüssel ohne Biometrie | Ablehnen und Abrufen gehen sofort. Wer das entsperrte Gerät hält, kann ablehnen, aber nicht freigeben. |

**Empfehlung: R2.** Ablehnen muss der leichtere Weg sein. Der Prototyp baut R2. Für R1 entfällt im Stub ein Zweig in `Decide` und in der App ein Schlüssel.

## Wahl 4: Weg der App ins Tailnet

Bericht 81 hat TailscaleKit gebaut und gemessen: Größe, Start, Ablage des Schlüssels, Verhalten im Hintergrund. Dieser Spike wiederholt das nicht. Er prüft nur, ob das Framework in die App passt.

| Frage | Befund |
|---|---|
| Baut es für den Simulator? | **[Gemessen]** Ja, mit `go build` und `xcodebuild`, ohne Xcode-Fenster und ohne Signatur: 15 s für arm64 bei gefülltem Cache. Der Bau mit `ts_omit_logtail` enthält `log.tailscale.com` nicht mehr. |
| Bindet es sich in die App ein? | **[Gemessen]** Ja, für den Simulator und für iOS ohne Signatur. Nötig sind ein Suchpfad und ein Schritt, der das Framework in die App kopiert. |
| Läuft der Knoten im Simulator? | **[Gemessen]** Ja. Aufnahme, Abruf und Entscheidung gehen über den Knoten der App zum Knoten `a38-freigabe` und von dort zum Stub. |
| Was kostet es an Größe? | **[Gemessen]** Die App im Simulator hat 25 MB statt 2,3 MB (Debug). |
| Was braucht der Bau? | Go, den Quelltext von `libtailscale` an einem festen Commit und iOS 18.1 als Ziel. |
| Genügt HTTP ohne TLS? | **[Gemessen]** Im Simulator ja, mit einer Ausnahme in `Info.plist` für `100.64.0.0/10`. Auf dem Gerät offen. |

Was der Spike nicht belegt:

- Der Koordinationsserver war der Testserver von Tailscale auf `127.0.0.1`. Ein echter Beitritt mit Auth-Key ist nicht geprüft.
- Der Simulator hält Apps nicht so an wie ein Gerät. Die Auflage aus Bericht 81 bleibt offen: Der Knoten startet bei jedem Öffnen neu. Der Prototyp schließt ihn im Hintergrund.
- **[Bericht 81]** `up()` hat keine eigene Zeitgrenze. Der Prototyp wartet höchstens 20 s und meldet dann „No connection“. Dieser Fall ist nicht getestet.

| Option | Bewertung |
|---|---|
| **K1** eigener Knoten in der App | Wunsch des Eigentümers; trägt im Simulator |
| **K2** App von Tailscale | kleiner; scheitert, wenn das Gerät in einem anderen Tailnet aktiv ist |

**Empfehlung: K1**, vorbehaltlich des Tests mit echtem Gerät. K2 bleibt der Ersatz. Die App baut mit und ohne Framework aus demselben Projekt.

## Anleitung: Test mit dem iPad Air 4

Die Anleitung gilt für das iPad Air der 4. Generation des Eigentümers. Es hat **Touch ID im Einschaltknopf** und kein Face ID. Es hängt per Kabel am Mac.

### Stand am 2026-12-18

Der Eigentümer hat Signatur, Installation und Start der Test-App auf dem iPad erlaubt. Der Spike hat das nicht ausgeführt:

- **[Gemessen]** Das iPad ist gekoppelt, der Entwicklermodus ist an, iPadOS 27.2.1 läuft. Das iPad war **gesperrt** (`passcodeRequired: true`).
- **[Gemessen]** Auf dem Mac liegt nur eine „Developer ID Application“. Für iOS braucht Xcode ein Zertifikat „Apple Development“. Xcode legt es neu an, mit einem neuen Schlüssel im Schlüsselbund. Diese Änderung am Konto nannte die Erlaubnis nicht.
- **[Gemessen]** Die App baut für iOS ohne Signatur.

Der Spike hat im Apple-Konto **nichts angelegt** und auf dem iPad nichts installiert. Die Skripte `device-build.sh` und `device-test.sh` sind nie gelaufen.

### Schritt 1: Signieren und installieren

1. Entsperren Sie das iPad und lassen Sie es entsperrt.
2. Öffnen Sie Xcode, „Settings“, „Accounts“. Ihr Apple-Konto muss dort stehen.
3. Nennt `xcrun devicectl list devices` das iPad als `physical`, kopieren Sie seine Kennung.
4. Führen Sie aus:

    ```sh
    cd spikes/geraete-app
    TEAM=<Team-ID> DEVICE=<Kennung> scripts/device-build.sh
    ```

5. Fragt der Mac nach dem Schlüsselbund, will `codesign` den neuen Schlüssel benutzen.

| Schritt | Ändert Ihr Apple-Konto? | Was entsteht |
|---|---|---|
| Zertifikat | **ja**, wenn keines besteht | „Apple Development“ und ein Schlüssel im Schlüsselbund „Anmeldung“ |
| Gerät registrieren | **ja** | Das iPad steht in der Liste der Geräte. Es zählt zu den 100 iPads je Jahr. |
| App-ID | **ja** | Kennung `invalid.example.a38-geraete-app.spike208` oder eine Wildcard des Teams |
| Profil | **ja** | Entwicklungsprofil „iOS Team Provisioning Profile“ |
| Bauen, installieren, starten | nein | App „a38 Prototype“ auf dem iPad |
| Test | nein | Schlüssel in der Secure Enclave, nur für diese App |

Die Tabelle beschreibt die automatische Signatur von Xcode (**[Annahme]**, nicht ausgeführt). Die App hat keine Berechtigung für Mitteilungen.

### Schritt 2: Test starten

1. iPad und Mac hängen im selben WLAN. Für diesen Test braucht es kein Tailnet.
2. Führen Sie in einem Terminal aus:

    ```sh
    DEVICE=<Kennung> scripts/device-test.sh
    ```

3. Das Skript startet den Stub und die App. Die App nimmt sich selbst auf. Fragt der Mac nach eingehenden Verbindungen, erlauben Sie sie. Fragt das iPad nach dem lokalen Netzwerk, tippen Sie auf „Erlauben“ und starten Sie das Skript neu.
4. Vergleichen Sie den Fingerabdruck auf dem iPad mit dem im Terminal. Tippen Sie ihn im Terminal ohne Leerzeichen ein.
5. Nach 10 s erscheint die erste Anfrage. Setzen Sie das Häkchen, halten Sie „Hold“ und legen Sie den Finger auf den Einschaltknopf.

Der Stub ist dabei im lokalen Netz ohne TLS erreichbar. Er enthält nur erfundene Daten. Beenden Sie ihn danach mit `ctrl-c`.

### Schritt 3: Prüfen

| Nr. | Was Sie tun | Worauf Sie achten |
|---|---|---|
| 1 | Eine Anfrage freigeben | Touch ID erscheint bei jeder Freigabe. Der Stub schreibt `decision` mit `approve`. Damit hat Go die Signatur der echten Secure Enclave geprüft. |
| 2 | Mehrmals einen nicht eingerichteten Finger auflegen | Der Dialog bietet **keinen** Gerätecode an. Nach der Sperre von Touch ID bleibt die Freigabe gesperrt. Notieren Sie die Meldung der App mit Domäne und Nummer. |
| 3 | Eine Anfrage ablehnen | Kein Dialog erscheint. Der Stub schreibt `deny`. |
| 4 | Den Finger nur auflegen, ohne die Geste | Nichts wird freigegeben. |
| 5 | Die Vorlagen B und C benutzen (Auswahl auf der Seite „No request waits“, App ohne Skript öffnen, der Stub läuft weiter) | Welche Vorlage lesen Sie wirklich? |
| 6 | `scripts/device-test.sh button` starten | Reicht bei Touch ID die Schaltfläche? Der Finger ist hier schon eine bewusste Handlung. |
| 7 | Zuletzt: einen Finger in den Einstellungen ergänzen, dann freigeben | Die Freigabe scheitert. Ablehnen geht weiter. Ein neuer Lauf des Skripts nimmt das iPad neu auf. |

**Dauer:** Der Stub schreibt je Entscheidung `ms_request_to_fetch` (Anfrage bis Abruf) und `ms_fetch_to_decision` (Abruf bis Entscheidung). Die App fragt zweimal je Sekunde, solange sie offen ist. Die Dauer einer Mitteilung misst dieser Test nicht, weil APNs fehlt. Im Simulator tippt ein Skript; seine Werte taugen nicht als Vergleich.

### Schritt 4: Weg ins Tailnet

Dieser Teil braucht einen eigenen Termin. Er tritt einem Tailnet bei.

1. Legen Sie ein Tailnet nur für den Test an. Erzeugen Sie zwei Auth-Keys, die je einmal gelten.
2. Bauen Sie das Framework und danach die App damit:

    ```sh
    scripts/build-tailscalekit.sh device /tmp/tailscalekit
    xcodebuild build -project ios/A38Device.xcodeproj -scheme A38Device \
      -xcconfig ios/node.xcconfig A38_TAILSCALEKIT_DIR=<Ordner von TailscaleKit.framework> \
      -destination "id=$DEVICE" DEVELOPMENT_TEAM="$TEAM" -derivedDataPath ios/build-device
    xcrun devicectl device install app --device "$DEVICE" \
      ios/build-device/Build/Products/Debug-iphoneos/A38Device.app
    ```

3. Starten Sie den Knoten am Mac. Geben Sie den ersten Auth-Key verdeckt ein:

    ```sh
    cd tailnet && go build -tags ts_omit_logtail -o /tmp/a38-relay ./relay
    read -rs TS_AUTHKEY && export TS_AUTHKEY
    /tmp/a38-relay -control https://controlplane.tailscale.com -dir /tmp/a38-relay-state
    ```

4. Starten Sie den Stub mit der Adresse, die der Knoten nennt: `go run ./cmd/stub -url http://<Adresse> -delay 20s`.
5. Fügen Sie die Zeile des Stubs in die App ein. Schalten Sie „Use the own node of the app“ ein und geben Sie den zweiten Auth-Key ein.
6. Prüfen Sie: Erreicht die App den Stub, während die App von Tailscale in einem anderen Tailnet aktiv ist? Geht es über ein anderes Netz, zum Beispiel einen Hotspot? Geht es nach 1 min, 10 min und einer Nacht mit gesperrtem iPad?

### Aufräumen

1. **App:** Halten Sie das Symbol „a38 Prototype“ auf dem iPad und wählen Sie „App löschen“. Oder: `xcrun devicectl device uninstall app --device "$DEVICE" invalid.example.a38-geraete-app.spike208`. Damit sind auch die Schlüssel unbrauchbar.
2. **Apple-Konto** unter `developer.apple.com/account`, „Certificates, Identifiers & Profiles“:
    - „Profiles“: das Profil mit der Kennung `…spike208` löschen.
    - „Identifiers“: die App-ID mit der Endung `.spike208` löschen.
    - „Devices“: das iPad deaktivieren. Der Platz wird erst mit dem neuen Jahr der Mitgliedschaft frei (**[Annahme]**).
    - „Certificates“: „Apple Development“ widerrufen, wenn Sie es nur für diesen Test haben.
3. **Schlüsselbund:** das Zertifikat „Apple Development“ und seinen Schlüssel löschen, wenn Sie es widerrufen haben. Lassen Sie „Developer ID Application“ unberührt.
4. **Tailnet** (nur nach Schritt 4): beide Knoten in der Verwaltung entfernen und `/tmp/a38-relay-state` löschen. Dort liegt der Schlüssel des Knotens im Klartext.

## Entscheidungen für den Eigentümer

| Nr. | Frage | Optionen | Vorschlag |
|---|---|---|---|
| 1 | Welche Vorlage? | A, B, C | A |
| 2 | Welche Geste? | GS1, GS2, GS3 | GS3 |
| 3 | Braucht die Ablehnung Face ID? | R1 ja; R2 nein, zweiter Schlüssel | R2 |
| 4 | Wie kommt die App ins Tailnet? | K1 eigener Knoten; K2 App von Tailscale | K1, nach dem Test am Gerät |
| 5 | Trägt die Bindung die Laufzeit? | ja; nein (dann gilt auf dem Gerät nur die Laufzeit der Konfiguration) | ja |

## Offene Punkte

- Alle Punkte aus Schritt 3 und Schritt 4 der Anleitung.
- QR-Code für die Aufnahme. Der Prototyp nutzt eine Zeile Text.
- Mitteilungen (APNs) und die Frist für unterwegs (Bericht 81, Nr. 5 und 6).
- Anfragen mit vielen Zugangsdaten, eine Abweichung von einem Grant, sehr lange Kommandos und prod sind nicht gezeichnet.
- Große Schrift und VoiceOver sind nicht geprüft.
- Ein langes Argument bricht am Bindestrich um. Der Mensch kann den Umbruch für ein Leerzeichen halten (**[Annahme]**). Das Produkt sollte Argumente einzeln zeigen.
- Der Stub kennt den Absender nicht. Im Produkt nennt ihn `WhoIs`.
