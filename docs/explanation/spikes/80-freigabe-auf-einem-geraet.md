---
title: "Spike: Freigabe auf einem eigenen Gerät"
description: "Der Spike prüft, wie der Eigentümer eine Anfrage auf einem eigenen Gerät freigibt, wenn er nicht am Mac sitzt. Er baut eine Seite des Daemons mit Passkey-Prüfung in Go und vergleicht sie mit einer eigenen App und mit einem reinen Hinweis."
render_macros: true
tags:
  - Spike
  - Sicherheit
  - Freigabe
---
# Spike: Freigabe auf einem eigenen Gerät

Stand: 2026-12-12. Bezug: [Issue 184](https://github.com/seletz/passierschein/issues/184), Entscheidungen des Eigentümers in [Issue 181](https://github.com/seletz/passierschein/issues/181), Vorbericht [Anfrage über das Tailnet](70-anfrage-ueber-das-tailnet.md) (Weg O5). Gegenstück: der Bericht im [Entwurfs-PR 65 im Projekt personal-assistant](https://github.com/seletz/personal-assistant/pull/65).

Der Spike entscheidet nichts. Er vergleicht Wege und nennt die Entscheidungen für den Eigentümer.

Der Spike hat keinen echten Passkey angelegt. Er hat kein echtes Gerät, kein echtes Tailnet, keinen Browser und keinen Dialog von Touch ID benutzt. Ein Authenticator in Software steht für Browser und Gerät. Ein Aufruf einer Funktion steht für Touch ID am Mac. Das Backend ist eine Tabelle mit erfundenen Werten. Der Code liegt unter `spikes/freigabe-auf-geraet/`.

## Frage

{{ ref("G9") }} fragt: Wie läuft eine Freigabe, wenn der Mensch nicht am Mac sitzt? Heute bestätigt nur Touch ID in der Freigabe-App eine Freigabe ({{ ref("D7") }}, {{ ref("D31") }}).

Der Rahmen des Eigentümers vom 2026-12-12:

- Weg O1: Der Daemon hat je Welt einen eigenen `tsnet`-Knoten. Agents fragen den Daemon direkt.
- Der Personal Assistant (`pa`) hält nie einen Wert. `pa` gibt nie frei. `pa` liegt nie im Weg einer Freigabe.
- Passierschein bleibt der einzige Bestandteil mit Zugriff auf den Tresor ({{ ref("D1") }}). Der Daemon liest die Werte auf dem Mac ({{ ref("D53") }}).

Der Spike beantwortet:

1. Welche Seite zeigt die Anfrage auf dem Gerät?
2. Was trägt die Signatur, und wie prüft der Daemon sie selbst?
3. Wo entsteht der Schlüssel, und wie wird er an den Daemon gebunden?
4. Was sieht der Mensch, und was kann eine kompromittierte Seite, ein kompromittiertes Gerät oder ein anderer Knoten?
5. Welche Entscheidungen und welche Zeilen der Security Boundaries ändern sich?
6. Was bleibt ungelöst, wenn der Mac schläft oder aus ist?
7. Was ist der kleinste Umfang, und wo beginnt ein eigenes Produkt?

## Kennzeichen der Aussagen

- **[Gemessen]** Ein Test unter `spikes/freigabe-auf-geraet/` belegt die Aussage. Umgebung: macOS 27.2, arm64, Go 1.27.5, `github.com/go-webauthn/webauthn` v0.18.2.
- **[Doku]** Eine Dokumentation belegt die Aussage. Die Quelle steht dabei.
- **[Quelltext]** Der Quelltext von `go-webauthn` v0.18.2 belegt die Aussage. Die Datei steht dabei.
- **[Annahme]** Ableitung ohne Beleg.
- **[Offen, Test des Eigentümers]** Die Aussage braucht ein echtes Gerät, einen echten Passkey oder ein echtes Tailnet. Nur der Eigentümer führt diesen Test aus.

## Ergebnis

| Weg | Kurzbeschreibung | Bewertung |
|---|---|---|
| W1 | Seite des Daemons auf einem eigenen `tsnet`-Knoten, HTTPS im Tailnet, Passkey (WebAuthn) auf dem Gerät | trägt; **kleinster Umfang**; der Mensch sieht nicht, was signiert wird |
| W2 | Eigene App auf dem Gerät, Schlüssel in der Secure Enclave, Signatur über eine Nachricht des Daemons | trägt; stärkere Bindung an Biometrie; **eigenes Produkt** |
| W3 | Keine Freigabe aus der Ferne: nur ein Hinweis und eine längere Wartezeit | trägt ohne neue Grenze für die Entscheidung; löst {{ ref("G9") }} nicht |
| W4 | Ergänzt: Secure Payment Confirmation, ein Dialog des Browsers zeigt die Fakten | nicht nutzbar: kein Safari, für Zahlungen gebaut |
| W5 | Ergänzt: Passkey über das Hybrid-Verfahren (QR-Code am Mac) | löst die Frage nicht: das Gerät muss in der Nähe des Mac sein |

Die wichtigsten Befunde:

- **[Gemessen]** Der Daemon prüft eine Assertion von WebAuthn selbst. Er berechnet die Challenge aus seinem eigenen Zustand: Anfrage-ID, Hash der Anzeige, Entscheidung, Umfang, Ablaufzeit und Einmalwert. Eine gültige Freigabe besteht. Eine Wiederholung, ein veränderter Hash der Anzeige, ein größerer Umfang, eine falsche Herkunft, eine falsche Relying Party, eine Assertion ohne Benutzerverifikation und eine Assertion für eine andere Anfrage scheitern.
- **[Gemessen]** Eine Ablehnung trägt dieselbe Signatur. Eine Signatur für „Ablehnen“ wird nie zu „Freigeben“.
- **[Gemessen]** Ein Zähler, der immer 0 bleibt, besteht die Prüfung. **[Doku]** Passkeys von Apple senden immer 0. Der Zähler schützt dann nicht vor einem kopierten Schlüssel.
- **[Doku]** Der Authenticator signiert eine Challenge ohne Bedeutung für den Menschen. Der Dialog des Geräts zeigt nur den Namen der Relying Party. **Was der Mensch liest, zeigt die Seite.** WebAuthn kennt heute keine Anzeige der Fakten durch das Gerät.
- **[Doku]** Ein Passkey auf dem iPhone fällt ohne Face ID auf den Gerätecode zurück. Das Flag UV unterscheidet das nicht. Das widerspricht {{ ref("D31") }} („nur Touch ID, kein Passwort als Ersatz“).
- **[Doku]** Ein Passkey in iCloud Keychain ist synchronisiert. Er liegt dann auch auf dem Mac.
- **[Doku]** HTTPS im Tailnet bringt den Namen des Knotens und des Tailnets in ein öffentliches Log (Certificate Transparency).
- Kein Weg löst {{ ref("G9") }} ganz. Schläft der Mac, gibt es keinen Daemon und keine Seite.

## Was der Spike gebaut hat

| Datei | Inhalt |
|---|---|
| `daemon.go` | Daemon des Spikes: Anfragen, Anzeige mit Hash, Bindung und Challenge, Prüfung der Assertion, Fake-Backend, Einträge des Audit-Logs |
| `enrol.go` | Aufnahme eines Passkeys: Fenster nach Touch ID am Mac, Code, Registrierung, Bestätigung des Fingerabdrucks am Mac |
| `http.go` | Seite und API auf einem eigenen Listener; `WhoIs` als Funktion |
| `static/freigabe.js` | Skript der Seite; kein Test führt es aus |
| `softauth_test.go` | Authenticator in Software: ES256, Attestierung `none`, Flags UP, UV, BE, BS, Zähler |
| `approval_test.go` | `TestApprovalAssertion` (17 Fälle), `TestBeginRejectsWrongInput`, `TestApprovalGrantsOnlyTheSignedScope`, `TestDenialDeliversNothing`, `TestChallengeTTLNotBeyondRequestDeadline` |
| `enrol_test.go` | `TestEnrolment` (11 Fälle) |
| `http_test.go` | `TestDevicePageOverHTTP` |
| `cmd/sizeprobe`, `cmd/baseline` | Messung von Größe und Abhängigkeiten |

Grenzen der Testumgebung:

- Der Authenticator in Software signiert jede Challenge für jede Herkunft. Ein Browser tut das nicht. **[Doku]** Der Browser erlaubt eine Relying Party nur, wenn sie zur Herkunft der Seite passt ([WebAuthn Level 3, RP ID](https://www.w3.org/TR/webauthn-3/#rp-id)). Der Test prüft deshalb die zweite Sperre im Daemon.
- Der Spike hat keinen `tsnet`-Knoten. `WhoIs` ist eine Funktion. Der [Vorbericht](70-anfrage-ueber-das-tailnet.md#identitat) hat `WhoIs` im Test-Tailnet gemessen.
- Der Spike hat kein TLS. Die Herkunft steht im `clientDataJSON`. Sie hängt nicht vom Transport ab.

## Bibliothek

- `github.com/go-webauthn/webauthn` v0.18.2 prüft Registrierung und Assertion.
- **[Gemessen]** Gelinkte Module: `github.com/fxamacker/cbor/v2` v2.9.4, `github.com/go-viper/mapstructure/v2` v2.5.0, `github.com/go-webauthn/x` v0.3.1, `github.com/golang-jwt/jwt/v5` v5.3.1, `github.com/google/go-tpm` v0.9.8, `github.com/google/uuid` v1.6.0, `github.com/philhofer/fwd` v1.2.0, `github.com/tinylib/msgp` v1.6.4, `github.com/x448/float16` v0.8.4, `golang.org/x/crypto` v0.57.0, `golang.org/x/sys` v0.48.0.
- **[Gemessen]** `govulncheck` v1.10.0 meldet keinen erreichbaren Befund. Es meldet einen Befund in einem benötigten Modul ohne Aufruf: GO-2026-5932 in `golang.org/x/crypto` v0.57.0.
- **[Gemessen]** Größe mit `CGO_ENABLED=0`, `-trimpath -ldflags "-s -w"`:

| Programm | darwin/arm64 | linux/amd64 |
|---|---|---|
| Bezug: `net/http`, `crypto/ecdsa`, `encoding/json`, `html/template` | 6,1 MB | 6,4 MB |
| Probe mit Daemon des Spikes und `go-webauthn` | 9,7 MB | 10,1 MB |

- **[Gemessen]** Die Probe hat 234 Pakete, der Bezug 204 Pakete (darwin).
- **[Quelltext]** Die Bibliothek nimmt eine eigene Challenge an (`WithChallenge` in `webauthn/login_opt.go`, Feld `SessionData.Challenge`). Der Daemon braucht deshalb keine eigene Kryptografie.
- **[Quelltext]** Die Bibliothek prüft den Ablauf der Sitzung mit `time.Now()` (`webauthn/login.go`, `validateLogin`). Der Spike setzt `Expires` nicht. Er prüft den Ablauf mit der Uhr des Daemons.
- **[Quelltext]** Ein Zähler, der nicht steigt, setzt nur `CloneWarning` (`webauthn/authenticator.go`, `UpdateCounter`). Die Bibliothek lehnt nicht ab. Der Daemon muss selbst ablehnen.
- **[Annahme]** Das Produkt nutzt nur das Paket `protocol` und einen kleinen Teil von `webauthn`. `go-tpm`, `jwt` und `msgp` dienen Attestierungen und Metadaten, die der Daemon nicht braucht. Sie bleiben trotzdem im Build.

## Wo der Knoten der Seite hängt

Unter O1 hat der Daemon einen Knoten je Welt. Die VMs der Welt erreichen diesen Knoten. Das Gerät des Eigentümers hängt nicht in einer Welt.

Vorschlag: ein eigener `tsnet`-Knoten des Daemons für die Freigabe, im Tailnet des Eigentümers, mit eigenem Listener.

- Keine VM hängt in diesem Tailnet. Die Seite ist für Agents nicht erreichbar.
- Der Daemon nimmt nur Knoten mit Benutzeridentität des Eigentümers und Knoten-ID aus der Liste der Geräte an (`WhoIs`). **[Annahme]** Der Mechanismus ist derselbe wie im [Vorbericht](70-anfrage-ueber-das-tailnet.md#identitat), nur mit anderer Liste.
- **[Gemessen]** Der Listener der Seite kennt keinen Admin-Befehl. Ein Pfad wie `/api/admin/grants` endet mit 404 (`TestDevicePageOverHTTP`).
- **[Gemessen]** Ein Knoten außerhalb der Liste erhält 403, auch für die Anzeige.
- **[Doku]** `tsnet` bietet `ListenTLS` mit einem Zertifikat für den Namen `<knoten>.<tailnet>.ts.net` ([tsnet](https://tailscale.com/kb/1244/tsnet), [Enabling HTTPS](https://tailscale.com/kb/1153/enabling-https)). WebAuthn braucht HTTPS.
- **[Doku]** Das Zertifikat kommt von Let's Encrypt. Der Name des Knotens und der Name des Tailnets stehen danach in einem öffentlichen Log ([Enabling HTTPS](https://tailscale.com/kb/1153/enabling-https)). Der Knoten braucht deshalb einen neutralen Namen, etwa `a38-freigabe`.
- Alternative: die Seite auf dem Knoten einer Welt, auf einem zweiten Port. Dann erreicht die Policy der Welt die Seite. Eine zu weite Regel lässt VMs an die Seite. Der Spike rät davon ab.

## W1: Seite des Daemons mit Passkey

### Ablauf

```mermaid
sequenceDiagram
    autonumber
    participant M as a38 mcp (vm-beispiel)
    participant D as Daemon
    participant N as Knoten a38-freigabe<br/>(im Daemon, HTTPS)
    participant B as Browser auf geraet-beispiel
    participant A as Passkey auf geraet-beispiel
    actor H as Mensch
    M->>D: Anfrage über den Knoten von welt-a (O1)
    D->>D: WhoIs, Policy, Bündel, Anzeige mit Hash
    Note over D: Audit: Anfrage
    H->>B: öffnet https://a38-freigabe.…ts.net/freigabe/req-1
    B->>N: GET /freigabe/req-1
    N->>D: WhoIs: Gerät in der Liste?
    D-->>B: Seite: geprüfte Fakten, Angaben des Agents,<br/>Hash der Anzeige, kein Häkchen gesetzt
    H->>B: Häkchen, „Freigeben“ nach 1,5 s
    B->>N: begin: Entscheidung, Umfang, Hash der Anzeige
    D->>D: Hash gleich? Umfang Teil der Anfrage?<br/>Bindung mit Einmalwert und Ablauf speichern
    D-->>B: Optionen: challenge = SHA-256(Bindung),<br/>rpId, allowCredentials, UV required
    B->>A: navigator.credentials.get
    H->>A: Face ID oder Gerätecode
    A-->>B: Assertion
    B->>N: finish: Assertion
    D->>D: Bindung entnehmen (einmal), Ablauf, Verzögerung,<br/>Challenge, Herkunft, rpId, UV, Signatur, Zähler
    Note over D: Audit: Entscheidung (Gerät, Fingerabdruck, Bindung, Flags), Grant
    D->>D: Wert aus dem Backend lesen
    Note over D: Audit: Auslieferung
    D-->>M: Antwort wie bei B1
```

### Was die Signatur trägt

Die Challenge ist `SHA-256("a38-approval-v1\n" || JSON(Bindung))`. Die Bindung hat feste Felder in fester Reihenfolge. Der Umfang ist sortiert.

| Feld | Inhalt | Zweck |
|---|---|---|
| `v` | Version 1 | Wechsel des Formats |
| `request_id` | Kennung der Anfrage | Assertion für eine andere Anfrage scheitert |
| `view_hash` | SHA-256 über die Anzeige: geprüfte Fakten, Angaben des Agents, Frist | Eine Seite mit anderen Fakten scheitert |
| `decision` | `approve` oder `deny` | Eine Ablehnung wird keine Freigabe |
| `scope` | angehakte Referenzen | Kein größerer Umfang als gesehen |
| `expires_at` | höchstens 60 s, nie nach der Frist der Anfrage ({{ ref("D30") }}) | alte Assertion scheitert |
| `nonce` | 32 Byte vom Daemon | Wiederholung scheitert |

- **[Gemessen]** Ein Beispiel aus `TestApprovalGrantsOnlyTheSignedScope`: `{"v":1,"request_id":"req-1","view_hash":"19d9…6186","decision":"approve","scope":["beispiel.app.k8s-dev/datenbank-dev/password"],"expires_at":1797069662,"nonce":"RwDc…Ytuw"}`. Die Challenge hat 32 Byte.
- **[Doku]** Die Signatur des Authenticators deckt `authenticatorData` und den Hash von `clientDataJSON`. `clientDataJSON` enthält die Challenge, die Herkunft und den Typ ([WebAuthn Level 3, Verifying an Authentication Assertion](https://www.w3.org/TR/webauthn-3/#sctn-verifying-assertion)). `authenticatorData` enthält den Hash der Relying Party, die Flags und den Zähler.

### Wie der Daemon prüft

Der Daemon nimmt von der Seite nur drei Dinge an: Entscheidung, Umfang und Hash der Anzeige bei `begin`, die Assertion bei `finish`. Er speichert die Bindung bei sich. Er berechnet die Challenge bei `finish` erneut aus der gespeicherten Bindung. Was die Seite bei `finish` sonst sendet, zählt nicht.

Reihenfolge in `FinishApproval`:

1. Bindung der Anfrage entnehmen und löschen. Jede Challenge gilt höchstens einmal, auch bei einem Fehler.
2. Ablauf mit der Uhr des Daemons.
3. Mindestzeit seit der Anzeige: 1,5 s ({{ ref("D31") }}).
4. Credential bekannt und am Mac bestätigt.
5. `go-webauthn`: Challenge, Typ, Herkunft, Hash der Relying Party, UP, UV, Signatur, Flags BE und BS.
6. Zähler: `CloneWarning` führt zur Ablehnung.
7. Flag BS (synchronisiert): nur, wenn die Konfiguration es erlaubt.

**[Gemessen]** `TestApprovalAssertion`:

| Fall | Ergebnis |
|---|---|
| gültige Freigabe | `approve` |
| gültige Ablehnung | `deny` |
| dieselbe Assertion ein zweites Mal | `no pending challenge for this request` |
| alte Assertion nach neuem `begin` derselben Anfrage | `Error validating challenge` |
| Signatur über einen anderen Hash der Anzeige | `Error validating challenge` |
| Signatur über einen größeren Umfang | `Error validating challenge` |
| Signatur für „Ablehnen“, eingereicht für „Freigeben“ | `Error validating challenge` |
| Herkunft `https://boese.tailnet-beispiel.ts.net` | `Error validating origin` |
| Relying Party `tailnet-beispiel.ts.net` statt des vollen Namens | `Error validating the authenticator response` |
| ohne UV | `Error validating the authenticator response` |
| Assertion der Anfrage `req-1` für `req-2` | `Error validating challenge` |
| 61 s nach `begin` | `challenge expired` |
| vor 1,5 s | `assertion before the minimum delay` |
| Zähler steigt nicht | `signature counter did not increase` |
| Zähler immer 0 | `approve` (keine Erkennung einer Kopie) |
| nicht aufgenommenes Credential | `unknown credential` |
| synchronisierter Passkey, erlaubt | `approve` |

**[Gemessen]** `TestBeginRejectsWrongInput`: `begin` lehnt ab: Freigabe ohne Häkchen, Referenz außerhalb der Anfrage, doppelte Referenz, unbekannte Entscheidung, Hash einer anderen Anzeige.

**[Gemessen]** `TestApprovalGrantsOnlyTheSignedScope`: Der Grant enthält nur die signierte Referenz. Das Audit-Log enthält keinen Wert. Ein zweites `begin` nach der Entscheidung endet mit `request already decided`.

**[Gemessen]** Eine abgelehnte Assertion ändert die Anfrage nicht. Die Anfrage wartet weiter, bis ihre Frist abläuft ({{ ref("D30") }}, {{ ref("D35") }}). Der Daemon schreibt `approval_rejected` mit Grund in das Audit-Log.

- **[Annahme]** Wer die Seite erreicht, kann eine Anfrage nur mit einer gültigen Assertion ablehnen. Ein Knoten aus der Liste der Geräte ohne Passkey stört die Freigabe nicht.
- **[Annahme]** Mac und Gerät zeigen dieselbe Anfrage. Die erste gültige Entscheidung gilt. Das Popup am Mac schließt dann. Der Spike hat das nicht gebaut.

### Was der Mensch sieht

- **[Gemessen]** Die Seite zeigt zwei getrennte Abschnitte: „Geprüft vom Daemon“ (Welt, VM, Projekt, Umgebung, Referenzen) und „Angaben des Agents (nicht geprüft)“ (Name der Sitzung, Grund) ({{ ref("D4") }}). Kein Häkchen ist gesetzt. Die Seite zeigt den Hash der Anzeige. Sie enthält keinen Wert.
- **[Gemessen]** Die Seite sendet `Content-Security-Policy: default-src 'none'; script-src 'self'; connect-src 'self'; style-src 'self'; frame-ancestors 'none'`. Sie lädt nur Skript vom eigenen Knoten. Keine fremde Seite bettet sie ein.
- **[Doku]** Der Dialog des Passkeys zeigt den Namen der Relying Party und das Konto. Er zeigt keine Fakten ([passkeys.dev, iOS](https://passkeys.dev/docs/reference/ios)). Der Mensch signiert eine Zahl, die er nicht lesen kann.
- **[Doku]** WebAuthn Level 1 hatte eine Erweiterung `txAuthSimple` für eine Anzeige durch den Authenticator. Kein Browser hat sie gebaut. Level 2 hat sie entfernt ([w3c/webauthn Issue 1386](https://github.com/w3c/webauthn/issues/1386)). Ein neuer Vorschlag ist offen ([w3c/webauthn PR 2020](https://github.com/w3c/webauthn/pull/2020)).

### Wer was kann

Die Seite bestimmt, was signiert wird. Die folgende Tabelle sagt, was den Menschen schützt und was nicht.

| Angreifer | Was er kann | Was schützt | Was nicht schützt |
|---|---|---|---|
| Agent in einer VM | nichts an der Seite | eigener Knoten im Tailnet des Eigentümers; `WhoIs` mit Liste der Geräte | – |
| anderer Knoten im Tailnet des Eigentümers | Seite abrufen, wenn die Policy es erlaubt | **[Gemessen]** 403 außerhalb der Liste; ohne Passkey keine Assertion | Ein Knoten in der Liste sieht die Namen der Anfrage. |
| fremde Seite, etwa ein Knoten von `pa` | den Menschen auf eine eigene Seite locken | **[Doku]** Der Browser gibt die Relying Party nur für ihre Herkunft frei. **[Gemessen]** Der Daemon lehnt eine andere Herkunft ab. | Eine fremde Seite zeigt falsche Fakten. Sie erhält aber keine gültige Assertion. |
| kompromittierte Seite (Code des Daemons verändert) | andere Fakten zeigen als signiert; selbst `begin` mit vollem Umfang rufen | nichts im Weg W1 | Der Daemon selbst ist dann kompromittiert. Er liest ohnehin die Werte ({{ ref("RI5") }}). |
| Erweiterung oder Schadcode im Browser des Geräts | Anzeige ändern, eigenes `begin` senden, den Menschen eine andere Bindung signieren lassen | Der Umfang ist auf die Anfrage begrenzt. Die Frist ist kurz. Der Mensch muss jede Signatur selbst auslösen. | **not-provided**: Der Mensch sieht nicht, was er signiert. |
| Dieb des Geräts | mit Gerätecode freigeben | Gerätecode | **[Doku]** UV fällt auf den Gerätecode zurück. Der Daemon unterscheidet das nicht. |
| Besitzer einer Kopie des Passkeys (synchronisiert) | von einem anderen Gerät freigeben | Konfiguration: BS=1 abweisen | **[Doku]** Passkeys von Apple setzen BE und BS immer auf 1. Abweisen heißt: kein Passkey von Apple. |
| Prozess auf dem Mac desselben Benutzers | mit einem synchronisierten Passkey auf dem Mac freigeben | Der Prozess braucht den Knoten und UV. | **[Annahme]** Der Prozess ändert ohnehin Konfiguration und Liste der Geräte ({{ ref("RI5") }}). |

**[Annahme]** Die Seite verbessert nichts gegenüber dem Popup am Mac in der Frage „Sieht der Mensch, was er freigibt?“. Auch das Popup zeigt Fakten aus Code, den ein Prozess desselben Benutzers ersetzen kann ({{ ref("G5") }}). Der Unterschied: Am Mac zeigt Touch ID den Namen der App ({{ ref("RI6") }}). Auf dem Gerät zeigt der Dialog nur den Namen des Knotens.

### Zonen und Grenzen

Neue Zone und neue Grenze (Namen sind Entwürfe, Z8 und Z9 stehen im [Vorbericht](70-anfrage-ueber-das-tailnet.md#neue-zonen-und-grenzen)):

| Zone | Inhalt | Vertrauen |
|---|---|---|
| Z10 Gerät des Eigentümers (Vorschlag) | Telefon oder Tablet mit Browser und Passkey | vertraut für die Entscheidung; die Anzeige im Browser ist nicht geprüft |

| Grenze | Zwischen | Transport | Was die Grenze überquert |
|---|---|---|---|
| B9 Freigabe auf dem Gerät (Vorschlag) | Z2 ↔ Z10 | eigener `tsnet`-Knoten, HTTPS im Tailnet des Eigentümers | Anzeige ohne Secret-Werte; Entscheidung mit Assertion |

Maßnahmen der Grenze B9:

| Maßnahme | Klasse | Mechanismus | Nachweis |
|---|---|---|---|
| Das Gerät erhält keinen Secret-Wert. | enforced | Die Anzeige hat kein Feld für einen Wert ({{ ref("D34") }}). | Spike: `TestDevicePageOverHTTP` |
| Nur ein aufgenommenes Gerät erreicht die Seite. | inherited und enforced | Policy des Tailnets; `WhoIs` mit Liste der Geräte im Daemon | Spike: `TestDevicePageOverHTTP` (403); `WhoIs` im Vorbericht |
| Nur ein am Mac bestätigter Passkey entscheidet. | enforced | Aufnahme mit Touch ID am Mac und Fingerabdruck | Spike: `TestEnrolment` |
| Eine Entscheidung gilt nur für die gezeigte Anfrage, den gezeigten Umfang und die gewählte Entscheidung. | enforced | Challenge aus der Bindung im Daemon | Spike: `TestApprovalAssertion` |
| Eine Entscheidung gilt nur einmal und nur kurz. | enforced | Einmalwert, Löschung vor der Prüfung, Ablauf | Spike: `TestApprovalAssertion` |
| Die Entscheidung kommt von der Seite des Daemons. | enforced | Prüfung von Herkunft und Relying Party; Browser bindet die Relying Party an die Herkunft | Spike: `TestApprovalAssertion`; Browser: [Doku] |
| Der Mensch bestätigt mit Biometrie. | **not-provided** | UV fällt auf den Gerätecode zurück. | – |
| Der Mensch sieht, was er signiert. | **not-provided** | Der Authenticator zeigt keine Fakten. Die Anzeige macht der Browser. | – |
| Eine Kopie des Schlüssels ist erkennbar. | **not-provided** | Passkeys von Apple senden den Zähler 0. | Spike: Fall „Zähler immer 0“ |
| Der Schlüssel bleibt auf einem Gerät. | **not-provided** mit Passkeys von Apple | iCloud Keychain synchronisiert. BS=1 abweisen schließt Apple aus. | Spike: `TestEnrolment` (Abweisung) |
| Die Seite ist für Agents nicht erreichbar. | inherited | eigener Knoten im Tailnet des Eigentümers, keine VM darin | – |
| Der Admin-Socket ist über die Seite nicht erreichbar. | enforced | eigener Listener ohne Admin-Befehle ({{ ref("D44") }}) | Spike: `TestDevicePageOverHTTP` |

## W2: Eigene App mit Schlüssel in der Secure Enclave

Der Spike baut W2 nicht. Er bewertet nur.

### Ablauf

```mermaid
sequenceDiagram
    autonumber
    participant D as Daemon
    participant N as Knoten a38-freigabe
    participant P as Push-Dienst (APNs)
    participant G as App auf geraet-beispiel<br/>Schlüssel in der Secure Enclave
    actor H as Mensch
    D->>D: Anfrage signieren (Schlüssel des Daemons):<br/>Anfrage-ID, Fakten, Frist, Einmalwert
    D-)P: Hinweis ohne Namen (optional)
    P-)G: Hinweis
    G->>N: Anfrage abholen
    N-->>G: signierte Anfrage
    G->>G: Signatur des Daemons prüfen<br/>(öffentlicher Schlüssel aus der Aufnahme)
    G->>H: Fakten aus der signierten Anfrage
    H->>G: Häkchen, Entscheidung, Face ID
    G->>G: signieren (nur Biometrie):<br/>Bindung wie W1
    G->>N: Entscheidung mit Signatur
    D->>D: Schlüssel des Geräts, Bindung, Frist,<br/>Einmalwert prüfen
```

### Bewertung

- **[Doku]** Ein Schlüssel in der Secure Enclave mit `[.privateKeyUsage, .biometryCurrentSet]` erlaubt nur Biometrie, ohne Gerätecode. Eine neue Biometrie macht den Schlüssel ungültig ([SecAccessControlCreateFlags](https://developer.apple.com/documentation/security/secaccesscontrolcreateflags), [Apple Developer Forums 122531](https://developer.apple.com/forums/thread/122531)). Das entspricht {{ ref("D31") }} besser als W1. **[Offen, Test des Eigentümers]**
- **[Annahme]** Die App zeigt die Fakten aus einer Nachricht, die der Daemon signiert hat. Die App signiert eine Nachricht, die sie selbst aufbaut. Das schließt eine veränderte Seite aus. Es schließt ein kompromittiertes Gerät nicht aus.
- **[Annahme]** Der Schlüssel bleibt auf dem Gerät. Er wird nicht synchronisiert.
- Der Daemon prüft eine ECDSA-Signatur über eine feste Nachricht. Das kann die Standardbibliothek ohne `go-webauthn`. Die Bindung ist dieselbe wie in W1.
- Ein Hinweis auf dem gesperrten Gerät braucht den Push-Dienst von Apple. **[Annahme]** Das braucht einen Schlüssel für APNs und eine Mitgliedschaft im Apple Developer Program. Der Hinweis darf keine Namen tragen, weil er über Apple läuft.
- Die App braucht Bau, Signatur, Verteilung, Aktualisierung und Tests auf iOS. **[Annahme]** Die freie Signatur für das eigene Gerät gilt nur sieben Tage. TestFlight und App Store brauchen die bezahlte Mitgliedschaft.
- Eine App mit der Plattform-API für Passkeys braucht Associated Domains. **[Doku]** Apple lädt die Datei `apple-app-site-association` über ein eigenes CDN. Nur `?mode=developer` lädt sie direkt vom Server ([Supporting associated domains](https://developer.apple.com/documentation/xcode/supporting-associated-domains)). **[Annahme]** Das CDN erreicht einen Knoten im Tailnet nicht. Eine App kann deshalb keinen Passkey für den Knoten anlegen. W2 nutzt daher einen eigenen Schlüssel, keinen Passkey.
- W2 ist ein eigenes Produkt: eine zweite Plattform, die {{ ref("D53") }} ausschließt („Daemon und Freigabe-App laufen nur auf macOS“).

### Zonen und Grenzen

W2 nutzt Z10 und B9 wie W1. Diese Zeilen ändern sich gegenüber W1:

| Maßnahme | Klasse mit W2 | Mechanismus |
|---|---|---|
| Der Mensch bestätigt mit Biometrie. | enforced (Annahme) | Zugriffskontrolle `biometryCurrentSet` ohne Gerätecode |
| Der Schlüssel bleibt auf einem Gerät. | enforced (Annahme) | Secure Enclave, keine Synchronisierung |
| Der Mensch sieht, was er signiert. | **not-provided** | Die App zeigt die Fakten. Ein kompromittiertes Gerät zeigt andere. |
| Die Anzeige stammt vom Daemon. | enforced (Annahme) | Signatur des Daemons, Schlüssel aus der Aufnahme |
| Ein Hinweis erreicht das Gerät ohne Namen. | inherited | Push-Dienst von Apple, neue Zone außerhalb der Kontrolle (Z7) |

## W3: Nur ein Hinweis und eine längere Wartezeit

### Ablauf

```mermaid
sequenceDiagram
    autonumber
    participant M as a38 mcp (vm-beispiel)
    participant D as Daemon
    participant N as Knoten a38-freigabe<br/>(nur lesen)
    participant B as Browser auf geraet-beispiel
    actor H as Mensch
    M->>D: Anfrage (O1)
    D->>D: Bündel, Frist für Anfragen aus einer Welt,<br/>etwa 30 min statt 2 min
    H->>B: öffnet die Liste
    B->>N: GET /wartend
    N-->>B: Liste: Welt, VM, Projekt, Zahl, Frist
    H->>H: geht zum Mac
    D->>H: Popup der Freigabe-App
    H-->>D: Touch ID
    D-->>M: Antwort wie B1
```

### Bewertung

- W3 ändert keine Entscheidung über die Freigabe. Touch ID am Mac bleibt die einzige Bestätigung ({{ ref("D7") }}, {{ ref("D40") }}).
- W3 ändert {{ ref("D30") }}: eine eigene Frist für Anfragen aus einer Welt.
- **[Annahme]** Eine Frist von Minuten überschreitet die Zeitgrenze mancher MCP-Clients ({{ ref("G36") }}). `a38 mcp` muss dann eine Antwort „wartet“ geben und erneut fragen. Das braucht einen neuen Ablauf im Protokoll.
- Ohne `pa` erreicht der Hinweis das Gerät nur auf zwei Arten: Der Mensch öffnet die Liste selbst, oder ein Push-Dienst trägt den Hinweis. **[Doku]** Web Push verschlüsselt den Inhalt Ende zu Ende ([RFC 8291](https://www.rfc-editor.org/rfc/rfc8291)). **[Annahme]** Safari auf iOS unterstützt Web Push nur für eine Web-App auf dem Home-Bildschirm. Der Push-Dienst sieht Zeitpunkt und Gerät.
- Die Liste zeigt Namen. Sie braucht dieselbe Sperre wie W1: eigener Knoten, `WhoIs`, Liste der Geräte. Sie braucht keinen Passkey.
- W3 löst {{ ref("G9") }} nicht. Der Mensch muss zum Mac. Es verkürzt nur den Umweg über eine abgelaufene Anfrage ({{ ref("RI8") }}).

### Zonen und Grenzen

| Maßnahme | Klasse | Mechanismus |
|---|---|---|
| Das Gerät erhält keinen Secret-Wert. | enforced | Liste nur mit Namen ({{ ref("D34") }}) |
| Das Gerät entscheidet nichts. | enforced | Der Listener hat nur `GET`. |
| Nur ein aufgenommenes Gerät sieht die Liste. | inherited und enforced | wie W1 |
| Ein Hinweis erreicht das Gerät von selbst. | **not-provided** ohne Push-Dienst | – |

## W4 und W5: weitere Wege

- **W4 Secure Payment Confirmation.** **[Doku]** Der Browser zeigt die Daten der Transaktion in einem eigenen Dialog. Die Seite kann ihn nicht verändern ([W3C SPC](https://www.w3.org/TR/secure-payment-confirmation/)). Chrome und Edge unterstützen SPC, Safari nicht ([caniuse](https://caniuse.com/wf-secure-payment-confirmation)). Der Dialog zeigt Zahlungsfelder: Empfänger, Betrag, Währung. **[Annahme]** Fakten einer Freigabe passen nur verbogen hinein. Auf einem iPhone ist der Weg nicht nutzbar.
- **W5 Hybrid-Verfahren.** **[Annahme]** Der Browser am Mac zeigt einen QR-Code. Das Telefon signiert über Bluetooth in der Nähe des Mac. Der Mensch muss am Mac sein. Der Weg löst die Frage nicht.

## Aufnahme des Schlüssels

Vorschlag des Projekts `pa`: Anlage nur in der Freigabe-App, Relying Party ist der volle Name des Knotens, UV verlangt. Der Spike prüft diesen Vorschlag.

- **[Annahme]** Die Freigabe-App am Mac kann den Passkey nicht selbst für das Gerät anlegen. Ein Passkey entsteht im Authenticator, den der Browser des Geräts nutzt. Die Plattform-API einer App braucht Associated Domains ([W2](#w2-eigene-app-mit-schlussel-in-der-secure-enclave)).
- Der Spike baut deshalb eine Aufnahme in zwei Schritten am Mac und einem Schritt am Gerät.

```mermaid
sequenceDiagram
    autonumber
    actor H as Mensch
    participant F as Freigabe-App (Mac)
    participant D as Daemon
    participant B as Browser auf geraet-beispiel
    participant A as Passkey
    H->>F: „Gerät aufnehmen“, Touch ID
    F->>D: Fenster öffnen
    D-->>F: Code (16 Zeichen, 5 min, einmal)
    F-->>H: Code anzeigen
    H->>B: https://a38-freigabe.…ts.net/aufnahme, Code eingeben
    B->>D: begin: Code
    D->>D: Code prüfen und verbrauchen,<br/>falscher Code schließt das Fenster
    D-->>B: Optionen: rpId, residentKey required, UV required,<br/>excludeCredentials, Attestierung none
    B->>A: navigator.credentials.create
    H->>A: Face ID oder Gerätecode
    A-->>B: Credential
    B->>D: finish
    D->>D: Herkunft, rpId, UV, BS-Regel prüfen,<br/>Credential speichern, unbestätigt
    D-->>B: Fingerabdruck
    D->>F: Fingerabdruck, Gerät aus WhoIs, Flags
    H->>H: vergleicht Fingerabdruck auf Gerät und Mac
    H->>F: bestätigen, Touch ID
    F->>D: Credential bestätigen
    Note over D: Audit: enrol_open, enrol_registered, enrol_confirmed
```

**[Gemessen]** `TestEnrolment`:

| Fall | Ergebnis |
|---|---|
| Fenster ohne Touch ID | `enrolment needs Touch ID at the Mac` |
| Registrierung ohne Fenster | `enrolment code is wrong, used or expired` |
| richtiger Code nach falschem Code | abgelehnt: der falsche Code schließt das Fenster |
| Code ein zweites Mal | abgelehnt |
| Code nach 5 min | abgelehnt |
| Registrierung von einer anderen Herkunft | `Error validating origin` |
| Registrierung ohne UV | `Error validating the authenticator response` |
| synchronisierter Passkey (BE, BS) im Standard | `synced passkey not allowed by config` |
| Bestätigung ohne Touch ID | abgelehnt |
| Freigabe mit unbestätigtem Credential | `credential is not confirmed at the Mac` |
| vollständige Aufnahme | Fingerabdruck, etwa `d4364dc9bebf4ebd` |

Bewertung:

- Relying Party ist der volle Name des Knotens, etwa `a38-freigabe.tailnet-beispiel.ts.net`. **[Gemessen]** Eine Assertion mit der Relying Party `tailnet-beispiel.ts.net` scheitert. **[Annahme]** Eine Umbenennung des Knotens macht jeden Passkey ungültig. Ein neuer Name des Tailnets ebenso.
- Der Code bindet die Aufnahme an eine Handlung am Mac. Ein Knoten in der Liste kann ohne Code keinen Passkey aufnehmen.
- Die Bestätigung des Fingerabdrucks am Mac bindet den Passkey an das Gerät, das der Mensch in der Hand hält. **[Annahme]** Ohne diesen Schritt nimmt ein anderer Knoten mit einem abgelesenen Code seinen eigenen Passkey auf.
- **[Doku]** Passkeys von Apple liefern keine Attestierung und eine AAGUID aus Nullen ([Apple Developer Forums 726208](https://developer.apple.com/forums/thread/726208)). Der Daemon kann nicht prüfen, wo der Schlüssel liegt. Er vertraut der Aufnahme.
- **[Doku]** Passkeys von Apple setzen BE und BS auf 1 ([Apple Developer Forums 742209](https://developer.apple.com/forums/thread/742209)). Der Passkey liegt dann in iCloud Keychain. Er liegt auch auf dem Mac und auf jedem Gerät mit derselben Apple-ID. **[Offen, Test des Eigentümers]**
- Folge: Mit einem Passkey von Apple ist „ein Schlüssel auf einem bestimmten Gerät“ nicht erreichbar. Der Eigentümer entscheidet: synchronisierte Passkeys erlauben, oder einen Sicherheitsschlüssel mit NFC verlangen. **[Annahme]** Ein Sicherheitsschlüssel mit NFC am iPhone liefert BE=0 und einen steigenden Zähler.

## Entscheidungen, die sich ändern

| Entscheidung | W1 | W2 | W3 |
|---|---|---|---|
| {{ ref("D6") }} Freigabe-UI als Swift-App über stdin und stdout | ergänzt: zweite Oberfläche im Daemon selbst (HTTP) | ergänzt: zweite App auf iOS | ergänzt: Liste nur lesen |
| {{ ref("D7") }} genau eine Bestätigung mit Touch ID | ersetzt: Touch ID **oder** Passkey mit UV; weiter genau eine Bestätigung je Bündel | ersetzt: Touch ID oder Biometrie in der App | unverändert |
| {{ ref("D30") }} eine Anfrage, zwei Minuten | ergänzt: Mac und Gerät zeigen dieselbe Anfrage; die erste gültige Entscheidung gilt | wie W1 | ersetzt für Anfragen aus einer Welt: längere Frist |
| {{ ref("D31") }} kein Standard-Button, 1,5 s, nur Touch ID | ergänzt: Verzögerung zusätzlich im Daemon (**[Gemessen]**); Ersatz durch Gerätecode möglich: **Widerspruch** | erfüllt mit `biometryCurrentSet` | unverändert |
| {{ ref("D34") }} kein Wert in Log und Anfrage | gilt für Seite und Audit (**[Gemessen]**) | gilt für die Nachricht an die App | gilt für die Liste |
| {{ ref("D35") }} jeder Fehler lehnt ab | ergänzt: eine abgelehnte Assertion lässt die Anfrage warten; die Frist lehnt ab | wie W1 | unverändert |
| {{ ref("D36") }} Audit-Log | ergänzt: Felder `way: geraet`, `device`, `cred_fp`, `binding`, `flags`; Ereignisse `approval_rejected`, `enrol_*` | wie W1 | ergänzt: `notice_via` |
| {{ ref("D40") }} echtes Backend nur mit `--ui app` | ergänzt: `--ui app` plus Gerät erlaubt, nur mit mindestens einem am Mac bestätigten Credential | wie W1 | unverändert |
| {{ ref("D44") }} Admin-Socket | bestätigt: eigener Listener ohne Admin-Befehle | wie W1 | wie W1 |
| {{ ref("D53") }} nur macOS | unverändert | **gebrochen**: zweite Plattform iOS | unverändert |

Zeilen der Security Boundaries, die sich ändern:

| Grenze | Maßnahme | Klasse heute | Klasse mit W1 |
|---|---|---|---|
| Schutzgut | Freigabe des Menschen: Nur der Mensch gibt frei, mit Touch ID. | Ziel | Ziel neu: mit Touch ID am Mac oder mit einem aufgenommenen Passkey |
| B2 | Nur Touch ID bestätigt eine Freigabe. | enforced | enforced für Touch ID oder Passkey mit UV; **not-provided** für „nur Biometrie“ auf dem Gerät |
| B2 | Eine gefälschte Freigabe ist mit dem echten Backend unmöglich. | enforced | enforced, wenn {{ ref("D40") }} um die Bedingung „bestätigtes Credential“ ergänzt wird |
| B2 | Ein anderer Prozess kann kein täuschend echtes Popup zeigen. | not-provided | not-provided; neu dazu: ein Browser kann eine täuschende Seite zeigen, aber keine gültige Assertion für sie erhalten |
| B2 | Ein Fehler, eine Ablehnung oder eine Zeitüberschreitung gibt nichts frei. | enforced | enforced, auch für eine abgelehnte Assertion (**[Gemessen]**) |
| B5 | Admin-Socket | enforced | unverändert; die Aufnahme eines Geräts läuft über die Freigabe-App und Touch ID |
| B6 | Nur der Mensch ändert die Konfiguration. | not-provided | not-provided; neu betroffen: die Liste der Geräte und Credentials. Ein Prozess desselben Benutzers trägt einen eigenen Passkey ein ({{ ref("RI5") }}). |
| Z7 | Außenwelt | – | neu: Name des Knotens und des Tailnets im öffentlichen Log der Zertifikate |

## Was ungelöst bleibt, wenn der Mac schläft

- Der Daemon liest die Werte auf dem Mac ({{ ref("D53") }}). Der Knoten der Seite läuft im Daemon. Schläft der Mac, gibt es weder Seite noch Auslieferung. Das gilt für W1, W2 und W3.
- **[Annahme]** Ein gesperrter Bildschirm hält den Daemon nicht an. W1 wirkt also, wenn der Mac wach und gesperrt ist. Das ist der Fall „Mensch nicht am Mac“, den W1 löst.
- **[Annahme]** Ein Mac im Ruhezustand weckt `tsnet` nicht für eine eingehende Verbindung. Der Ruhezustand des Mac muss dann aus sein, etwa am Netzteil. **[Offen, Test des Eigentümers]**
- Ein Mac, der aus ist, hat keine Lösung im Rahmen von {{ ref("D53") }}. Eine Lösung braucht einen Daemon mit Zugriff auf den Tresor auf einer Maschine, die immer läuft. Das ist eine neue Entscheidung gegen {{ ref("D53") }} und gegen den Schutz des Tokens im Schlüsselbund.
- {{ ref("RI8") }} bleibt: Der Agent wartet und erhält `timeout`.

## Kleinster Umfang und eigenes Produkt

Der kleinste Umfang, der {{ ref("G9") }} für den Fall „Mac wach, Mensch weg“ beantwortet:

1. Ein eigener `tsnet`-Knoten des Daemons im Tailnet des Eigentümers, mit `ListenTLS`.
2. Eine Seite mit HTML, CSP und etwa 40 Zeilen Skript; keine Bibliothek für das Frontend.
3. Prüfung mit `go-webauthn` und der Bindung aus diesem Bericht. Der Spike braucht dafür etwa 640 Zeilen Go ohne Tests.
4. Aufnahme mit Code und Bestätigung in der Freigabe-App.
5. Liste der Geräte und Credentials in der Konfiguration ({{ ref("D49") }}), Widerruf über den Admin-Socket.
6. Kein Hinweis: Der Mensch öffnet die Seite selbst.

Ein eigenes Produkt beginnt bei:

- einer App auf iOS (W2): Plattform, Signatur, Verteilung, APNs;
- einem Hinweis über einen Push-Dienst: neuer Dienst außerhalb der Kontrolle;
- einem Daemon, der ohne den Mac ausliefert.

## Vorschläge für den Designlauf

Der Spike legt kein Artefakt an und ändert keines. Die Titel sind Entwürfe für den Eigentümer.

### Use Cases

- **Neuer Use Case** „Der Mensch gibt eine Anfrage auf einem eigenen Gerät frei“: Ablauf wie [W1](#ablauf). Abweichungen: Gerät nicht in der Liste, Assertion abgelehnt, Frist abgelaufen, Mac hat schon entschieden.
- **Neuer Use Case** „Der Mensch nimmt ein Gerät auf und entfernt es“: Ablauf wie [Aufnahme](#aufnahme-des-schlussels); Entfernen über den Admin-Socket oder `a38 tui`.
- {{ ref("UC1") }} bleibt unverändert. {{ ref("UC4") }} ergänzen: Mac und Gerät zeigen dieselbe Anfrage.

### Entscheidungen (Entwürfe)

1. Der Daemon hat für die Freigabe auf dem Gerät einen eigenen `tsnet`-Knoten im Tailnet des Eigentümers, getrennt von den Knoten der Welten.
2. Die Relying Party ist der volle Name dieses Knotens. Der Knoten hat einen neutralen Namen.
3. Ein Passkey entscheidet nur nach Aufnahme mit Code und Bestätigung des Fingerabdrucks in der Freigabe-App mit Touch ID.
4. Die Challenge ist der Hash der Bindung aus Anfrage-ID, Hash der Anzeige, Entscheidung, Umfang, Ablauf und Einmalwert. Der Daemon berechnet sie selbst.
5. Eine Ablehnung braucht dieselbe Assertion wie eine Freigabe.
6. Der Daemon prüft die Verzögerung von 1,5 s selbst ({{ ref("D31") }}).
7. Eine abgelehnte Assertion beendet die Anfrage nicht.
8. Ein Zähler, der nicht steigt, lehnt ab; ein Zähler, der immer 0 ist, gilt.
9. Synchronisierte Passkeys (BS=1): erlaubt oder nicht, nach Wahl des Eigentümers.
10. Ersetzt {{ ref("D7") }}: Touch ID am Mac oder ein aufgenommener Passkey bestätigen ein Bündel einmal.
11. Ergänzt {{ ref("D40") }}: Mit dem echten Backend ist die Freigabe auf dem Gerät nur mit einem bestätigten Credential erlaubt.

### Gaps (Entwürfe)

- Der Mensch erfährt ohne Hinweis nicht, dass eine Anfrage wartet.
- UV auf dem Gerät erlaubt den Gerätecode; {{ ref("D31") }} verbietet einen Ersatz.
- Ein Passkey von Apple ist synchronisiert und liegt auch auf dem Mac.
- Das Verhalten des Knotens nach dem Schlaf des Mac ist offen.
- Widerruf und Wechsel eines Geräts sind offen.

### Risiken (Entwürfe)

- Der Mensch signiert, was der Browser zeigt; ein veränderter Browser zeigt anderes.
- Der Name des Knotens und des Tailnets steht in einem öffentlichen Log.
- Ein Prozess desselben Benutzers trägt einen eigenen Passkey in die Liste ein ({{ ref("RI5") }}).
- Freigabe aus der Ferne fördert blindes Bestätigen unterwegs ({{ ref("RI3") }}).
- Ein gestohlenes Gerät mit bekanntem Gerätecode gibt frei.

## Empfehlung

Der Spike empfiehlt W1 als kleinsten Umfang, mit drei Bedingungen:

- eigener Knoten im Tailnet des Eigentümers, nicht im Tailnet einer Welt;
- Aufnahme nur mit Code und Bestätigung in der Freigabe-App;
- Freigabe auf dem Gerät nur für dev, bis der Eigentümer {{ ref("D31") }} für das Gerät neu fasst.

Gründe:

- W1 hält `pa` vollständig aus dem Weg. Die Seite kommt vom Daemon. Der Daemon prüft jede Entscheidung selbst.
- W1 braucht keine eigene Kryptografie. `go-webauthn` prüft. Die Bindung ist ein Hash über eigene Daten.
- W1 bleibt auf macOS ({{ ref("D53") }}).
- **[Gemessen]** Alle verlangten Fälle (Wiederholung, veränderter Hash, falsche Herkunft, ohne UV, andere Anfrage) scheitern.
- W1 schützt nicht davor, dass der Mensch etwas anderes signiert, als er sieht. Das leistet auch W2 nicht. Das leistet heute auch das Popup am Mac nicht gegen einen Prozess desselben Benutzers.
- W2 bringt Biometrie ohne Gerätecode und einen Schlüssel auf einem Gerät. Es ist ein eigenes Produkt auf einer zweiten Plattform.
- W3 ist der Weg ohne neue Grenze für die Entscheidung. Er löst {{ ref("G9") }} nicht.

## Entscheidungen für den Eigentümer

1. Welcher Weg: W1, W2, W3 oder keiner?
2. Hängt der Knoten der Seite in einem eigenen Tailnet des Eigentümers oder in einer Welt?
3. Sind synchronisierte Passkeys (iCloud Keychain) erlaubt? Oder nur ein Sicherheitsschlüssel mit NFC?
4. Ist der Gerätecode als Ersatz für Biometrie auf dem Gerät hinnehmbar? Das widerspricht {{ ref("D31") }}.
5. Welche Umgebungen erreicht eine Freigabe auf dem Gerät? Vorschlag: nur dev.
6. Braucht eine Ablehnung eine Assertion, oder genügt ein Knoten aus der Liste?
7. Gibt es einen Hinweis auf das Gerät? Wenn ja: Web Push über Apple, ohne Namen?
8. Ist der Name des Knotens im öffentlichen Log der Zertifikate hinnehmbar?
9. Gilt der Ruhezustand des Mac als Grenze, oder bleibt der Mac am Netzteil wach?

## Offene Punkte

Diese Punkte braucht ein Test des Eigentümers mit einem echten Gerät und einem echten Tailnet:

- Anlage eines Passkeys für `a38-freigabe.<tailnet>.ts.net` in Safari auf iOS, mit einem Test-Konto, nicht mit einem echten Konto.
- Flags BE und BS, AAGUID und Zähler des echten Passkeys.
- Synchronisierung des Passkeys auf den Mac über iCloud Keychain.
- Dialog des Passkeys auf iOS: Was zeigt er? Fällt er auf den Gerätecode zurück?
- Zertifikat über `ListenTLS` für den Knoten und Eintrag im öffentlichen Log.
- Verhalten des Knotens nach dem Schlaf des Mac und bei gesperrtem Bildschirm.
- Für W2: Schlüssel mit `biometryCurrentSet` in einer Test-App auf dem eigenen Gerät.

## Quellen

WebAuthn und Browser:

- [W3C Web Authentication Level 3](https://www.w3.org/TR/webauthn-3/)
- [w3c/webauthn Issue 1386](https://github.com/w3c/webauthn/issues/1386), [w3c/webauthn PR 2020](https://github.com/w3c/webauthn/pull/2020)
- [web.dev: userVerification deep dive](https://web.dev/articles/webauthn-user-verification)
- [passkeys.dev: iOS](https://passkeys.dev/docs/reference/ios)
- [W3C Secure Payment Confirmation](https://www.w3.org/TR/secure-payment-confirmation/), [caniuse: SPC](https://caniuse.com/wf-secure-payment-confirmation)
- [RFC 8291: Message Encryption for Web Push](https://www.rfc-editor.org/rfc/rfc8291)

Apple:

- [Apple Developer Forums 712079: signCount](https://developer.apple.com/forums/thread/712079)
- [Apple Developer Forums 742209: BE und BS](https://developer.apple.com/forums/thread/742209)
- [Apple Developer Forums 726208: AAGUID](https://developer.apple.com/forums/thread/726208)
- [Supporting associated domains](https://developer.apple.com/documentation/xcode/supporting-associated-domains)
- [SecAccessControlCreateFlags](https://developer.apple.com/documentation/security/secaccesscontrolcreateflags), [Apple Developer Forums 122531](https://developer.apple.com/forums/thread/122531)

Tailscale:

- [tsnet](https://tailscale.com/kb/1244/tsnet)
- [Enabling HTTPS](https://tailscale.com/kb/1153/enabling-https)

`go-webauthn` v0.18.2, Quelltext:

- `webauthn/login_opt.go`: `WithChallenge`
- `webauthn/login.go`: `ValidateLogin`, `validateLogin`
- `webauthn/authenticator.go`: `UpdateCounter`
- `webauthn/types_session.go`: `SessionData`

Projekt:

- [Spike 70: Anfrage über das Tailnet](70-anfrage-ueber-das-tailnet.md)
- [Spike 20: Freigabe-UI](20-freigabe-ui.md)
- Projekt personal-assistant: Bericht im [Entwurfs-PR 65 im Projekt personal-assistant](https://github.com/seletz/personal-assistant/pull/65)
