---
title: "Spike: Daemon auf Linux"
description: "Der Spike prüft, ob a38 serve auf Linux in einer eigenen VM läuft, damit Agents auch ohne den Mac Zugangsdaten anfragen. Er misst das 1Password-SDK unter Linux, vergleicht Orte für das Token und beschreibt die Freigabe ohne Mac."
render_macros: true
tags:
  - Spike
  - Sicherheit
  - Linux
---
# Spike: Daemon auf Linux

Stand: 2026-12-18. Bezug: [Issue 204](https://github.com/seletz/passierschein/issues/204). Vorberichte: [Anfrage über das Tailnet](70-anfrage-ueber-das-tailnet.md), [Freigabe auf einem eigenen Gerät](80-freigabe-auf-einem-geraet.md), Bericht 81 „App für die Freigabe auf dem Gerät“ im [Entwurfs-PR 199](https://github.com/seletz/passierschein/pull/199).

Der Spike entscheidet nichts. Er vergleicht Wege und nennt die Entscheidungen für den Eigentümer. Das Thema ist nicht Teil von `0.3.0`.

Der Spike hat kein echtes Token, keinen Tresor, kein echtes Tailnet und kein echtes Gerät benutzt. Das Token ist ein erfundener Text. Ein gefälschter Server im selben Prozess spielt 1Password. Ein Gerät in Software steht für das Telefon. Die Messungen liefen in einer Wegwerf-VM auf dem Mac, angelegt mit dem vorhandenen Lima 2.3.1 (`limactl start --vm-type=vz --rosetta --mount-none template:debian-13`). Der Spike hat dafür nur das Image von Debian 13 heruntergeladen und VM und Image danach gelöscht. Der Code liegt unter `spikes/daemon-auf-linux/`.

## Frage

Kann `a38 serve` auf Linux in einer eigenen VM laufen, damit Agents in VMs auch dann Zugangsdaten anfragen, wenn der Mac aus ist? {{ ref("G9") }} nennt die Frage. {{ ref("D53") }} schließt den Weg heute aus.

Der Rahmen des Eigentümers vom 2026-12-18:

- Die Freigabe kommt von einem eigenen Gerät mit einer eigenen App (Weg W2 aus Bericht 80).
- App und Daemon hängen für die Freigabe in genau einem Tailnet. Die App hängt nicht in jeder Welt ([Issue 197](https://github.com/seletz/passierschein/issues/197)). Die Knoten des Daemons in den Welten bleiben ({{ ref("D81") }}).
- Mitteilungen sind Pflicht.
- Der Personal Assistant hält nie einen Wert und gibt nie frei ({{ ref("D82") }}).

## Kennzeichen der Aussagen

- **[Gemessen]** Ein Test oder ein Skript unter `spikes/daemon-auf-linux/` belegt die Aussage. Umgebung: Debian 13, Kernel 6.12, systemd 257, arm64, 2 Kerne, 2 GB Speicher, Go 1.27.5, SDK v0.4.1. Programme für amd64 liefen übersetzt durch Rosetta.
- **[Doku]** Eine Dokumentation belegt die Aussage. Die Quelle steht dabei.
- **[Quelltext]** Der Quelltext dieses Repositorys belegt die Aussage.
- **[Bericht 81]** Der Vorbericht belegt die Aussage.
- **[Annahme]** Ableitung ohne Beleg.
- **[Offen, Test des Eigentümers]** Die Aussage braucht ein echtes Token, ein echtes Gerät oder ein echtes Tailnet.

## Ergebnis

**Ja, technisch trägt der Weg.** Das 1Password-SDK läuft unter Linux ohne cgo. Schwer sind nicht Bau und Start. Schwer ist das Token: Es verlässt den Mac und liegt in einer Maschine, die immer läuft.

Die wichtigsten Befunde:

- **[Gemessen]** Das SDK baut für linux/amd64 und linux/arm64 mit `CGO_ENABLED=0` als statisches Programm. Der WebAssembly-Kern startet, meldet sich am gefälschten Server an und arbeitet.
- **[Gemessen]** Das echte `a38` braucht dafür nur andere Build-Bedingungen in drei Dateipaaren. `a38 serve --backend 1password` startet dann unter Linux.
- **[Gemessen]** Die Einstellung `MemoryDenyWriteExecute=yes` von systemd beendet den Kern mit `panic: permission denied`. Das ist unter Linux das Gegenstück zum Problem der Hardened Runtime ({{ ref("D59") }}).
- **[Gemessen]** Root in der VM liest das Token bei jedem geprüften Ort aus dem Speicher des Daemons. Kein Ort schützt vor Root.
- **[Gemessen]** Eine verschlüsselte Datei von systemd ohne TPM schützt nicht vor einer Kopie der ganzen Platte. Der Schlüssel liegt auf derselben Platte.
- **[Gemessen]** Ein Gerät kann den Daemon nach einem Neustart entsperren, ohne das Token zu sehen. Auf der Platte liegt dann kein Token, das ohne Gerät lesbar ist.
- **[Gemessen]** Zwei Daemons arbeiten getrennt. Ein Agent, der den falschen fragt, erhält `not_allowed`. Die Meldung nennt den richtigen Daemon nicht.
- Ohne die App auf dem Gerät hat ein Daemon auf Linux keine Freigabe. Die App kommt deshalb zuerst.

**Empfehlung:** zwei Daemons mit getrennten Aufgaben. Der Mac bedient die lokalen Agents. Die VM bedient die Welten, nur dev, mit eigenem Service Account. Der [Abschnitt Empfehlung](#empfehlung) nennt Gründe und Bedingungen.

## Was sich genau ändert

Heute liest nur der Mac aus 1Password. Mit einem Daemon in der VM gilt:

| Aussage | Heute | Mit Daemon in der VM |
|---|---|---|
| Maschinen mit Zugang zum Tresor | eine: der Mac | zwei: der Mac und die VM |
| Schutz des Tokens vor Prozessen desselben Benutzers | Schlüsselbund, an das Programm gebunden ({{ ref("D72") }}) | eigener Benutzer ohne andere Prozesse; kein Schlüsselbund |
| Schutz des Tokens vor dem Administrator | – | keiner |
| Wer außer dem Eigentümer an das Token kommt | niemand mit Absicht | der Betreiber des Hypervisors |
| Zeit, in der das Token im Speicher liegt | solange der Mac läuft | immer |
| Bestätigung der Freigabe | Touch ID am Mac | Biometrie auf dem Gerät |
| Läuft ein Agent neben dem Daemon? | ja ({{ ref("RI5") }}) | nein |

Die Freigabe schützt nur den Weg durch den Daemon. **Wer das Token hat, braucht keine Freigabe.** Er liest alle Vaults des Service Accounts, ohne Eintrag im Audit-Log von `a38`, bis der Eigentümer das Token widerruft.

## Was der Spike gebaut hat

| Datei | Inhalt |
|---|---|
| `daemon.go` | Modell des Daemons: Start ohne Token, Eingabe über stdin, Entsperren durch ein Gerät, Aufnahme und Entfernen eines Geräts |
| `daemon_test.go` | `TestStartIsLockedUntilStdin`, `TestDeviceUnlocksAfterRestart`, `TestEnrolmentWithoutMac`, `TestLossOfADevice` |
| `cmd/sdkstart` | Start des echten SDK-Kerns gegen den gefälschten Server aus [Spike 90](90-sitzung-des-sdk.md) |
| `cmd/tokenprobe` | hält ein erfundenes Token; ein zweiter Prozess sucht es in Speicher, Umgebung und Dateien |
| `vm/measure.sh` | Messungen zu SDK, systemd und Token in der VM |
| `vm/a38.sh` | Läufe des echten `a38` in der VM, auch mit zwei Daemons |

Grenzen der Testumgebung:

- Das gefälschte Konto hat keine Schlüssel. „Arbeitet“ heißt: Der Client kommt so weit wie in Spike 90.
- amd64 lief übersetzt. Die Zeiten für amd64 sagen nichts über echte Hardware.
- Die VM hatte kein TPM. Aussagen zum TPM kommen aus der Doku.
- Das Modell signiert das Angebot zum Entsperren nicht. Ein Produkt muss es signieren, wie Bericht 81 es für die Anfrage zeigt.

## Punkt 1: Was auf Linux fehlt

### Der heutige linux-Build

**[Gemessen]** `vm/a38.sh` ruft das unveränderte `a38` in der VM:

| Teil | Meldung oder Zustand heute | Was nötig ist |
|---|---|---|
| 1Password-Backend | `--backend 1password is not available on this platform` | Build-Bedingung in drei Dateipaaren |
| Ablage des Tokens | `token_source: keychain` gibt es nicht; `file` arbeitet | neue Quelle, siehe [Punkt 2](#punkt-2-wo-das-token-liegt) |
| Dienst | `a38 service: not available on this platform` | Unit für systemd |
| Freigabe | `--ui app` startet, aber jede Anfrage endet mit `ui_failed` | neuer Wert, etwa `--ui device` ({{ ref("D40") }}) |
| Auswertung | `a38 tui: not available on this platform`; `a38 audit` arbeitet | Entscheidung, ob `a38 tui` in der VM nötig ist ({{ ref("D57") }}) |
| Aufnahme einer VM | Befehl am Admin-Socket ({{ ref("D87") }}) | arbeitet über SSH, sobald er gebaut ist |

### Das 1Password-SDK ohne cgo

**[Gemessen]** `cmd/sdkstart`, ohne Netz:

| Messung | linux/arm64 | linux/amd64 (übersetzt) |
|---|---|---|
| statisch gebunden, `CGO_ENABLED=0` | ja | ja |
| Größe der Probe | 22,0 MB | 22,8 MB |
| erster Client, mit Übersetzung des Kerns und Anmeldung | 2,1 s | 5,9 s |
| zweiter Client im selben Prozess | 0,5 s | 1,1 s |
| größter Speicherbedarf | 173 MB | 222 MB |
| Kern arbeitet | ja | ja |

**[Gemessen]** Der Spike hat in einer Kopie des Repositorys die Build-Bedingungen von `sdk_darwin.go`, `serve_onepassword_darwin.go`, `selftest_darwin.go` und ihren Gegenstücken geändert. Sonst blieb der Code gleich.

| Messung am echten `a38` | linux/arm64 | linux/amd64 |
|---|---|---|
| Größe heute | 13,8 MB | 14,8 MB |
| Größe mit 1Password-Backend | 30,4 MB | 31,8 MB |
| `a38 selftest sdk-core` | läuft (1,6 s) | nicht ausgeführt |
| `a38 serve --backend 1password` mit erfundenem Token | startet, meldet `backend_locked` | nicht ausgeführt |

- **[Gemessen]** Der neue Build enthält weder `purego` noch die Pakete des Produkts für Schlüsselbund, LaunchAgent und `a38 tui` (`go list -deps`).
- **Folge für {{ ref("D42") }}:** Die VM der Agents braucht weiter den Build ohne 1Password. Der Daemon braucht deshalb ein **zweites** Artefakt für Linux. `scripts/linux-deps-check.sh` prüft dann zwei Listen: den Client streng wie heute und den Daemon ohne `purego` und Schlüsselbund.
- **[Offen, Test des Eigentümers]** Anmeldung bei 1Password mit einem echten Token unter Linux.

### Dienst mit systemd

**[Gemessen]** Der Kern läuft mit diesen Einstellungen: `User=a38`, `NoNewPrivileges=yes`, `ProtectSystem=strict`, `ProtectHome=yes`, `PrivateTmp=yes`, `ProtectProc=invisible`, `CapabilityBoundingSet=` (leer), `SystemCallFilter=@system-service`, `LimitCORE=0`, `MemorySwapMax=0`.

| Einstellung | Ergebnis | Grund |
|---|---|---|
| `MemoryDenyWriteExecute=yes` | **[Gemessen]** Absturz beim Start des Kerns | wazero schaltet beschriebenen Speicher auf ausführbar. **[Doku]** systemd nennt die Einstellung unverträglich mit Programmen, die zur Laufzeit Code erzeugen ([systemd.exec](https://man7.org/linux/man-pages/man5/systemd.exec.5.html)). |
| `Restart=` | Vorschlag: `no` | Ein Neustart hebt die Sperre nach einer Störung auf ({{ ref("D48") }}, {{ ref("D56") }}). Das gilt auch unter Linux. |

## Punkt 2: Wo das Token liegt

### Die Orte

| Ort | Kurzbeschreibung | Start ohne Mensch |
|---|---|---|
| L1 | Datei mit Modus `0600` für den Benutzer `a38` | ja |
| L2 | verschlüsselte Datei von systemd, Schlüssel auf der Platte (`systemd-creds --with-key=host`) | ja |
| L3 | verschlüsselte Datei von systemd, Schlüssel zusätzlich an das TPM gebunden (`host+tpm2`) | ja |
| L4 | Eingabe nach dem Start, nur im Speicher | nein: der Mensch braucht SSH |
| L5 | Datei verschlüsselt; der Schlüssel liegt nur auf den Geräten; ein Gerät entsperrt nach dem Start | nein: der Mensch braucht das Gerät |

### Angreifer je Ort

„Liest“ heißt: Der Angreifer erhält das Token.

| Angreifer | L1 | L2 | L3 | L4 | L5 |
|---|---|---|---|---|---|
| anderer Benutzer in der VM | nein **[Gemessen]** | nein **[Gemessen]** | nein | nein **[Gemessen]** | nein |
| Prozess desselben Benutzers `a38` | liest **[Gemessen]** | liest aus `/run/credentials` **[Gemessen]** | liest | nein, wenn der Daemon den Zugriff auf seinen Speicher sperrt **[Gemessen]** | wie L4 |
| Root in der laufenden VM | liest **[Gemessen]** | liest **[Gemessen]** | liest | liest **[Gemessen]** | liest |
| Kopie der Platte, Sicherung, Snapshot ohne Speicher | liest | liest **[Gemessen]** | nein **[Doku]** | nein **[Gemessen]** | nein **[Gemessen]** |
| nur die Token-Datei, ohne den Rest der Platte | liest | nein **[Gemessen]** | nein | keine Datei | nein **[Gemessen]** |
| Snapshot mit Speicher, Betreiber des Hypervisors | liest | liest | liest | liest | liest |
| Dieb der Platte, der den Daemon anderswo startet | liest | liest | nein **[Annahme]** | nein | nur, wenn der Mensch das Entsperren bestätigt |

Einzelheiten:

- **[Gemessen]** Im Standard liest ein Prozess desselben Benutzers den Speicher des Daemons (`ptrace_scope` steht auf 0). Mit `PR_SET_DUMPABLE` 0 endet der Versuch mit `permission denied`. `a38` setzt das heute nicht.
- **[Doku]** Wer das Recht `CAP_SYS_PTRACE` hat, umgeht diese Sperre ([ptrace](https://man7.org/linux/man-pages/man2/ptrace.2.html)). Root hat es.
- **[Gemessen]** `mlockall` scheitert mit der üblichen Grenze für den Dienst. `MemorySwapMax=0` oder eine VM ohne Auslagerung ersetzt es.
- **[Gemessen]** Der entschlüsselte Wert von L2 liegt in einem `tmpfs` mit `noswap` und Modus `0700`. Er verschwindet mit dem Ende des Dienstes.
- **[Doku]** `systemd-creds` wählt im Standard den Schlüssel der Platte und, wenn vorhanden, das TPM. Es bindet im Standard an kein PCR, also an keinen Zustand des Systemstarts ([systemd-creds](https://man7.org/linux/man-pages/man1/systemd-creds.1.html)).
- **[Annahme]** Das TPM einer VM ist Software des Hypervisors. Sein Betreiber kopiert es zusammen mit der Platte.
- Eine Umgebungsvariable scheidet aus ({{ ref("D72") }}).

### L4 und L5 im Ablauf

**[Gemessen]** `TestStartIsLockedUntilStdin` und `TestDeviceUnlocksAfterRestart`:

| Fall | Ergebnis |
|---|---|
| Anfrage vor der Eingabe des Tokens | `backend_locked` |
| Anfrage nach der Eingabe, Freigabe auf dem Gerät | geliefert |
| Platte nach der Eingabe (L4) | leer |
| Anfrage nach einem Neustart | `backend_locked` |
| Entsperren durch das Gerät (L5) | arbeitet |
| alte Antwort des Geräts nach einem Neustart | abgelehnt |
| fremdes Gerät öffnet das Angebot | scheitert |
| alter Schlüssel eines entfernten Geräts | abgelehnt |

So arbeitet L5:

1. Der Daemon verschlüsselt das Token mit einem zufälligen Schlüssel K.
2. Er verschließt K für jedes aufgenommene Gerät mit HPKE (P-256, Standardbibliothek von Go).
3. Nach einem Neustart schickt er dem Gerät nur das verschlossene K und einen frischen Schlüssel dieses Laufs.
4. Das Gerät öffnet K nach Biometrie und verschließt es für diesen Lauf.

Das Gerät sieht K, aber nie das Token und nie die verschlüsselte Datei. **[Gemessen]** Der Schritt auf dem Gerät besteht die Typprüfung von Swift mit einem Schlüssel der Secure Enclave und `biometryCurrentSet`. Der Spike hat ihn nicht ausgeführt. **[Offen, Test des Eigentümers]**

**Bewertung:** L4 ist der kleinste Weg ohne Token auf der Platte. L5 ist das Ziel, weil der Mensch unterwegs nach einem Neustart kein SSH braucht. L3 ist die Wahl, wenn der Daemon ohne Menschen starten muss. L1 und L2 sind nicht zu empfehlen.

## Ablauf

### Start

```mermaid
sequenceDiagram
    autonumber
    participant S as systemd (VM)
    participant D as Daemon (VM)
    participant W as Knoten der Welten
    participant P as APNs
    participant G as App auf geraet-beispiel
    S->>D: a38 serve --backend 1password --ui device
    D->>D: Konfiguration und Audit-Log prüfen
    D->>D: kein Token: gesperrt
    Note over D: Audit: Start, gesperrt
    D->>W: Knoten starten
    D-)P: fester Text: „Der Daemon wartet.“
    P-)G: Mitteilung
    W->>D: Anfrage einer VM
    D-->>W: backend_locked, keine Freigabeanfrage
```

### Eingabe des Tokens

```mermaid
sequenceDiagram
    autonumber
    actor H as Mensch
    participant T as Terminal, SSH zur VM
    participant D as Daemon (VM)
    participant O as 1Password
    participant G as App auf geraet-beispiel
    alt L4: Eingabe im Terminal
        H->>T: Befehl zum Entsperren, Token ohne Echo
        T->>D: Token über den Admin-Socket
    else L5: Entsperren durch das Gerät
        D-->>G: verschlossenes K, Schlüssel dieses Laufs,<br/>vom Daemon signiert
        G->>G: Signatur prüfen
        G-->>H: „Daemon entsperren? Start um 08:12“
        H->>G: Face ID oder Touch ID
        G->>D: K, verschlossen für diesen Lauf
        D->>D: Token mit K öffnen
    end
    D->>D: Token nur im Speicher
    D->>O: anmelden
    O-->>D: Sitzung
    Note over D: Audit: entsperrt, Weg, Gerät
```

### Eine Freigabe

```mermaid
sequenceDiagram
    autonumber
    participant M as a38 mcp (vm-beispiel)
    participant D as Daemon (VM)
    participant P as APNs
    participant G as App auf geraet-beispiel
    participant O as 1Password
    actor H as Mensch
    M->>D: Anfrage über den Knoten von welt-a
    D->>D: WhoIs, Aufnahme, Policy, Bündel
    Note over D: Audit: Anfrage
    D-)P: „Eine Anfrage wartet.“
    P-)G: Mitteilung
    H->>G: öffnet die App
    G->>D: Anfrage abholen (Tailnet der Freigabe)
    D-->>G: Anzeige mit Name des Daemons, signiert
    H->>G: Häkchen, „Freigeben“, Biometrie
    G->>D: Bindung mit Signatur
    D->>D: prüfen wie in Bericht 81
    Note over D: Audit: Entscheidung, Grant
    D->>O: Wert lesen
    O-->>D: Wert
    Note over D: Audit: Auslieferung
    D-->>M: Antwort
```

Der Mac kommt in keinem Ablauf vor.

## Punkt 3: Freigabe ohne Mac

### Was Touch ID und der Mac heute leisten

| Handlung | Heute oder im Vorschlag der Berichte 80 und 81 | Ohne Mac |
|---|---|---|
| eine Anfrage freigeben | Touch ID in der Freigabe-App ({{ ref("D7") }}) | Biometrie in der App auf dem Gerät |
| erstes Gerät aufnehmen | Touch ID am Mac, QR-Code am Bildschirm | Konsole der VM über SSH; der QR-Code steht im Terminal |
| weiteres Gerät aufnehmen | wie das erste | ein aufgenommenes Gerät bestätigt mit Biometrie, oder die Konsole |
| Gerät entfernen | Admin-Socket am Mac | anderes Gerät oder Konsole |
| VM aufnehmen ({{ ref("D87") }}) | Admin-Socket oder `a38 tui` | Konsole; später das Gerät |
| Grant widerrufen | Admin-Socket | Konsole; später das Gerät |
| Sperre nach einer Störung aufheben ({{ ref("D48") }}) | Admin-Socket | nur die Konsole |
| Token eingeben | Terminal am Mac | Terminal über SSH (L4) oder Gerät (L5) |
| Konfiguration ändern | Datei am Mac | Datei über SSH |

Die **Konsole** ersetzt den Mac für die Verwaltung. Ihr Schutz ist der Zugang über SSH. **[Annahme]** Ein SSH-Schlüssel in Hardware, der je Anmeldung eine Berührung verlangt, kommt Touch ID am nächsten. Wer die Konsole hat, nimmt ein eigenes Gerät auf und gibt sich selbst frei. Er braucht das aber nicht: Mit Root liest er das Token direkt.

### Aufnahme

**[Gemessen]** `TestEnrolmentWithoutMac`:

| Fall | Ergebnis |
|---|---|
| Anfrage ohne aufgenommenes Gerät | `ui_failed` |
| Fenster über das Netz öffnen | abgelehnt |
| falscher Code, danach der richtige | beide abgelehnt; das Fenster ist zu |
| Freigabe durch ein nicht bestätigtes Gerät | abgelehnt |
| ein Gerät bestätigt sich selbst | abgelehnt |
| die Konsole bestätigt das erste Gerät | arbeitet |
| das erste Gerät bestätigt das zweite | arbeitet |
| Signatur einer Freigabe, eingereicht für eine Verwaltung | abgelehnt |

Jede Handlung der Verwaltung hat eine eigene Kennung in der Signatur. Das Gerät verlangt dafür eine eigene Anzeige und eine eigene Bestätigung.

### Verlust des Geräts

**[Gemessen]** `TestLossOfADevice`:

| Lage | Weg | Ergebnis |
|---|---|---|
| ein zweites Gerät ist aufgenommen | Das zweite Gerät entfernt das verlorene. | Das verlorene Gerät gibt nichts mehr frei, auch keine offene Anfrage. |
| kein zweites Gerät | Die Konsole entfernt das Gerät. | Jede Anfrage endet mit `ui_failed`, bis ein neues Gerät aufgenommen ist. |
| kein zweites Gerät, Zugang über SSH lag nur auf dem Gerät | Die Konsole des Hypervisors. | Der Eigentümer braucht einen Zugang außerhalb des Geräts. |

- **[Bericht 81]** Ein Dieb mit dem Gerätecode gibt nichts frei, weil eine neue Biometrie den Schlüssel ungültig macht. Das ist aus der Doku belegt und nicht gemessen.
- Bei L5 erzeugt das Entfernen einen neuen Schlüssel K. Der alte öffnet nichts mehr (**[Gemessen]**).
- Das Token muss nach dem Verlust eines Geräts nicht wechseln. Das Gerät hat es nie gesehen.
- Vorschlag: mindestens zwei Geräte aufnehmen, etwa Telefon und Tablet.

### Umgebungen

{{ ref("D88") }} erlaubt einer Welt im Standard nur dev. Vorschlag: Der Daemon in der VM bedient **nur** dev. Seine Konfiguration und sein Service Account nennen keinen Vault aus test oder prod. Die Grenze liegt dann auch in 1Password und nicht nur in `a38`.

## Punkt 4: Ein Daemon oder zwei

### Die Aufteilungen

| Weg | Wer bedient was | Bewertung |
|---|---|---|
| S1 | nur der Mac (heute) | löst die Frage nicht |
| S2 | Mac: lokale Agents. VM: alle Welten. | **Empfehlung**: klare Regel, der Mac braucht keinen Knoten in den Welten |
| S3 | nur die VM, auch für Agents auf dem Mac | ein Audit-Log, aber lokale Agents brauchen das Netz; der Daemon verliert die Peer-Daten ({{ ref("D25") }}) |
| S4 | beide bedienen dieselben Welten, die VM springt ein | nicht zu empfehlen: doppelte Grants, zwei Logs für einen Vorgang, unklare Zuständigkeit |

Die Regel für S2: **Jede Quelle einer Anfrage hat genau einen Daemon.** Eine Welt steht in genau einer Konfiguration. Der Agent wählt den Daemon nicht. Die Konfiguration von `a38 mcp` nennt ihn.

### Was sich je Teil ergibt

| Teil | Verhalten mit S2 |
|---|---|
| Grants | Jeder Daemon hat eigene Grants im Speicher. Ein Grant gilt nie beim anderen. Das folgt aus {{ ref("D33") }}. |
| Audit-Log | Zwei Dateien mit zwei Hash-Ketten. **[Gemessen]** Jede Kette prüft für sich. Ein Zusammenführen ändert die Ketten; die Auswertung liest deshalb zwei Quellen. |
| Konfiguration | Zwei Dateien. Vorschlag: kein Abgleich durch `a38`. Jeder Daemon hat einen Namen, und die Anzeige nennt ihn. |
| Service Account | Je Daemon ein eigener. **[Doku]** Der Zugriff auf Vaults lässt sich nach der Anlage nicht ändern ([1Password](https://www.1password.dev/service-accounts/security/)). Ein neuer Vault braucht einen neuen Service Account. |
| Vault in beiden Konfigurationen | erlaubt, aber nur mit Absicht; jeder Daemon liest ihn mit seinem eigenen Token |
| App | Sie kennt zwei Daemons im selben Tailnet, jeden mit eigener Aufnahme und eigenem Schlüssel. |
| Höchstens eine Freigabeanfrage ({{ ref("D30") }}) | Die Regel gilt je Daemon. Die App muss selbst eine nach der anderen zeigen. |
| Version | Zwei Daemons können verschiedene Versionen haben. `a38 doctor` prüft nur den eigenen. |

### Was ein Agent beim falschen Daemon sieht

**[Gemessen]** `vm/a38.sh` mit zwei echten Daemons und dem Fake-Backend:

| Fall | Antwort |
|---|---|
| richtiger Daemon | Wert |
| Vault des anderen Daemons | `not_allowed: the policy does not allow the request` |
| Daemon ist aus | `daemon_unavailable: cannot connect to the daemon; the human must start "a38 serve"` |
| der andere Daemon, während einer aus ist | arbeitet weiter |

- Die Ablehnung erzeugt keine Freigabeanfrage. Sie steht im Audit-Log des gefragten Daemons.
- Die Meldung nennt den anderen Daemon nicht. Das ist richtig: Der Agent soll keinen Umweg suchen ({{ ref("RI8") }}). Der Mensch braucht den Hinweis. Vorschlag: `a38 doctor` zeigt ihn, nicht der Agent.
- Über das Tailnet lehnt ein Daemon eine VM ohne Aufnahme schon vor der Anfrage ab ({{ ref("D84") }}).

## Punkt 5: Welche VM

### Orte

| Ort | Betreiber | Vorteil | Nachteil |
|---|---|---|---|
| V1 | VM auf eigener Hardware des Eigentümers | Nur der Eigentümer liest Platte und Speicher. | Der Eigentümer sorgt selbst für Strom, Netz und Updates. |
| V2 | VM auf einem gemeinsam betriebenen Hypervisor | läuft zuverlässig | Jeder Administrator des Hypervisors liest das Token. |
| V3 | VM bei einem Cloud-Anbieter | läuft zuverlässig | Anbieter und jeder Inhaber des Cloud-Kontos kommen an Platte und Speicher. |
| V4 | dieselbe Maschine wie die VMs der Agents | keine neue Hardware | Ein Ausbruch aus einer VM erreicht Agent und Daemon auf demselben Host. |
| V5 | kein Linux: ein zweiter Mac, der immer läuft | {{ ref("D42") }} und der Schlüsselbund bleiben; {{ ref("D53") }} bleibt für den Daemon | neue Hardware; der LaunchAgent braucht eine angemeldete Sitzung, nach einem Neustart also einen Menschen |

Vorschlag: V1, getrennt vom Host der Agents. Regeln für die VM:

- nur `a38`, kein Agent, kein anderer Dienst, kein zweiter Benutzer;
- SSH nur aus dem Tailnet der Freigabe und nur vom Eigentümer;
- verschlüsselte Platte, keine Auslagerung, kein Snapshot mit Speicher;
- kein Port nach außen, außer den Knoten im Tailnet;
- ausgehend nur 1Password, Tailscale, APNs, Zeit und Updates.

V5 ist die ehrliche Gegenprobe: Wer einen zweiten Mac hat, braucht keinen Daemon für Linux. Er braucht trotzdem die App und das Entsperren nach einem Neustart.

### Ist ein Einbruch schlimmer als am Mac?

| Frage | Einbruch am Mac | Einbruch in der VM |
|---|---|---|
| Was liest der Angreifer aus 1Password? | alle Vaults der Service Accounts; dazu die Desktop-App, sobald sie entsperrt ist | nur die Vaults des Service Accounts der VM |
| Was braucht er? | einen Prozess des Benutzers; der Schlüsselbund hält ihn teilweise auf | Root oder den Hypervisor; dann hält ihn nichts auf |
| Läuft dort fremder Code? | ja: Agents, Browser, viele Programme | nein, nach den Regeln oben |
| Merkt es der Mensch? | eher: Dialog des Schlüsselbunds, der Mensch sitzt davor | kaum: Niemand sitzt davor |
| Wie lange wirkt es? | solange der Mac läuft | durchgehend |
| Führt der Einbruch weiter? | ja: über SSH des Eigentümers auch in die VM | nicht zum Mac, wenn die VM dort keinen Zugang hat |

**Antwort:** Ein Einbruch in der VM ist im Umfang **nicht schlimmer**, wenn der Service Account nur die dev-Vaults der Welten liest. Er ist schwerer zu bemerken. Mit einem breiten Service Account ist er schlimmer.

**Die Gesamtlage wird in jedem Fall ungünstiger.** Es gibt zwei Orte für einen Angriff statt einem. Ein Einbruch am Mac erreicht weiter alles.

Was den Schaden begrenzt:

- **[Doku]** Ein Widerruf entzieht den Zugriff sofort ([1Password](https://www.1password.dev/service-accounts/manage-service-accounts/)).
- **[Doku]** Ein Nutzungsbericht zeigt, welche Items ein Service Account liest ([1Password](https://www.1password.dev/service-accounts/)). Ein Zugriff ohne Eintrag im Audit-Log ist dort sichtbar. Der Eigentümer muss beide vergleichen.
- Eine Beschränkung des Tokens auf eine IP-Adresse nennt die Doku von 1Password nicht.

## Zonen und Grenzen

Z10, B9 und B10 stehen in den Berichten 80 und 81. Z11, Z12, B11 und B12 sind Entwürfe.

| Zone | Inhalt | Vertrauen |
|---|---|---|
| Z2 Daemon | gibt es zweimal: auf dem Mac und in der VM | vertraut |
| Z11 VM des Daemons (Vorschlag) | Betriebssystem, Root, Dateien und SSH-Zugang der VM | vertraut; Root entspricht dem Token |
| Z12 Hypervisor (Vorschlag) | Host, Betreiber, Sicherungen, virtuelles TPM | vertraut, extern; liest Platte und Speicher |

| Grenze | Zwischen | Transport | Was die Grenze überquert |
|---|---|---|---|
| B3 Backend | Z2 (VM) → Z4 | Go-SDK von 1Password | wie heute, aber aus einer zweiten Maschine |
| B9 Freigabe auf dem Gerät | Z2 ↔ Z10 | Knoten im Tailnet der Freigabe | Anzeige, Entscheidung; neu: Entsperren und Verwaltung, nie das Token |
| B11 Konsole (Vorschlag) | Z1 → Z11 | SSH, dann Admin-Socket | Token (L4), Aufnahme, Konfiguration |
| B12 Host (Vorschlag) | Z12 → Z11 | Platte und Speicher der VM | alles |

Maßnahmen:

| Maßnahme | Klasse | Mechanismus | Nachweis |
|---|---|---|---|
| Nur der Daemon liest das Token, kein anderer Benutzer der VM. | inherited | Rechte von Linux, eigener Benutzer | Spike: `vm/measure.sh` |
| Ein Prozess desselben Benutzers liest das Token nicht. | enforced mit L4 und L5 | `PR_SET_DUMPABLE` 0, keine lesbare Datei | Spike: `vm/measure.sh` |
| Root liest das Token nicht. | **not-provided** | Root liest den Speicher. | Spike: `vm/measure.sh` |
| Der Betreiber des Hypervisors liest das Token nicht. | **not-provided** | Er liest Platte und Speicher. | – |
| Eine Kopie der Platte enthält kein lesbares Token. | enforced mit L4 und L5; inherited mit L3; **not-provided** mit L1 und L2 | siehe [Punkt 2](#punkt-2-wo-das-token-liegt) | Spike: `TestDeviceUnlocksAfterRestart`, `vm/measure.sh` |
| Nach einem Neustart liefert der Daemon erst nach einer Handlung des Menschen. | enforced mit L4 und L5 | Start ohne Token, `backend_locked` | Spike: `TestStartIsLockedUntilStdin` |
| Das Gerät erhält das Token nicht. | enforced | nur der Schlüssel K überquert B9 | Spike: `TestDeviceUnlocksAfterRestart` |
| Nur Konsole oder aufgenommenes Gerät nimmt ein Gerät auf. | enforced | Code, Bestätigung, eigene Kennung der Signatur | Spike: `TestEnrolmentWithoutMac` |
| Kein Agent läuft neben dem Daemon. | inherited | Aufbau der VM | – |
| Nur der Mensch ändert die Konfiguration. | inherited, heute **not-provided** | kein Prozess des Agents in der VM; Root kann sie ändern | – |
| Der Zugang ist auf die dev-Vaults der Welten begrenzt. | inherited | Rechte des eigenen Service Accounts | offen, Test des Eigentümers |
| Eine Änderung am Audit-Log durch Root ist erkennbar. | **not-provided** | Root berechnet die Kette neu ({{ ref("D37") }}). | – |
| Der Zustand der Knoten ist geschützt. | **not-provided** gegen eine Kopie der Platte | **[Doku]** `tailscaled` verschlüsselt seinen Zustand mit einem TPM; für `tsnet` nennt die Doku nichts ([Tailscale](https://tailscale.com/kb/1596/secure-node-state-storage)). | – |

## Entscheidungen, die sich ändern

| Entscheidung | Änderung |
|---|---|
| {{ ref("D53") }} nur macOS | **ersetzt**: Der Daemon läuft auch unter Linux, nur mit Freigabe auf dem Gerät. |
| {{ ref("D42") }} linux-Build ohne 1Password | **ersetzt**: Der Client für Linux bleibt ohne 1Password. Ein zweites Artefakt für den Daemon enthält es. |
| {{ ref("D7") }} eine Bestätigung mit Touch ID | ersetzt wie in Bericht 81; in der VM gilt nur das Gerät |
| {{ ref("D31") }} nur Touch ID | Text ergänzt um Biometrie auf dem Gerät |
| {{ ref("D40") }} echtes Backend nur mit `--ui app` | ergänzt: auch `--ui device`, nur mit einem bestätigten Gerät; ohne Gerät `ui_failed` |
| {{ ref("D30") }} eine Anfrage, zwei Minuten | Die Regel gilt je Daemon; die Frist ist offen wie in Bericht 81. |
| {{ ref("D44") }} Admin-Socket | bleibt; SSH führt zum Socket; einzelne Handlungen kommen signiert vom Gerät |
| {{ ref("D72") }} Token im Schlüsselbund | ergänzt: eigene Quelle für Linux (L4, dann L5) |
| {{ ref("D73") }} Token beim Start, kein Neuladen | ergänzt: Der Daemon startet unter Linux gesperrt und erhält das Token danach. |
| {{ ref("D79") }} Tokens nebeneinander lesen | unter Linux ohne Wirkung; ein Entsperren öffnet alle Konten |
| {{ ref("D56") }} LaunchAgent ohne Neustart | ergänzt: Unit für systemd mit `Restart=no` |
| {{ ref("D59") }} Entitlement | Gegenstück: kein `MemoryDenyWriteExecute` |
| {{ ref("D3") }} Unix-Socket | bleibt am Mac; in der VM nur für die Konsole |
| {{ ref("D81") }} Knoten je Welt | bleibt; die Knoten liegen in der VM |
| {{ ref("D82") }} Personal Assistant | bleibt; er läuft nicht neben dem Daemon der VM, {{ ref("RI18") }} entfällt dort |
| {{ ref("D86") }} Beitrittsschlüssel über stdin | bleibt, über SSH |
| {{ ref("D87") }}, {{ ref("D91") }} Aufnahme einer VM | bleiben, über die Konsole |
| {{ ref("D88") }} Umgebungen je Welt | verschärft: nur dev |
| {{ ref("D89") }} `tsnet` ohne Upload | bleibt; der Satz „kein unterstützter Betrieb“ zu Linux entfällt |
| {{ ref("D90") }}, {{ ref("D93") }} Felder im Audit-Log | ergänzt: Name des Daemons, Gerät, Ereignisse für Sperren und Entsperren |
| {{ ref("D94") }}, {{ ref("D95") }} neue Verbindung | bleiben |
| {{ ref("D70") }}, {{ ref("D71") }}, {{ ref("D74") }} bis {{ ref("D78") }}, {{ ref("D83") }} bis {{ ref("D85") }}, {{ ref("D92") }} | unverändert, je Daemon |

Zeilen der [Security Boundaries](../../design/50-security-boundaries.md):

| Grenze | Maßnahme | Klasse heute | Klasse in der VM |
|---|---|---|---|
| Schutzgut | Zugriff auf 1Password: Nur der Daemon nutzt den Zugriff. | Ziel | Ziel neu: zwei Daemons, je ein Service Account |
| B2 | Nur Touch ID bestätigt eine Freigabe. | enforced | ersetzt durch Biometrie auf dem Gerät (Bericht 81) |
| B3 | Nur der Daemon enthält Code für 1Password. | enforced | enforced, mit zwei Artefakten und zwei Prüfungen |
| B3 | Das Token ist vor anderen Prozessen des Benutzers geschützt. | **not-provided** | enforced mit L4 und L5 |
| B5 | Admin-Socket | enforced | enforced; der Zugang über SSH ist inherited |
| B6 | Nur der Mensch ändert die Konfiguration. | **not-provided** | inherited |

{{ ref("G62") }} gilt auch unter Linux: Alle Konten teilen einen Kern des SDK. Ein hängendes Konto bremst die anderen.

## Entwürfe für den Designlauf

Der Spike legt kein Artefakt an und ändert keines.

### Entscheidungen

1. Der Daemon läuft auch unter Linux in einer eigenen VM. Dort gibt nur ein aufgenommenes Gerät frei.
2. Der Daemon für Linux ist ein eigenes Artefakt. Der Client für die VM der Agents bleibt ohne 1Password.
3. Jede Quelle einer Anfrage hat genau einen Daemon: lokale Agents den Mac, jede Welt die VM.
4. Der Daemon in der VM hat einen eigenen Service Account, der nur dev-Vaults der Welten liest.
5. Der Daemon startet unter Linux gesperrt. Das Token kommt aus dem Terminal und bleibt im Speicher.
6. Ein Gerät entsperrt den Daemon mit einem Schlüssel, den es verschlossen aufbewahrt bekommt. Das Gerät sieht das Token nie.
7. Das erste Gerät nimmt die Konsole auf. Ein aufgenommenes Gerät bestätigt weitere Geräte.
8. Das Entfernen eines Geräts beendet seine Grants und wechselt den Schlüssel K.
9. Der Daemon sperrt den Zugriff auf seinen Speicher für Prozesse desselben Benutzers.
10. Die Unit nutzt `Restart=no` und verzichtet auf `MemoryDenyWriteExecute`.
11. Jeder Daemon hat einen Namen. Anzeige und Audit-Log nennen ihn.

### Gaps

- Anmeldung mit einem echten Token unter Linux, auch auf echter amd64-Hardware.
- Auswertung über zwei Audit-Logs in `a38 tui`.
- Anker für die Hash-Kette außerhalb der VM. Idee: Das Gerät merkt sich bei jeder Freigabe den letzten Hash.
- Aktualisierung des Daemons in der VM; jede Aktualisierung sperrt ihn.
- Schutz von Knotenschlüssel, Signaturschlüssel und APNs-Schlüssel auf der Platte der VM ({{ ref("G57") }}).
- Vergleich des Nutzungsberichts von 1Password mit dem Audit-Log.
- Wie der Mensch ein echtes Entsperren von einem gefälschten unterscheidet.
- Aufhebung einer Störung von unterwegs ({{ ref("D48") }}).

### Risiken

- Root oder der Betreiber des Hypervisors liest das Token und umgeht jede Freigabe.
- Ein Einbruch in der VM bleibt lange unbemerkt.
- Ein Dieb der Platte startet eine Kopie und bittet das Gerät um das Entsperren. Der Mensch bestätigt aus Gewohnheit ({{ ref("RI3") }}).
- Der Daemon bleibt nach einem Neustart in der Nacht gesperrt. Die Agents suchen Umwege ({{ ref("RI8") }}).
- Zwei Konfigurationen laufen auseinander.
- Ein verlorenes Gerät ohne zweites Gerät und ohne Zugang über SSH sperrt den Eigentümer aus.
- Pflege einer zweiten Plattform und einer VM ({{ ref("RI10") }}).

## Empfehlung

**S2 mit V1 und L4, später L5: der Mac für lokale Agents, eine eigene VM für die Welten, nur dev, eigener Service Account, Token nur im Speicher.**

Der Grund: Nur dieser Weg beantwortet {{ ref("G9") }}, und er hält den Schaden klein. Ein Einbruch in der VM trifft nur dev-Vaults der Welten. Diese Werte gibt `a38` den Agents der Welten ohnehin nach einer Freigabe.

Bedingungen:

- Die App auf dem Gerät ist vorher gebaut und geprüft. Ohne sie liefert der Daemon nichts aus.
- Der Eigentümer betreibt die VM und ihren Host allein. Ist das nicht möglich, rät der Spike vom Daemon in der VM ab.
- Der Service Account liest keinen Vault aus test oder prod.

Was dagegen spricht: Das Token verlässt den Mac, und niemand schützt es vor Root. Wer das nicht hinnimmt, bleibt bei S1 oder wählt V5.

### Kleinster erster Schritt

Ein Daemon unter Linux, der **nichts ausliefern kann**:

1. zweites Artefakt für Linux mit 1Password-Backend, dazu die zweite Prüfung der Abhängigkeiten;
2. Start ohne Token, Eingabe im Terminal, Token nur im Speicher;
3. Unit für systemd mit den gemessenen Einstellungen;
4. `a38 doctor` zeigt den Zustand des Kontos;
5. keine Freigabe: Jede Anfrage endet mit `ui_failed`.

Der Eigentümer prüft damit die Anmeldung mit dem Test-Vault `passierschein.dev`. Der Schritt hat keinen neuen Weg für einen Wert. Danach folgt der Teil der App im Daemon aus Bericht 81. Er ist für Mac und VM derselbe.

## Entscheidungen für den Eigentümer

| Nr. | Frage | Optionen | Vorschlag |
|---|---|---|---|
| 1 | Darf das Token eines Service Accounts in eine VM? | ja; nein (dann S1 oder V5) | ja, nur mit den Bedingungen oben |
| 2 | Welche Aufteilung gilt? | S1; S2; S3; S4 | S2 |
| 3 | Wo läuft die VM? | V1; V2; V3; V4; V5 | V1 |
| 4 | Wo liegt das Token? | L1; L2; L3; L4; L5 | L4, dann L5 |
| 5 | Darf der Daemon ohne Menschen starten? | ja (dann L3); nein | nein |
| 6 | Welche Umgebungen bedient die VM? | nur dev; dev und test; alle | nur dev |
| 7 | Eigener Service Account für die VM? | ja; derselbe wie am Mac | ja |
| 8 | Darf ein Vault in beiden Konfigurationen stehen? | ja, mit Absicht; nie | ja, mit Absicht |
| 9 | Wer nimmt ein weiteres Gerät auf? | nur Konsole; Konsole oder Gerät | Konsole oder Gerät |
| 10 | Sind zwei Geräte Pflicht? | ja; nein, mit Warnung | nein, mit Warnung in `a38 doctor` |
| 11 | Wie ist die Konsole geschützt? | SSH-Schlüssel in Datei; SSH-Schlüssel in Hardware; nur Konsole des Hypervisors | SSH-Schlüssel in Hardware |
| 12 | Wie heißt das zweite Artefakt, und wie entsteht es? | Build-Tag im selben Programm; eigenes Programm | Build-Tag, eigener Name im Release |
| 13 | Wann beginnt die Arbeit? | vor der App; nach der App; nie | erster Schritt jederzeit, Rest nach der App |

## Offene Punkte

Diese Punkte braucht ein Test des Eigentümers:

- Anmeldung und Lesen mit dem echten SDK unter Linux, Test-Vault, eigenes Token.
- L5 mit einem Schlüssel der echten Secure Enclave.
- Dauer von der Mitteilung bis zum Entsperren.
- Verhalten der Knoten der Welten in der VM nach einem Neustart.
- L3 mit dem TPM des gewählten Hypervisors.

Annahmen, die der Eigentümer bestätigt:

- „Genau ein Tailnet“ meint den Weg der Freigabe, nicht die Knoten der Welten.
- Der Eigentümer kann eine VM allein betreiben, samt Host.
- Die Agents der Welten brauchen unterwegs nur dev.

## Quellen

Der Spike hat die Dokumentation am 2026-12-18 abgerufen.

- systemd: [Credentials](https://systemd.io/CREDENTIALS/), [systemd-creds](https://man7.org/linux/man-pages/man1/systemd-creds.1.html), [systemd.exec](https://man7.org/linux/man-pages/man5/systemd.exec.5.html)
- Linux: [PR_SET_DUMPABLE](https://man7.org/linux/man-pages/man2/PR_SET_DUMPABLE.2const.html), [ptrace](https://man7.org/linux/man-pages/man2/ptrace.2.html)
- 1Password: [Service Accounts](https://www.1password.dev/service-accounts/), [Verwaltung](https://www.1password.dev/service-accounts/manage-service-accounts/), [Sicherheit](https://www.1password.dev/service-accounts/security/)
- Tailscale: [Secure node state storage](https://tailscale.com/kb/1596/secure-node-state-storage)
- Projekt: [Spike 50](50-token-im-schluesselbund.md), [Spike 60](60-hardened-runtime-wasm.md), [Spike 70](70-anfrage-ueber-das-tailnet.md), [Spike 80](80-freigabe-auf-einem-geraet.md), Bericht 81 im [PR 199](https://github.com/seletz/passierschein/pull/199), [Spike 90](90-sitzung-des-sdk.md)
