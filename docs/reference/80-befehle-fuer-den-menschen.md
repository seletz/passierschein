---
title: Befehle für den Menschen
description: "a38 grants, fault, config, service, doctor, audit und tui: Argumente, Ausgabe und Exit-Codes."
render_macros: true
tags:
  - Thema/Betrieb
---
# Befehle für den Menschen

Diese Befehle bedient der Mensch.
Ein Agent hat keinen Zugang zu ihnen: Die Befehle `grants`, `fault` und `doctor` sprechen mit dem Daemon über den Admin-Socket.
Der Agent-Socket lehnt die Nachrichten des Admin-Sockets ab.
Ein Befehl zeigt nie einen Secret-Wert.

Alle Befehle lesen die Konfigurationsdatei mit `--config <datei>`.
Ohne das Argument gilt `A38_CONFIG`, danach der Standardort.
Die Befehle `grants`, `fault`, `doctor`, `config path`, `config show`, `config validate`, `config account list`, `config vault list`, `config project list` und `config onepassword-token status` kennen `--json`.

Die Schalter dürfen vor und nach den Argumenten stehen.
`a38 grants revoke <grant-id> --config <datei>` und `a38 grants revoke --config <datei> <grant-id>` sind gleich.
Ein `--` beendet die Schalter.

## Exit-Codes

| Code | Bedeutung |
|---|---|
| 0 | Der Befehl ist gelungen. |
| 1 | Der Befehl ist gescheitert, oder `doctor` hat einen Befund. |
| 2 | Der Aufruf ist falsch. |

Läuft der Daemon nicht, nennen `grants` und `fault` den Grund und enden mit 1.

## a38 serve

`a38 serve` startet den Daemon.
Der Mensch startet ihn, nicht der Agent.

| Schalter | Bedeutung |
|---|---|
| `--config <datei>` | Konfigurationsdatei, siehe oben. |
| `--backend fake\|1password` | Das Backend. Ein echtes Backend verlangt `--ui app` ({{ ref("D40") }}). `1password` gibt es nur im macOS-Build; unter Linux bricht der Start mit „not available on this platform“ ab ({{ ref("D42") }}). |
| `--fake-file <datei>` | YAML-Datei des Fake-Backends. Pflicht mit `--backend fake`. |
| `--ui app\|auto-approve\|auto-deny\|script` | Die Freigabe. `app` startet die Freigabe-App. Die anderen Werte sind nur mit dem Fake-Backend erlaubt. `app` mit dem Fake-Backend ist erlaubt, um die Oberfläche zu testen. |
| `--ui-script <befehl>` | Programm der Freigabe mit `--ui script`. |
| `--ui-app <pfad>` | Pfad der Freigabe-App mit `--ui app`. |

### Konfiguration des 1Password-Backends

Die Konfiguration nennt die 1Password-Konten ({{ ref("D71") }}).
Jedes Konto hat einen eigenen Service Account und ein eigenes Token.
Jeder Vault nennt sein Konto ({{ ref("D70") }}); es gibt kein Standardkonto.

```yaml
vaults:
  - name: beispiel.app.k8s-dev
    environment: dev
    account: privat
  - name: datenbank-dev
    environment: dev
    account: firma
backend:
  onepassword:
    accounts:
      - name: privat
      - name: firma
        token_source: file
        token_file: ~/.config/a38/onepassword-token-firma
```

| Schlüssel | Standard | Bedeutung |
|---|---|---|
| `backend.onepassword.accounts[].name` | – (Pflicht) | Name des Kontos in `a38`. Kleinbuchstaben, Ziffern und Bindestrich, 1 bis 32 Zeichen, am Anfang ein Buchstabe oder eine Ziffer. Jeder Name nur einmal. `service-account` ist gesperrt. |
| `backend.onepassword.accounts[].token_source` | `keychain` | Quelle des Tokens: `keychain` (Schlüsselbund von macOS) oder `file` (Token-Datei). Ein anderer Wert verhindert das Laden der Konfiguration. |
| `backend.onepassword.accounts[].token_file` | `$XDG_CONFIG_HOME/a38/onepassword-token-<name>`, ohne die Variable `~/.config/a38/onepassword-token-<name>` | Token-Datei des Kontos. Nur `--backend 1password` mit `token_source: file` liest sie. Zwei Konten mit derselben Datei sind ein Fehler. |
| `vaults[].account` | – (Pflicht) | Name des Kontos des Vaults. Das Konto muss in `accounts` stehen. |

Ein Konto ohne Vault ist erlaubt; der Daemon liest sein Token nicht, und `a38 doctor` nennt es als Hinweis.
Der Name eines Vaults ist über alle Konten eindeutig ({{ ref("G41") }}).
Die Referenz des Agents nennt kein Konto; der Daemon findet das Konto über den Vault.

Die Schlüssel `backend.onepassword.token_source` und `backend.onepassword.token_file` direkt unter `onepassword` stammen aus der Konfiguration mit einem Token.
Sie verhindern das Laden ({{ ref("D75") }}).
Die Meldung nennt den Umbau; die Schritte stehen in [Mehrere 1Password-Konten einrichten](../how-to/31-mehrere-1password-konten.md#von-einem-token-auf-konten-umstellen).

Die Quelle `keychain` ist der Standard ({{ ref("D72") }}).
Der Daemon liest dann den Eintrag mit dem Dienst `a38.onepassword` und dem Konto `<name>` im Anmelde-Schlüsselbund.
`a38 config onepassword-token set --account <name>` legt ihn an (siehe [a38 config](#a38-config)).
Wartet der Schlüsselbund länger als zwei Minuten, zum Beispiel auf einen Dialog von macOS, gilt das Token des Kontos als fehlend.

Die Quelle `file` ist der Ausweichweg für Entwicklung und CI.
Die Token-Datei ist eine reguläre Datei, gehört dem Benutzer und hat genau den Modus `0600`.
Jeder Prozess desselben Benutzers kann die Datei lesen, auch ein Agent ({{ ref("RI5") }}).
`A38_CONFIG` verschiebt die Token-Datei nicht.

Beim Start ({{ ref("D73") }}):

- Der Daemon liest das Token jedes Kontos einmal, in der Reihenfolge der Konfiguration. Ein Konto ohne Vault liest er nicht.
- Fehlt das Token eines Kontos, startet der Daemon trotzdem. Jede Anfrage an einen Vault dieses Kontos endet mit `backend_locked`. Das Log nennt das Konto und den nächsten Schritt.
- Hat kein Konto ein Token, startet der Daemon nicht. Die Meldung nennt jedes Konto mit Befund und nächstem Schritt.
- Das Backend hält einen Client des SDK je Konto. Lehnt 1Password das Token eines Kontos ab, sperrt das nur die Vaults dieses Kontos.
- Eine Änderung eines Tokens wirkt erst nach einem Neustart des Daemons.
- Ein ungültiges Token oder ein fehlendes Netz verhindern den Start nicht: Jede Anfrage an das Konto endet dann mit `backend_locked` oder `backend_unavailable`.

Die Einrichtung beschreiben [1Password-Backend einrichten](../how-to/30-1password-backend-einrichten.md) und [Mehrere 1Password-Konten einrichten](../how-to/31-mehrere-1password-konten.md).

### Umgebungen und exec-Weg

Die Abschnitte `environments` und `exec` setzen Weg, Laufzeit und Bindung je Umgebung und die Grenzen des exec-Wegs ({{ ref("D66") }}, {{ ref("F22") }}).
Die Versionsnummer bleibt `1`. Jeder Schlüssel hat einen Standard.

```yaml
environments:
  dev:
    delivery: [mcp, exec]
    grant_lifetime: 4h
    binding: none
  test:
    delivery: [exec]
    grant_lifetime: 30m
    binding: program
  prod:
    delivery: []
    grant_lifetime: 0s
    binding: command
exec:
  default_timeout: 2m
  max_timeout: 10m
  output_limit: 64KiB
```

| Schlüssel | Standard | Erlaubte Werte |
|---|---|---|
| `environments.<env>.delivery` | dev `[mcp, exec]`, test `[exec]`, prod `[]` | Liste aus `mcp` und `exec`, ohne Wiederholung. `mcp` nur bei dev ({{ ref("D62") }}). Die leere Liste schaltet die Umgebung aus. |
| `environments.<env>.grant_lifetime` | dev `4h`, test `30m`, prod `0s` | Dauer von `0s` bis `24h`. Bei prod nur `0s`. `0s` heißt: Ein Grant gilt für genau eine Auslieferung ({{ ref("D63") }}). |
| `environments.<env>.binding` | dev `none`, test `program`, prod `command` | `none`, `program` oder `command`. Bei test nicht `none`. Bei prod nur `command`. |
| `exec.default_timeout` | `2m` | Dauer größer als 0, höchstens `exec.max_timeout`. |
| `exec.max_timeout` | `10m` | Dauer größer als 0, höchstens `1h`. |
| `exec.output_limit` | `64KiB` | Größe von `1KiB` bis `1MiB` mit der Einheit `KiB` oder `MiB`; gilt je Strom ({{ ref("D64") }}). |

`<env>` ist `dev`, `test` oder `prod`. Eine andere Umgebung unter `environments` ist ein unbekannter Schlüssel.
Die festen Regeln stehen im Code. Die Konfiguration kann sie nicht lockern.
Der Mensch kann prod einschalten (`delivery: [exec]`) und dev und test enger fassen.
Ein Verstoß verhindert das Laden; die Meldung nennt den Schlüssel.

`grant.lifetime` ist veraltet ({{ ref("D32") }}).
Der Schlüssel setzt weiter die Laufzeit von dev.
Zusammen mit `environments.dev.grant_lifetime` ist er ein Fehler.
`a38 config validate` und `a38 doctor` nennen ihn als veraltet (Zeile `NOTE`, Exit-Code bleibt 0) und nennen den neuen Schlüssel.
`a38 config show` führt `grant.lifetime` nur auf, wenn die Datei ihn setzt.

`a38 doctor` zeigt je Umgebung Weg, Laufzeit und Bindung in der Prüfung `environment`.
`a38 tui` zeigt dieselben Werte in der Zeile `ENV` der Übersicht ({{ ref("F22") }}).
Beide zeigen die Werte, die der Daemon anwendet: die Datei mit den festen Regeln ({{ ref("D62") }}, {{ ref("D63") }}, {{ ref("D76") }}).
Die Laufzeit `0s` schließt den Weg `mcp` aus und gibt die Bindung `command`, auch in dev und test.
prod hat immer die Laufzeit `0s`.
Die Werte stammen aus der Konfigurationsdatei, nicht vom Daemon.
Der Daemon liest die Datei nur beim Start.
Der Broker wertet die Schlüssel mit den Methoden `Policy`, `DeliveryAllowed`, `GrantLifetime` und `Binding` der Konfiguration und mit dem Feld `Exec` aus.

### Obergrenze eines Bündels

Der Schlüssel `bundle.max_entries` der Konfiguration legt fest, wie viele Einträge ein Bündel höchstens hat.
Der Standard ist 10.
Der größte erlaubte Wert ist 50.
Die Freigabe-App lehnt eine Anfrage mit mehr als 50 Einträgen ab.
`a38 serve` und jeder andere Befehl lehnen die Konfiguration mit einem größeren Wert beim Laden ab.
In Go steht die Grenze in `config.MaxBundleEntries`, in Swift in `app/Sources/A38ApprovalCore/Decoding.swift`.

### Ort der Freigabe-App

Der Daemon sucht den Pfad in dieser Reihenfolge:

1. Schalter `--ui-app`. Ein relativer Pfad gilt ab dem Arbeitsverzeichnis von `a38 serve`.
2. Schlüssel `paths.ui_app` der Konfigurationsdatei.
3. Der Daemon löst die symbolischen Links seines eigenen Binarys auf. Danach sucht er der Reihe nach:
    1. Läuft `a38` in einem Bundle (`<X>.app/Contents/MacOS/a38`), das Geschwister `<X>.app/Contents/MacOS/Passierschein`.
    2. Neben `a38`: `Passierschein.app/Contents/MacOS/Passierschein`, danach eine einfache ausführbare Datei `Passierschein`.
    3. `/Applications/Passierschein.app/Contents/MacOS/Passierschein`, danach `~/Applications/Passierschein.app/Contents/MacOS/Passierschein`.

Der erste vorhandene Treffer gilt.
Die Prüfung der Datei unten gilt für jeden Treffer.
Ein Bundle in `/Applications` gehört meist dem Benutzer oder `root`; beides ist erlaubt.
Der Daemon schreibt beim Start den gewählten Pfad ins Log.
Die App heißt „Passierschein“, das Werkzeug `a38` ({{ ref("D50") }}).

### Auslieferung

Das Release kann `a38` im Bundle `Passierschein.app` ausliefern (`Contents/MacOS/a38`) und einen symbolischen Link in den `PATH` legen.
Der Linux-Build bleibt das einzelne Binary `a38` ohne App.
Die Paketierung gehört zur Arbeit am Release ({{ ref("G5") }}, {{ ref("D46") }}) und nicht zu diesem Stand.

### Prüfung vor jedem Start

Der Daemon prüft die Datei vor jedem Start der App ({{ ref("D6") }}, {{ ref("D40") }}):

- Die Datei existiert und ist eine reguläre Datei. Ein symbolischer Link gilt als sein Ziel.
- Die Datei gehört dem Benutzer des Daemons oder `root`.
- Weder die Gruppe noch andere dürfen schreiben.
- Der Besitzer darf die Datei ausführen.
- Die Datei hat kein Setuid- und kein Setgid-Bit.

Besteht die Datei eine Prüfung nicht, startet der Daemon die App nicht.
Die Anfrage endet mit `ui_failed`, und der Daemon schreibt eine Zeile ins Log.
Der Daemon selbst startet trotzdem.
`a38 doctor` meldet den Befund in der Prüfung `approval UI`.
Die Prüfung der Code-Signatur fehlt noch ({{ ref("G5") }}).

## a38 service

Der Befehl richtet den Daemon als LaunchAgent ein ({{ ref("F15") }}, {{ ref("D56") }}).
Nur der macOS-Build kennt ihn.
Unter Linux endet jeder Unterbefehl mit „not available on this platform“ und dem Exit-Code 1 ({{ ref("D53") }}).
Die Schritte stehen in [Daemon als Dienst einrichten](../how-to/28-daemon-als-dienst-einrichten.md).

| Aufruf | Wirkung |
|---|---|
| `a38 service install` | Prüft, ob der Daemon starten kann, schreibt die plist und lädt den Dienst (`launchctl enable`, `launchctl bootstrap gui/<uid>`). Ein zweiter Aufruf mit denselben Angaben ändert nichts. |
| `a38 service uninstall [--force]` | Beendet den Daemon (`launchctl bootout`) und entfernt die plist. Das Log bleibt. |
| `a38 service restart` | Startet den Daemon neu (`launchctl kickstart -k`). Ist der Dienst nicht geladen, lädt der Befehl ihn. |
| `a38 service status [--config <datei>] [--json]` | Zeigt plist, Programm, Zustand bei launchd, letzten Exit-Code, letzten Grund des Abbruchs, Log und die Antwort des Daemons. Exit-Code 0, wenn der Dienst läuft und das Programm passt, sonst 1. |

Schalter von `install`:

| Schalter | Bedeutung |
|---|---|
| `--backend 1password\|fake` | Backend des Daemons. Standard: `1password`. |
| `--ui app\|auto-approve\|auto-deny` | Freigabe. Standard: `app`. Die anderen Werte nur mit `--backend fake` ({{ ref("D40") }}). |
| `--fake-file <datei>` | YAML-Datei des Fake-Backends. Pflicht mit `--backend fake`. |
| `--ui-app <pfad>` | Pfad der Freigabe-App. Ohne den Schalter gilt die Suche von `a38 serve`. |
| `--config <datei>` | Konfigurationsdatei. Nur mit diesem Schalter oder mit `A38_CONFIG` steht `--config` in der plist. |
| `--force` | Ersetzt eine plist, die `a38` nicht geschrieben hat. |
| `--dry-run` | Prüft und zeigt die plist. Ändert nichts. |

Die plist:

| Schlüssel | Wert |
|---|---|
| `Label` | `io.github.seletz.passierschein.daemon` |
| `ProgramArguments` | echter Pfad des aufrufenden `a38` (Links aufgelöst), dann `serve --backend … --ui …` |
| `RunAtLoad` | `true` |
| `KeepAlive` | `false`: launchd startet den Daemon nie von selbst neu. |
| `LimitLoadToSessionType` | `Aqua`: nur in der Sitzung am Bildschirm |
| `ProcessType` | `Interactive` |
| `AssociatedBundleIdentifiers` | `io.github.seletz.passierschein` |
| `ExitTimeOut` | 20 Sekunden zwischen SIGTERM und SIGKILL |
| `WorkingDirectory` | `/` |
| `Umask` | `077` |
| `StandardOutPath`, `StandardErrorPath` | `~/Library/Logs/a38/serve.log` |
| `EnvironmentVariables` | nur `XDG_CONFIG_HOME` und `XDG_STATE_HOME`, wenn die Shell sie setzt; nie ein Secret |

Ein Kommentar in der plist kennzeichnet sie als Datei von `a38`.
Fehlt er, ändern `install` und `uninstall` die Datei nur mit `--force`.
Alle Aufrufe von launchctl laufen über `/bin/launchctl`, ohne Shell und mit einer Zeitgrenze von 15 Sekunden.

Exit-Codes von `a38 serve` unter launchd:

| Code | Bedeutung | Neustart durch launchd |
|---|---|---|
| 0 | normales Ende nach SIGTERM (Abmeldung, `uninstall`, `restart`) | nein |
| 1 | Fehler beim Start oder im Betrieb: Konfiguration, Quelle des Tokens, Verzeichnis der Sockets, Audit-Log; das Log nennt die Ursache | nein |
| 2 | falscher Aufruf in der plist oder Absturz der Go-Laufzeit | nein |
| Signal | Absturz oder Ende von außen | nein |

Nennt launchd einen Grund des Abbruchs (`last exit reason` in `launchctl print`), zeigt `a38 service status` ihn mit an.
Mit `--json` steht er im Feld `last_exit.Reason`.
Ein Abbruch durch den Kernel hat oft nur den Grund, keinen Exit-Code und kein Signal.
Der Grund `OS_REASON_CODESIGNING` heißt: macOS hat den Daemon wegen seiner Signatur beendet.
Die Hardened Runtime der Signatur verbietet Code, den `a38` ausführt ({{ ref("D59") }}).
Der nächste Schritt ist `a38 selftest sdk-core` mit dem `a38` des Dienstes ([Störung finden und beheben](../how-to/24-stoerung-finden-und-beheben.md#daemon-wegen-der-signatur-beendet)).

## a38 grants

| Aufruf | Wirkung |
|---|---|
| `a38 grants list` | Zeigt die Grants aller Sitzungen. |
| `a38 grants revoke <grant-id>` | Beendet einen Grant. Die nächste Anfrage braucht eine neue Freigabe. |

`list` zeigt eine Tabelle mit diesen Spalten:

| Spalte | Inhalt |
|---|---|
| `GRANT` | Kennung des Grants |
| `SESSION` | die ersten acht Zeichen der Kennung der Sitzung |
| `NAME` | Name der Sitzung |
| `PROJECT` | Projekt der Sitzung |
| `CREDENTIALS` | Referenzen, nie ein Wert; vor jeder Referenz das 1Password-Konto des Vaults, zum Beispiel `privat · op://beispiel.app.k8s-dev/datenbank-dev/password` ({{ ref("D74") }}) |
| `REMAINING` | Restlaufzeit |

Ohne Grants steht `No active grants.` in der Ausgabe.
Mit `--json` gibt `list` ein JSON-Array mit den vollen Angaben aus, auch mit der ganzen Kennung der Sitzung.
Das Feld `accounts` nennt das Konto jeder Referenz, in der Reihenfolge von `references`.
Der Daemon nimmt das Konto aus der Konfiguration.
Ein Vault ohne Konto (Fake-Backend) hat einen leeren Text; ohne jedes Konto fehlt das Feld.
Die Tabelle zeigt dann nur die Referenz.
Die Antwort an den Agent (`grant_status`) nennt kein Konto.
Ein unbekannter Grant endet mit einer Meldung und dem Exit-Code 1.
Der Widerruf steht als Ereignis `revocation` im Audit-Log.

## a38 world

Eine Welt ist ein Tailnet mit VMs, in denen Agents laufen ({{ ref("D81") }}).
Der Daemon hat in jeder Welt der Konfiguration einen eigenen Knoten mit dem Tag `tag:a38-host`.
Ohne Welt startet er keinen Knoten.

| Aufruf | Wirkung |
|---|---|
| `a38 world join <name> [--config <datei>]` | Tritt der Welt einmal bei ({{ ref("D86") }}, {{ ref("D124") }}). Liest den Auth-Key von stdin: im Terminal ohne Echo, sonst eine Zeile aus einer Pipe. Überschreibt keinen Zustand. |
| `a38 world status [--config <datei>] [--json]` | Zeigt je Welt Zustand, Adresse und Port des Knotens. Fragt den Daemon. Exit-Code 1, wenn eine Welt nicht beigetreten ist. |
| `a38 world vms [--config <datei>] [--json]` | Zeigt je Welt die wartenden, die abgelehnten und die aufgenommenen VMs. Der Name einer wartenden oder abgelehnten VM ist eine Angabe des Knotens (`claimed`). Ein Versuch wartet höchstens 24 Stunden ({{ ref("D139") }}). |
| `a38 world admit <welt> <knoten-id> --name <name> --project <projekt>` | Nimmt eine wartende VM auf ({{ ref("D87") }}). |
| `a38 world update <welt> <knoten-id> --name <name> --project <projekt>` | Ändert Name und Projekt einer VM. Beendet ihre Sitzungen und Grants. |
| `a38 world remove <welt> <knoten-id>` | Entfernt eine VM. Beendet ihre Sitzungen und Grants. |
| `a38 world discard <welt> <knoten-id>` | Verwirft eine wartende VM. Sie steht 24 Stunden als `rejected` in der Liste und wartet in dieser Zeit nicht neu. `admit` nimmt sie trotzdem auf ({{ ref("D139") }}). |

`a38` nimmt den Schlüssel nie als Argument und nie aus einer Umgebungsvariable an.
Setzt eine Variable einen Schlüssel oder einen Koordinationsserver für `tsnet`, startet kein Knoten ({{ ref("D125") }}).
Der Daemon startet den Knoten nach dem Beitritt aus dem Zustand, ohne Schlüssel.

| Zustand | Bedeutung |
|---|---|
| `joined` | Der Knoten ist im Tailnet. |
| `starting` | Der Knoten verbindet sich. |
| `not_joined` | Die Welt hat noch keinen Zustand. |
| `error` | Der Knoten arbeitet nicht. Die Zeile darunter nennt den Befund. |

Der Daemon prüft jede Verbindung, bevor er eine Nachricht liest ({{ ref("D84") }}).
Er nimmt nur einen Knoten an, der das Tag der VMs trägt und unter `worlds[].vms` dieser Welt steht.
Der Daemon schreibt eine Aufnahme selbst in die Konfiguration und wendet sie ohne Neustart an ({{ ref("D91") }}).
Hat sich die Datei seit dem Start geändert, schreibt er nicht. Starte ihn dann neu.
Je Welt warten höchstens 16 VMs. Ein Neustart vergisst die wartenden und die abgelehnten VMs.
Jeder andere Knoten erhält `peer_rejected`. Den Grund nennt nur das Log des Daemons.
Eine VM erreicht nur Vaults der Umgebung dev, auch wenn die Welt test oder prod nennt. Die Grenze je Welt ({{ ref("D88") }}) folgt.

| Schlüssel | Standard | Regel |
|---|---|---|
| `paths.worlds_dir` | `$XDG_STATE_HOME/a38/worlds`, ohne die Variable `~/.local/state/a38/worlds` | Zustand der Knoten. Er enthält den privaten Schlüssel des Knotens. |
| `worlds[].name` | – (Pflicht) | Kleinbuchstaben, Ziffern und Bindestrich, höchstens 32 Zeichen. |
| `worlds[].port` | `8438` | Port des Knotens im Tailnet. |
| `worlds[].vm_tag` | `tag:agent` | Tag der VMs. Nicht `tag:a38-host` und nicht `tag:pa`. |
| `worlds[].environments` | `[dev]` | Umgebungen, die eine VM dieser Welt erreicht. Nicht leer. |
| `worlds[].projects` | keine | Projekte für VMs dieser Welt. |
| `worlds[].vms[]` | keine | Aufgenommene VMs: `node_id`, `name`, `project`. Das Projekt steht in `projects`. |

Anleitung: [Einer Welt beitreten](../how-to/32-welt-beitreten.md).

## a38 device

Ein Gerät ist ein iPhone oder iPad des Menschen, das Anfragen freigibt ({{ ref("D98") }}).
Der Daemon hat dafür einen eigenen Knoten `a38-freigabe` in einem eigenen Tailnet ({{ ref("D105") }}).
Dieses Tailnet ist keine Welt. Es hat keine VM.
Ohne den Abschnitt `device_approval` startet der Daemon keinen Knoten ({{ ref("D131") }}).
Die Schritte für Aufnahme, Entfernen und Verlust stehen in der Anleitung [Gerät aufnehmen und entfernen](../how-to/33-geraet-aufnehmen-und-entfernen.md).

!!! warning "Im Aufbau"
    Der Daemon kann eine Anfrage an ein Gerät geben und dessen Entscheidung annehmen ([Protokoll des Geräts](87-protokoll-des-geraets.md)).
    Er sendet noch keine Mitteilung an das Gerät: Der Ort des APNs-Schlüssels ist offen ({{ ref("G68") }}). Der Mensch öffnet die App selbst.

| Aufruf | Wirkung |
|---|---|
| `a38 device join [--config <datei>]` | Tritt dem Tailnet der Freigabe einmal bei. Nennt Betriebsart und passenden Auth-Key. Liest den Auth-Key von stdin wie `a38 world join`. Überschreibt keinen Zustand. |
| `a38 device status [--config <datei>] [--json]` | Zeigt Zustand, Betriebsart (`Owner`), Adresse und Port des Knotens. Fragt den Daemon. Exit-Code 1, wenn der Knoten nicht beigetreten ist. |
| `a38 device enrol [--config <datei>] [--json]` | Nimmt ein Gerät auf und wartet auf das Ende ({{ ref("UC21") }}). Strg-C beendet die Aufnahme. |
| `a38 device list [--config <datei>] [--json]` | Zeigt die bestätigten Geräte mit Knoten-ID und Fingerabdruck. |
| `a38 device remove <name> [--config <datei>] [--json]` | Entfernt ein Gerät sofort und ohne Neustart ({{ ref("D120") }}). Exit-Code 1, wenn die Konfiguration das Gerät danach noch nennt. |

Der Knoten nimmt nur Geräte aus der Liste `device_approval.devices` an.
Er weist geteilte Knoten und Knoten mit dem Tag einer VM, eines Daemons oder des Assistenten ab.
Einen Assistenten ohne Tag weist er ab, weil er nicht in der Liste steht ({{ ref("G89") }}).
Er kennt keinen Admin-Befehl und keine Nachricht eines Agents.

| Schlüssel | Standard | Regel |
|---|---|---|
| `paths.device_dir` | `$XDG_STATE_HOME/a38/device-approval`, ohne die Variable `~/.local/state/a38/device-approval` | Zustand der Freigabe auf dem Gerät. Er enthält den privaten Schlüssel des Knotens. |
| `device_approval` | fehlt | Schaltet den Knoten ein. `{}` nimmt die Standardwerte. |
| `device_approval.port` | `8439` | Port des Knotens im Tailnet. |
| `device_approval.node_owner` | `tag` | Wem der Knoten gehört ({{ ref("D141") }}). `tag`: Er trägt `tag:a38-host`. `user`: Er trägt kein Tag und gehört dem Nutzer, der den Auth-Key erzeugt hat. Ein Wechsel verlangt einen neuen Beitritt. Der Schlüssel gilt nicht für Welten. |
| `device_approval.devices[]` | keine | Bestätigte Geräte: `name`, `node_id`, `key`, `plain_key`, `confirmed_with`. |

### Freigabe am Mac und auf dem Gerät

Der Daemon zeigt eine Anfrage am Mac und auf jedem aufgenommenen Gerät ({{ ref("D114") }}).
Die erste gültige Entscheidung gilt. Danach schließt der Daemon das Popup, und ein spätes Gerät erhält `decided`.
Ein Gerät gibt Anfragen aus allen Umgebungen frei ({{ ref("D115") }}). Eine Grenze je Gerät gibt es nicht.
Der Daemon erzwingt auf dem Gerät dieselben Regeln wie am Mac ({{ ref("D136") }}): test und prod nur als Kommando, prod ohne Laufzeit und für genau ein Kommando.
Was der Daemon vor der Freigabe ablehnt, erscheint auf keinem Gerät.
Die Frist beträgt zwei Minuten, mit und ohne Gerät. Fünf Minuten mit einem Gerät gelten erst, wenn die Zeitgrenze der MCP-Clients geklärt ist ({{ ref("D113") }}, {{ ref("G63") }}, {{ ref("G36") }}).
Scheitert das Popup am Mac, endet die Anfrage mit `ui_failed`, auch wenn ein Gerät sie zeigt ({{ ref("G77") }}).
`a38 device remove` beendet die Grants, die das Gerät freigegeben hat. Grants vom Mac bleiben.

### Mitteilung an das Gerät

Der Code für die Mitteilung ist fertig und getestet. `a38 serve` schaltet ihn noch nicht ein und schreibt das beim Start in sein Log.

- Der Daemon sendet höchstens eine Mitteilung je Anfrage und Gerät ({{ ref("D112") }}): sofort bei gesperrtem Mac, sonst nach 20 Sekunden ohne Entscheidung.
- Der Daemon erkennt die Sperre noch nicht ({{ ref("G69") }}). Er behandelt den Mac deshalb als entsperrt.
- Die Mitteilung nennt die Zahl der wartenden Anfragen und die Welt oder das Projekt, sonst nichts ({{ ref("D111") }}, {{ ref("D135") }}). Apple und der Sperrbildschirm zeigen beides ({{ ref("RI30") }}).
- Ein Fehler beim Senden ändert die Anfrage nicht.
- Das Gerätetoken liegt in `push-tokens.json` unter `paths.device_dir`, mit den Rechten `0600`. `a38 device remove` löscht es.

### Aufnahme

Die Aufnahme braucht zweimal Touch ID am Mac ({{ ref("D108") }}).
Der Befehl allein öffnet nichts.
Mit `--ui app` zeigt die Freigabe-App jeden Schritt am Mac ([Aufnahme eines Geräts](85-freigabe-app.md#aufnahme-eines-gerats)).

1. Der Mensch gibt den Auth-Key für das Gerät ein. Touch ID öffnet ein Fenster von fünf Minuten.
2. Der Mac zeigt einen QR-Code mit Adresse, Einmalcode, Auth-Key und Fingerabdruck des Daemons.
3. Das Gerät weist den Code mit einem HMAC nach ({{ ref("D128") }}). Die erste Nachricht mit dem richtigen Code schließt das Fenster. Eine falsche ändert es nicht; nach 5 Minuten endet es ({{ ref("G82") }}).
4. Der Mensch vergleicht den Fingerabdruck auf beiden Bildschirmen und vergibt einen Namen. Touch ID bestätigt das Gerät.

Vor Schritt 4 erhält das Gerät keine Anfrage.
Ohne Schritt 4 verwirft der Daemon das Gerät.
Auth-Key und Einmalcode stehen in keiner Konfiguration, keinem Log und keinem Audit-Log.
Das Audit-Log nennt `enrolment_opened`, `device_registered`, `device_confirmed` und `device_removed`.
Ein Eintrag mit Feldern des Geräts nutzt die kanonische Form `a38-audit-v5` ({{ ref("D133") }}).

Der Daemon signiert mit einem eigenen Schlüssel ({{ ref("G68") }}).
Mit einem echten Backend liegt er im Schlüsselbund: Dienst `a38.device-approval`, Konto `signing-key`.
Mit dem Fake-Backend liegt er in `signing-key` unter `paths.device_dir`.
Ist der Schlüssel nicht lesbar, startet der Daemon nicht. Er legt nie still einen neuen an.

Für Tests nimmt der Daemon mit dem Fake-Backend und `--ui auto-approve` ein Gerät ohne Touch ID auf.
Den Text des QR-Codes schreibt er dann nach `enrolment.json` unter `paths.device_dir`. Die Datei verschwindet mit dem Fenster.
Jede Aufnahme mit dem Fake-Backend trägt `confirmed_with: none`, auch mit `--ui app` und Touch ID ({{ ref("D109") }}).
`a38 device list` und `a38 tui` zeigen dafür `none (test only: fake backend)`. Mit `--json` bleibt der Wert `none`.
Mit einem echten Backend verweigert der Daemon damit den Start und nennt das Gerät ({{ ref("D109") }}).

## a38 fault

Der Befehl bedient die globale Sperre der Auslieferung (siehe [Störung finden und beheben](../how-to/24-stoerung-finden-und-beheben.md)).

| Aufruf | Wirkung |
|---|---|
| `a38 fault status` | Zeigt, ob die Auslieferung gesperrt ist, mit Ursache und Beginn, soweit der Daemon sie meldet. Exit-Code 1, solange die Sperre besteht. |
| `a38 fault clear` | Bittet den Daemon, die Sperre aufzuheben. Der Daemon hebt sie nur auf, wenn die Ursache behoben ist. Sonst steht der Befund in der Ausgabe, und der Exit-Code ist 1. |

Die Namen sind eine Wahl von Issue 25 und warten auf die Bestätigung durch den Eigentümer.

## a38 config

`a38 config` fasst die Befehle für die Konfiguration zusammen.
`a38 config --help` listet die Unterbefehle.
Jeder Unterbefehl kennt `--help` und `--config <datei>`.
Eine Anleitung steht in [Konfiguration anlegen und ändern](../how-to/26-konfiguration-anlegen-und-aendern.md).
Die Entscheidung dazu ist {{ ref("D55") }}.

| Unterbefehl | Wirkung |
|---|---|
| `path` | Zeigt die Datei, die gilt, den Grund (Schalter, `A38_CONFIG`, `XDG_CONFIG_HOME`, Standard) und ob sie existiert. Exit-Code 0. |
| `show` | Zeigt jeden Wert mit der Herkunft (`file`, `default`), auch die Schlüssel von `environments` und `exec`, die aufgelösten Pfade (Sockets, Audit-Datei), die Konten mit ihrer Quelle des Tokens, die vorhandenen Vaults mit Umgebung und Konto und die Projekte mit Pfaden (geschrieben, aufgelöst, fehlend) und die Prüfung. Eine Datei, die nicht lädt, gibt den Fehler mit Zeile und Exit-Code 1, nie eine Teilausgabe. Der Befehl liest das Token nie. |
| `init [--force]` | Legt die Datei mit den Standardwerten (auch `environments` und `exec`) und Kommentaren an (Verzeichnis 0700, Datei 0600). Eine vorhandene Datei bleibt; der Befehl endet mit 1. `--force` verschiebt sie nach `config.yaml.bak-<Zeitstempel>`. |
| `validate` | Lädt und prüft die Datei wie die Prüfung `configuration` von `a38 doctor`. Exit-Code 0 ohne Befund, sonst 1 mit dem nächsten Schritt. |
| `account add <name> [--token-source keychain\|file] [--token-file <pfad>]` | Trägt ein 1Password-Konto ein ({{ ref("D71") }}). `--token-file` gilt nur mit der Quelle `file`. Ein doppelter oder ungültiger Name ist ein Fehler. Die Ausgabe nennt den nächsten Schritt `a38 config onepassword-token set --account <name>`. |
| `account remove <name>` | Entfernt ein Konto. Nennt ein Vault das Konto, endet der Befehl mit 1 und nennt die Vaults. Der Eintrag im Schlüsselbund bleibt. |
| `account list` | Listet die Konten mit Quelle und Vaults. |
| `vault add <name> --environment dev\|test\|prod --account <konto>` | Trägt einen Vault ein. Ein doppelter Name, eine andere Umgebung oder ein Konto, das nicht in der Liste steht, ist ein Fehler. Ohne `--account` endet der Befehl mit 2. |
| `vault remove <name>` | Entfernt einen Vault. Nutzt ihn ein Projekt, endet der Befehl mit 1 und nennt die Projekte. |
| `vault list` | Listet die Vaults mit Umgebung und Konto. |
| `project add <name> --path <dir> [--path …] --vault <vault> [--vault …]` | Trägt ein Projekt ein. Jeder Pfad ist absolut oder beginnt mit `~/`. Jeder Vault steht in der Liste. Ein fehlender Pfad ist ein Hinweis. |
| `project remove <name>` | Entfernt ein Projekt. |
| `project list` | Listet die Projekte. |
| `onepassword-token` | Siehe unten. |

Die Befehle `account add|remove`, `vault add|remove` und `project add|remove` ändern nur den Block der Liste.
Kommentare, Reihenfolge und Leerzeilen bleiben erhalten; ein Kommentar über einem entfernten Eintrag bleibt stehen.
Die Änderung durchläuft vor dem Schreiben dieselben Regeln wie das Laden.
Eine Datei, die nicht lädt, ändern sie nicht.
Sie schreiben eine temporäre Datei im selben Verzeichnis und benennen sie um; der Modus der Datei bleibt.
Sie schreiben nicht durch einen symbolischen Link.
Eine Sperrdatei `<datei>.lock` und ein Vergleich vor dem Umbenennen verhindern gleichzeitige Änderungen.
Nach der Änderung weisen sie darauf hin, dass der Daemon die Datei nur beim Start liest und neu starten muss.
Ein Schalter darf vor und nach den Argumenten stehen.

### a38 config onepassword-token

Der Befehl verwaltet das Token des Service Accounts jedes 1Password-Kontos im Schlüsselbund von macOS ({{ ref("D72") }}).
Jedes Konto hat einen eigenen Eintrag: Dienst `a38.onepassword`, Konto `<name>`.
Nur der macOS-Build kennt ihn.
Unter Linux endet jeder Unterbefehl mit „not available on this platform“ und dem Exit-Code 1.

| Aufruf | Wirkung |
|---|---|
| `a38 config onepassword-token set --account <name> [--replace]` | Liest das Token vom Terminal und legt es im Eintrag des Kontos ab. Das Konto muss in der Konfiguration stehen; sonst liest der Befehl nichts und endet mit 1. Ohne `--account` endet er mit 2. Ein vorhandener Eintrag bleibt ohne `--replace` unverändert; der Befehl endet dann mit 1. |
| `a38 config onepassword-token status [--account <name>] [--json]` | Zeigt je Konto Vaults, Quelle, die Metadaten des Eintrags und die Token-Datei; dazu den alten Eintrag und die alte Token-Datei der Konfiguration mit einem Token und die Signatur von `a38`. Mit `--account` nur dieses Konto. Exit-Code 1, wenn ein Konto mit Vault kein Token hat oder die Konfiguration nicht lädt. |
| `a38 config onepassword-token delete --account <name>` | Löscht den Eintrag des Kontos. Das Konto muss nicht in der Konfiguration stehen. Die Ausgabe nennt, was der Daemon beim nächsten Start tut. |
| `a38 config onepassword-token delete --legacy` | Löscht den alten Eintrag `a38.onepassword/service-account` der Konfiguration mit einem Token ({{ ref("D75") }}). Der Daemon liest ihn nicht mehr. |

Alle Aufrufe kennen `--config <datei>`.
Kein Unterbefehl zeigt das Token oder einen Wert, der daraus abgeleitet ist (Länge, Prüfsumme).

`set`:

- Die Standardeingabe muss ein Terminal sein. Der Befehl fragt auf stderr nach dem Token des genannten Kontos und liest ohne Echo.
- Ist die Standardeingabe kein Terminal, zum Beispiel eine Pipe oder eine Datei, liest der Befehl nichts und endet mit dem Exit-Code 2.
- Das Token ist nie ein Argument und nie eine Umgebungsvariable. Ein Argument ist ein Aufruffehler (Exit-Code 2); der Befehl wiederholt es nicht.
- Die Prüfung der Form: nicht leer, mindestens 16 und höchstens 4096 Bytes, kein Leerzeichen, kein Steuerzeichen. Ein zu kurzes Token endet mit „too short“. Ein Token ohne den Anfang `ops_` ergibt nur eine Warnung, denn dieser Anfang ist eine Annahme.
- Die Ausgabe nennt nur Konto und Eintrag.
- `a38` legt den Eintrag selbst an, nicht über `/usr/bin/security`. Der Schlüsselbund vertraut dann nur diesem Build von `a38`.
- `--replace` löscht den alten Eintrag und legt ihn neu an. Danach vertraut der Eintrag dem neuen Build.
- Nutzt das Konto die Quelle `file`, legt der Befehl den Eintrag trotzdem an und weist darauf hin, dass der Daemon ihn nicht liest.

`status`:

- Der Befehl liest kein Token. Er zeigt deshalb nie einen Dialog von macOS.
- Je Konto: die Zeile `Account` mit den Vaults, die Zeile `Source`, die Zeile `Keychain` mit Eintrag, Datum der Anlage und der letzten Änderung, vertrauten Programmen und Partitionsliste, und die Zeile `Token file`.
- Nennt die Partitionsliste weder den Hash dieses Builds (`cdhash:`) noch bei einer Signatur mit Developer ID das Team dieses Builds (`teamid:`), folgt ein Hinweis: Der nächste Start des Daemons zeigt einen Dialog. `a38 doctor` nutzt dieselbe Regel.
- Die Zeile `Token file` nennt die Token-Datei des Kontos. Der Befehl prüft nur Besitzer und Rechte und liest den Inhalt nicht. Ist die Quelle der Schlüsselbund, ist eine übrige Datei ein Befund.
- Die Zeilen `Old item` und `Old file` nennen den Eintrag und die Token-Datei der Konfiguration mit einem Token, wenn es sie noch gibt, mit dem nächsten Schritt.
- Die Zeile `Signature` nennt die Art der Signatur von `a38`: `unsigned`, `ad-hoc`, `developer-id` oder `other-certificate`. Ohne Developer ID folgt eine Warnung ({{ ref("G5") }}).

## a38 doctor

`a38 doctor` führt die Prüfungen aus.
Jede Prüfung steht als Zeile `OK`, `NOTE` oder `FINDING`.
Eine Zeile `NOTE` nennt eine bekannte Grenze und ist kein Befund.
Ein Befund nennt die Ursache und den nächsten Schritt.
Der Exit-Code ist 0 ohne Befund.

| Prüfung | Inhalt |
|---|---|
| `configuration` | Die Konfiguration lädt. Je ungültigem Projekt folgt ein Befund mit dem Namen des Projekts. Ein veralteter Schlüssel (`grant.lifetime`) steht als Zeile `NOTE` mit dem neuen Schlüssel. |
| `environment` | Eine Zeile `NOTE` sagt: Die Werte stammen aus der Konfigurationsdatei, und der Daemon liest die Datei nur beim Start. Danach folgt je Umgebung eine Zeile `OK` mit Weg, Laufzeit und Bindung, wie der Daemon sie anwendet ({{ ref("D66") }}), zum Beispiel `dev: delivery mcp, exec; grant lifetime 4h0m0s; binding none`. Ein ausgeschalteter Weg heißt `none (off)`. Bei der Laufzeit `0s` folgt der Zusatz `each command needs an approval` ({{ ref("D76") }}). Ändert eine feste Regel einen Wert der Datei, nennt die Zeile den Wert der Datei und die Regel, zum Beispiel `the file sets delivery mcp, exec and binding none (fixed rule of the lifetime 0, D76)`. Lädt die Konfiguration nicht, sagt eine Zeile `NOTE` das. |
| `socket modes` | Das Verzeichnis hat den Modus 0700, die Sockets 0600. |
| `service` | Nur macOS. Der LaunchAgent: nicht eingerichtet (Zeile `OK`, kein Befund), eingerichtet und läuft, eingerichtet und läuft nicht (Befund mit letztem Exit-Code, Grund des Abbruchs und Log), von macOS wegen der Signatur beendet (`OS_REASON_CODESIGNING`, eigener Befund mit `a38 selftest sdk-core` als nächstem Schritt), plist nennt ein fehlendes oder ein anderes `a38` (Befund), plist nicht von `a38` (Befund), abgeschaltet (Befund). |
| `daemon` | Der Daemon antwortet auf dem Admin-Socket. Die Zeile nennt Version, Sitzungen und Grants. |
| `delivery lock` | Zustand der Sperre mit Ursache und Beginn. Nächster Schritt: `a38 fault clear`. |
| `audit file` | Die Datei existiert und ist schreibbar, das Verzeichnis ebenfalls. |
| `audit space` | Im Verzeichnis sind mindestens 100 MiB frei. |
| `audit chain` | Die Hash-Kette stimmt. Die Prüfung liest die Datei nur. |
| `backend` | Zustand des Backends, soweit der Daemon ihn meldet: `ok`, `locked` oder `unreachable`. Für 1Password heißt `locked`: 1Password lehnt das Token ab. |
| `1password token` | Nur macOS. Läuft der Daemon mit dem Fake-Backend, entfällt die Prüfung. Sonst prüft sie je Konto die Quelle aus `token_source`, ohne ein Token zu lesen ({{ ref("D74") }}). Jede Zeile nennt das Konto und seine Vaults. Ein Konto ohne Vault ergibt eine Zeile `NOTE`. Der alte Eintrag `a38.onepassword/service-account` und die alte Token-Datei `onepassword-token` sind Befunde mit dem nächsten Schritt ({{ ref("D75") }}). Die Signatur zeigt die Prüfung einmal. Quelle `keychain`: Der Eintrag existiert; die Zeile nennt Datum und vertraute Programme. Ein vertrautes Programm außer diesem `a38` ist ein Befund. Ein Eintrag eines anderen Builds ergibt eine Zeile `NOTE`. Die Signatur von `a38` ohne Developer ID ergibt eine Zeile `NOTE` ({{ ref("G5") }}). Eine übrige Token-Datei ist ein Befund. Quelle `file`: Die Datei existiert, ist eine reguläre Datei des Benutzers und hat den Modus `0600`. Ein fehlender Eintrag oder eine fehlende Datei ist nur ein Befund, wenn der Daemon mit `--backend 1password` läuft. |
| `approval UI` | Zustand der Freigabe-App, soweit der Daemon ihn meldet. Im Modus `app` prüft die Prüfung die Datei der App wie der Daemon vor dem Start. |

Mit `--json` gibt der Befehl ein Objekt mit `ok` und der Liste `results` aus.
Jedes Ergebnis hat `check`, `ok`, `detail` oder `finding`, `cause` und `next_step`.
Eine Zeile `NOTE` hat zusätzlich `note: true`.

Nennt die Konfiguration eine Welt, gibt es je Welt eine Zeile `world <name>` mit dem Zustand des Knotens, der Zahl der VMs und den Umgebungen.
Eine wartende VM ist ein Hinweis (`NOTE`). Eine Welt ohne Beitritt oder mit einem Fehler ist ein Befund mit dem nächsten Schritt.

Enthält die Konfiguration `device_approval`, gibt es eine Zeile `device approval` mit Zustand, Betriebsart und Adresse des Knotens und der Zahl der Geräte. Eine zweite Zeile nennt `node_owner` und den passenden Auth-Key.
Sie nennt bis zu drei Geräte mit Namen. Ohne Gerät nennt sie `a38 device enrol`.
Nennt die Konfiguration ein Gerät mit `confirmed_with: touch_id` und das Audit-Log keine Bestätigung dazu, ist das ein Befund ({{ ref("RI24") }}).

## a38 audit

| Aufruf | Wirkung |
|---|---|
| `a38 audit list` | Listet das Audit-Log mit Filtern (`--project`, `--session-name`, `--ref`, `--type`, `--code`, `--since`, `--until`, `--limit`). |
| `a38 audit verify` | Prüft die Hash-Kette. Bei einem Bruch nennt der Befehl den ersten fehlerhaften Eintrag und endet mit 1. |
| `a38 audit stats` | Gibt die Kennzahlen der Übersicht von `a38 tui` aus: Popups, Freigaben, Ablehnungen, Abweichungen, Auslieferungen mit dem Anteil des exec-Wegs, Ausführungen, Größe der Bündel, Rangfolgen. Schalter: `--range today\|7d\|30d\|all` (Standard `7d`), `--project`, `--session-name`, `--top N` (Standard 5, 0 für alle), `--json`. |

Die Befehle öffnen die Audit-Datei nur lesend.
Der Daemon muss nicht laufen.
`--file <audit-datei>` ersetzt den Pfad aus der Konfiguration.
`list` kennt `--json` und gibt je Eintrag eine Zeile aus.
`stats --json` gibt ein Objekt aus; die Felder heißen wie im Paket `internal/auditstats` (`popups`, `denied`, `denial_share`, `deviations`, `deliveries_under_grant`, `days`, `top_sessions` …).
Die Definitionen der Kennzahlen stehen in der Anleitung [Freigaben auswerten](../how-to/29-freigaben-auswerten.md#was-die-kennzahlen-bedeuten).

### Kommando im Audit-Log

Ein Eintrag des exec-Wegs trägt das Kommando: Weg `exec`, Programm, Argumente (höchstens 4 KiB, mit Kürzungsvermerk), Arbeitsverzeichnis und Namen der Variablen ({{ ref("D65") }}).
Ein Eintrag ohne Kommando gehört zum Weg `mcp` ({{ ref("D77") }}).
Das Ereignis `execution` nennt Exit-Code, Dauer, Zeitüberschreitung und Zahl der Maskierungen. Diese Angaben stammen von `a38 mcp` und sind nicht geprüft.

Die Auswertung zeigt diese Felder ({{ ref("D65") }}).
Nach einer Ablehnung „Wert im Kommando“ verbirgt sie die Argumente der Einträge dieses Aufrufs ({{ ref("G51") }}).
An der Stelle der Argumente, des Arbeitsverzeichnisses, der Aufgabe und der Begründung steht der Hinweis `(hidden: the command contains a value of a credential)`.
Das Programm bleibt sichtbar.
Das Audit-Log selbst bleibt unverändert.
Das Audit-Log verbindet die Einträge eines Aufrufs nicht durch eine ID.
Die Auswertung verbirgt deshalb die Einträge jedes Aufrufs der Sitzung, der bei der Ablehnung noch offen ist.

- `a38 audit list` hat die Spalten `WAY` und `COMMAND`. `WAY` ist `exec` bei einem Eintrag mit Kommando und `mcp` bei Anfrage, Grant und Auslieferung ohne Kommando. `COMMAND` nennt Programm und Argumente. Bei einem verborgenen Eintrag nennt `COMMAND` das Programm und den Hinweis. Die Ausgabe mit `--json` lässt bei einem verborgenen Eintrag Argumente, Arbeitsverzeichnis, Aufgabe und Begründung leer und nennt den Hinweis im Feld `hidden`.
- Ein Text, der nicht nur aus sichtbaren Zeichen besteht, steht in Anführungszeichen. Das gilt für Programm, Argumente, Arbeitsverzeichnis und Namen der Variablen. In den Anführungszeichen steht jedes unsichtbare oder täuschende Zeichen als Escape: Tabulator `\t`, Zeilenumbruch `\n`, Steuerzeichen `\x1b`, Bidi-Steuerzeichen, Füllzeichen wie U+3164 und U+2800 und kombinierende Zeichen als `\uNNNN`. Ein Argument wirkt so nie wie zwei Argumente und nie wie der Vermerk `… (arguments cut)`. Umlaute bleiben.
- Beim Ereignis `execution` nennt die Spalte `RESULT` den Ausgang mit dem Vermerk der Herkunft, zum Beispiel `exit 3 (claim of a38 mcp)`. Der Ausgang ist `exit N`, `signal NAME`, `timed out`, `not started` oder `no result`. Er ist eine Angabe von `a38 mcp` und nicht geprüft.
- `a38 audit stats` nennt die Auslieferungen des exec-Wegs und die Ausführungen. Eine Ausführung mit Exit-Code ungleich 0, Signal, Zeitüberschreitung oder ohne Start zählt als `not clean`. Die Felder in `--json` heißen `exec_deliveries`, `executions` und `executions_failed`.
- `a38 tui` zeigt in der Übersicht die Zeile `EXECUTIONS`. Die Liste der Ereignisse nennt den Ausgang mit dem Vermerk `(claim)`. Die Detailansicht eines Eintrags nennt den Weg, den Abschnitt `COMMAND` (Programm, Argumente, Arbeitsverzeichnis, Variablen mit Referenz, Zeitgrenze, Bindung; das Kommando steht ganz da, ohne Kürzung durch die Ansicht) und beim Ereignis `execution` den Abschnitt `RESULT OF THE COMMAND`. Bei einem verborgenen Eintrag stehen unter `Arguments`, `Directory`, `Task` und `Reason` der Hinweis; die Suche findet den verborgenen Text nicht. Dieser Abschnitt steht nach den geprüften Fakten und nach den Angaben des Agents, weil seine Felder Angaben von `a38 mcp` sind.
Ein Wert und die Ausgabe des Kommandos stehen nie im Audit-Log.
Das Programm steht mit dem Pfad nach dem Auflösen der symbolischen Links im Audit-Log. `a38 mcp` sendet schon diesen Pfad und startet genau ihn ({{ ref("G48") }}). Der Daemon löst den Pfad noch einmal auf; der Eintrag `request` nennt den Pfad, wie er ankommt, jeder spätere Eintrag den Pfad des Daemons ({{ ref("D63") }}).

Bekannte Grenze ({{ ref("G46") }}): Schreibt ein Agent einen Wert in das Programm, ein Argument, das Arbeitsverzeichnis, die Aufgabe oder den Grund, stehen der Wert und das Kommando in den Einträgen `request`, `decision` und `grant`. Die Auswertung zeigt diese Felder nicht ({{ ref("G51") }}).
Diese Einträge entstehen vor dem Lesen der Werte.
Der Daemon findet den Wert danach, liefert nicht aus und schreibt die Ablehnung mit dem Code `invalid_request` ohne das Kommando und ohne Aufgabe und Grund.
Der Daemon sucht den ganzen Wert in jedem Feld einzeln.
Einen Wert, den der Agent auf zwei Argumente aufteilt, findet er nicht.
Der Skill verbietet einen Wert im Kommando.

### Konto im Audit-Log

Jedes Ereignis mit einem Vault speichert je Referenz das 1Password-Konto des Vaults ({{ ref("D74") }}, {{ ref("D93") }}).
Beim exec-Weg trägt jede Variable des Kommandos das Konto ihrer Referenz.
Der Daemon nimmt das Konto aus der Konfiguration, nie aus der Anfrage des Agents.
Ein Eintrag aus der Zeit vor den Konten und ein Eintrag des Fake-Backends haben kein Konto.

- `a38 audit list` nennt in der Spalte `REFERENCES` das Konto vor jeder Referenz, zum Beispiel `privat · op://beispiel.app.k8s-dev/datenbank-dev/password`. Ohne Konto steht nur die Referenz da.
- Die Ausgabe mit `--json` nennt die Konten im Feld `accounts`, in der Reihenfolge von `references`. Eine Variable nennt ihr Konto im Feld `account`. Ein Eintrag ohne Konto hat kein Feld `accounts`.
- `a38 tui` zeigt in der Liste der Ereignisse die Spalte `ACCOUNT` vor `REFERENCES`, sobald ein Eintrag des Audit-Logs ein Konto nennt. Die Spalte nennt jedes Konto des Eintrags einmal. Die Spalte erscheint ab einer Breite von 110 Zeichen, wie `REFERENCES`. Die Detailansicht nennt das Konto vor jeder Referenz und vor der Referenz jeder Variable. Die Ansicht der Sitzung nennt bei jedem Grant seine Konten.
- Ein verborgener Eintrag ({{ ref("G51") }}) behält sein Konto.
- `a38 audit verify` prüft das Konto in der Hash-Kette. Ein Eintrag mit Konto nutzt die kanonische Form `a38-audit-v3`, ein Eintrag ohne Konto behält `a38-audit-v1` oder `a38-audit-v2`. Die Form legt {{ ref("D93") }} fest.

### Welt und VM im Audit-Log

Jedes Ereignis einer Anfrage aus einer VM speichert Welt, Knoten-ID, Namen der VM und Tags ({{ ref("D90") }}).
Der Eintrag behält diese Werte, auch wenn der Mensch die VM später ändert oder entfernt.

- `a38 audit list` nennt Welt und VM in der Spalte `VM`, zum Beispiel `welt-a/vm-beispiel`. Bei einer lokalen Anfrage steht dort `-`.
- Die Ausgabe mit `--json` nennt den Weg im Feld `way`: `tailnet` oder `unix`. Die Felder `world`, `node_id`, `vm_name` und `tags` stehen in `verified`. Ein lokaler Eintrag hat sie nicht.
- `a38 tui` zeigt Weg, Welt, VM, Knoten-ID und Tags in der Detailansicht. Die Suche findet Welt, Namen und Knoten-ID.
- `a38 audit verify` prüft die Felder. Ein Eintrag aus einer VM nutzt die kanonische Form `a38-audit-v4` ({{ ref("D126") }}). Ein lokaler Eintrag behält seine Form.

### Gerät im Audit-Log

Ist `device_approval` eingeschaltet, nennt jede Entscheidung ihren Ort ({{ ref("D119") }}).

- Die Ausgabe mit `--json` hat dafür das Feld `device`: `decided_via` (`mac` oder `device`), Name, Knoten-ID, Fingerabdruck, Bindung, Signatur und der Zeitpunkt der Mitteilung (`notice_sent_at`, Nanosekunden seit 1970).
- `a38 tui` zeigt Ort, Name, Knoten-ID und Fingerabdruck in der Detailansicht. Die Suche findet das Gerät.
- Eine abgelehnte Nachricht eines Geräts ergibt das Ereignis `decision_rejected` mit dem Grund. Von vielen gleichen Versuchen schreibt der Daemon den 1., 10., 100. und so weiter.
- Ohne `device_approval` ändert sich kein Eintrag.

## a38 tui

`a38 tui` zeigt das Audit-Log im Terminal ({{ ref("F13") }}, {{ ref("UC6") }}).
Den Befehl gibt es nur unter macOS ({{ ref("D57") }}).
Unter Linux endet er mit 1 und nennt `a38 audit list` und `a38 audit stats`.

| Schalter | Wirkung |
|---|---|
| `--config <datei>` | Konfigurationsdatei; die Audit-Datei steht in `paths.audit_file`. |
| `--file <audit-datei>` | ersetzt den Pfad aus der Konfiguration. |
| `--range today\|7d\|30d\|all` | Zeitraum beim Start, Standard `7d`. Die Taste `t` wechselt ihn. |
| `--refresh <dauer>` | liest das Audit-Log nach der Dauer erneut, zum Beispiel `30s`. Standard `0`: nur mit der Taste `r`. Der kleinste Wert ist `1s`. |

Die Ansicht öffnet die Audit-Datei nur lesend und schließt sie nach jedem Lesen.
In das Audit-Log schreibt sie nie.
Für das Audit-Log muss der Daemon nicht laufen. Den Stand der Konten, der Welten und der Geräte erfragt die Ansicht über den Admin-Socket.
Ohne Terminal endet der Befehl mit 1.
Eine fehlende oder unlesbare Datei endet vor dem Start der Ansicht mit 1.
Ein falscher Schalter endet mit 2.
`NO_COLOR` schaltet die Farben ab; Fettdruck, Klammern und Marken bleiben.
Die Tasten stehen in der Anleitung [Freigaben auswerten](../how-to/29-freigaben-auswerten.md#tasten).

### Reiter devices

Enthält die Konfiguration `device_approval`, hat die Ansicht den Reiter `devices` ({{ ref("F34") }}, {{ ref("UC24") }}).
Er steht nach `worlds`. Ohne Welt hat er die Nummer 4, sonst 5.
Oben stehen Zustand und Adresse des Knotens. Darunter steht je Gerät der Name, der Fingerabdruck und die letzte Entscheidung.
Die letzte Entscheidung kommt aus dem Audit-Log der Ansicht. Eine Entscheidung am Mac zählt nicht.
Zum gewählten Gerät zeigt der Reiter auch Knoten-ID, Art der Bestätigung und Projekt der letzten Entscheidung.
Steht die Bestätigung nicht im Audit-Log, nennt der Reiter sie `NOT PROVEN`: Der Eintrag der Konfiguration allein belegt kein Touch ID ({{ ref("RI24") }}).

| Taste | Wirkung |
|---|---|
| `↑` `↓` | wechselt das Gerät |
| `enter` | öffnet das Entfernen |
| `ctrl+s` im Dialog | entfernt das Gerät. Die Taste ist gesperrt, bis der Mensch den Namen des Geräts getippt hat. |
| `esc` im Dialog | schließt ohne Änderung |

Das Entfernen wirkt sofort und braucht kein Touch ID ({{ ref("D120") }}).
Die Ansicht nennt die Zahl der beendeten Grants.
Kann der Daemon die Konfiguration nicht schreiben, bleibt der Befund im Reiter stehen.
Ein Gerät nimmt nur `a38 device enrol` auf ([Anleitung](../how-to/33-geraet-aufnehmen-und-entfernen.md#gerat-aufnehmen)).

### Reiter worlds

Nennt die Konfiguration eine Welt, hat die Ansicht den Reiter `worlds` ({{ ref("F29") }}).
Oben stehen die Welten mit Zustand, Adresse und Umgebungen. Unten stehen die VMs der gewählten Welt.
Der Reiter nennt die Zahl der wartenden VMs, auch wenn ein anderer Reiter offen ist.

| Taste | Wirkung |
|---|---|
| `4` | öffnet den Reiter |
| `←` `→` | wechselt die Welt |
| `↑` `↓` | wechselt die VM |
| `enter` | öffnet die Aufnahme einer wartenden oder abgelehnten VM oder das Formular einer aufgenommenen VM |
| `↑` `↓` im Dialog | wählt das Projekt |
| `ctrl+s` im Dialog | bestätigt. Die Taste ist gesperrt, bis Name und Projekt feststehen. |
| `ctrl+d` in der Aufnahme | öffnet das Verwerfen einer wartenden VM. `ctrl+s` bestätigt es ({{ ref("D139") }}). |
| `ctrl+d` im Formular | öffnet das Entfernen. Der Mensch tippt dazu den Namen der VM. |
| `esc` im Dialog | schließt ohne Änderung |

Die Eingabetaste bestätigt im Dialog nie.
Der Dialog trennt die geprüften Fakten vom Namen, den der Knoten selbst angibt.
Die Ansicht schreibt die Konfiguration nicht selbst. Der Daemon schreibt die Änderung ({{ ref("D91") }}). Lehnt er sie ab, bleibt der Dialog mit der Meldung offen.

## a38 selftest

`a38 selftest sdk-core` prüft das laufende Binary ({{ ref("D59") }}, {{ ref("T30") }}).
Der Befehl lädt den WebAssembly-Kern des 1Password-SDK und gibt ihm ein ungültiges Token und die Version von `a38`, wie der Daemon.
Das SDK prüft dabei auch die Version (höchstens 20 Zeichen; Buchstaben, Ziffern, Leerzeichen, `-`, `.`, `_`).
`a38` kürzt und ersetzt die Version vorher; aus `SNAPSHOT` wird `snap`.
Er liest kein Token, keine Datei und keinen Eintrag im Schlüsselbund.
Er ruft kein Netz: Der Kern lehnt das Token vorher ab.

| Ergebnis | Bedeutung |
|---|---|
| Exit-Code 0 | Der Kern läuft in diesem `a38`. Die Zeile nennt die Dauer. |
| Exit-Status 137 in der Shell (`Killed: 9`) | macOS hat `a38` wegen der Signatur beendet. Die Hardened Runtime verbietet den Code des Kerns. Dieses `a38` kann das 1Password-Backend nicht nutzen. |
| Exit-Code 1 | Der Kern hat nicht wie erwartet geantwortet, oder die Plattform hat kein SDK (Linux). |
| Exit-Code 2 | Falscher Aufruf. |

## a38 hook

`a38 hook op-guard` ist ein Hook für das Agent-Werkzeug ({{ ref("F16") }}, {{ ref("F24") }}, {{ ref("D58") }}, {{ ref("D67") }}).
Das Agent-Werkzeug startet ihn vor jedem Befehl des Werkzeugs `Bash`.
Der Mensch richtet ihn ein ([Hook gegen den direkten Aufruf von op einrichten](../how-to/23-hook-gegen-op-einrichten.md)).

| Aufruf | Wirkung |
|---|---|
| `a38 hook op-guard` | Liest die Eingabe des Hooks (JSON) von stdin und entscheidet. Führt den Befehl der Eingabe nie aus. |
| `a38 hook op-guard --print-config` | Gibt den Block `hooks` für die `settings.json` von Claude Code aus, mit dem Namen `a38` (`--scope project`, Standard). |
| `a38 hook op-guard --print-config --scope user` | Derselbe Block mit dem absoluten Pfad des laufenden `a38`. |
| `a38 hook op-guard --strict` | Wie oben. Ein Befehl, den der Hook nicht prüfen kann, blockiert, wenn er `op` als eigenes Wort enthält ({{ ref("D67") }}). |
| `a38 hook op-guard --print-config --strict` | Der Block mit dem Schalter `--strict` im Aufruf des Hooks. Kombinierbar mit `--scope user`. |

Der Befehl liest weder die Konfigurationsdatei noch den Daemon.
Er ändert keine Datei.

Die Exit-Codes folgen dem Vertrag des Agent-Werkzeugs, nicht der Tabelle oben:

| Code | Bedeutung |
|---|---|
| 0 | Durchlassen. Keine Ausgabe. Auch bei einer Eingabe, die kein JSON ist, größer als 1 MiB ist oder deren Befehl kein Parser versteht; dann steht nur der Grund auf stderr, nie ein Teil der Eingabe. Mit `--strict` blockiert ein Befehl, den der Hook nicht prüfen kann, wenn er `op` als eigenes Wort enthält. |
| 2 | Blockieren. Die Meldung für den Agent steht auf stderr, stdout bleibt leer. |
| 1 | Falscher Aufruf, zum Beispiel ein unbekannter Schalter. Das Agent-Werkzeug lässt den Befehl dann durch. |

Der Hook prüft nur das Werkzeug `Bash`. Er blockiert drei Fälle:

| Regel | Fall |
|---|---|
| `op-cli` | Ein Befehl startet `op`, auch über einen Pfad, hinter `sudo`, `env`, `command`, `exec`, `nohup`, `time`, `nice`, `timeout`, `xargs`, `find -exec`, in Pipeline, Liste, Subshell, Befehlsersetzung oder in der Zeichenkette von `bash -c`, `sh -c`, `zsh -c`, `eval` und `env -S` (bis zur Tiefe 3). |
| `a38-token-file` | Ein Befehl nennt einen Pfad auf `/onepassword-token` oder `/onepassword-token-<name>` als Argument oder als Eingabe (`<`). `ls`, `stat`, `test`, `[`, `echo`, `printf` und `a38` lesen die Datei nicht und passieren. |
| `a38-keychain-token` | `security find-generic-password` mit `-w` oder `-g` für einen Eintrag `a38.onepassword` oder sein Label, auch das Label eines Kontos. |
