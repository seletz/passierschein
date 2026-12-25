---
title: "Review: Geräte-Stapel"
description: "Unabhängige Prüfung des Geräte-Stapels (PR 225 bis 237) mit sechs Befunden, sieben Hinweisen und dem heutigen Stand jedes Punkts."
render_macros: true
tags:
  - Sicherheit
  - Freigabe
---
# Review: Geräte-Stapel

Prüfung vom 2026-12-18, Stand der Befunde vom 2026-12-25. Bezug: [Issue 223](https://github.com/seletz/passierschein/issues/223).

Gegenstand ist der Teil des Daemons für die Freigabe auf dem Gerät: die Pull Requests [225](https://github.com/seletz/passierschein/pull/225), [226](https://github.com/seletz/passierschein/pull/226), [227](https://github.com/seletz/passierschein/pull/227), [229](https://github.com/seletz/passierschein/pull/229), [230](https://github.com/seletz/passierschein/pull/230), [231](https://github.com/seletz/passierschein/pull/231), [234](https://github.com/seletz/passierschein/pull/234), [236](https://github.com/seletz/passierschein/pull/236) und [237](https://github.com/seletz/passierschein/pull/237). Die Prüfung las und testete die Spitze des Stapels (Commit [`2069145`](https://github.com/seletz/passierschein/commit/2069145)). Sie gehört nicht zur Umsetzung und hat keinen Code geändert.

## Ergebnis

**Kein Befund verhindert den Merge.** Die Prüfung fand keinen Weg, auf dem jemand anderes als ein aufgenommenes Gerät mit seinem Freigabeschlüssel eine Freigabe auslöst. Sie fand kein Leck eines Werts, eines Tokens, eines Schlüssels oder des Auth-Keys.

Die Prüfung nennt sechs Befunde und sieben Hinweise. Zwölf davon sind behoben. Offen ist Hinweis 11.

| Nr. | Befund | Stand | Pull Request |
|---|---|---|---|
| 1 | Entfernen während der Auslieferung | behoben | 229, 231 |
| 2 | Aufnahme ohne Touch ID gilt als bestätigt | behoben | 236 |
| 3 | Keine Grenze für Verbindungen und Logzeilen | behoben | 225 |
| 4 | {{ ref("T86") }} beweist die Signatur nicht | behoben | 227 |
| 5 | Kein Test für ein Kommando eines entfernten Geräts | behoben | 229 |
| 6 | Fremder Knoten beendet die Aufnahme | behoben, Bestätigung der Regel offen ({{ ref("G82") }}) | 226 |
| 7 | Fünf weitere Prüfungen ohne Test | behoben | 225, 226, 227, 229 |
| 8 | `audit verify` nimmt einen zusätzlichen Schlüssel an | behoben | 226 |
| 9 | Reiter „devices“ behauptet Touch ID | behoben | 237 |
| 10 | Kein Hinweis nach einem fremden Gerät | behoben | 226 |
| 11 | Aufnahme wartet nicht auf eine offene Anfrage | **offen**, [Issue 263](https://github.com/seletz/passierschein/issues/263) | 236 |
| 12 | {{ ref("D131") }} widerspricht dem Code | behoben | 231 |
| 13 | Format nennt einen Code, den der Daemon nicht sendet | behoben | 227 |

„Behoben“ heißt: Der Code oder der Text ist geändert, und bei Code zeigt ein Test das richtige Verhalten. Der Stand ist am Code geprüft. Die Beweise der Prüfung liefen dafür noch einmal gegen die Spitze des Stapels.

## Befunde

### 1. Das Entfernen eines Geräts hält einen eben freigegebenen Wert nicht auf

- **Ort:** `authorizeExec` in `internal/broker/exec.go`.
- **Ablauf:** Das Gerät gibt ein Kommando für prod frei. Der Daemon liest den Wert aus dem Backend. Das kann Sekunden dauern. In dieser Zeit entfernt der Mensch das Gerät.
- **Folge:** Der Agent erhält den Wert. Das Entfernen meldet 0 beendete Grants. Ein Grant mit der Laufzeit 0 steht nicht im Speicher der Grants, deshalb findet ihn das Entfernen nicht. {{ ref("D120") }} verlangt, dass das Entfernen sofort wirkt.

**Stand: behoben.** Der Broker fragt direkt vor der Auslieferung noch einmal, ob das Gerät in der Liste steht. Der Agent erhält dann `denied`.

- PR 231, Commit [`2c7451d`](https://github.com/seletz/passierschein/commit/2c7451d): Korrektur, Test `TestRemovedDeviceGetsNoCommand` für test und prod ({{ ref("T80") }}).
- PR 229, Commit [`48b60e2`](https://github.com/seletz/passierschein/commit/48b60e2): dieselbe Korrektur, Test `TestRemovedDuringSingleDelivery` ({{ ref("T80") }}). Die Nachprüfung am 2026-12-25 zeigte: Auf dem Branch von PR 229 allein war der Befund noch offen. Er betraf dort auch dev mit `grant_lifetime: 0s`.

### 2. Ein Gerät ohne Touch ID kann als mit Touch ID bestätigt gelten

- **Ort:** `cmd/a38/device.go`, `internal/device/enrol.go`.
- **Ablauf:** Der Daemon läuft mit dem Fake-Backend und `--ui app`. Die App ist ein Skript, das „biometrics“ antwortet. Der Daemon schreibt das Gerät mit `confirmed_with: touch_id` in die Konfiguration. Später startet er mit einem echten Backend und derselben Datei.
- **Folge:** Die Prüfung beim Start nimmt das Gerät an. Nach {{ ref("D109") }} ist es mit einem echten Backend nicht gültig.
- **Grenzen:** Der Ablauf braucht eine App, die nicht die echte ist. Ein signiertes `a38` prüft die Signatur der App. Ein Prozess desselben Benutzers kann den Eintrag auch selbst schreiben ({{ ref("RI24") }}).

**Stand: behoben** in PR 236, Commit [`adcfc85`](https://github.com/seletz/passierschein/commit/adcfc85). Jede Aufnahme mit dem Fake-Backend erhält `confirmed_with: none`. Tests: `TestServeEnrolmentWithApp` ({{ ref("T82") }}) und `TestEnrolmentWithFakeBackend`.

### 3. Der Port der Geräte hat keine Grenze für Verbindungen und Logzeilen

- **Ort:** `internal/daemon/device.go`, `internal/device/http.go`.
- **Ablauf:** Ein Knoten im Tailnet der Freigabe, der kein Gerät ist, öffnet Verbindungen und sendet Anfragen in einer Schleife.
- **Folge:** Der Daemon hält jede Verbindung und schreibt je Anfrage eine Logzeile. Die Prüfung maß: 200 von 200 Verbindungen bleiben offen, 200 Logzeilen für 200 Anfragen.

**Stand: behoben** in PR 225, Commit [`db82b5c`](https://github.com/seletz/passierschein/commit/db82b5c). Eine abgelehnte Anfrage beendet ihre Verbindung. Eine Adresse hat höchstens 16 Verbindungen. Eine wiederholte Ablehnung schreibt eine Logzeile je Minute, wie am Port einer Welt ({{ ref("G60") }}). Test: `TestDeviceNodeLimits`. Der Beweis der Prüfung meldet heute 0 offene Verbindungen von 200.

### 4. {{ ref("T86") }} beweist nicht, dass das Abholen die richtige Signatur braucht

- **Ort:** `TestPendingNeedsSignature` in `internal/device/decide_test.go`.
- **Ablauf:** Jeder Fall mit falschem Schlüssel oder falscher Domäne hatte auch eine erfundene Challenge. Er scheiterte an der Challenge, nicht an der Signatur.
- **Folge:** Eine Fassung ohne wirksame Prüfung der Signatur ließ alle Tests grün. Der Code selbst war richtig.

**Stand: behoben** in PR 227, Commit [`6ecda58`](https://github.com/seletz/passierschein/commit/6ecda58). `TestPendingNeedsSignature` ({{ ref("T86") }}) prüft jetzt fünf Fälle mit frischer Challenge, in denen nur die Signatur falsch ist.

### 5. Kein Test deckt ein Kommando ab, dessen Gerät vor dem Grant entfernt wird

- **Ort:** `internal/broker/exec.go`. `TestNoGrantForRemovedDevice` prüfte nur `request_credentials`.
- **Folge:** Eine Fassung ohne diese Prüfung ließ alle Tests grün. Der Code selbst war richtig.

**Stand: behoben** in PR 229, Commit [`1fd41ea`](https://github.com/seletz/passierschein/commit/1fd41ea). Test: `TestNoCommandForRemovedDevice` ({{ ref("T80") }}).

### 6. Jeder Knoten im Tailnet der Freigabe kann jede Aufnahme beenden

- **Ort:** `internal/device/enrol.go`, `internal/device/http.go`.
- **Ablauf:** Das Fenster der Aufnahme ist offen. Ein Knoten ohne den Code sendet `{}` an `/v1/enrol`.
- **Folge:** Das Fenster schließt sich, und das Gerät des Eigentümers erhält `rejected`. Der Knoten erkennt auch den Zeitpunkt: Eine fehlerhafte Nachricht erhielt 403 ohne Fenster und 400 mit Fenster. Ein fremdes Gerät kommt dadurch nicht in die Liste.
- **Ursache:** {{ ref("D108") }} verlangt, dass ein falscher Nachweis das Fenster schließt. Bei einem Code mit 128 Bit schützt das nicht vor dem Raten.

**Stand: behoben** in PR 226, Commit [`ee865a6`](https://github.com/seletz/passierschein/commit/ee865a6). Eine Nachricht ohne richtigen Nachweis ändert nichts. Ein fremder Knoten erhält immer dieselbe Antwort. Tests: `TestHandlerHidesWindow` und `TestEnrolRejects` ({{ ref("T71") }}, {{ ref("T75") }}).

Der Code weicht damit von {{ ref("D108") }} ab. Der Eigentümer hat die Regel noch nicht bestätigt. {{ ref("G82") }} nennt die Optionen. Ob die Laufzeit der Antwort das offene Fenster verrät, ist nicht gemessen.

## Hinweise

### 7. Fünf weitere Prüfungen haben keinen Test

Die Prüfung entfernte jede dieser Prüfungen aus dem Code, und alle Tests blieben grün. Ein sechster Punkt ist ein Wettlauf, den die Prüfung nur gelesen hat.

**Stand: behoben.**

| Prüfung | Test | Pull Request, Commit |
|---|---|---|
| Ablehnung mit Umfang | `TestDecideDeny` | 227, `6ecda58` |
| Laufzeit 0 ohne Kommando | `TestValidLifetime` | 227, `6ecda58` |
| Aufgenommenes Gerät meldet sich mit richtigem Code noch einmal an | `TestHandlerHidesWindow` | 226, `ee865a6` |
| VM-Tag einer Welt, das vom Standard abweicht | `TestDeviceNodeRejectsPeer` | 225, `db82b5c` |
| Zeitgrenzen des HTTP-Servers | `TestDeviceNodeTimeouts` | 225, `db82b5c` |
| Entscheidung des Geräts im Moment der Frist | `TestQueueDeviceAtDeadline` ({{ ref("T72") }}) | 229, `1fd41ea` |

### 8. `audit verify` nimmt einen zusätzlichen Schlüssel in der Spalte `device` an

Der Hash umfasst die Felder, nicht den Text der Spalte. Ein zusätzlicher Schlüssel im JSON blieb deshalb unbemerkt.

**Stand: behoben** in PR 226, Commit [`fe2a1e1`](https://github.com/seletz/passierschein/commit/fe2a1e1). Die Prüfung vergleicht den Text der Spalte mit der Fassung, die `a38` schreibt. Test: `TestVerifyDeviceColumn` ({{ ref("T81") }}). Commit [`a76ce88`](https://github.com/seletz/passierschein/commit/a76ce88) ergänzt drei Fälle aus dem Beweis der Prüfung: leeres Objekt hinzugefügt, leeres Objekt entfernt, Feld hinzugefügt.

### 9. Der Reiter „devices“ zeigt „Touch ID“ für einen Eintrag, den ein Prozess geschrieben hat

Der Text kam aus der Konfiguration, nicht aus einer Prüfung. {{ ref("RI24") }} nimmt den Angriff hin, aber der Eigentümer sah eine falsche Aussage.

**Stand: behoben** in PR 237, Commit [`591acb6`](https://github.com/seletz/passierschein/commit/591acb6). Der Reiter und `a38 doctor` suchen das Ereignis `device_confirmed` für denselben Schlüssel im Audit-Log. Fehlt es, melden beide das Gerät. Tests: `TestDeviceWithoutConfirmation`, `TestDeviceCheckConfirmation` und `TestDeviceConfirmed`.

### 10. Nach einem fremden Gerät sagt nichts, was der Eigentümer tun soll

Hat ein fremdes Gerät den QR-Code benutzt, ist sein Knoten im Tailnet. Nach {{ ref("RI28") }} prüft der Eigentümer dann die Knoten. Weder die App noch `a38 device enrol` sagte das.

**Stand: behoben** in PR 226, Commit [`ee865a6`](https://github.com/seletz/passierschein/commit/ee865a6). Die Fehlermeldung von `a38 device enrol` nennt den Schritt nach jeder Aufnahme, die nach dem Öffnen des Fensters scheitert. Test: `TestEnrolRejects`. Die Anleitung [Gerät aufnehmen und entfernen](../../how-to/33-geraet-aufnehmen-und-entfernen.md) beschreibt den Schritt. Die Ansicht der App nennt ihn nicht.

### 11. Eine Aufnahme wartet nicht auf eine offene Freigabeanfrage

`RunEnrolment` nutzt die Warteschlange der Freigaben nicht. Zwei Fenster, die beide Touch ID verlangen, können zur gleichen Zeit offen sein. Der Text jedes Dialogs nennt seinen Zweck. Der Hinweis ist am Code gelesen, nicht mit einem Lauf bewiesen.

**Stand: offen.** [Issue 263](https://github.com/seletz/passierschein/issues/263) nennt die Optionen. {{ ref("D30") }} regelt nur Freigabeanfragen, nicht das Fenster der Aufnahme.

### 12. Der Text zum Abschnitt `device_approval` widerspricht dem Code

{{ ref("D131") }} nannte einen Schlüssel für Umgebungen. Der Code kennt ihn nicht, und `environments: [dev]` verhindert den Start. {{ ref("D115") }} verlangt keine Auswahl.

**Stand: behoben** in PR 231, Commit [`34869fb`](https://github.com/seletz/passierschein/commit/34869fb). {{ ref("D131") }} sagt jetzt: Der Abschnitt hat keinen Schlüssel für Umgebungen.

### 13. Das Format nennt `enrolment_closed`, der Daemon sendet `rejected`

**Stand: behoben** in PR 227, Merge-Commit [`f4285e2`](https://github.com/seletz/passierschein/commit/f4285e2). Das Format nennt den Code `enrolment_closed` nicht mehr. Die Seite [Protokoll des Geräts](../../reference/87-protokoll-des-geraets.md) nennt `rejected` für einen falschen Code, eine fehlerhafte Nachricht und ein geschlossenes Fenster. `TestHandlerHidesWindow` prüft die Antwort.

## Antworten auf die Prüffragen

1. **Freigabe durch jemand anderen: nein.** Der Daemon lehnt ab: Wiederholung, zweite Form der Signatur, alte Nonce, andere Anfrage, anderes Gerät, zweiter Schlüssel und jede Änderung an `view_hash`, Umfang, Laufzeit oder Ablauf. Eine Sperre entscheidet zwischen Mac und Gerät.
2. **Aufnahme: nicht ohne Bestätigung am Mac.** Der Admin-Socket allein öffnet nichts. Ein zweites Gerät kann die Aufnahme nicht übernehmen. Code und Auth-Key stehen in keinem Log, keinem Audit-Ereignis, keinem Fehler und keiner Konfiguration.
3. **Lecks: keine gefunden.** Die Mitteilung enthält den Schlüssel des Texts, die Nummer und einen Namen. Fehler des Push-Clients enthalten kein Token des Geräts. Der Daemon sendet noch keine Mitteilung, weil der Schlüssel für den Push-Dienst fehlt ({{ ref("G68") }}).
4. **Regeln für test und prod: Der Daemon setzt sie durch** ({{ ref("D136") }}), vor dem Angebot und noch einmal bei der Entscheidung. prod hat die Laufzeit 0 und gilt für ein Kommando.
5. **Grenzen:** 64 KiB je Nachricht, 8 KiB Kopfzeilen, 10 Sekunden je Lesevorgang, 16 offene Nonces und Challenges je Gerät. Ungültige Signaturen füllen das Audit-Log nicht. Verbindungen und Logzeilen hatten keine Grenze (Befund 3).
6. **Tests:** Siehe [Mutationen](#mutationen).
7. **Oberfläche:** Die Ansicht zeigt keinen anderen Fingerabdruck als den des Geräts, das sich anmeldet. App am Mac, Reiter und Geräte-App nutzen dieselben 32 Stellen.

## Mutationen

Eine Mutation entfernt oder ändert genau eine Prüfung im Code. Danach laufen die Tests des Pakets. Bleiben sie grün, fehlt ein Test. Die unabhängige Prüfung brach so 65 Stellen. Die Tests fanden 57. Die acht übrigen sind die Befunde 4 und 5 und der Hinweis 7.

So läuft eine Mutation, ohne den Worktree zu ändern:

1. Kopiere die Quelldatei an einen Ort außerhalb des Repos und ändere dort eine Stelle.
2. Schreibe eine Overlay-Datei: `{"Replace": {"<Pfad der Quelldatei>": "<Pfad der Kopie>"}}`.
3. Starte die Tests: `go test -vet=off -count=1 -timeout=90s -overlay <Overlay-Datei> <Paket>`. Setze vorher `GOFLAGS=-tags=ts_omit_logtail` und `CGO_ENABLED=0`.
4. Ein roter Test oder ein Ablauf der Zeitgrenze heißt: gefunden. Ein Fehler beim Bauen zählt nicht als gefunden.

Die Nachprüfung am 2026-12-25 wiederholte alle 65 Mutationen am heutigen Stand. Drei Textstellen waren nach den Korrekturen am Code angepasst. Die Tests fanden alle 65.

Dazu kamen vier neue Mutationen für die Korrekturen selbst. Die Tests fanden drei: keine zweite Prüfung vor der Auslieferung, keine Grenze der Verbindungen, Fake-Backend zählt als Touch ID. Die vierte entfernt die Zeitgrenze für ungenutzte Verbindungen (`IdleTimeout`). Sie blieb unbemerkt. Der HTTP-Server von Go nutzt dann die Grenze für das Lesen. Eine Verbindung bleibt also auch ohne den Wert begrenzt.

Die beiden Skripte der Prüfung liegen nicht im Repo. Sie enthalten feste Pfade und suchen Textstellen im Code. Nach einer Änderung am Code passen diese Stellen nicht mehr.

## Beweise und Tests

Die Beweise der Prüfung liegen nicht im Repo, weil einige absichtlich fehlschlagen. Jeder Beweis hat einen Test im Stapel:

| Beweis der Prüfung | Test im Repo |
|---|---|
| `TestReviewRemovedDuringDelivery` | `TestRemovedDeviceGetsNoCommand`, `TestRemovedDuringSingleDelivery` |
| `TestServeEnrolmentWithApp` mit einer weiteren Prüfung | `TestServeEnrolmentWithApp` |
| `TestReviewDevicePortLimits` | `TestDeviceNodeLimits` |
| `TestReviewWorldTag` | `TestDeviceNodeRejectsPeer` |
| `TestReviewFetchSignature` | `TestPendingNeedsSignature` |
| `TestReviewForeignNodeAndWindow` | `TestHandlerHidesWindow` |
| `TestReviewUncoveredChecks` | `TestDecideDeny`, `TestValidLifetime`, `TestHandlerHidesWindow` |
| `TestReviewDeviceColumn` | `TestVerifyDeviceColumn`, `TestDeviceRoundTrip` |

## Nicht geprüft

- Ein echtes Tailnet, ein echtes Gerät, die Secure Enclave, echtes Touch ID und der Push-Dienst von Apple.
- Der Schlüsselbund-Eintrag des Signaturschlüssels: nur gelesen. Kein Start mit einem echten Backend.
- Die Geräte-App ([PR 228](https://github.com/seletz/passierschein/pull/228)), außer dem Fingerabdruck. Damit auch {{ ref("T83") }} bis {{ ref("T85") }} und {{ ref("T88") }} bis {{ ref("T90") }} für die App.
- Jeder Pull Request für sich. Die Prüfung ließ nur die Spitze des Stapels laufen. Die Nachprüfung holte das nur für Befund 1 auf PR 229 nach.
- Die Tests von `internal/mcp`, Lint, `govulncheck`, die Änderungen an der CI und die Ansicht der App auf einem Bildschirm.
- Last: Ein aufgenommenes Gerät sendet viele gültige Signaturen. Die Prüfung der Signatur läuft unter einer Sperre und kann einen Grant verzögern. Das ist weder gemessen noch bewiesen.
