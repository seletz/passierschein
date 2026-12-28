---
title: Geräte-App
description: "Die App für iPhone und iPad: Aufbau, Schlüssel, Transport, Tests im Simulator, Nachrichtenformat, CI und Signatur."
render_macros: true
tags:
  - Thema/Freigabe
---
# Geräte-App

Die Geräte-App zeigt eine Anfrage auf einem eigenen iPhone oder iPad.
Der Mensch gibt sie dort frei oder lehnt sie ab.
Die App liegt im Ordner `device-app/` des Repos.
Die Anleitung [Geräte-App bauen und ausprobieren](../how-to/42-geraete-app-bauen-und-ausprobieren.md) nennt die Befehle.
Das Design steht im [Pull Request 214](https://github.com/seletz/passierschein/pull/214).
Die Messungen des Prototyps stehen im [Bericht zum Prototyp](../explanation/spikes/83-prototyp-der-geraete-app.md).

!!! warning "Nur im Simulator geprüft"
    Kein Test lief auf einem echten Gerät.
    Face ID, Touch ID, die Secure Enclave und der QR-Scanner sind nicht geprüft.
    Gegen den echten Daemon lief die App nur im Simulator, mit Fake-Backend und Test-Tailnet ([Tests gegen den echten Daemon](#tests-gegen-den-echten-daemon)).

## Aufbau

| Ordner | Inhalt |
|---|---|
| `Core/` | Nachrichten, Prüfung der Signaturen, Ablauf, Regeln der Karte, Texte |
| `App/` | Ansichten, Schlüssel, Transport, QR-Scanner, Testschalter |
| `Icon/` | Programm für das [App-Icon](#app-icon) |
| `UnitTests/` | Tests von `Core/` mit Prüfwerten aus Go (`vectors.json`) |
| `UITests/` | Tests der App im Simulator gegen den Stub, Prüfung der Barrierefreiheit |
| `teststub/` | Steuerbarer Daemon-Stub auf `127.0.0.1`. Er folgt dem Protokoll des Daemons und ist unabhängig vom Prototyp. `realdaemon/` startet für die Tests ein echtes `a38`. |
| `scripts/` | Skripte der Tasks `device-app:*` |

## Schlüssel

| Schlüssel | Zweck | Bedingung auf dem Gerät |
|---|---|---|
| Freigabe | signiert eine Freigabe | Secure Enclave, `biometryCurrentSet`, kein Code als Ersatz |
| einfach | holt eine Anfrage, signiert eine Ablehnung | Secure Enclave, ohne Biometrie |

Der Fingerabdruck des Geräts deckt beide Schlüssel ab.

Ein Softwareschlüssel steht nur in `App/SoftwareKeys.swift`.
Die ganze Datei steht unter `#if targetEnvironment(simulator)`.
Der Task `device-app:check` prüft das und übersetzt den Code der Secure Enclave mit dem SDK des Simulators.

### Bau für iOS ohne Signatur

`device-app:build:ios` baut die App in der Release-Konfiguration für iOS-Geräte, ohne Signatur.

| Build | Größe der App | Dauer (2026-12-19) |
|---|---|---|
| ohne Knoten | 1,5 MB | 9 s |
| mit Knoten | 24 MB | 7 s |

- **Belegt:** Der Code für das Gerät übersetzt und bindet mit dem SDK für iOS. Die App enthält die Schlüssel der Secure Enclave, keinen Softwareschlüssel und keine Testschalter. TailscaleKit passt zur App.
- **Nicht belegt:** Signatur, Profil, Installation und Start. Das Verhalten von Secure Enclave, Face ID, Touch ID, Kamera und Knoten auf einem Gerät ist offen. Die Größe nach der Signatur kann abweichen.

### Ad-hoc-Build

`device-app:adhoc` baut ein Archiv und eine signierte `.ipa` für die eigenen Geräte. Das ist der vorläufige Weg für die ersten Tests; der Signier-Job der CI steht noch aus ({{ ref("G88") }}). Die Schritte stehen in der [Anleitung](../how-to/42-geraete-app-bauen-und-ausprobieren.md#app-auf-ein-echtes-gerat-bringen).

| Teil | Wert |
|---|---|
| Werte | `A38_TEAM`, `A38_BUNDLE_ID`, `A38_PROFILE` in `device-app/Config/Local.xcconfig`; Git ignoriert die Datei |
| Profil | das neueste mit diesem Namen; geprüft sind Ablauf, Team, Bundle-ID und die Art „Ad Hoc“ |
| Zertifikat | das erste aus dem Profil, dessen Schlüssel im Schlüsselbund liegt |
| Knoten | immer der eigene (Annahme, zu bestätigen durch Stefan) |
| Build-Nummer | Zahl der Commits des gebauten Stands; bei offenen Änderungen warnt der Task |
| Ergebnis | `device-app/build/adhoc/passierschein-<Nummer>.ipa` |
| Ältere Ergebnisse | Nach einem erfolgreichen Bau entfernt der Task seine älteren `.ipa` und Archive. Es bleibt nur die neueste `.ipa`. |
| `-- unsigned` | nur das Archiv, ohne Konto, Zertifikat und lokale Werte; eine `.ipa` bleibt liegen |

- Der Task prüft die fertige `.ipa`: Schlüssel der Secure Enclave, eigener Knoten, kein Softwareschlüssel, keine Testschalter. App und TailscaleKit tragen die Signatur des Teams, und das Profil liegt bei. Scheitert eine Prüfung, entsteht keine `.ipa`.
- Er lädt nichts hoch, ändert das Apple-Konto nicht und installiert nichts. Er läuft nicht in der CI.
- `device-app:repo` scheitert, wenn die Projektdatei ein Team, ein Profil oder eine echte Bundle-ID nennt oder Git eine Datei des Kontos enthält. Gibt es die lokale Datei, sucht der Task ihr Team und ihre Bundle-ID auch in den Dateien der Geräte-App und in den Commits des Branches. Er ist Teil von `device-app:check`.

**Belegt (2026-12-27):** Das Archiv ohne Signatur baut in 38 s und hat 27 MB. Die übrigen Schritte prüft `adhoc_test.py` mit Ersatzprogrammen für `xcodebuild`, `security` und `codesign`.
Mit echter Signatur lief der Task beim Eigentümer am 2026-12-27. Installation und Start liefen auf einem iPad Air (4. Generation), am 2026-12-28 auch mit dem App-Icon.
**Nicht belegt:** Aufnahme, Kamera, Secure Enclave, Biometrie und echtes Tailnet auf dem Gerät.

### Entwicklungs-Build für ein Gerät

`device-app:build:device` baut und signiert die App für ein Gerät.
Team-ID, Bundle-ID und UDID sind Parameter. Ohne sie endet der Task mit Exit-Code 2 und signiert nichts.
Der Build enthält immer den eigenen Knoten (Annahme, zu bestätigen durch Stefan).
Nur mit `--provisioning` darf Xcode das Apple-Konto ändern.
Der Task installiert nichts und läuft nicht in der CI. Er lief noch nie mit einer Signatur; geprüft sind nur die Parameter.

## Transport

Das Protokoll `Transport` trennt den Ablauf vom Netz.

| Transport | Einsatz |
|---|---|
| `NodeTransport` | eigener Knoten im Tailnet mit TailscaleKit, ohne die Tailscale-App; Build `device-app:build -- node` |
| `DirectTransport` | `URLSession` über das Netz des Geräts; Build `device-app:build` |

Beide Wege haben eigene Tests.
Der Standard ist heute der Build ohne eigenen Knoten. Das Design nennt den eigenen Knoten als Annahme ({{ ref("D104") }}). Die Wahl des Eigentümers ist offen.
Der Build mit Knoten nutzt den Knoten, wenn die Zeile der Aufnahme `auth_key` enthält.
Der Build ohne Knoten meldet bei so einer Zeile: „This build has no own node for the tailnet.“
Der Mac fragt bei der Aufnahme immer nach einem Auth-Key. Mit dem echten Daemon gelingt die Aufnahme deshalb nur im Build mit Knoten.

### Build mit eigenem Knoten

TailscaleKit entsteht aus einem festen Commit von libtailscale:

| Task | Plattform | Ordner unter `device-app/build/` |
|---|---|---|
| `device-app:tailscalekit` | Simulator | `tailscalekit` |
| `device-app:tailscalekit:device` | iOS-Gerät | `tailscalekit-device` |

Beide Frameworks sind 23 MB groß und nicht mit einer Identität signiert.
Sie enthalten die Adresse des Log-Servers von Tailscale nicht. Der Task prüft Adresse, Plattform und Signatur.
Der Bau für iOS dauert mit leerem Go-Cache 19 s, mit vollem 8 s (gemessen am 2026-12-19, ohne Herunterladen der Quellen).
Das Framework für iOS lief noch auf keinem Gerät.
`device-app:build -- node` baut die App damit. `device-app:test:node` führt die Tests in einem Test-Tailnet auf `127.0.0.1` aus.
Die Schritte stehen in der Anleitung [Geräte-App bauen und ausprobieren](../how-to/42-geraete-app-bauen-und-ausprobieren.md#app-mit-eigenem-knoten-bauen-und-testen).

Die Tests prüfen Aufnahme, Freigabe nach einem Neustart des Knotens, Ablehnung und einen Daemon ohne Antwort.
Im Simulator lehnt die App jeden anderen Kontrollserver ab.
Zwei Läufe desselben Tasks auf demselben Mac liefern dieselbe Prüfsumme der Programmdatei.
Ein Vergleich zwischen zwei Rechnern fehlt.
Kontrollserver und Gegenstelle stammen aus `spikes/geraete-app/tailnet`.

### Tests gegen den echten Daemon

`device-app:test:daemon` baut `a38` aus `A38_SOURCE` und lässt die App im Simulator dagegen laufen.
Geprüft ist der Stand `634b22e` aus [Pull Request 237](https://github.com/seletz/passierschein/pull/237) am 2026-12-26.

| Teil | Im Test |
|---|---|
| Daemon | echtes `a38 serve` mit Fake-Backend, Dateien nur in einem temporären Ordner |
| Beitritt, Aufnahme, Entfernen | echte Befehle `a38 device join`, `enrol` und `remove` |
| Agent | echtes `a38 mcp` mit `request_credentials` und `run_with_credentials` |
| App | Build mit eigenem Knoten, Softwareschlüssel des Simulators |
| Tailnet | Kontrollserver und DERP-Server auf `127.0.0.1` |
| Freigabe-App am Mac | ein Programm ohne Fenster und ohne Touch ID |

`a38` hat keinen Schalter für einen anderen Kontrollserver. Der Task ergänzt dafür beim Bauen eine Datei mit einem Overlay des Go-Compilers. Der Quelltext bleibt unverändert, und die Datei erlaubt nur `127.0.0.1`.

| Test in `DaemonTests` | Belegt |
|---|---|
| `testEnrolment` | Beide Seiten zeigen denselben Fingerabdruck. Das Gerät wartet auf die Bestätigung. Ein benutzter Code wird abgelehnt. |
| `testApproveCredentialsThenRemoveTheDevice` | Der Agent erhält die Werte. Das Audit-Log nennt das Gerät. Das Entfernen beendet den Grant und wirkt sofort. |
| `testDeny` | Der Agent erhält `denied`. |
| `testCommandsOfEachEnvironment` | Kommandos für test, prod und ein gemischtes Bündel laufen nach der Freigabe. |
| `testDeviation` | Eine Anfrage über den Grant hinaus zeigt den Grant. |
| `testTheMacDecidesAndRestarts` | Entscheidet der Mac, verschwindet die Karte. Nach einem Neustart des Daemons bleibt das Gerät aufgenommen. |
| `testTheBackgroundTheLongLookAndTheDeadline` | Freigabe nach dem Hintergrund und nach 36 s. Der Agent erhält nur den ausgewählten Wert. Nach der Frist verschwindet die Karte. |

Nicht belegt sind echtes Tailnet, Netzwechsel, Secure Enclave, Biometrie, Kamera, die echte Freigabe-App am Mac und das 1Password-Backend.

## Anzeige und Bedienung

- Eine Karte zeigt zuerst die geprüften Fakten, dann die Angaben des Agents mit „NOT verified“.
- Ein Gerät gibt jede Umgebung frei. Banner, Frage von VoiceOver und Systemdialog nennen die Umgebung. Bei „TEST“ und „PROD“ steht sie auch fest über den Knöpfen.
- Ohne angebotene Laufzeit zeigt die Karte „Only this command, one time“ und keine Auswahl. Das gilt für prod. Der Daemon erzwingt die Regeln der Umgebung ({{ ref("D136") }}).
- Die Frist kommt aus der Anfrage. Die App hat keine eigene Frist.
- Jedes Zugangsdatum zeigt seine Umgebung, wenn der Daemon sie nennt. Bei mehreren Umgebungen bestimmt die kritischste die Farbe.
- Geht die Anfrage über einen Grant hinaus, zeigt die Karte den aktiven Grant und „NEW ITEM“ oder „NEW VAULT“.
- Kein Zugangsdatum ist vorausgewählt.
- Halten für eine Sekunde gibt frei. Ein Halten, das in den ersten 1,5 s beginnt, zählt nicht.
- „Deny“ wirkt sofort.
- Mit VoiceOver öffnet ein Doppeltipp eine Rückfrage. Die Antwort ist der zweite Schritt.
- Namen und Argumente brechen an jedem Zeichen um, ohne Trennstrich und ohne Kürzung.
- Die Fußzeile wächst ab einer festen Schriftgröße nicht weiter, damit die Fakten Platz behalten.

## App-Icon

Das App-Icon zeigt den Reisepass des [Icons am Mac](85-freigabe-app.md#app-icon) mit eigenem Hintergrund ({{ ref("D142") }}).
`mise run device-app:icon` zeichnet es aus derselben Quelle, `app/Icon/render-icon.swift`.
`device-app/Icon/main.swift` ersetzt nur den Hintergrund: Er füllt das ganze Quadrat und hat keinen Schatten, denn iOS rundet die Ecken selbst.

Der Asset-Katalog `device-app/App/Assets.xcassets` enthält drei Bilder mit 1024 × 1024 Pixeln ohne Alphakanal:

| Datei | Variante | Hintergrund |
|---|---|---|
| `light.png` | hell | sandfarben wie am Mac |
| `dark.png` | dunkel | dunkelbraun |
| `tinted.png` | getönt, in Graustufen | schwarz |

Die dunkle und die getönte Variante zeigt iOS nur, wenn der Benutzer sie für den Home-Bildschirm einstellt.

`device-app:check` zeichnet die Bilder neu und vergleicht sie mit den Dateien.
Die Prüfung erlaubt kleine Unterschiede an Kanten, weil macOS-Versionen sie verschieden zeichnen können.
Jeder Bau prüft, dass die `Info.plist` das Icon nennt und `Assets.car` alle drei Varianten für iPhone und iPad enthält.

## Nachrichtenformat

Der Daemon legt das Format fest.
Die Seite „Protokoll des Geräts“ beschreibt es. Sie kommt mit Issue 223 (`docs/reference/87-protokoll-des-geraets.md`).
Namen von Feldern, Pfaden, Kennungen und Codes stehen in der App nur in `Core/Wire.swift`.

- Jeder Abruf signiert eine neue Zufallszahl des Daemons. Lehnt der Daemon den Abruf ab, versucht die App es einmal mit einer neuen Zahl.
- Die App fragt alle 2 s nach, solange sie sichtbar ist.
- Ein einzelner verlorener Abruf ändert die Seite nicht. Erst der zweite in Folge zeigt „The Mac is not reachable“. Ein Abruf wartet höchstens 10 s auf Daten. Eine neue Verbindung über den eigenen Knoten bricht nach 5 s ab. „No request waits“ kann deshalb rund 20 s zu lange stehen.
- Eine sichtbare Anfrage verschwindet schon beim ersten verlorenen Abruf.
- Die Seiten ohne Anfrage zeigen unten eine Diagnose: Alter und Dauer der letzten Antwort sowie Alter, Dauer, Art und Code des letzten Fehlers. Sie nennt keine Adresse, keinen Namen und keinen Schlüssel.
- Für eine Freigabe nimmt sie die neueste Antwort, die mindestens 1,5 s alt ist. Hash und Einmalwert stammen aus derselben Antwort.
- Ändern sich Fakten, Angaben oder Frist, baut die App die Karte neu. Auswahl und Halten beginnen von vorn.
- Nach `204` zeigt die App „No longer waits“. „Already decided“ und „Expired“ zeigt sie nach dem passenden Code auf eine Entscheidung. „Expired“ zeigt sie auch, wenn ihre eigene Uhr die Frist erreicht.
- Sind `issued_at` und `expires_at` gleich, gilt die Anfrage als abgelaufen. Das sendet nur ein Daemon ohne die Korrektur aus Pull Request 227.
- Der bestehende Grant kann vor der Anfrage enden. Das ist kein Fehler.
- `project`, `environment` und `session_id` dürfen nicht leer sein. Fehlt ein Pflichtfeld, zeigt die App keine Fakten.
- Bei einem gemischten Bündel ist `facts.environment` die strengste Umgebung. Die App nennt jede Umgebung, die strengste zuerst.
- `rejected` nennt keinen Grund. Verweigert der Daemon schon die Zufallszahl, wartet ein neues Gerät auf die Bestätigung. Ein bestätigtes Gerät zeigt „This device is not accepted“ und nennt die Entfernung als wahrscheinlichen Grund.
- Gibt der Daemon eine Zufallszahl, lehnt er aber zwei signierte Abrufe ab, zeigt die App „The signature is not accepted“. Beide Antworten sind nicht signiert. Die App löscht deshalb nichts.
- Bei der Aufnahme ergeben ein falscher Code und ein geschlossenes Fenster dieselbe Antwort `rejected`. Die App nennt deshalb alle möglichen Gründe in einem Satz.
- Nach `rejected` beendet der Daemon die Verbindung. Die App öffnet für die nächste Nachricht eine neue.
- Ein unbekanntes Feld der Anfrage ist ein Fehler. Die App zeigt dann keine Fakten.

## Mitteilung

Der Daemon sendet den Schlüssel des Textes, die Zahl und den Namen ({{ ref("D111") }}, {{ ref("D135") }}).
Die Sätze stehen deutsch und englisch in `App/Localizable.xcstrings`. iOS setzt Zahl und Namen ein.

| Schlüssel | Englisch | Deutsch |
|---|---|---|
| `REQUEST_WAITS` | „A request waits.“, darunter der Name | „Eine Anfrage wartet.“, darunter der Name |
| `REQUESTS_WAIT` | „2 requests wait.“, darunter der Name | „2 Anfragen warten.“, darunter der Name |

- Die App liest nichts aus der Mitteilung. Zahl und Name sind nicht signiert.
- Ein Tippen öffnet die App. Sie schließt das Ergebnis der letzten Anfrage und fragt den Daemon.
- „Result not known“ bleibt stehen, bis der Mensch es schließt.
- Eine offene App zeigt keine Mitteilung. Sie holt die Anfrage selbst ab.

Ein Unit-Test vergleicht die Schlüssel mit der Seite „Protokoll des Geräts“. Er wird übersprungen, solange die Seite auf dem Branch fehlt.
Die App meldet sich noch nicht für Mitteilungen an. Sie fragt nicht nach der Erlaubnis und sendet kein `push_token`.

## CI

Der Workflow `device-app.yml` läuft bei Änderungen in `device-app/**`, an der Quelle des Icons `app/Icon/render-icon.swift`, an der Seite „Protokoll des Geräts“ und von Hand.
Er führt `device-app:check` und `device-app:test` auf dem Runner `xcode-27` aus.
Unit-Tests, iPhone und iPad haben je einen eigenen Job.
Läuft die Steuerung des Simulators in ein Zeitlimit, wiederholt `device-app:test` nur diesen Test einmal und meldet das. Eine verletzte Erwartung wiederholt es nie.
Er hat kein Secret, signiert nichts und lädt nichts hoch.
Die Tests mit eigenem Knoten laufen nur lokal. Sie brauchen einen Bau von TailscaleKit aus dem Quelltext.
Einzelheiten stehen unter [CI](55-ci.md).

## Signatur und Verteilung

Entschieden vom Eigentümer am 2026-12-18, bis auf den lokalen Ad-hoc-Build noch nicht umgesetzt:

1. Der erste Test auf dem Gerät läuft über Xcode. Seit dem 2026-12-27 nutzt der Eigentümer für die ersten Tests vorläufig den lokalen [Ad-hoc-Build](#ad-hoc-build).
2. Danach folgt die Verteilung Ad-hoc. TestFlight folgt, wenn die App veröffentlicht wird.
3. Das Apple-Konto ist das Konto der vorhandenen Developer ID.
4. Die CI signiert die App ({{ ref("D117") }}). Nur ein geschützter Job erhält die Geheimnisse ({{ ref("D137") }}). Der Job steht noch aus. Laufen die ersten Tests, kommt der volle Build von dort. Der Workflow für Pull Requests bleibt ohne Geheimnis.

Offen ist die Bundle-ID. Der Platzhalter ist `invalid.example.passierschein.device`.
