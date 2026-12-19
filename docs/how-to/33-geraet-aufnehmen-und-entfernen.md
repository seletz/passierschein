---
title: Gerät aufnehmen und entfernen
description: "Ein iPhone oder iPad für Freigaben aufnehmen, die Geräte anzeigen und ein Gerät entfernen, auch nach einem Verlust."
render_macros: true
tags:
  - Thema/Betrieb
  - Thema/Freigabe
---
# Gerät aufnehmen und entfernen

Ein aufgenommenes iPhone oder iPad gibt Anfragen frei, zusätzlich zum Mac ({{ ref("UC21") }}, {{ ref("UC24") }}).
Es gibt Anfragen aus allen Umgebungen frei ({{ ref("D115") }}).

!!! warning "Nicht mit echtem Gerät getestet"
    Kein Schritt dieser Anleitung lief bisher mit einem echten Gerät, echtem Touch ID oder einem echten Tailnet.
    Automatische Tests prüfen die Befehle mit einem Gerät in Software, einem Tailnet im Testprozess und einem gefälschten Touch ID.
    Jeder Schritt, dem der echte Versuch fehlt, trägt den Vermerk **Nicht getestet** und nennt, was fehlt.
    Die App für das Gerät ist noch nicht ausgeliefert ([Pull Request 228](https://github.com/seletz/passierschein/pull/228)). Es gibt noch keinen signierten Build und keinen Bau für iOS.

## Voraussetzungen

- Ein eigenes Tailnet nur für die Freigabe, ohne VM ({{ ref("D105") }}).
- Die Policy dieses Tailnets kennt `tag:a38-host` für den Daemon und einen eigenen Tag für das Gerät, zum Beispiel `tag:a38-geraet`. Sie erlaubt nur `tag:a38-geraet` → `tag:a38-host:8439`.
- Der Daemon läuft mit `--ui app`.
- Touch ID ist am Mac eingerichtet, Face ID oder Touch ID auf dem Gerät.
- Die App ist auf dem Gerät installiert. Sie braucht den Build mit eigenem Knoten: Der QR-Code enthält immer einen Auth-Key, und der Build ohne Knoten lehnt ihn ab.

## Knoten der Freigabe einrichten

Diese Schritte brauchst du einmal je Mac.

1. Schalte den Knoten in der Konfiguration ein:

    ```yaml
    device_approval: {}
    ```

2. Prüfe die Datei mit `a38 config validate`.
3. Erzeuge in der Admin-Konsole des Tailnets einen Auth-Key mit `tag:a38-host` für genau eine Nutzung.

    **Nicht getestet:** echtes Tailnet.

4. Tritt dem Tailnet bei:

    ```sh
    a38 device join
    ```

    Füge den Auth-Key ein und drücke die Eingabetaste. Das Terminal zeigt ihn nicht.
    Gib den Schlüssel nie als Argument an.

    **Nicht getestet:** echtes Tailnet.

5. Starte den Daemon neu, als Dienst mit `a38 service restart`.
6. Prüfe den Knoten mit `a38 device status`. Der Zustand ist `joined`.

    **Nicht getestet:** echtes Tailnet.

7. Widerrufe den Auth-Key in der Admin-Konsole des Tailnets.

    **Nicht getestet:** echtes Tailnet.

## Gerät aufnehmen

Ein Gerät nimmst du nur mit `a38 device enrol` auf. `a38 tui` zeigt Geräte und entfernt sie, nimmt aber keines auf.
Die Aufnahme braucht zweimal Touch ID am Mac ({{ ref("D108") }}).

### Fenster öffnen

1. Erzeuge in der Admin-Konsole des Tailnets einen zweiten Auth-Key für das Gerät: eine Nutzung, kurze Gültigkeit, vorab genehmigt, mit `tag:a38-geraet` ({{ ref("D121") }}).

    **Nicht getestet:** echtes Tailnet.

2. Starte die Aufnahme am Mac:

    ```sh
    a38 device enrol
    ```

    Der Befehl wartet bis zum Ende der Aufnahme. Strg-C beendet sie.

3. Trage im Fenster „Enrol a device: step 1 of 3“ den Auth-Key ein. Klicke „Open with Touch ID“ und bestätige.

    **Nicht getestet:** echtes Touch ID.

    Der Mac zeigt einen QR-Code. Ab jetzt hast du fünf Minuten für die ganze Aufnahme, auch für den Vergleich.

4. Öffne die App auf dem Gerät, wähle „Scan the QR code“ und scanne den Code.

    **Nicht getestet:** echtes Gerät, Kamera und echtes Tailnet.

Der QR-Code enthält den Auth-Key. Lass ihn niemanden sehen oder fotografieren ({{ ref("RI28") }}).

### Fingerabdruck vergleichen

1. Lies den Fingerabdruck auf dem Gerät. Der Mac zeigt ihn unter „Fingerprint of the device“. Beide zeigen ihn in Gruppen zu vier Zeichen.

    **Nicht getestet:** echtes Gerät.

2. Vergleiche jede Gruppe.

    - **Gleich:** Bestätige das Gerät wie im nächsten Abschnitt.
    - **Verschieden, oder das Gerät zeigt keinen:** Klicke „Cancel (Esc)“. Der Daemon verwirft das Gerät.

Verlass dich nicht auf den Namen neben „Name of the node. NOT verified.“ Ihn setzt der Knoten selbst.

### Gerät bestätigen

1. Setze das Häkchen „The device shows the same fingerprint.“
2. Gib dem Gerät einen Namen, zum Beispiel `geraet-beispiel`.
3. Klicke „Enrol with Touch ID“ und bestätige.

    **Nicht getestet:** echtes Touch ID.

4. Lies die Ausgabe von `a38 device enrol`. Sie nennt Name, Knoten-ID und Fingerabdruck.
5. Prüfe, dass das Gerät in der Liste steht: `a38 device list`.

Das Gerät gibt ab jetzt Anfragen frei. Ein Neustart ist nicht nötig.
Der Daemon sendet noch keine Mitteilung ({{ ref("G68") }}). Öffne die App selbst, wenn du eine Anfrage erwartest.

### Wenn die Aufnahme scheitert

| Meldung oder Zustand | Nächster Schritt |
|---|---|
| `the node of the approval has no address` | Prüfe den Knoten mit `a38 device status`. |
| `another enrolment runs` | Beende die laufende Aufnahme mit Strg-C oder warte höchstens sieben Minuten. |
| `the human did not confirm the step on the Mac` | Beginne neu. |
| `the time for the enrolment ended` | Beginne neu. |
| Das Gerät meldet „The daemon refused the enrolment.“ | Der Code ist falsch, verbraucht oder abgelaufen. Ist das Fenster am Mac noch offen ({{ ref("G82") }}), schließe es mit „Cancel (Esc)“. Beginne neu. |
| Das Gerät meldet „This build has no own node for the tailnet.“ | Installiere den Build mit eigenem Knoten. |
| `It is valid only with the fake backend.` | Das Gerät kam mit dem Fake-Backend in die Liste. Entferne es und nimm es mit dem echten Backend neu auf ({{ ref("D109") }}). |

War der QR-Code schon sichtbar, nimm für den neuen Versuch einen neuen Auth-Key: Das Gerät kann den alten verbraucht haben.
Suche dann in der Admin-Konsole des Tailnets nach einem unbekannten Knoten und entferne ihn.
Widerrufe einen nicht verbrauchten Auth-Key.

## Geräte anzeigen

Im Terminal:

```sh
a38 device list
```

Die Ausgabe nennt je Gerät Name, Knoten-ID, Fingerabdruck und Art der Bestätigung. `touch_id` heißt: am Mac mit Touch ID bestätigt.

In `a38 tui`:

1. Öffne den Reiter `devices`. Er hat die Nummer 4, mit einer Welt in der Konfiguration die Nummer 5.
2. Wähle ein Gerät mit `↑` und `↓`. Unten stehen Knoten-ID, Art der Bestätigung und letzte Entscheidung.

Steht dort `NOT PROVEN`, fehlt die Bestätigung im Audit-Log ({{ ref("RI24") }}).
Vergleiche den Fingerabdruck mit deinem Gerät. Entferne ein Gerät, das du nicht kennst.
`a38 doctor` meldet denselben Befund in der Zeile `device approval`.

## Gerät entfernen

Das Entfernen wirkt sofort und braucht weder Touch ID noch einen Neustart ({{ ref("D120") }}).
Es beendet jeden Grant, den das Gerät freigegeben hat. Grants vom Mac bleiben.

1. Entferne das Gerät auf einem der beiden Wege:

    - **Terminal:**

        ```sh
        a38 device remove geraet-beispiel
        ```

    - **`a38 tui`:** Wähle das Gerät im Reiter `devices` und drücke `enter`. Tippe den Namen des Geräts und bestätige mit `ctrl+s`.

2. Lies die Ausgabe. Sie nennt die Zahl der beendeten Grants.

    Nennt sie einen Befund, steht das Gerät noch in der Konfiguration. Lösche dann seinen Eintrag unter `device_approval.devices` von Hand. Mach das vor dem nächsten Start des Daemons, sonst ist das Gerät wieder da.

3. Entferne den Knoten des Geräts in der Admin-Konsole des Tailnets. `a38` macht das nicht.

    **Nicht getestet:** echtes Tailnet.

4. Wähle in der App auf dem Gerät „Remove the enrolment“, wenn du das Gerät noch hast.

    **Nicht getestet:** echtes Gerät.

Wechselst du das Gerät, nimm das neue auf und entferne das alte. Der Schlüssel zieht nicht um.

## Verlorenes Gerät sperren

Handle in dieser Reihenfolge. Schritt 1 geht von jedem Rechner mit Browser.

1. Entferne den Knoten des Geräts in der Admin-Konsole des Tailnets. Das Gerät erreicht den Daemon danach nicht mehr.

    **Nicht getestet:** echtes Tailnet und echtes Gerät.

2. Entferne das Gerät am Mac, sobald du dort bist: `a38 device remove geraet-beispiel`. Erst das beendet seine Grants.
3. Prüfe, was das Gerät freigegeben hat. Öffne `a38 tui`, wechsle mit `2` zu den Ereignissen und suche mit `/` nach dem Namen des Geräts.

    Als JSON zeigt es `a38 audit list --type decision,denial --json`. Das Feld `device` nennt Ort, Name und Fingerabdruck.

4. Rotiere alle Zugangsdaten, die ein Fremder freigegeben haben kann. Ein ausgelieferter Wert bleibt beim Agent ({{ ref("RI11") }}).

Eine Sperre unterwegs ohne Admin-Konsole gibt es nicht ({{ ref("G66") }}).

## Weiter

- [Befehl `a38 device`](../reference/80-befehle-fuer-den-menschen.md#a38-device)
- [Fenster der Aufnahme am Mac](../reference/85-freigabe-app.md#aufnahme-eines-gerats)
- [Protokoll des Geräts](../reference/87-protokoll-des-geraets.md)
