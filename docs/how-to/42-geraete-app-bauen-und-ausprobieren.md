---
title: Geräte-App bauen und ausprobieren
description: "Die App für iPhone und iPad bauen, im Simulator bedienen, gegen Stub und echten Daemon testen, einen Test-Daemon neben dem installierten Dienst starten und die bekannten Schritte für ein echtes Gerät."
render_macros: true
tags:
  - Thema/Freigabe
---
# Geräte-App bauen und ausprobieren

Diese Anleitung baut die App für iPhone und iPad.
Danach bedienst du sie im Simulator gegen einen Stub mit erfundenen Daten.
Ein eigener Teil startet einen Test-Daemon neben deinem installierten Dienst.
Der letzte Teil nennt die Schritte für ein echtes Gerät. Sie sind nicht auf einem Gerät getestet.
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

### Gegen den echten Daemon testen

Dieser Task baut `a38` aus einem Checkout und lässt die App dagegen laufen:

```sh
A38_SOURCE=<Checkout mit a38 device> mise run device-app:test:daemon -- iphone
```

Bis zum Merge von [Pull Request 237](https://github.com/seletz/passierschein/pull/237) braucht der Task `A38_SOURCE`. Danach reicht das eigene Repo.
Der Daemon läuft mit dem Fake-Backend in einem temporären Ordner und in einem Test-Tailnet auf `127.0.0.1`.
Ein Programm spielt die Freigabe-App am Mac und den Agent. Kein Fenster und kein Touch ID erscheint.
Was die Tests belegen, steht in der [Referenz](../reference/86-geraete-app.md#tests-gegen-den-echten-daemon).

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

## Test-Daemon neben dem installierten Dienst starten

Für den Versuch mit einem echten Gerät brauchst du einen Daemon, der `a38 device` kennt.
Dieser zweite Daemon hat erfundene Zugangsdaten und einen eigenen Ordner.
Dein installierter Dienst läuft dabei weiter. Stoppe ihn nicht und starte ihn nicht neu.

| Teil | Installierter Dienst | Test-Daemon |
|---|---|---|
| Programm | `~/.local/bin/a38` | `~/a38-geraetetest/quelle/bin/a38` |
| Freigabe-App | `/Applications/Passierschein.app` | `~/a38-geraetetest/quelle/app/.build/bundle/Passierschein.app` |
| Konfiguration | `~/.config/a38/config.yaml` | `~/a38-geraetetest/config.yaml` |
| Sockets, Audit-Log, Knoten | `~/.local/state/a38/` | `~/a38-geraetetest/` |
| Signaturschlüssel des Daemons | Schlüsselbund | Datei `device-approval/signing-key` im Testordner |
| Backend | 1Password | Fake-Backend mit erfundenen Werten |

!!! warning "Jeder Befehl braucht `--config`"
    Ohne `--config` spricht `a38` mit deinem installierten Dienst.
    Nutze den ganzen Pfad des Programms und lass `--config` nie weg. Führe `a38 service` für den Test-Daemon nie aus.

### Bauen

1. Lege den Testordner an und hole einen Stand mit `a38 device`:

    ```sh
    mkdir -m 700 ~/a38-geraetetest
    git fetch origin
    git worktree add --detach ~/a38-geraetetest/quelle origin/feat/223-geraet-9-tui
    ```

2. Baue `a38` und die Freigabe-App:

    ```sh
    cd ~/a38-geraetetest/quelle
    mise trust && mise install
    mise run build
    mise run app:build
    ```

    Beide sind nur ad hoc signiert. Die installierte App passt nicht: Die Version 0.3.0 kennt die Aufnahme eines Geräts nicht.

### Konfiguration schreiben

```sh
cd ~/a38-geraetetest
mkdir beispielprojekt
cat > config.yaml <<'EOF'
version: 1
vaults:
  - {name: beispiel.app.k8s-dev, environment: dev, account: beispiel}
  - {name: beispiel.app.k8s-prod, environment: prod, account: beispiel}
projects:
  - name: beispielprojekt
    paths: ["~/a38-geraetetest/beispielprojekt"]
    vaults: [beispiel.app.k8s-dev, beispiel.app.k8s-prod]
environments:
  prod:
    delivery: [exec]
paths:
  socket_dir: ~/a38-geraetetest/run
  audit_file: ~/a38-geraetetest/audit.db
  worlds_dir: ~/a38-geraetetest/worlds
  device_dir: ~/a38-geraetetest/device-approval
backend:
  onepassword:
    accounts:
      - {name: beispiel, token_source: file, token_file: ~/a38-geraetetest/kein-token}
device_approval: {}
EOF
cat > fake.yaml <<'EOF'
vaults:
  - name: beispiel.app.k8s-dev
    items:
      - name: datenbank-dev
        fields:
          - {name: username, value: beispiel-wert-1}
          - {name: password, value: beispiel-wert-2}
  - name: beispiel.app.k8s-prod
    items:
      - name: datenbank-prod
        fields:
          - {name: password, value: beispiel-wert-3}
EOF
chmod 600 config.yaml fake.yaml
quelle/bin/a38 config validate --config config.yaml
```

Die vier Pfade unter `paths` trennen den Test-Daemon vom Dienst. Fehlt einer, nutzt `a38` den Ordner des Diensts.
Das Konto ist erfunden. Die Datei `kein-token` gibt es nicht, und das Fake-Backend liest sie nicht.

### Starten

Tritt zuerst dem Tailnet bei ([Schritt 4](#schritt-4-gerat-am-mac-aufnehmen-nicht-auf-einem-gerat-getestet)). Der Daemon braucht den Beitritt vor dem Start.
Starte ihn dann in einem eigenen Terminal:

```sh
cd ~/a38-geraetetest
quelle/bin/a38 serve --config config.yaml --backend fake --fake-file fake.yaml \
  --ui app --ui-app quelle/app/.build/bundle/Passierschein.app/Contents/MacOS/Passierschein
```

Das Log nennt `daemon started` und die Sockets unter `~/a38-geraetetest/run`. Steht dort ein anderer Ordner, beende den Daemon mit Strg-C.

### Eine Anfrage stellen

Schreibe die Anfragen eines Agents in zwei Dateien:

```sh
cd ~/a38-geraetetest
cat > anfrage-dev.jsonl <<'EOF'
{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"handaufruf","version":"1"}}}
{"jsonrpc":"2.0","method":"notifications/initialized"}
{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"request_credentials","arguments":{"references":["op://beispiel.app.k8s-dev/datenbank-dev/username","op://beispiel.app.k8s-dev/datenbank-dev/password"],"task":"Test der Geräte-App","reason":"Erste Freigabe auf dem Gerät"}}}
EOF
cat > anfrage-prod.jsonl <<'EOF'
{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"handaufruf","version":"1"}}}
{"jsonrpc":"2.0","method":"notifications/initialized"}
{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"run_with_credentials","arguments":{"command":"/usr/bin/true","args":[],"env":{"PGPASSWORD":"op://beispiel.app.k8s-prod/datenbank-prod/password"},"task":"Test der Geräte-App","reason":"Kommando für prod"}}}
EOF
```

Stelle eine Anfrage aus dem Projektordner:

```sh
cd ~/a38-geraetetest/beispielprojekt
(cat ../anfrage-dev.jsonl; sleep 130) | ../quelle/bin/a38 mcp --config ../config.yaml --session-name geraetetest
```

Die Anfrage wartet zwei Minuten. Auch der Mac zeigt sie: Lass das Fenster stehen und entscheide auf dem Gerät.
Nach der Freigabe zeigt das Terminal die erfundenen Werte, nach einer Ablehnung den Code `denied`. Strg-C beendet die Sitzung. Beende sie vor der nächsten Anfrage: Zwei Sitzungen mit demselben Namen lehnt der Daemon ab.

Prüfe, wo die Entscheidung fiel:

```sh
cd ~/a38-geraetetest
quelle/bin/a38 audit list --config config.yaml --type decision,denial --json
```

Das Feld `device` nennt `"decided_via":"device"` und den Namen des Geräts.

### Aufräumen

1. Entferne das Gerät ([Gerät wieder entfernen](#gerat-wieder-entfernen-nicht-auf-einem-gerat-getestet)). Das geht nur, solange der Test-Daemon läuft.
2. Beende den Daemon mit Strg-C.
3. Entferne den Knoten `a38-freigabe` in der Admin-Konsole des Tailnets.
4. Lösche den Ordner. Er enthält den privaten Schlüssel des Knotens:

    ```sh
    git -C ~/a38-geraetetest/quelle worktree list
    ```

    Wechsle in den Ordner deines Klons, den die Liste zuerst nennt:

    ```sh
    git worktree remove --force ~/a38-geraetetest/quelle
    rm -rf ~/a38-geraetetest
    ```

## App auf ein echtes Gerät bringen

!!! warning "Nicht auf einem Gerät getestet"
    Kein Schritt dieses Abschnitts lief auf einem echten Gerät, mit einem echten Tailnet, mit Signatur oder mit echtem Touch ID.
    Geprüft ist im Simulator: Aufnahme, Freigabe, Ablehnung und Entfernen gegen den echten Daemon, mit Fake-Backend und Test-Tailnet.
    Gebaut sind das Framework und die App für iOS nur ohne Signatur.

### Voraussetzungen und Grenzen

- Das Gerät braucht den Build mit eigenem Knoten. Der Mac fragt bei der Aufnahme immer nach einem Auth-Key, und ein Build ohne Knoten lehnt ihn ab.
- Das Gerät braucht den echten Daemon, denn der Stub nimmt nur Verbindungen vom selben Mac an. Nimm für den ersten Versuch den [Test-Daemon](#test-daemon-neben-dem-installierten-dienst-starten).
- Du brauchst ein Tailnet nur für die Freigabe. Seine Policy kennt `tag:a38-host` für den Daemon und einen eigenen Tag für das Gerät, zum Beispiel `tag:a38-geraet`. Sie erlaubt nur `tag:a38-geraet` → `tag:a38-host:8439`.
- Die Bundle-ID ist offen. Der Eigentümer legt sie fest.

### Schritt 1: Gerät und Konto vorbereiten (nicht getestet)

Das Gerät braucht iOS oder iPadOS 18.1 oder neuer und eingerichtetes Face ID oder Touch ID.

1. Verbinde das Gerät mit dem Mac und entsperre es. Schalte den Entwicklermodus des Geräts ein.
2. Öffne in Xcode „Settings“, „Accounts“. Dort steht das Konto der vorhandenen Developer ID ({{ ref("D116") }}).
3. Lies die UDID des Geräts. Sie steht in Klammern hinter dem Namen und der Version:

    ```sh
    xcrun xctrace list devices
    ```

    Nimm nicht die Kennung aus `xcrun devicectl list devices`: `xcodebuild` erwartet die UDID.

### Schritt 2: App bauen und signieren (nicht getestet)

!!! warning "Ändert das Apple-Konto"
    Mit `--provisioning` registriert Xcode das Gerät und legt eine App-ID und ein Profil an.
    Fehlt ein Zertifikat „Apple Development“, legt Xcode es mit einem neuen Schlüssel im Schlüsselbund an.
    Der Mac kann dabei nach dem Schlüsselbund fragen.

1. Baue TailscaleKit für iOS. Der Task braucht github.com und den Go-Modul-Proxy:

    ```sh
    mise run device-app:tailscalekit:device
    ```

    Dieser Task lief, das Framework aber noch auf keinem Gerät. Es ist nicht signiert.

2. Baue und signiere die App. Ersetze die Werte in spitzen Klammern:

    ```sh
    mise run device-app:build:device -- <Team-ID> <Bundle-ID> <UDID> --provisioning
    ```

    Der Build enthält immer den eigenen Knoten. Der Task signiert auch das Framework und prüft das Ergebnis.
    Lass `--provisioning` weg, wenn Gerät, App-ID und Profil schon bestehen. Dann ändert der Task das Konto nicht.
    Ohne die drei Werte baut und signiert der Task nichts.
    Schreibe Team-ID, Bundle-ID und UDID nicht in das Projekt und nicht in einen Commit.

### Schritt 3: App installieren und starten (nicht getestet)

```sh
xcrun devicectl device install app --device <UDID> \
  device-app/build/device/Build/Products/Release-iphoneos/DeviceApp.app
xcrun devicectl device process launch --device <UDID> <Bundle-ID>
```

### Schritt 4: Gerät am Mac aufnehmen (nicht auf einem Gerät getestet)

Den Ablauf beschreibt {{ ref("UC21") }}. Die Befehle gelten für den Test-Daemon.

1. Erzeuge in der Admin-Konsole des Tailnets zwei Auth-Keys für je eine Nutzung: einen mit `tag:a38-host` für den Daemon, einen mit `tag:a38-geraet` für das Gerät.

    Der Daemon lehnt ein Gerät mit `tag:a38-host`, `tag:agent` oder `tag:pa` ab.

2. Tritt dem Tailnet bei. Der Daemon muss dafür nicht laufen. Füge den ersten Auth-Key ein, wenn der Befehl danach fragt. Gib ihn nie als Argument an:

    ```sh
    cd ~/a38-geraetetest
    quelle/bin/a38 device join --config config.yaml
    ```

3. [Starte den Daemon](#starten). Läuft er schon, starte ihn neu. Prüfe dann den Knoten:

    ```sh
    quelle/bin/a38 device status --config config.yaml
    ```

    Der Zustand ist nach einigen Sekunden `joined`. Vorher ist er `starting`, und der Befehl endet mit 1.

4. Starte die Aufnahme. Der Befehl wartet bis zu ihrem Ende:

    ```sh
    quelle/bin/a38 device enrol --config config.yaml
    ```

5. Trage im Fenster „Enrol a device: step 1 of 3“ den zweiten Auth-Key ein. Klicke „Open with Touch ID“ und bestätige.

    Der Mac zeigt den QR-Code. Er gilt einmal, und die ganze Aufnahme dauert höchstens fünf Minuten. Er enthält den Auth-Key: Zeige und fotografiere ihn nicht.

6. Tippe in der App auf „Scan the QR code“ und scanne den Code. Die App zeigt „Compare with the Mac“ und den Fingerabdruck.
7. Vergleiche jede Gruppe des Fingerabdrucks auf beiden Bildschirmen. Klicke am Mac bei jeder Abweichung auf „Cancel (Esc)“.
8. Setze bei Gleichheit das Häkchen „The device shows the same fingerprint.“ Vergib einen Namen, klicke „Enrol with Touch ID“ und bestätige.

    Die App wechselt zu „No request waits“. Der Befehl nennt Name, Knoten-ID und Fingerabdruck.
    Er meldet auch: „It is valid only with the fake backend.“ Das ist richtig: Ein Daemon mit 1Password nimmt dieses Gerät nicht an ({{ ref("D109") }}). Nimm es dort später neu auf.

9. Widerrufe beide Auth-Keys, falls die Admin-Konsole sie noch zeigt.

Lehnt der Daemon die Aufnahme ab, beginne mit einem neuen Auth-Key für das Gerät neu. Das Gerät kann den alten verbraucht haben.

### Schritt 5: Auf dem Gerät prüfen (nicht getestet)

[Stelle Anfragen](#eine-anfrage-stellen) an den Test-Daemon und öffne die App.

| Handlung | Erwartung |
|---|---|
| Eine Anfrage freigeben | Face ID oder Touch ID erscheint bei jeder Freigabe. |
| Mehrmals einen fremden Finger oder ein fremdes Gesicht zeigen | Der Dialog bietet keinen Gerätecode an. Nichts ist freigegeben. |
| Eine Anfrage ablehnen | Kein Dialog erscheint. |
| Das Gerät sperren und später die App öffnen | Die App erreicht den Daemon wieder. |
| Zuletzt: Face ID oder Touch ID in den Einstellungen ändern, dann freigeben | Die Freigabe scheitert. Das Gerät braucht eine neue Aufnahme. |

Die App sendet noch kein Gerätetoken. Eine Mitteilung kommt deshalb nicht an. Öffne die App selbst.

### Gerät wieder entfernen (nicht auf einem Gerät getestet)

1. Entferne das Gerät am Mac ({{ ref("UC24") }}):

    ```sh
    quelle/bin/a38 device remove <Name> --config config.yaml
    ```

    Der Befehl braucht den laufenden Daemon und nennt die Zahl der beendeten Grants. Die App zeigt „This device is not accepted“.

2. Entferne den Knoten der App, `a38-device`, in der Admin-Konsole des Tailnets.
3. Tippe in der App auf „Remove the enrolment“ und lösche danach die App.
4. Räume bei Bedarf das Apple-Konto auf. Die Einträge nennt der [Bericht zum Prototyp](../explanation/spikes/83-prototyp-der-geraete-app.md#aufraumen).

Die Verteilung Ad-hoc und die Signatur in der CI sind noch nicht gebaut ([Signatur und Verteilung](../reference/86-geraete-app.md#signatur-und-verteilung)).
