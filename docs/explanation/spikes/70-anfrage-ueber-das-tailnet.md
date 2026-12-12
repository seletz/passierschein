---
title: "Spike: Anfrage über das Tailnet"
description: "Der Spike vergleicht die Wege, auf denen ein Agent in einer VM über das Tailnet seiner Welt Zugangsdaten anfragt, und prüft jeden Weg gegen die Security Boundaries. Der Personal Assistant erhält dabei keine neuen Rechte."
render_macros: true
tags:
  - Spike
  - Sicherheit
  - Tailscale
---
# Spike: Anfrage über das Tailnet

Stand: 2026-12-12. Bezug: [Issue 181](https://github.com/seletz/passierschein/issues/181), im Projekt personal-assistant [Issue 54](https://github.com/seletz/personal-assistant/issues/54). Gegenstück: der Bericht von `pa` im [Entwurfs-PR 65 im Projekt personal-assistant](https://github.com/seletz/personal-assistant/pull/65) (Vorschlag, nichts entschieden).

Der Spike entscheidet nichts. Er vergleicht Wege und nennt die Entscheidungen für den Eigentümer.

Der Spike ist keinem echten Tailnet beigetreten. Er hat keinen echten Auth-Key und keinen OAuth-Client benutzt. Er hat auf dem Mac keinen Befehl von `tailscale` ausgeführt. Jeder Test startet seine Tailnets im Testprozess: einen Koordinationsserver aus `tailscale.com/tstest/integration/testcontrol` und einen DERP- und STUN-Server auf `127.0.0.1` je Welt. Das Backend ist eine Tabelle mit erfundenen Werten. Der Code liegt unter `spikes/tailnet-anfrage/`.

## Frage

Agenten laufen in VMs. Jede VM hängt in genau einem Tailnet, ihrer „Welt“. Der Personal Assistant (`pa`) läuft als ein Prozess auf dem Mac des Eigentümers. `pa` hat in jeder Welt einen eigenen `tsnet`-Knoten. Der Eigentümer will: Ein Agent in einer VM fragt über das Tailnet Zugangsdaten an.

Der Eigentümer hat am 2026-12-12 den Rahmen festgelegt:

- `pa` erhält keine erweiterten Rechte.
- `pa` hält nie einen Secret-Wert.
- `pa` gibt nie frei.
- `pa` kann keine Identität fälschen.
- Passierschein bleibt der einzige Bestandteil mit Zugriff auf den Tresor ({{ ref("D1") }}).

Der Spike beantwortet je Weg:

1. Welche Zone und welche Grenze der [Security Boundaries](../../design/50-security-boundaries.md) ändert sich?
2. Was weiß der Daemon über Welt, VM und Sitzung, und wer liefert es?
3. Wie arbeitet ein Daemon mit mehreren Tailnets, und welches neue Geheimnis entsteht?
4. Was bedeutet der exec-Weg in der VM?
5. Bleibt der Admin-Socket unerreichbar?
6. Welche Felder braucht das Audit-Log?
7. Was löst kein Weg ({{ ref("G9") }})?
8. Was kostet `tsnet` im Build?
9. Wie wachsen die Use Cases, und welche Entscheidungen, Gaps und Risiken entstehen?

## Kennzeichen der Aussagen

- **[Gemessen]** Ein Test unter `spikes/tailnet-anfrage/` belegt die Aussage. Umgebung: macOS 27.2, arm64, Go 1.27.5, `tailscale.com` v1.106.5.
- **[Doku]** Die Dokumentation von Tailscale belegt die Aussage. Die Quelle steht dabei.
- **[Quelltext]** Der Quelltext von `tailscale.com` v1.106.5 belegt die Aussage. Die Datei steht dabei.
- **[Annahme]** Ableitung ohne Beleg.
- **[pa, Entwurf]** Angabe des Projekts personal-assistant, Entwurfsstand vom 2026-12-12. Nichts davon ist gebaut.
- **[Offen, Test des Eigentümers]** Die Aussage braucht ein echtes Tailnet. Nur der Eigentümer führt diesen Test aus.

## Ergebnis

| Weg | Kurzbeschreibung | Bewertung |
|---|---|---|
| O1 | `a38 serve` hängt mit je einem eigenen `tsnet`-Knoten in jeder Welt. `a38 mcp` in der VM verbindet sich direkt. Identität über `WhoIs`. | trägt; **Empfehlung** |
| O2 | O1, dazu ein Hinweis des Daemons an `pa`: „eine Anfrage wartet“, nur Namen, nur in eine Richtung. | trägt; optional zu O1 |
| O3 | `pa` als blindes Relay: Der Agent spricht mit dem Knoten von `pa`, `pa` leitet Bytes oder Umschläge an den Daemon weiter. | trägt nur mit eigenem Ende-zu-Ende-Kanal; verliert die Identität aus dem Tailnet |
| O4 | `pa` als Anwendungs-Gateway: `pa` beendet die Anfrage und reicht Werte weiter. | **nicht annehmbar** |
| O5 | `pa` oder ein Gerät des Eigentümers als Weg der Entscheidung. Nur bewertet, nicht gebaut. | möglich nur mit einem Schlüssel außerhalb des Mac und einer eigenen Anzeige; ersetzt Teile von {{ ref("D7") }} und {{ ref("D40") }} |
| O6 | Ergänzt: `a38 mcp` in der VM hängt mit einem eigenen `tsnet`-Knoten in einem eigenen Tailnet von `a38`. | trägt; teurer im Linux-Build |
| O7 | Ergänzt: Ein Knoten des Daemons wird aus einem eigenen Tailnet in die Welten geteilt. | nicht geprüft; offen |

Die wichtigsten Befunde:

- **[Gemessen]** Ein Prozess betreibt einen `tsnet`-Knoten je Welt. Der Test startet zwei Welten mit je einem Knoten des Daemons im selben Prozess. Jeder Knoten hat einen eigenen Listener und eine eigene Abfrage `WhoIs`.
- **[Gemessen]** Zwei Welten vergeben dieselben Adressen und dieselben Knoten-IDs. Im Test haben beide Knoten des Daemons die Adresse `100.64.0.1`. Beide VMs haben die Adresse `100.64.0.2` und die Knoten-ID `TESTCTRL00000002`. Die Welt folgt deshalb nur aus dem Knoten, der die Verbindung annimmt. Eine Knoten-ID gilt nur zusammen mit der Welt.
- **[Gemessen]** Der Daemon lehnt den Knoten von `pa`, einen Knoten ohne Tag und einen Knoten mit Tag ohne Aufnahme ab. Er nimmt nur einen aufgenommenen Knoten mit dem Tag der VMs an.
- **[Gemessen]** Ein Relay mit Ende-zu-Ende-Kanal sieht weder Referenz, Namen der Sitzung noch Wert. Ein verändertes Bit, ein eigener Schlüssel von `pa`, eine Wiederholung und eine vertauschte Antwort scheitern. Der Daemon sieht dann aber nur einen Schlüssel der VM und keinen Knoten des Tailnets mehr.
- **[Gemessen]** Der Hinweis an `pa` (O2) blockiert keine Anfrage, auch wenn `pa` fehlt oder hängt.
- **[Gemessen]** `tsnet` vergrößert ein Programm um rund 15 MB (darwin) bis 16 MB (linux) und bringt 37 Go-Module mit. Es bringt kein Paket von 1Password und keinen Code für den Schlüsselbund.
- **[Quelltext]** `tsnet` sendet im Standard Logs an `log.tailscale.com`. Der Build-Tag `ts_omit_logtail` entfernt das.
- Kein Weg löst {{ ref("G9") }}. Daemon und `pa` laufen auf demselben Mac.

## Was der Spike gebaut hat

| Datei | Inhalt |
|---|---|
| `broker.go` | Daemon des Spikes: ein Listener je Welt, Identität über `WhoIs`, Fake-Backend, Ersatz der Freigabe, Einträge des Audit-Logs |
| `notice.go` | O2: Hinweis an `pa` über einen Unix-Socket |
| `stream.go` | O3 über ein Byte-Relay: TLS 1.3 mit festen ed25519-Schlüsseln auf beiden Seiten |
| `envelope.go` | O3 über ein Relay mit Ablage und Abruf: versiegelte und signierte Nachrichten |
| `o1_test.go` | `TestO1TwoWorldsWhoIs`, `TestO1JoinKey` |
| `o2_test.go` | `TestO2NoticeNamesOnly`, `TestO2PaAbsentOrStuck` |
| `o3_test.go` | `TestO3StreamRelayOverTailnet`, `TestO3EnvelopeOverInbox` |
| `cmd/sizeprobe`, `cmd/baseline` | Messung von Größe und Abhängigkeiten |

Grenzen der Testumgebung:

- **[Quelltext]** Der Testserver verteilt eine Paketregel, die alles erlaubt (`packetFilterWithIngress` in `tstest/integration/testcontrol/testcontrol.go`). Der Spike prüft die Policy des Tailnets deshalb nicht. Er prüft nur die zweite Sperre im Daemon.
- **[Quelltext]** Der Testserver übernimmt die Tags aus der Anmeldung, wenn `TagOwners` gesetzt ist. Er prüft die Besitzer der Tags bei der Anmeldung nicht.
- **[Gemessen]** Der Testserver verlangt den Auth-Key bei jeder Anmeldung, auch beim Neustart aus einem gespeicherten Zustand. Der echte Koordinationsserver verlangt ihn dann nicht ([Abschnitt Beitrittsschlüssel](#beitrittsschlussel-je-welt)).

## Angaben zu `pa`

Die Angaben stammen vom Koordinator des Projekts personal-assistant und aus dem Bericht im [Entwurfs-PR 65 im Projekt personal-assistant](https://github.com/seletz/personal-assistant/pull/65). Sie sind **[pa, Entwurf]**. Der Abschnitt [Abgleich mit dem Bericht von pa](#abgleich-mit-dem-bericht-von-pa) nimmt zu den Vorschlägen Stellung.

- `pa` hat je Welt eine Adresse: den MagicDNS-Namen seines Knotens. `pa` nimmt Anfragen über HTTPS mit `ListenTLS` auf Port 443 an: `POST /inbox` mit JSON. Eine Zustellung darf sich wiederholen. Erfolg heißt nur „angenommen“. Der Agent holt Antworten durch erneutes Fragen ab. Felder und Schema sind offen.
- Der Knoten von `pa` trägt `tag:pa`, der Knoten des Daemons `tag:a38-host`, Agenten-VMs tragen `tag:agent`. Die Policy je Tailnet erlaubt `tag:agent` → `tag:pa:443` und `tag:agent` → `tag:a38-host:<port>`. Zwischen `tag:pa` und `tag:a38-host` gibt es keine Regel. `pa` prüft `WhoIs` zusätzlich gegen eine eigene Liste.
- Jede Welt ist ein eigenes Tailnet. Es gibt drei Welten. `pa` hat in jeder Welt einen Knoten.
- `pa` hat je Welt einen Auth-Key mit Tag und ein eigenes Zustandsverzeichnis. Ein OAuth-Client ist nicht geplant.
- Ein Hinweis eines lokalen Prozesses an `pa` ist heute nicht möglich. Der Bericht von `pa` schlägt vor: je Welt ein Unix-Socket von `pa` (Verzeichnis `0700`, Socket `0600`), HTTP/1.1 mit `POST /v1/credential-notices`, je Änderung einer Anfrage eine Meldung mit dem ganzen Stand, `epoch` je Lauf des Daemons und `seq` je Änderung, Antwort nur ein Statuscode.

Der Spike übernimmt diese Namen: Der Knoten des Daemons trägt `tag:a38-host` wie in [Spike 40](40-tailscale-vm-zugang.md), die VMs `tag:agent` wie bei `pa` statt `tag:agent-vm` aus Spike 40, der Knoten von `pa` `tag:pa`. Der Port des Daemons ist `8438`, ein Beispiel.

- **[Annahme]** `pa` läuft unter demselben macOS-Benutzer wie der Daemon.

## Neue Zonen und Grenzen

Die Seite [Security Boundaries](../../design/50-security-boundaries.md) kennt `pa` nicht. Jeder Weg braucht deshalb Vorschläge für neue Einträge. Die Namen sind Entwürfe.

| Zone | Inhalt | Vertrauen |
|---|---|---|
| Z8 `pa` (Vorschlag) | Prozess `pa` auf dem Mac mit je einem Knoten je Welt | **nicht vertraut** für Zugangsdaten; vertraut nur für die Anzeige von Namen |
| Z9 Tailnet (Vorschlag) | Koordinationsserver von Tailscale und Policy je Welt | vertraut, extern; liefert die Identität der Knoten |

| Grenze | Zwischen | Transport | Was die Grenze überquert | Weg |
|---|---|---|---|---|
| B4 Zugang aus der VM | VM → Z2 | `tsnet`-Knoten des Daemons je Welt | dieselben Nachrichten wie B1 | O1, O2, O6 |
| B7 Hinweis an `pa` (Vorschlag) | Z2 → Z8 | Unix-Socket von `pa` | Namen, keine Werte; nichts zurück | O2 |
| B8 Relay `pa` (Vorschlag) | VM → Z8 → Z2 | Knoten von `pa`, dann ein eigener Eingang des Daemons | verschlüsselte Nachrichten wie B1 | O3 |

## O1: Der Daemon hängt selbst in jeder Welt

### Ablauf

```mermaid
sequenceDiagram
    autonumber
    participant A as Agent in vm-beispiel
    participant M as a38 mcp (VM)
    participant N as tsnet-Knoten welt-a<br/>(im Daemon)
    participant D as Daemon
    actor H as Mensch
    A->>M: request_credentials
    M->>N: TCP über das Tailnet von welt-a<br/>tag:agent → tag:a38-host:8438
    N->>D: Verbindung angenommen
    D->>N: WhoIs(Quelladresse)
    N-->>D: Knoten-ID, Tags, Sharer
    D->>D: Welt = Knoten, der annahm<br/>Tag, Aufnahme je Welt prüfen
    Note over D: Audit: Anfrage (Welt, Knoten-ID, Tags)
    D->>H: Popup der Freigabe-App<br/>geprüft: Welt, VM aus der Liste
    H-->>D: Auswahl und Touch ID
    Note over D: Audit: Entscheidung, Grant, Auslieferung
    D-->>M: Antwort wie bei B1
    M-->>A: MCP-Antwort
```

### Zonen und Grenzen

O1 ändert keine Zone. `pa` ist nicht beteiligt. O1 legt den offenen Transport der Grenze B4 fest. Die Tabelle ersetzt die Tabelle „B4 Zugang aus der VM“ für diesen Weg.

| Maßnahme | Klasse | Mechanismus | Nachweis |
|---|---|---|---|
| Die VM enthält keine Werkzeuge von 1Password. | inherited | Aufbau der VM ({{ ref("D2") }}) | – |
| Nur eine aufgenommene VM der Welt erreicht den Agent-Endpunkt. | inherited und enforced | Policy je Welt `tag:agent` → `tag:a38-host:8438`; im Daemon: Tag, kein Sharer, Knoten-ID in der Liste dieser Welt | Spike: `TestO1TwoWorldsWhoIs` (Daemon); Policy offen, Test des Eigentümers |
| Der Endpunkt ist vor anderen Geräten und Prozessen geschützt. | enforced | Listener von `tsnet`, kein Listener des Betriebssystems; Ablehnung jedes Knotens ohne Tag | Spike: `TestO1TwoWorldsWhoIs` (Knoten des Eigentümers abgelehnt); Listener: [Doku] |
| Die Welt einer Anfrage bestimmt der Daemon. | enforced | Die Welt ist der Knoten, der annimmt. Die Angabe des Agents steht getrennt. | Spike: `TestO1TwoWorldsWhoIs` |
| Die VM erreicht nur den Agent-Endpunkt, nie den Admin-Socket. | enforced | Der Listener von `tsnet` bedient nur das Agent-Protokoll ({{ ref("D44") }}). | Spike: `TestO1TwoWorldsWhoIs`, Schritt 4 |
| Der Daemon kennt die VM. | enforced | Knoten-ID und Tags aus `WhoIs`; Name aus der Liste des Daemons | Spike: `TestO1TwoWorldsWhoIs` |
| Der Daemon unterscheidet Sitzungen in der VM. | **not-provided** | Tailscale kennt keinen Prozess. Die VM ist die Sitzung. | – |
| Der Knotenschlüssel der VM bleibt in der VM. | **not-provided** | Ein Agent mit Root-Recht kopiert den Zustand von `tailscaled`. | – |
| Die Identität eines Knotens ist echt. | inherited | Koordinationsserver von Tailscale; optional Tailnet Lock | – |
| Der Zustand der Knoten des Daemons ist geschützt. | **not-provided** | Datei `0600` mit dem privaten Knotenschlüssel; ein Prozess desselben Benutzers liest sie ({{ ref("RI5") }}). | Spike: `TestO1JoinKey` (Modus und Inhalt) |

Die Zeilen der Grenze B1 bleiben unverändert. Ausnahme: „Die Sitzung und die Herkunft bestimmt der Daemon“ gilt auf dem Weg O1 mit `WhoIs` statt der Peer-Daten des Sockets.

### Identität

- **[Gemessen]** Der Daemon erhält aus `WhoIs` die Knoten-ID, die Tags und die Quelladresse. Der Test schreibt diese Fakten in die Freigabeanfrage: `{"world":"welt-a","project":"beispielprojekt","env":"dev","node_id":"TESTCTRL00000002","vm_name":"vm-beispiel (welt-a)","tags":["tag:agent"],"tailnet_addr":"100.64.0.2:43833","way":"tailnet"}`.
- **[Gemessen]** Der Agent nennt `"world":"welt-b"`. Der Daemon prüft trotzdem `welt-a` und schreibt die Angabe getrennt als `claimed_world` ({{ ref("D4") }}).
- **[Gemessen]** Die VM in `welt-a` wählt die Adresse des Knotens von `welt-b`. Die Adresse ist in beiden Welten gleich. Die Verbindung erreicht deshalb den Knoten von `welt-a`. Der Daemon prüft `welt-a` und lehnt das Zugangsdatum aus `welt-b` mit `not_allowed` ab.
- **[Doku]** Ein Knoten mit Tag hat keine Benutzeridentität. Der Knoten kann die Tags eines Auth-Keys nicht selbst entfernen ([Tags](https://tailscale.com/kb/1068/tags)).
- `pa` liefert in O1 nichts. `pa` kann keine Identität fälschen. Der Knoten von `pa` erreicht den Daemon nur, wenn die Policy das erlaubt. Dann lehnt der Daemon ihn ab: **[Gemessen]** `peer node does not have the vm tag`.
- Der Agent fälscht die Identität nicht über das Protokoll. Mit Root-Recht kopiert er den Knotenschlüssel seiner VM. Er tritt dann als dieselbe VM auf, nie als eine andere VM ([Spike 40](40-tailscale-vm-zugang.md)).
- „Die VM ist die Sitzung“ bleibt wahr. Der Daemon vergibt je Verbindung eine Kennung für Bündel und Audit-Log. Diese Kennung ist keine Sicherheitsgrenze.

### Kosten für den Eigentümer

| Posten | O1 | O3 |
|---|---|---|
| Neue Knoten | einer je Welt (drei) | keiner |
| Beitrittsschlüssel | einer je Welt, einmal | keiner für `a38` |
| Regeln der Policy | eine je Welt: `tag:agent` → `tag:a38-host:8438`, dazu `tests` | keine neue; die Regel zu `pa` besteht [pa, Entwurf] |
| Aufnahme einer VM | Knoten-ID je VM in die Liste der Welt | Schlüssel von `a38 mcp` je VM in die Liste |
| Neuer Code im Daemon | `tsnet`, Prüfungen, Liste je Welt | eigener Eingang für `pa`, Protokoll mit Ende-zu-Ende-Schutz |

## O2: O1 mit einem Hinweis an `pa`

### Ablauf

```mermaid
sequenceDiagram
    autonumber
    participant M as a38 mcp (VM)
    participant D as Daemon
    participant P as pa (Unix-Socket 0600)
    actor H as Mensch
    M->>D: Anfrage über den Knoten von welt-a (wie O1)
    D->>D: WhoIs, Policy, Bündel
    D-)P: Hinweis: Anfrage-ID, Welt, VM,<br/>Projekt, Umgebung, Vaults, Zahl
    Note over D,P: eigene Goroutine, Frist 200 ms<br/>nichts kommt zurück
    P-->>H: Hinweis in der Oberfläche von pa
    D->>H: Popup der Freigabe-App
    H-->>D: Auswahl und Touch ID
    Note over D: Audit: Entscheidung, notice_via = app, pa-hinweis
    D-->>M: Antwort wie O1
```

### Zonen und Grenzen

O2 fügt die Zone Z8 und die Grenze B7 hinzu. Die Zeilen von O1 bleiben.

| Maßnahme | Klasse | Mechanismus | Nachweis |
|---|---|---|---|
| Der Hinweis enthält keinen Secret-Wert. | enforced | Der Typ des Hinweises hat kein Feld für einen Wert; nur Anfrage-ID, Welt, VM, Projekt, Umgebung, Vaults und Zahl ({{ ref("D34") }}). | Spike: `TestO2NoticeNamesOnly` |
| Keine Entscheidung kommt von `pa` zurück. | enforced | Der Daemon ist Client, schreibt eine Zeile und liest nichts. Die Freigabe bleibt in der Freigabe-App ({{ ref("D7") }}). | Spike: `TestO2NoticeNamesOnly` (Aufbau) |
| Ein fehlendes oder hängendes `pa` verzögert keine Anfrage. | enforced | eigene Goroutine, Frist für Aufbau und Schreiben | Spike: `TestO2PaAbsentOrStuck` |
| Nur `pa` empfängt den Hinweis. | **not-provided** | Ein Prozess desselben Benutzers legt den Socket an diesem Pfad an ({{ ref("RI5") }}). Er erfährt nur Namen. | – |
| `pa` drängt den Menschen nicht zur Freigabe. | **not-provided** | `pa` zeigt eigene Texte. Ein verändertes `pa` fordert zur Freigabe einer fremden Anfrage auf ({{ ref("RI3") }}, {{ ref("RI6") }}). Das Popup zeigt die geprüften Fakten. | – |

- **[Gemessen]** Der Hinweis lautet im Test: `{"request_id":"req-1","world":"welt-a","vm_name":"vm-beispiel","project":"beispielprojekt","env":"dev","ref_count":1,"vaults":["beispiel.app.k8s-dev"]}`.
- **[Gemessen]** Ohne Socket endet die Anfrage in 7 µs mit `ok`. Der Fehler des Hinweises geht nur an das Log. Mit einem `pa`, das nie liest, endet die Anfrage in 2 µs mit `ok`.
- **[Annahme]** Die Anfrage-ID im Hinweis erlaubt `pa` die Zuordnung zu seiner Anzeige. Sie gibt `pa` kein Recht beim Daemon.
- Der Spike sendet eine Zeile JSON ohne HTTP. Der Vorschlag von `pa` nutzt HTTP/1.1 über denselben Socket-Typ. Die gemessenen Eigenschaften (nur Namen, nichts zurück, kein Warten) hängen nicht davon ab.
- Offen für den Eigentümer: Nennt der Hinweis die Items oder nur die Vaults? Der Spike nennt nur die Vaults und die Zahl der Zugangsdaten. Der Vorschlag von `pa` nennt Vault, Item, Feld und Umgebung ([Bewertung](#namen-von-vault-item-und-feld-in-pa)).

## O3: `pa` als blindes Relay

O3 hat zwei Formen. Die Form „Strom“ leitet Bytes weiter. Die Form „Ablage“ folgt dem Modell von `pa` [pa, Entwurf]: `POST /inbox` legt ab, der Empfänger holt ab.

### Ablauf, Form Strom

```mermaid
sequenceDiagram
    autonumber
    participant M as a38 mcp (VM)<br/>Schlüssel der VM
    participant P as pa-Knoten welt-a
    participant D as Daemon<br/>Eingang für pa
    actor H as Mensch
    M->>P: TCP über das Tailnet (tag:agent → tag:pa)
    P->>D: neue Verbindung zum Eingang für pa
    M->>D: TLS 1.3 durch pa hindurch<br/>beide Seiten mit festem Schlüssel
    Note over P: sieht nur TLS-Records
    D->>D: Schlüssel der VM in der Aufnahme?<br/>Welt aus der Aufnahme
    D->>H: Popup (Weg: Relay, ohne Knoten-ID)
    H-->>D: Touch ID
    D-->>M: Antwort im TLS-Kanal
```

### Ablauf, Form Ablage

```mermaid
sequenceDiagram
    autonumber
    participant M as a38 mcp (VM)
    participant P as pa /inbox
    participant D as Daemon
    actor H as Mensch
    M->>M: Umschlag: X25519 flüchtig, AES-GCM,<br/>Signatur mit dem Schlüssel der VM
    M->>P: POST /inbox (Umschlag)
    P-->>M: angenommen
    D->>P: abholen (Abfrage)
    P-->>D: Umschlag
    D->>D: Signatur, Aufnahme, Alter, Wiederholung
    D->>H: Popup
    H-->>D: Touch ID
    D->>P: Antwort-Umschlag ablegen
    M->>P: erneut fragen
    P-->>M: Antwort-Umschlag
    M->>M: Signatur des Daemons, Anfrage-ID prüfen
```

### Was der Spike gemessen hat

Form Strom (`TestO3StreamRelayOverTailnet`): Die VM wählt den Knoten von `pa` in `welt-a`. `pa` leitet an einen Unix-Socket des Daemons weiter.

- **[Gemessen]** `pa` leitet 3933 Bytes weiter. Weder der Wert noch die Referenz noch `datenbank-dev` noch der Name der Sitzung stehen im Klartext darin.
- **[Gemessen]** `pa` kippt nach dem Handshake ein Bit. Die VM erhält `tls: bad record MAC`. Der Daemon liefert nichts aus.
- **[Gemessen]** `pa` beendet TLS mit eigenem Schlüssel. Die VM lehnt ab: `daemon key does not match the pin`.
- **[Gemessen]** `pa` verbindet sich mit eigenem Schlüssel als VM. Der Daemon lehnt ab: `tls: bad certificate`.
- **[Gemessen]** Der Daemon kennt auf diesem Weg nur den Schlüssel: `"node_id":"key:65c6a3adec95d8a2","way":"relay"`. Knoten-ID, Tags und Adresse der VM fehlen.

Form Ablage (`TestO3EnvelopeOverInbox`):

- **[Gemessen]** Ein Umschlag der Anfrage hat 569 Bytes, ein Umschlag der Antwort 397 Bytes. Die Ablage von `pa` enthält keine Referenz, keinen Namen der Sitzung und keinen Wert im Klartext.
- **[Gemessen]** Der Daemon lehnt ab: eine Wiederholung, einen veränderten Umschlag, einen Umschlag mit dem Schlüssel von `pa`, einen Umschlag von `pa` mit der Schlüssel-ID der VM und einen zehn Minuten alten Umschlag.
- **[Gemessen]** Die VM lehnt ab: eine veränderte Antwort und die Antwort auf eine andere Anfrage.

### Was nötig ist, damit `pa` nichts lesen, ändern oder fälschen kann

1. **Eigener Schlüssel in der VM.** `a38 mcp` braucht ein Schlüsselpaar für die Signatur. Der Schlüssel liegt in der VM, zum Beispiel im Zustand von `a38 mcp`. **[Annahme]** Ein Agent mit Root-Recht kopiert ihn wie den Knotenschlüssel.
2. **Aufnahme der VM.** Der Eigentümer trägt den öffentlichen Schlüssel der VM mit Welt, Projekt und Name in die Liste des Daemons ein. Der Weg muss an `pa` vorbeigehen, zum Beispiel über den Admin-Socket mit einem Fingerabdruck, den der Eigentümer in der VM abliest. Eine Aufnahme über `pa` erlaubt `pa` einen eigenen Schlüssel unterzuschieben.
3. **Fester Schlüssel des Daemons in der VM.** Die VM erhält den öffentlichen Schlüssel des Daemons bei der Aufnahme. Sonst beendet `pa` den Kanal selbst.
4. **Ende-zu-Ende-Protokoll.** Für die Form Strom genügt TLS 1.3 mit festen Schlüsseln aus der Standardbibliothek. Für die Form Ablage braucht es ein Nachrichtenprotokoll mit flüchtigen Schlüsseln, Anfrage-ID, Zeitpunkt und Liste gesehener IDs im Daemon.
5. **Eigener Eingang des Daemons.** Der Knoten des Daemons lehnt `tag:pa` ab ([O1](#identitat)). O3 braucht deshalb einen eigenen Eingang, etwa einen Unix-Socket für `pa`. Jeder Prozess desselben Benutzers erreicht ihn ({{ ref("RI5") }}). Der Schlüssel der VM bleibt die Prüfung.
6. **[Annahme]** Die Konstruktion des Spikes ist nicht vorwärts sicher gegenüber dem Schlüssel des Daemons: Die Antwort nutzt den festen X25519-Schlüssel des Daemons. Wer diesen Schlüssel stiehlt und die Ablage von `pa` hat, liest alte Werte. Ein Produkt braucht einen flüchtigen Schlüssel auch auf der Seite des Daemons und ein geprüftes Verfahren, etwa HPKE oder Noise, statt eigener Kryptografie.

### Was gegenüber O1 verloren geht

- Der Daemon prüft keine Identität aus dem Tailnet mehr. Knoten-ID, Tag und Welt aus `WhoIs` fehlen. Die Welt folgt nur aus der Aufnahme des Schlüssels.
- Der Schlüssel der VM ist nicht an den Knoten gebunden. Ein kopierter Schlüssel wirkt von jedem Knoten, der `pa` erreicht, auch aus einer anderen Welt, wenn `pa` dort annimmt.
- Die VM hält einen zweiten, eigenen Schlüssel. Er braucht Aufnahme, Wechsel und Löschung.
- `pa` sieht Metadaten: welche VM, wann, wie oft, wie groß. `pa` kann verwerfen, verzögern und vertauschen. Die Verfügbarkeit hängt an `pa`.
- In der Form Ablage liegt der verschlüsselte Wert in der Ablage von `pa`, bis die VM ihn abholt. `pa` hält dann keinen Wert, aber einen Geheimtext eines Werts. Ob das mit dem Rahmen des Eigentümers vereinbar ist, entscheidet der Eigentümer.
- In der Form Ablage verlängert der Abruf jeden Schritt. Das Bündelfenster ({{ ref("D29") }}) sammelt dann Anfragen, die im Takt des Abrufs ankommen. **[Annahme]** Die Wartezeit auf den Menschen plus zwei Abrufe überschreitet die Zeitgrenze mancher MCP-Clients ({{ ref("G36") }}). `a38 mcp` müsste dann selbst warten und erneut fragen.
- Der Daemon braucht eine Uhr in der VM, die ungefähr stimmt, oder eine Abfrage mit Einmalwert vom Daemon. Das kostet einen weiteren Umlauf über `pa`.

### Zonen und Grenzen

| Maßnahme | Klasse | Mechanismus | Nachweis |
|---|---|---|---|
| `pa` liest keine Anfrage und keine Antwort. | enforced | Ende-zu-Ende-Kanal mit festen Schlüsseln | Spike: `TestO3StreamRelayOverTailnet`, `TestO3EnvelopeOverInbox` |
| `pa` ändert keine Anfrage und keine Antwort unbemerkt. | enforced | AEAD und Signatur | Spike: wie oben |
| `pa` gibt sich nicht als VM aus. | enforced | Liste der aufgenommenen Schlüssel im Daemon | Spike: wie oben |
| `pa` wiederholt keine Anfrage. | enforced | Anfrage-ID, Zeitpunkt, Liste gesehener IDs (Form Ablage); TLS (Form Strom) | Spike: `TestO3EnvelopeOverInbox` |
| Der Daemon kennt die VM aus dem Tailnet. | **not-provided** | Der Daemon sieht nur `pa` oder einen lokalen Socket. | Spike: `TestO3StreamRelayOverTailnet` |
| Nur die vorgesehene VM erreicht den Endpunkt. | inherited | Policy zu `tag:pa` und Prüfung in `pa` [pa, Entwurf]; der Daemon prüft nur den Schlüssel | – |
| `pa` sieht keine Metadaten. | **not-provided** | `pa` leitet weiter. | – |
| Eine Anfrage erreicht den Daemon, auch wenn `pa` stört. | **not-provided** | `pa` kann verwerfen und verzögern. Die sichere Richtung bleibt: keine Auslieferung. | – |

## O4: `pa` als Anwendungs-Gateway

### Ablauf

```mermaid
sequenceDiagram
    autonumber
    participant M as Agent (VM)
    participant P as pa
    participant D as Daemon
    actor H as Mensch
    M->>P: Anfrage an /inbox
    P->>D: Anfrage im Namen der VM<br/>Welt und VM als Angabe von pa
    D->>H: Popup: geprüfte Fakten von pa
    H-->>D: Touch ID
    D-->>P: Werte
    Note over P: pa hält den Wert
    P-->>M: Werte
```

### Ergebnis

O4 ist nicht annehmbar. O4 bricht den Rahmen des Eigentümers: `pa` hält einen Wert. O4 bricht außerdem diese Entscheidungen:

| Entscheidung | Was O4 bricht |
|---|---|
| {{ ref("D25") }} | Herkunft und Sitzung bestimmt `pa`, nicht der Daemon. |
| {{ ref("D4") }} | Die geprüften Fakten sind Angaben von `pa`. Der Daemon kann sie nicht von Angaben trennen. |
| {{ ref("D34") }} | `pa` hält den Wert über die Auslieferung des Daemons hinaus. Keine Regel begrenzt Cache, Log oder Fehlermeldung in `pa`. |
| {{ ref("D36") }} | Das Ereignis „Auslieferung“ nennt `pa` als Empfänger. Was `pa` weitergibt, steht in keinem geprüften Log. |
| {{ ref("D62") }}, {{ ref("D61") }} | Der exec-Weg liefert an `a38 mcp`. Mit O4 liefert der Daemon an `pa`. Die Bindung an Programm und Kommando ({{ ref("D63") }}) prüft dann niemand. |
| {{ ref("D2") }} | `pa` wird zu einem Werkzeug mit Zugriff auf Werte, erreichbar aus der Zone des Agents. |

Zeilen der Security Boundaries, die O4 bricht:

| Grenze | Maßnahme | Klasse heute | Klasse mit O4 |
|---|---|---|---|
| Schutzgut | Zugriff auf 1Password: Nur der Daemon nutzt den Zugriff. | Ziel | verletzt: `pa` wird zum Orakel für Werte |
| B1 | Die Sitzung und die Herkunft bestimmt der Daemon. | enforced | **not-provided** |
| B1 | Die Angaben des Agents ändern die geprüften Fakten nicht. | enforced | **not-provided**: `pa` liefert die Fakten |
| B3 | Der Daemon hält keinen Secret-Wert länger als für die Auslieferung. | enforced | **not-provided** für den Wert in `pa` |
| B4 | Der Daemon kennt die VM und die Sitzung. | not-provided | bleibt **not-provided**; die Angabe von `pa` ist kein Beweis |
| Z7 | Ein dev-Secret erreicht kein Transkript. | not-provided, akzeptiert | zusätzlich: Logs und Speicher von `pa` |

O4 berührt außerdem {{ ref("G16") }}: `pa` würde eine Ausnahme mit mehr Rechten als jeder Agent.

## O5: Die Entscheidung über `pa` oder ein Gerät

Der Spike baut O5 nicht. Er bewertet nur.

### Ablauf (Skizze)

```mermaid
sequenceDiagram
    autonumber
    participant D as Daemon
    participant P as pa (nur Transport)
    participant G as Gerät des Eigentümers<br/>Schlüssel in Hardware
    actor H as Mensch
    D->>D: Freigabeanfrage signieren:<br/>Anfrage-ID, Fakten, Umfang, Frist, Einmalwert
    D->>P: signierte Freigabeanfrage
    P->>G: weiterleiten
    G->>G: Signatur des Daemons prüfen,<br/>Fakten selbst anzeigen
    H->>G: Auswahl und Biometrie
    G->>G: signieren: Anfrage-ID, Hash der Fakten,<br/>Entscheidung, Umfang, Frist, Einmalwert
    G->>P: Entscheidung
    P->>D: weiterleiten
    D->>D: Schlüssel des Geräts, Hash, Frist,<br/>Einmalwert prüfen
```

### Bewertung

- Eine Entscheidung über `pa` ist nur sicher, wenn `pa` sie nicht erzeugen kann. Dazu braucht es einen Schlüssel, den `pa` nicht nutzen kann. Die Signatur deckt: Anfrage-ID, Hash der angezeigten Fakten, Entscheidung, Umfang je Zugangsdatum, Frist und den Einmalwert des Daemons.
- Ein solcher Ort ist die Secure Enclave eines eigenen Geräts, etwa eines iPhones, mit Biometrie bei jeder Signatur. **[Annahme]** `pa` auf dem Mac kann diesen Schlüssel nicht nutzen.
- Ein Schlüssel in der Secure Enclave des Mac schützt gegen `pa` nur, wenn der Eintrag an die Signatur einer App gebunden ist. Ein Prozess desselben Benutzers löst sonst die Abfrage selbst aus ([Spike 50](50-token-im-schluesselbund.md)). **[Annahme]** Auf dem Mac bringt O5 deshalb nichts gegenüber der Freigabe-App.
- Das Gerät muss die Fakten selbst anzeigen, aus der signierten Anfrage des Daemons. Zeigt `pa` die Fakten, unterschreibt der Mensch, was `pa` zeigt. Der Hash bindet dann nur die Bytes, nicht das Gesehene.
- Das Gerät muss die Regeln der Freigabe nachbauen: kein Standard-Button, kein vorab gesetztes Häkchen, Verzögerung ({{ ref("D31") }}).
- O5 ersetzt Teile von {{ ref("D7") }} (Touch ID in der Freigabe-App) und {{ ref("D40") }} (mit echtem Backend nur `--ui app`). Es braucht einen neuen Wert für `--ui` mit Prüfung im Daemon. Es berührt {{ ref("D6") }} (Freigabe-UI als Swift-App über stdin und stdout).
- `pa` bringt in O5 keine Sicherheit. `pa` ist nur Transport. Jeder andere Transport, etwa eine Push-Nachricht, leistet dasselbe.
- O5 löst {{ ref("G9") }} nicht: Der Daemon liest die Werte auf dem Mac ({{ ref("D53") }}). Schläft der Mac, gibt es keine Auslieferung.

## O6: `a38 mcp` mit eigenem Knoten in einem Tailnet von `a38`

Der Spike ergänzt diesen Weg. `a38 mcp` in der VM bettet `tsnet` ein und tritt einem eigenen Tailnet von `a38` bei. Der Daemon hat dort einen einzigen Knoten.

- Vorteil: ein Knoten des Daemons, ein Beitrittsschlüssel, eine Regel. Die Tailnets der Welten bleiben unberührt.
- Nachteil: Der Linux-Build von `a38` enthält dann `tsnet`. **[Gemessen]** Das sind rund 16 MB und 37 Module mehr ([Build](#build)).
- Nachteil: Jede VM braucht einen Beitrittsschlüssel für das Tailnet von `a38`. Der Zustand von `a38 mcp` liegt im Bereich des Agents. Der Agent liest ihn ohne Root-Recht.
- Nachteil: Die Welt folgt nicht aus dem Tailnet, sondern aus der Liste des Daemons.
- **[Annahme]** O6 ist sicher wie O1, aber teurer in der VM. Der Spike empfiehlt O6 nicht.

## O7: Ein geteilter Knoten des Daemons

**[Doku]** Tailscale teilt einen Knoten mit Benutzern eines anderen Tailnets ([Sharing](https://tailscale.com/kb/1084/sharing)). **[Annahme]** Das Teilen richtet sich an Benutzer. Ob ein Knoten mit Tag aus der Welt einen geteilten Knoten erreicht, und was `WhoIs` dann liefert, ist offen. Der Spike-40-Entwurf lehnt geteilte Knoten ab (`Node.Sharer`). **[Offen, Test des Eigentümers]**

## Abgleich mit dem Bericht von `pa`

Der Bericht von `pa` im [Entwurfs-PR 65 im Projekt personal-assistant](https://github.com/seletz/personal-assistant/pull/65) baut die Seite von `pa` für O2. Er ist ein Vorschlag. Alle Angaben sind **[pa, Entwurf]**. Die Nummern seines Design-Sets gelten nur dort.

- **[pa, Entwurf]** Der Bericht misst lokal ohne `tsnet`: Anfrage bis Eintrag in `pa` im Median 0,24 ms. Er findet in 49 868 empfangenen Bytes keinen Kanarienwert.
- Beide Spikes kommen zum selben Bild: Die Welt folgt aus dem Knoten, der annimmt; der Daemon ruft `pa`, nie umgekehrt; die Freigabe wartet nie auf `pa`.
- Der Bericht von `pa` beschreibt das Agent-Protokoll als HTTP (`POST /v1/requests`, `GET /v1/requests/{id}`). Das Agent-Protokoll von `a38` bleibt das Protokoll des Agent-Sockets ({{ ref("D26") }}), über TCP statt über den Unix-Socket. Für `pa` ändert das nichts.

### Stellung zu den sechs Punkten für den Broker

| Nr. | Punkt von `pa` | Stellung |
|---|---|---|
| 1 | Meldung nach Frage 5 senden: Format, Endpunkt, Wiederholung, `epoch` und `seq`; die Freigabe wartet nie auf `pa`. | Zustimmung im Grundsatz, wenn der Eigentümer O2 wählt. Die Bedingung „nie warten“ ist im Spike gemessen ([O2](#o2-o1-mit-einem-hinweis-an-pa)). Die Wiederholung braucht im Daemon eine Warteschlange je Welt mit fester Obergrenze; bei voller Schlange verwirft der Daemon die ältesten Meldungen. Die Zustände nach der Entscheidung (`approved`, `denied`, `revoked`, `expired`) melden ein Ergebnis, das schon feststeht; sie geben `pa` keinen Einfluss. Die Felder brauchen eine Änderung: siehe Punkt „Feld `origin.node`“ und [Namen in `pa`](#namen-von-vault-item-und-feld-in-pa). |
| 2 | Konfiguration je Tailnet: Pfad des Sockets von `pa`. | Zustimmung. Der Pfad gehört in die Konfiguration der Welt ({{ ref("D49") }}). Ohne Eintrag sendet der Daemon nichts. Ein Prozess desselben Benutzers kann den Socket an diesem Pfad selbst anlegen ({{ ref("RI5") }}); er erfährt dann die Namen der Meldung. |
| 3 | Eine Meldung nur für Anfragen über einen Tailnet-Knoten, nie für lokale Anfragen. | Zustimmung als Standard. Eine lokale Anfrage hat keine Welt. |
| 4 | Tags `tag:a38-host` und `tag:agent` abstimmen; keine Regel zu `tag:pa`. | Zustimmung. Dieser Bericht nutzt beide Tags. Der Tag der VMs ist je Welt konfigurierbar. **[Gemessen]** Der Daemon lehnt einen Knoten mit `tag:pa` auch bei einer zu weiten Policy ab. |
| 5 | Offene Anfragen regelmäßig erneut melden, damit `pa` nach einem Neustart vollständig ist. | Zustimmung mit Grenze: nur offene Anfragen, Takt aus der Konfiguration (Vorschlag 30 s), dieselbe Warteschlange wie Punkt 1. Der Daemon hält die offenen Anfragen ohnehin. Fehlt `pa` dauerhaft, schreibt der Daemon den Fehler einmal je Lauf in sein Log, nicht je Versuch. |
| 6 | Für O5: Relying Party ist der volle Name des Knotens, kein `/.well-known/webauthn` mit Herkunft von `pa`, Anlage des Passkeys nur in der Freigabe-App, Challenge über Anfrage-ID, Hash der Fakten, Entscheidung, Umfang, Ablauf und Nonce. | Zustimmung zu den Bedingungen. Sie passen zur [Bewertung von O5](#o5-die-entscheidung-uber-pa-oder-ein-gerat). Zusätzlich: Eine Seite des Brokers auf seinem Knoten ist ein neuer HTTP-Dienst im Tailnet. Er braucht einen eigenen Listener, getrennt vom Agent-Protokoll ({{ ref("D44") }}). O5 ersetzt Teile von {{ ref("D7") }} und {{ ref("D40") }} und bleibt ein eigenes Vorhaben. |

**Feld `origin.node`.** Der Bericht von `pa` übernimmt den Namen des Agent-Knotens aus `WhoIs`. Diesen Namen setzt der Knoten selbst; ein Agent mit Root-Recht ändert ihn ([Spike 40](40-tailscale-vm-zugang.md)). Vorschlag: Die Meldung nennt den Namen aus der Liste des Daemons (`vm_name`) und die Knoten-ID. Der Name des Knotens entfällt oder steht als Angabe bei `claims`.

**Freitexte des Agents.** Die Meldung trägt `claims.task` und `claims.reason`. Diesen Text wählt der Agent. **[Annahme]** Verarbeitet `pa` die Sicht mit einem Sprachmodell, ist der Text eine Eingabe des Agents in `pa`. Das ist eine Frage an das Projekt `pa`, kein Bruch einer Grenze von `a38`.

### Namen von Vault, Item und Feld in `pa`

Der Vorschlag von `pa` trägt je Zugangsdatum Vault, Item, Feld und Umgebung in die Zone Z8. `pa` speichert die letzte Meldung je Anfrage.

- {{ ref("D6") }} regelt die Freigabe-App: Sie erhält Namen und keinen Wert. Die Meldung an `pa` folgt demselben Muster. {{ ref("D6") }} sagt nichts über einen weiteren Empfänger. Die Meldung ist mit {{ ref("D6") }} vereinbar, aber nicht von ihr gedeckt.
- {{ ref("D34") }} verbietet einen Secret-Wert in Log, Audit-Log, Fehlermeldung und Freigabeanfrage. Namen sind kein Secret-Wert. Die Meldung ist mit {{ ref("D34") }} vereinbar.
- Trotzdem ändert sich etwas: Heute stehen Namen von Vaults und Items nur in Zonen des Daemons (Z2, Z3, Z6) und in den Angaben des Agents. Mit O2 liegen sie dauerhaft in einer neuen Zone. `pa` zeigt sie womöglich auf dem Telefon [pa, Entwurf]. Die Namen verraten, welche Systeme und Umgebungen es gibt. Die Regel des Projekts für Testdaten behandelt echte Namen von Vaults und Items als schützenswert.
- Vorschlag: eine eigene Entscheidung „Die Meldung an `pa` nennt nur Namen; welche Namen und wie lange `pa` sie hält, legt die Konfiguration je Welt fest“. Standard: Vault, Umgebung und Zahl der Zugangsdaten, ohne Item und Feld. Der Eigentümer kann Item und Feld je Welt einschalten.
- Vorschlag: ein Risiko „Namen von Vaults, Items und Feldern verlassen mit dem Hinweis an `pa` die Zonen des Daemons und liegen dort ohne Schutz von `a38`“. Maßnahme: kleinste Menge an Namen im Standard; Speicherdauer in `pa` begrenzt; Eintrag im Audit-Log mit `notice_via`.

## Querschnitt

### Mehrere Tailnets in einem Prozess

- **[Gemessen]** Ein Testprozess betreibt neun `tsnet`-Knoten in zwei Tailnets, davon zwei Knoten des Daemons. Jeder Knoten hat ein eigenes Zustandsverzeichnis.
- **[Doku]** `tsnet` erlaubt mehrere Dienste mit eigenen Adressen und Identitäten auf einem Gerät ([tsnet](https://tailscale.com/kb/1244/tsnet)).
- **[Gemessen]** Adressen und Knoten-IDs wiederholen sich zwischen den Welten. Die Liste der aufgenommenen VMs hängt deshalb an der Welt: Welt plus Knoten-ID ist der Schlüssel.
- Vorschlag für die Konfiguration ({{ ref("D49") }}): Jede Welt nennt Name, Port, Tag der VMs, Zustandsverzeichnis, erlaubte Projekte und die höchste erlaubte Umgebung. Die Umgebung eines Zugangsdatums folgt weiter dem Vault ({{ ref("D47") }}). Die Welt begrenzt nur, welche Umgebungen sie erreicht. Das Projekt einer Anfrage aus der VM folgt aus der Aufnahme der VM, weil das Arbeitsverzeichnis fehlt ({{ ref("D25") }}).
- **[Annahme]** Fällt der Knoten einer Welt aus, arbeiten die anderen Welten weiter. Der Spike hat das nicht gemessen.

### Beitrittsschlüssel je Welt

- **[Quelltext]** `tsnet.Server.AuthKey` wird nur für den ersten Beitritt genutzt: „If the node is already created (from state previously stored in Store), then this field is not used“ (`tsnet/tsnet.go`). Dasselbe gilt für `ClientSecret` und `ClientID`.
- **[Gemessen]** Nach dem Beitritt mit Schlüssel enthält die Zustandsdatei den Schlüssel nicht. Sie enthält den privaten Knotenschlüssel. Ihr Modus ist `0600`.
- **[Gemessen]** Ein neuer Knoten ohne Schlüssel tritt nicht bei (`invalid authkey`).
- **[Gemessen]** Der Testserver verlangt den Schlüssel auch beim Neustart aus dem Zustand. Der Spike kann deshalb nicht messen, dass der Schlüssel nur einmal nötig ist. **[Doku]** Der Ablauf und der Widerruf eines Auth-Keys entfernen keinen Knoten ([Auth keys](https://tailscale.com/kb/1085/auth-keys)). **[Offen, Test des Eigentümers]**
- Vorschlag nach der Regel des Produkts: `a38` liest den Beitrittsschlüssel einer Welt einmal von stdin im Terminal. Es übergibt ihn an `tsnet` und verwirft ihn. Es speichert ihn nicht, auch nicht im Schlüsselbund, weil er nach dem Beitritt keinen Zweck mehr hat. Es zeigt ihn nie.
- Alternative ohne Geheimnis: Ohne Schlüssel zeigt der erste Start eine Anmelde-URL ([Spike 40](40-tailscale-vm-zugang.md)). Der Eigentümer meldet den Knoten im Browser an.
- Ein OAuth-Client erzeugt beliebig viele Knoten mit Tag. Er müsste dauerhaft im Schlüsselbund liegen. Der Spike rät davon ab.
- Der Zustand je Welt hält den Knotenschlüssel. **[Annahme]** Ein eigener `ipn.StateStore` könnte ihn im Schlüsselbund halten. Ein Prozess desselben Benutzers liest die Datei sonst ({{ ref("RI5") }}). Er erreicht auch den Agent-Socket; ein neues Recht entsteht nicht.

### exec-Weg in der VM

- `run_with_credentials` startet das Kommando in `a38 mcp` ({{ ref("D61") }}). In der VM läuft das Kommando in der VM. Der Wert überquert die Grenze B4. Das gilt für O1, O2, O3 und O6 gleich. Der Transport ändert den Vertrag nicht.
- Die Bindung `program` ({{ ref("D63") }}) prüft einen Pfad, den `a38 mcp` in der VM meldet. Der Daemon kann die Datei in der VM nicht prüfen. Ein Agent mit Root-Recht ersetzt jedes Programm. Die Bindung ist in der VM eine Angabe von `a38 mcp` ({{ ref("G48") }}).
- dev: keine Änderung. Der Wert geht ohnehin als MCP-Antwort in die VM ({{ ref("D9") }}).
- test: Die Bindung `program` schützt in der VM wenig. Vorschlag: in der VM die Bindung `command` oder die Laufzeit 0 ({{ ref("D76") }}), bis {{ ref("G35") }} entschieden ist.
- prod: Der Wert erreicht die VM. Das ist die Frage von {{ ref("G35") }}. Vorschlag: Eine Welt erreicht prod nur, wenn die Konfiguration der Welt das ausdrücklich nennt. Im Standard ist prod für jede Welt aus.

### Admin-Socket

- **[Gemessen]** Ein Befehl `admin_list_grants` über den Knoten einer Welt endet mit `invalid_request`. Der Listener von `tsnet` hat keinen Handler für Admin-Befehle.
- **[Doku]** `Server.Listen` lauscht nur im Tailnet ([Paket `tsnet`](https://pkg.go.dev/tailscale.com/tsnet)). Es entsteht kein Listener des Betriebssystems.
- In O3 erreicht `pa` nur einen eigenen Eingang. Der Admin-Socket bleibt ein Unix-Socket ({{ ref("D44") }}). Kein Weg öffnet ihn zu einem Tailnet.

### Audit-Log

Vorschlag für zusätzliche Felder der Einträge ({{ ref("D36") }}):

| Feld | Inhalt | Herkunft | Weg |
|---|---|---|---|
| `way` | `unix`, `tailnet` oder `relay` | Daemon | alle |
| `world` | Name der Welt aus der Konfiguration | Knoten, der annahm (O1) oder Aufnahme des Schlüssels (O3) | alle |
| `node_id` | Knoten-ID aus `WhoIs`, nur zusammen mit `world` eindeutig | `WhoIs` | O1, O2 |
| `vm_name` | Name aus der Liste des Daemons | Daemon | alle |
| `tags` | Tags aus `WhoIs` | `WhoIs` | O1, O2 |
| `tailnet_addr` | Quelladresse mit Port | Verbindung | O1, O2 |
| `vm_key_id` | Fingerabdruck des Schlüssels der VM | Kanal | O3 |
| `notice_via` | `app`, dazu `pa-hinweis` | Daemon | O2 |
| `claimed_world` | Welt laut Agent | Angabe des Agents ({{ ref("D4") }}) | alle |

- **[Gemessen]** Ein Eintrag „Auslieferung“ im Spike: `{"event":"delivery","world":"welt-a","node_id":"TESTCTRL00000002","vm_name":"vm-beispiel (welt-a)","tags":["tag:agent"],"tailnet_addr":"100.64.0.2:43833","way":"tailnet","claimed_world":"welt-b","session_name":"beispiel-agent",…}`.
- **[Gemessen]** Der Daemon schreibt auch die Ablehnung eines Knotens (`rejected_peer`) mit Welt, Adresse und Grund.

### Was kein Weg löst ({{ ref("G9") }})

- Daemon und `pa` laufen auf demselben Mac. Schläft der Mac, gibt es weder Daemon noch `pa`. Keiner der Wege liefert dann aus.
- O5 mit einem Gerät verlegt nur die Entscheidung. Die Werte liest weiter der Daemon auf dem Mac ({{ ref("D53") }}).
- **[Annahme]** `pa` läuft unter demselben Benutzer wie der Daemon. `pa` liest dann die Dateien des Daemons: Zustand der Knoten, Konfiguration, Audit-Log und eine Token-Datei ({{ ref("RI5") }}, {{ ref("G3") }}). Kein Weg dieses Spikes trennt `pa` vom Daemon. Das leistet nur ein eigener macOS-Benutzer für `pa` oder für den Daemon.
- Ein verändertes `pa` kann den Menschen zu einer Freigabe drängen. Das Popup zeigt die geprüften Fakten. Der Mensch muss sie lesen ({{ ref("RI3") }}).

### Build

Gemessen mit `CGO_ENABLED=0`, `-trimpath -ldflags "-s -w"`:

| Programm | darwin/arm64 | linux/amd64 |
|---|---|---|
| `a38` heute (`./cmd/a38`) | 33,6 MB | 14,7 MB |
| Bezug: `net/http`, `crypto/tls`, `encoding/json` | 6,2 MB | 6,6 MB |
| Probe mit `tsnet` (`Listen`, `WhoIs`) | 21,0 MB | 22,6 MB |
| Probe mit `tsnet` und `ts_omit_logtail` | 20,7 MB | – |

- **[Gemessen]** `tsnet` kostet rund 14,8 MB (darwin) und 16,1 MB (linux) über dem Bezug. **[Annahme]** Im Binary von `a38` fällt der Zuwachs etwas kleiner aus, weil `a38` Teile davon schon enthält.
- **[Gemessen]** `tsnet` baut mit `CGO_ENABLED=0` für darwin/arm64, linux/amd64 und linux/arm64.
- **[Gemessen]** Die Probe für linux hat 572 Pakete aus 37 Modulen. `a38` für linux hat heute 295 Pakete aus 19 Modulen.
- **[Gemessen]** Die Abhängigkeiten der Probe für linux und für darwin enthalten kein Paket von 1Password, kein `purego` und kein Paket mit `keychain` oder `security` im Namen. Die Regel für den Linux-Build bleibt damit erfüllbar ({{ ref("D42") }}).
- **[Gemessen]** Neue Module unter anderem: `tailscale.com`, `gvisor.dev/gvisor`, `github.com/tailscale/wireguard-go`, `golang.org/x/oauth2`, `github.com/godbus/dbus/v5` (linux), `github.com/huin/goupnp`, `github.com/coder/websocket`.
- **[Gemessen]** `govulncheck` fand mit `golang.org/x/net` v0.62.0, das `tailscale.com` v1.106.5 mitbringt, einen erreichbaren Befund (GO-2026-7051, IDNA in `net/http`). Mit `golang.org/x/net` v0.64.0 meldet `govulncheck` keinen Befund.
- **[Quelltext]** `tsnet` lädt Logs zu `log.tailscale.com` hoch, außer im Test oder mit dem Build-Tag `ts_omit_logtail` (`startLogger` in `tsnet/tsnet.go`). **[Gemessen]** Mit dem Tag enthält das Binary die Adresse `log.tailscale.com` nicht mehr.
- Vorschlag: `tsnet` nur im darwin-Build, hinter einem Build-Tag wie das 1Password-Backend. Der Linux-Build braucht `tsnet` für O1 nicht: `a38 mcp` in der VM nutzt den Tailscale-Client des Betriebssystems und eine TCP-Adresse. Der Linux-Build wächst dann nicht. Folge: `a38 serve` unter Linux ({{ ref("D53") }}) hat keinen Weg über das Tailnet; das ist nur Entwicklung und CI.

## Vorschläge für den Designlauf

Der Spike legt kein Artefakt an und ändert keines. Die Titel sind Entwürfe für den Eigentümer.

### Use Cases

- **{{ ref("UC13") }} erweitern** („Ein Agent in der VM fordert Zugangsdaten an“) für O1:
    - Vorbedingung: Die Welt ist konfiguriert, ihr Knoten läuft, die VM ist aufgenommen.
    - Ablauf: wie {{ ref("UC1") }}. Schritt 3 ersetzt die Peer-Daten durch `WhoIs` auf dem Knoten der Welt. Die geprüften Fakten nennen Welt, VM aus der Liste und Tag.
    - Abweichungen: Knoten ohne Tag, mit falschem Tag, geteilt oder nicht aufgenommen → Ablehnung ohne Freigabeanfrage. Welt nicht erreichbar → `daemon_unavailable` in `a38 mcp`.
    - Mit O2: ein Schritt „Der Daemon sendet `pa` einen Hinweis“ zwischen Bündel und Freigabe.
- **Neuer Use Case** „Der Mensch richtet eine Welt ein“: Konfiguration der Welt, Beitrittsschlüssel über stdin oder Anmelde-URL, Regel und `tests` der Policy, Prüfung mit `a38 doctor`.
- **Neuer Use Case** „Der Mensch nimmt eine VM in eine Welt auf und entfernt sie“: erster Verbindungsversuch eines unbekannten Knotens, Bestätigung über den Admin-Socket oder `a38 tui`, Entfernen mit Knoten und Abbildern.
- **{{ ref("UC14") }}** ergänzen: neuer Code für einen abgelehnten Knoten, etwa `peer_rejected`; Knoten einer Welt nicht bereit.
- **{{ ref("UC15") }}** ergänzen: Einsatzfall VM mit O1; Bindung in test und prod in der VM nach {{ ref("G35") }}.
- **{{ ref("UC16") }}** ergänzen: Die Welt begrenzt die erreichbaren Umgebungen.
- {{ ref("UC1") }} bleibt unverändert.

### Entscheidungen (Entwürfe)

1. Der Daemon hängt mit je einem eigenen `tsnet`-Knoten mit `tag:a38-host` in jeder konfigurierten Welt; ohne Welt startet er keinen Knoten. Schließt den offenen Teil von {{ ref("D3") }} und den Transport in {{ ref("G1") }}.
2. Die Welt einer Anfrage folgt aus dem Knoten, der die Verbindung annimmt; eine Knoten-ID gilt nur zusammen mit ihrer Welt.
3. Der Daemon nimmt aus einer Welt nur Knoten mit dem Tag der VMs, ohne Sharer und mit Aufnahme in dieser Welt an; die VM ist die Sitzung.
4. Der Beitrittsschlüssel einer Welt kommt einmal über stdin und wird nicht gespeichert.
5. Der Listener einer Welt bedient nur das Agent-Protokoll; der Admin-Socket hat keinen Netzzugang. Bestätigt {{ ref("D44") }} für O1.
6. Eine Welt nennt erlaubte Projekte und die höchste Umgebung; prod ist für jede Welt im Standard aus.
7. `tsnet` liegt nur im darwin-Build und ohne Upload von Logs (`ts_omit_logtail`).
8. Nur mit O2: Der Daemon sendet `pa` je Welt einen Hinweis mit Namen über einen Unix-Socket von `pa`; nichts außer einem Statuscode kommt zurück; ein Fehler ändert die Anfrage nicht.
9. Ein Mensch gibt nur in der Freigabe-App frei; `pa` erhält nie einen Wert und nie eine Entscheidung. Hält den Rahmen vom 2026-12-12 fest und schließt O4 aus.
10. Nur mit O2: Welche Namen der Hinweis an `pa` trägt (Standard: Vault, Umgebung, Zahl) und wie lange `pa` sie hält, legt die Konfiguration je Welt fest.

### Gaps (Entwürfe)

- Die Aufnahme einer VM in eine Welt (Befehl, Anzeige des ersten Versuchs, Bestätigung) fehlt.
- Das Entfernen einer VM und die Wirkung von Snapshots auf die Aufnahme sind offen.
- Die Policy je Welt ist nur mit einem echten Tailnet prüfbar.
- Das Verhalten der Knoten des Daemons nach dem Schlaf des Mac ist offen.
- Die Felder des Hinweises an `pa` (Vaults oder Items) sind offen (nur mit O2).
- Ob ein Geheimtext eines Werts in der Ablage von `pa` mit dem Rahmen vereinbar ist, ist offen (nur mit O3).
- `pa` unter demselben macOS-Benutzer liest die Dateien des Daemons.

### Risiken (Entwürfe)

- Adressen und Knoten-IDs wiederholen sich zwischen Welten; eine Liste ohne Welt verwechselt VMs.
- `tsnet` vergrößert die Angriffsfläche und den Aufwand für `govulncheck`.
- `tsnet` sendet im Standard Logs an Tailscale.
- Ein verändertes `pa` drängt den Menschen zu einer Freigabe (nur mit O2 und O3).
- Namen von Vaults, Items und Feldern liegen mit dem Hinweis dauerhaft in `pa` (nur mit O2).
- Ein Prozess desselben Benutzers legt den Socket von `pa` an und liest die Hinweise (nur mit O2).
- Ein kopierter Knotenschlüssel oder Schlüssel der VM wirkt weiter, bis der Eigentümer ihn entfernt.

## Empfehlung

Der Spike empfiehlt O1. O2 ist eine Ergänzung, sobald `pa` einen Socket für Hinweise hat.

Gründe:

- O1 liefert eine Identität je VM, die der Daemon selbst abfragt. Weder der Agent noch `pa` liefert sie.
- O1 hält `pa` vollständig aus dem Weg der Werte und der Entscheidung. Der Rahmen des Eigentümers gilt ohne Prüfung von `pa`.
- O1 braucht keine eigene Kryptografie. Tailscale verschlüsselt und authentifiziert die Knoten.
- O1 kostet je Welt einen Knoten, einen einmaligen Beitrittsschlüssel und eine Regel. Bei drei Welten ist das überschaubar.
- O2 gibt dem Eigentümer den gewünschten Hinweis in `pa`, ohne eine Grenze zu öffnen.
- O3 ist möglich, verliert aber die Identität aus dem Tailnet, braucht einen zweiten Schlüssel je VM und eigene Kryptografie. Die Form Ablage verschlechtert Wartezeit und Zeitgrenzen.
- O4 bricht den Rahmen und sechs Entscheidungen.
- O5 lohnt nur mit einem eigenen Gerät und einer eigenen Anzeige. Das ist ein eigenes Produkt. `pa` bringt dabei keine Sicherheit.

## Entscheidungen für den Eigentümer

1. Welcher Weg: O1, O1 mit O2, O3 oder keiner?
2. Mit O2: Nennt der Hinweis nur Vaults oder auch Items und Felder? Wie lange hält `pa` sie? Gilt die Schnittstelle aus dem Bericht von `pa` (`/v1/credential-notices`, `epoch`, `seq`, Wiederholung offener Anfragen)?
3. Beitritt je Welt: Beitrittsschlüssel über stdin ohne Speicherung, oder Anmelde-URL ohne Schlüssel?
4. Aufnahme einer VM: über den ersten Verbindungsversuch mit Bestätigung, oder durch Eintrag der Knoten-ID von Hand?
5. Darf eine Welt test oder prod erreichen ({{ ref("G35") }})? Vorschlag: Standard nur dev; test mit Bindung `command`; prod nur ausdrücklich.
6. Kommt `tsnet` nur in den darwin-Build?
7. Wird der Upload von Logs durch `tsnet` abgeschaltet?
8. Soll `pa` oder der Daemon unter einem eigenen macOS-Benutzer laufen?
9. Wird O5 (Freigabe auf einem eigenen Gerät) als eigener Spike für {{ ref("G9") }} verfolgt?

## Offene Punkte

Diese Punkte braucht ein Test des Eigentümers mit einem echten Tailnet:

- Neustart eines Knotens des Daemons ohne Beitrittsschlüssel aus dem gespeicherten Zustand.
- Policy je Welt mit `tag:agent` → `tag:a38-host:8438` und Abschnitt `tests`.
- Erreichbarkeit des Knotens des Daemons für den Knoten von `pa` und für eigene Geräte.
- Verhalten nach dem Schlaf des Mac und ohne Internet.
- Drei Knoten des Daemons und drei Knoten von `pa` gleichzeitig mit dem Tailscale-Client des Mac.
- Ein geteilter Knoten (O7).
- Die Punkte aus dem [Testplan von Spike 40](40-tailscale-vm-zugang.md#testplan).

## Quellen

Tailscale, Dokumentation:

- [tsnet](https://tailscale.com/kb/1244/tsnet)
- [Paket `tsnet`](https://pkg.go.dev/tailscale.com/tsnet)
- [Tags](https://tailscale.com/kb/1068/tags)
- [Auth keys](https://tailscale.com/kb/1085/auth-keys)
- [Sharing](https://tailscale.com/kb/1084/sharing)
- [Tailnet Lock](https://tailscale.com/kb/1226/tailnet-lock)

Tailscale, Quelltext v1.106.5:

- `tsnet/tsnet.go`: Felder `AuthKey`, `ClientSecret`, `ClientID`, `Store`; Funktion `startLogger`
- `tstest/integration/testcontrol/testcontrol.go`: `TagOwners`, `RequireAuthKey`, `packetFilterWithIngress`
- `tsnet/tsnet_test.go`: Aufbau von Testserver und Knoten

Projekt:

- [Spike 40: Zugang der VMs über Tailscale](40-tailscale-vm-zugang.md)
- [Spike 50: Token im Schlüsselbund](50-token-im-schluesselbund.md)
- Projekt personal-assistant: [Issue 54](https://github.com/seletz/personal-assistant/issues/54), Bericht im [Entwurfs-PR 65 im Projekt personal-assistant](https://github.com/seletz/personal-assistant/pull/65)
