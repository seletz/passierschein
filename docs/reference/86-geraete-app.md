---
title: Geräte-App
description: "Die App für iPhone und iPad: Aufbau, Schlüssel, Transport, Tests im Simulator, Annahmen zum Nachrichtenformat, Vorschlag für CI und Signatur."
render_macros: true
tags:
  - Thema/Freigabe
---
# Geräte-App

Die Geräte-App zeigt eine Anfrage auf einem eigenen iPhone oder iPad.
Der Mensch gibt sie dort frei oder lehnt sie ab.
Die App liegt im Ordner `device-app/` des Repos.
Das Design steht im [Pull Request 214](https://github.com/seletz/passierschein/pull/214).
Die Messungen des Prototyps stehen im [Bericht zum Prototyp](../explanation/spikes/83-prototyp-der-geraete-app.md).

!!! warning "Nur im Simulator geprüft"
    Kein Test lief auf einem echten Gerät.
    Face ID, Touch ID, die Secure Enclave und der QR-Scanner sind nicht geprüft.
    Der Daemon-Teil ist [Issue 223](https://github.com/seletz/passierschein/issues/223). Die Tests nutzen einen Stub in Go.

## Aufbau

| Ordner | Inhalt |
|---|---|
| `Core/` | Nachrichten, Prüfung der Signaturen, Ablauf, Regeln der Karte, Texte |
| `App/` | Ansichten, Schlüssel, Transport, QR-Scanner, Testschalter |
| `UnitTests/` | Tests von `Core/` mit Prüfwerten aus Go (`vectors.json`) |
| `UITests/` | Tests der App im Simulator gegen den Stub, Prüfung der Barrierefreiheit |
| `teststub/` | Steuerbarer Daemon-Stub auf `127.0.0.1`, baut auf `spikes/geraete-app` auf |
| `scripts/` | Skripte der Tasks `device-app:*` |

## Schlüssel

| Schlüssel | Zweck | Bedingung auf dem Gerät |
|---|---|---|
| Freigabe | signiert eine Freigabe | Secure Enclave, `biometryCurrentSet`, kein Code als Ersatz |
| einfach | holt eine Anfrage, signiert eine Ablehnung | Secure Enclave, ohne Biometrie |

Ein Softwareschlüssel steht nur in `App/SoftwareKeys.swift`.
Die ganze Datei steht unter `#if targetEnvironment(simulator)`.
Der Task `device-app:check` prüft das und übersetzt den Code der Secure Enclave mit dem SDK des Simulators.
Ein Bau für iOS fand nicht statt.

## Transport

Das Protokoll `Transport` trennt den Ablauf vom Netz.

| Transport | Einsatz |
|---|---|
| `DirectTransport` | `URLSession`; Standard des Builds |
| `NodeTransport` | eigener Knoten im Tailnet mit TailscaleKit; nur im Build `device-app:build -- node` |

`device-app:tailscalekit` baut TailscaleKit aus einem festen Commit von libtailscale.
Zwei Läufe nacheinander auf demselben Mac liefern dieselbe Prüfsumme der Programmdatei.
Ein Vergleich zwischen zwei Rechnern fehlt.

## Anzeige und Bedienung

- Eine Karte zeigt zuerst die geprüften Fakten, dann die Angaben des Agents mit „NOT verified“.
- Kein Zugangsdatum ist vorausgewählt.
- Halten für eine Sekunde gibt frei. Ein Halten, das in den ersten 1,5 s beginnt, zählt nicht.
- „Deny“ wirkt sofort.
- Mit VoiceOver öffnet ein Doppeltipp eine Rückfrage. Die Antwort ist der zweite Schritt.
- Namen und Argumente brechen an jedem Zeichen um, ohne Trennstrich und ohne Kürzung.
- Die Fußzeile wächst ab einer festen Schriftgröße nicht weiter, damit die Fakten Platz behalten.

## Annahmen zum Nachrichtenformat

Jeder Punkt ist eine Annahme. Issue 223 bestätigt oder ändert ihn.

| Nr. | Annahme der App | Offen |
|---|---|---|
| 1 | Der Abruf signiert die Zeit des Geräts. | Das Design verlangt einen frischen Zufallswert vom Daemon. |
| 2 | Der Fingerabdruck deckt nur den Freigabeschlüssel ab. | Das Design verlangt beide Schlüssel. |
| 3 | Die App erkennt einen Fehler am Text. Ein unbestätigtes und ein entferntes Gerät liefern denselben Text. | Ein maschinenlesbarer Code fehlt. |
| 4 | Die Antwort auf eine Entscheidung und ein Fehler sind nicht signiert. Die Anfrage wiederholt den Abruf nicht. | Signatur und Bezug zum Abruf |
| 5 | Die App fragt alle 2 s nach, solange die Karte sichtbar ist. Die ältere Nonce bleibt gültig. Der Status 204 heißt „abgelaufen“ oder „schon entschieden“. | Ein eigener Aufruf für den Status |
| 6 | `account`, `auth_key` und `control_url` sind freiwillige Felder. Ein leeres `vm_name` heißt lokaler Prozess. | Namen und Pflicht der Felder |
| 7 | Eine Ablehnung braucht keine Wartezeit. | Der Stub des Prototyps verlangt 1,5 s. |
| 8 | Die App lehnt ein unbekanntes Feld der Anfrage ab. | Umgang mit einer neuen Version des Formats |
| 9 | Eine Abweichung von einer bestehenden Freigabe und ein Token für Mitteilungen fehlen im Format. | Felder dafür |

## Vorschlag für die CI

Nichts davon ist eingeschaltet.

- Ein eigener Workflow läuft nur bei Änderungen in `device-app/**`.
- Er nutzt den Runner `xcode-27` wie der Workflow `macos.yml`.
- Er führt `device-app:check` und `device-app:test` aus.
- Der iPhone-Teil mit Unit-Tests dauert auf dem Mac der Entwicklung etwa fünf Minuten. Die Dauer auf dem Runner ist nicht gemessen.
- Eine Minute auf macOS zählt in einem privaten Repo zehnfach. Ein Pull Request kann nur `unit` und `iphone` prüfen, der nächtliche Lauf auch `ipad`.
- Ob das Image die Simulatoren enthält, ist nicht geprüft. `A38_IPHONE` und `A38_IPAD` wählen andere Modelle.

## Vorschlag für die Signatur

Der Eigentümer entscheidet und führt jeden Schritt mit dem Apple-Konto selbst aus.

1. Er wählt die Bundle-ID. Der Platzhalter ist `invalid.example.passierschein.device`.
2. Er registriert Bundle-ID und Gerät und signiert für den ersten Test mit einem Entwicklungsprofil.
3. Für die Verteilung wählt er TestFlight (intern) oder Ad-hoc.
4. Die CI signiert erst danach, mit einem eigenen Schlüssel in einer geschützten Umgebung.
