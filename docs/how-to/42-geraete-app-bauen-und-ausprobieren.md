---
title: Geräte-App bauen und ausprobieren
description: "Die App für iPhone und iPad bauen, im Simulator gegen den Stub bedienen, die Tests ausführen und die bekannten Schritte für ein echtes Gerät."
render_macros: true
tags:
  - Thema/Freigabe
---
# Geräte-App bauen und ausprobieren

Diese Anleitung baut die App für iPhone und iPad.
Danach bedienst du sie im Simulator gegen einen Stub mit erfundenen Daten.
Der letzte Teil nennt die Schritte für ein echtes Gerät. Sie sind nicht getestet.
Aufbau, Schlüssel und Format stehen in der Referenz [Geräte-App](../reference/86-geraete-app.md).

## Voraussetzungen

- macOS mit Xcode und einem iOS-Simulator.
- `mise install` ist gelaufen.
- Alle Befehle laufen im Wurzelordner des Repos.

Der Simulator braucht kein Apple-Konto, keine Signatur und kein Tailnet.

## App bauen

```sh
mise run device-app:build
```

Der Task baut die App und ihre Tests für den Simulator.
Die App liegt danach unter `device-app/build/direct/Build/Products/Debug-iphonesimulator/DeviceApp.app`.

## App im Simulator gegen den Stub bedienen

1. Lege einen Simulator an und starte ihn:

    ```sh
    xcrun simctl create a38-device-app-iphone "iPhone 18 Pro"
    xcrun simctl bootstatus a38-device-app-iphone -b
    open -a Simulator
    ```

    Die Tests benutzen denselben Namen. Gibt es den Simulator schon, entfällt die erste Zeile.
    Für ein iPad nimm `a38-device-app-ipad` und `"iPad Pro 11-inch (M5)"`.

2. Installiere die App und starte sie:

    ```sh
    xcrun simctl install a38-device-app-iphone \
      device-app/build/direct/Build/Products/Debug-iphonesimulator/DeviceApp.app
    xcrun simctl launch a38-device-app-iphone invalid.example.passierschein.device -reset YES
    ```

    `-reset YES` löscht eine frühere Aufnahme. Die App zeigt „Enrol this device“.

3. Starte den Stub in einem zweiten Terminal:

    ```sh
    cd device-app/teststub
    go run .
    ```

    Er lauscht nur auf `127.0.0.1:8790` und schreibt beim Start nichts.

4. Starte ein Szenario. Der Befehl legt die Zeile der Aufnahme in die Zwischenablage des Simulators:

    ```sh
    curl -fs -X POST http://127.0.0.1:8790/scenarios/credentials |
      plutil -extract line raw -o - - |
      xcrun simctl pbcopy a38-device-app-iphone
    ```

    Die Zeile gilt fünf Minuten und einmal.

5. Halte in der App das Feld „Enrolment line“ gedrückt. Wähle „Paste“ und tippe auf „Enrol“.

    Der Stub bestätigt das Gerät selbst. Am echten Mac vergleicht der Mensch hier den Fingerabdruck.

6. Die Karte erscheint. Wähle ein Zugangsdatum und halte „Hold to approve 1“ eine Sekunde lang. „Deny“ lehnt sofort ab.

    Die Anfrage wartet beim Stub zehn Minuten, beim echten Daemon zwei. Im Simulator erscheint kein Dialog für Face ID oder Touch ID.

7. Lies die Entscheidung beim Stub:

    ```sh
    curl -s http://127.0.0.1:8790/running/1/log
    ```

    Das Log nennt `enrolled` und danach `decision` mit `approve` oder `deny`.
    Die Zahl im Pfad zählt die Szenarien seit dem Start des Stubs.

Für das nächste Szenario beginne bei Schritt 2 mit dem Befehl `launch` und der Option `--terminate-running-process` direkt nach `launch`.

| Szenario | Inhalt |
|---|---|
| `credentials` | Zugangsdaten für dev |
| `two` | zwei Anfragen nacheinander |
| `short` | Anfrage mit einer Frist von 30 Sekunden |
| `command` | Kommando für test mit langen Argumenten |
| `prod` | Kommando für prod, ohne Auswahl der Laufzeit |
| `deviation` | Abweichung von einem aktiven Grant |
| `idle` | keine Anfrage |

Zwei weitere Aufrufe zeigen Störungen:

```sh
curl -X POST http://127.0.0.1:8790/running/1/forget
curl -X POST http://127.0.0.1:8790/running/1/stop
```

Nach `forget` kennt der Stub das Gerät nicht mehr. Nach `stop` antwortet er nicht mehr.

### Aufräumen

Beende den Stub mit Strg-C. Lösche den Simulator:

```sh
xcrun simctl shutdown a38-device-app-iphone
xcrun simctl delete a38-device-app-iphone
```

## Einen Zustand ohne Stub zeigen

```sh
xcrun simctl launch --terminate-running-process a38-device-app-iphone \
  invalid.example.passierschein.device -demo once
```

Die App verbindet sich dabei mit nichts.
Die Namen der Zustände stehen in `device-app/App/TestSwitches.swift` unter `demoNames`.

Bilder aller Zustände legt dieser Task in einen Ordner:

```sh
mise run device-app:shots -- iphone light /tmp/a38-bilder
```

## Tests ausführen

```sh
mise run device-app:check
mise run device-app:test
```

`device-app:test` startet Stub und Simulatoren selbst. Beende vorher deinen eigenen Stub, denn beide nutzen Port 8790.
Einen Teil startest du mit `mise run device-app:test -- unit`, `iphone` oder `ipad`.

## App mit eigenem Knoten bauen und testen

1. Baue TailscaleKit für den Simulator. Der Task braucht github.com und den Go-Modul-Proxy:

    ```sh
    mise run device-app:tailscalekit
    ```

2. Baue die App mit dem Framework:

    ```sh
    mise run device-app:build -- node
    ```

3. Führe die Tests in einem Test-Tailnet auf `127.0.0.1` aus:

    ```sh
    mise run device-app:test:node -- iphone
    mise run device-app:test:node -- ipad
    ```

Ein echtes Tailnet ist nicht beteiligt. Im Simulator lehnt die App jeden anderen Kontrollserver ab.

## App für iOS ohne Signatur bauen

Dieser Bau findet Fehler im Code für das Gerät. Er braucht kein Apple-Konto, kein Zertifikat und kein Gerät.

```sh
mise run device-app:build:ios
mise run device-app:tailscalekit:device
mise run device-app:build:ios -- node
```

Der erste Befehl baut die App ohne Knoten, der dritte mit Knoten.
Das Ergebnis ist nicht signiert und läuft auf keinem Gerät.
Was der Bau belegt, steht in der [Referenz](../reference/86-geraete-app.md#bau-fur-ios-ohne-signatur).

## App auf ein echtes Gerät bringen

!!! warning "Nicht getestet"
    Kein Schritt dieses Abschnitts lief mit dieser App auf einem echten Gerät.
    Die Schritte stammen aus dem [Bericht zum Prototyp](../explanation/spikes/83-prototyp-der-geraete-app.md), aus dem Design und aus dem Code.
    Gebaut sind nur das Framework und die App ohne Signatur. Für Signatur und Installation gibt es keinen mise-Task.

### Was noch fehlt

- Der Stub nimmt nur Verbindungen vom selben Mac an. Das Gerät braucht deshalb den echten Daemon.
- Der Teil des Daemons kommt mit [Issue 223](https://github.com/seletz/passierschein/issues/223). Die Befehle `a38 device …` fehlen auf diesem Stand.
- Der Mac fragt bei der Aufnahme immer nach einem Auth-Key. Die App braucht deshalb den eigenen Knoten. Ein Build ohne Knoten lehnt die Aufnahme ab.
- Die Bundle-ID ist offen. Der Eigentümer legt sie fest.

### Schritt 1: Gerät und Konto vorbereiten (nicht getestet)

Das Gerät braucht iOS oder iPadOS 18.1 oder neuer und eingerichtetes Face ID oder Touch ID.

1. Verbinde das Gerät mit dem Mac und entsperre es. Schalte den Entwicklermodus des Geräts ein.
2. Öffne in Xcode „Settings“, „Accounts“. Dort steht das Konto der vorhandenen Developer ID ({{ ref("D116") }}).
3. Lies die Kennung des Geräts:

    ```sh
    xcrun devicectl list devices
    ```

### Schritt 2: App bauen und signieren (nicht getestet)

!!! warning "Ändert das Apple-Konto"
    Xcode registriert das Gerät und legt eine App-ID und ein Profil an.
    Fehlt ein Zertifikat „Apple Development“, legt Xcode es mit einem neuen Schlüssel im Schlüsselbund an.
    Der Mac kann dabei nach dem Schlüsselbund fragen.

1. Baue TailscaleKit für iOS. Der Task braucht github.com und den Go-Modul-Proxy:

    ```sh
    mise run device-app:tailscalekit:device
    ```

    Das Framework liegt danach in `device-app/build/tailscalekit-device`. Es ist nicht signiert.
    Der Task braucht kein Apple-Konto, kein Zertifikat und kein Gerät. Das Framework lief noch auf keinem Gerät.

2. Baue die App. Ersetze die Werte in spitzen Klammern:

    ```sh
    xcodebuild build -project device-app/DeviceApp.xcodeproj -scheme DeviceApp \
      -destination "id=<Kennung des Geräts>" -derivedDataPath device-app/build/device \
      DEVELOPMENT_TEAM=<Team-ID> A38_BUNDLE_ID=<Bundle-ID> \
      A38_TAILSCALEKIT_DIR="$PWD/device-app/build/tailscalekit-device" \
      -allowProvisioningUpdates
    ```

    Xcode signiert dabei auch das Framework.
    Schreibe Team-ID, Bundle-ID und Kennung nicht in das Projekt und nicht in einen Commit.

### Schritt 3: App installieren und starten (nicht getestet)

```sh
xcrun devicectl device install app --device <Kennung des Geräts> \
  device-app/build/device/Build/Products/Debug-iphoneos/DeviceApp.app
xcrun devicectl device process launch --device <Kennung des Geräts> <Bundle-ID>
```

### Schritt 4: Gerät am Mac aufnehmen (nicht getestet)

Den Ablauf beschreibt {{ ref("UC21") }}.

1. Trage `device_approval: {}` in die Konfiguration des Daemons ein.
2. Erzeuge im Tailnet der Freigabe zwei Auth-Keys für je eine Nutzung: einen für den Daemon, einen für das Gerät.
3. Tritt dem Tailnet bei. Füge den ersten Auth-Key ein, wenn der Befehl danach fragt. Gib ihn nie als Argument an:

    ```sh
    a38 device join
    ```

4. Starte den Daemon neu. Prüfe den Knoten mit `a38 device status`.
5. Starte die Aufnahme:

    ```sh
    a38 device enrol
    ```

6. Gib am Mac den zweiten Auth-Key ein und bestätige mit Touch ID. Der QR-Code gilt fünf Minuten. Er enthält den Auth-Key: Zeige und fotografiere ihn nicht.
7. Tippe in der App auf „Scan the QR code“ und scanne den Code.
8. Vergleiche den Fingerabdruck auf beiden Bildschirmen. Bestätige am Mac nur bei Gleichheit. Vergib einen Namen und bestätige mit Touch ID.

### Schritt 5: Auf dem Gerät prüfen (nicht getestet)

| Handlung | Erwartung |
|---|---|
| Eine Anfrage freigeben | Face ID oder Touch ID erscheint bei jeder Freigabe. |
| Mehrmals einen fremden Finger oder ein fremdes Gesicht zeigen | Der Dialog bietet keinen Gerätecode an. Nichts ist freigegeben. |
| Eine Anfrage ablehnen | Kein Dialog erscheint. |
| Das Gerät sperren und später die App öffnen | Die App erreicht den Daemon wieder. |
| Zuletzt: Face ID oder Touch ID in den Einstellungen ändern, dann freigeben | Die Freigabe scheitert. Das Gerät braucht eine neue Aufnahme. |

Die App sendet noch kein Gerätetoken. Eine Mitteilung kommt deshalb nicht an. Öffne die App selbst.

### Gerät wieder entfernen (nicht getestet)

1. Entferne das Gerät am Mac mit `a38 device remove <name>` ({{ ref("UC24") }}).
2. Entferne den Knoten der App in der Verwaltung des Tailnets.
3. Lösche die App auf dem Gerät.
4. Räume bei Bedarf das Apple-Konto auf. Die Einträge nennt der [Bericht zum Prototyp](../explanation/spikes/83-prototyp-der-geraete-app.md#aufraumen).

Die Verteilung Ad-hoc und die Signatur in der CI sind noch nicht gebaut ([Signatur und Verteilung](../reference/86-geraete-app.md#signatur-und-verteilung)).
