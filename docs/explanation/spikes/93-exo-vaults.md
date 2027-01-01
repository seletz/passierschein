---
title: "Spike: Exo Vaults im Vergleich zu Passierschein"
description: "Der Spike vergleicht die Vaults von Exo mit Passierschein. Er prüft, ob Passierschein sie einbinden, als Freigabe ergänzen oder als Vorbild nutzen kann."
render_macros: true
tags:
  - Spike
  - Sicherheit
  - Freigabe
---
# Spike: Exo Vaults im Vergleich zu Passierschein

Stand: 2027-01-01. Bezug: [Issue 276](https://github.com/seletz/passierschein/issues/276). Der parallele Spike zu fnox steht in [Issue 275](https://github.com/seletz/passierschein/issues/275).

Der Spike entscheidet nichts. Er hat Exo nicht gebaut und nicht ausgeführt. Er hat kein Konto angelegt, kein Secret benutzt und 1Password nicht berührt.

## Frage

Was leisten die [Vaults von Exo](https://exoharness.ai/docs/architecture/vaults) im Vergleich zu Passierschein? Kann Passierschein sie einbinden, nutzen oder daraus lernen?

Der Eigentümer prüft, ob Passierschein ein fremdes Werkzeug integriert und selbst nur die Freigabe-App und den Weg über das Tailnet liefert.

## Kurzantwort

- Exo ist eine Laufzeit für Agents, kein Broker für Zugangsdaten. Die Vaults sind ein Teil dieser Laufzeit und laufen nicht als eigener Dienst.
- Exo ist bei der Auslieferung stärker: Der Agent erhält nur einen Platzhalter. Ein Proxy außerhalb der Sandbox setzt den Wert in die HTTP-Anfrage ein, und nur für erlaubte Ziele.
- Exo fragt keinen Menschen, bevor es einen Wert benutzt. Es gibt eine Rückfrage je Werkzeugaufruf, ohne Biometrie und ohne Bezug zum Wert.
- Exo liest keine Werte aus 1Password. Es kopiert jeden Wert in einen eigenen Speicher.
- **Empfehlung:** Exo nicht einbinden (V4). Das Konzept „Platzhalter und Ziel je Zugangsdatum“ als eigenen Weg der Auslieferung für HTTP prüfen (V3), nach dem Ergebnis zu fnox.

## Quellen und Kennzeichen

Der Quelltext ist öffentlich: [exoharness/exo](https://github.com/exoharness/exo). Gelesen ist der Commit [`0b920ec`][commit] vom 2026-12-31. Jeder Verweis auf eine Datei meint diesen Commit.

- **[Code]** Der Quelltext belegt die Aussage.
- **[Doku]** Nur die Doku von Exo belegt die Aussage.
- **[Annahme]** Der Spike schließt die Aussage. Kein Test belegt sie.

Kein Befund ist gemessen.

## Befund

### Modell

- Ein Vault ist eine benannte Sammlung von Secrets. Jedes Secret hat einen Namen und eine Regel für erlaubte Ziele. **[Doku]** ([Vaults][doc-vaults])
- Ein Thread erbt den Vault `global`. Auf einem Server mit Anmeldung kommt der Vault `personal` dazu. Weitere Vaults hängt der Nutzer an. Bei gleichem Namen gewinnt der zuletzt angehängte Vault. **[Doku]**
- Die Werte liegen verschlüsselt in der Datei `vaults.json` auf dem Rechner der Laufzeit. Das Verfahren ist AES-256-GCM. Die Verschlüsselung bindet den Wert an den Vault und an die Metadaten mit der Regel. **[Code]** ([`secrets.rs`][secrets], [`local.rs`][local-aad])
- Der Hauptschlüssel liegt auf macOS im Standard im Schlüsselbund. Auf anderen Systemen liegt er in einer Datei mit dem Modus `0600`. **[Code]** ([`main.rs`][main-default], [`native.rs`][keys])
- Exo fragt beim Lesen des Hauptschlüssels keine Biometrie ab. Exo hält ihn danach im Speicher. **[Code]** ([`native.rs`][keys])
- Ein Anbieter ist nicht beteiligt, solange Exo lokal läuft. Ein entfernter „Provider“ führt Agents aus und hält dann auch die Vaults. Der Nutzer vertraut diesem Betreiber die Werte an. Gehostete Angebote sind angekündigt. **[Doku]** ([Providers][doc-providers])
- Der Server ist für vertraute Mitglieder gedacht, nicht für fremde Mandanten. Ohne Anmeldedatei handelt jede Anfrage als lokaler Besitzer; der Server hört dann nur auf Loopback. **[Doku]**, Entwurf ([`remote-server.md`][remote])
- Die innere Schnittstelle kennt einen Aufruf, der den Wert im Klartext zurückgibt. Mit Anmeldung verlangt er Schreibrecht auf den Vault. Der Entwurf verbietet, diese Schnittstelle am Server zu veröffentlichen. **[Code]** und **[Doku]** ([`server.rs`][server-get], [`access.rs`][access-get], [`remote-server.md`][remote])

### Weg zum Agenten

```mermaid
sequenceDiagram
    autonumber
    participant A as Agent in der Sandbox
    participant P as Proxy im Exo-Prozess
    participant V as Vault
    participant Z as Ziel (HTTPS)
    Note over A: Umgebung enthält nur<br/>den Platzhalter exo_egress_…
    A->>P: Anfrage mit Platzhalter im Header
    P->>P: Ziel gegen Netzregel und<br/>Regel des Secrets prüfen
    P->>V: Wert für dieses Ziel lesen
    V-->>P: Wert
    P->>Z: Anfrage mit echtem Wert
    Z-->>P: Antwort
    P-->>A: Antwort, unverändert
```

- Der Agent erhält eine Umgebungsvariable mit einem zufälligen Platzhalter. **[Code]** ([`egress_credentials.rs`][placeholder])
- Der Proxy beendet TLS mit einer eigenen CA. Er ersetzt den Platzhalter in Headern, auch in `Basic`-Anmeldungen. Er verlangt HTTPS. **[Code]** ([`egress_credentials.rs`][substitute])
- Zwei Regeln müssen das Ziel erlauben: die Netzregel der Sandbox und die Regel des Secrets. Eine Regel nennt eine Origin oder eine genaue URL. **[Code]** ([`credential_policy.rs`][policy])
- Exo liest den Wert bei jeder Anfrage neu. Ein Widerruf wirkt deshalb bei der nächsten Anfrage. **[Code]** und **[Doku]** ([`egress.md`][egress-md])
- Der Wert erreicht die Sandbox auf diesem Weg nicht. Exo filtert die Antwort des Ziels aber nicht. Gibt ein erlaubtes Ziel den Wert zurück, sieht ihn der Agent. Die Doku nennt diese Grenze. **[Doku]** ([`egress.md`][egress-echo])
- Der Spike findet keine Schwärzung des Werts in der Ausgabe von Kommandos. Eine Schwärzung gibt es nur in Fehlermeldungen beim Vorbereiten von Git. **[Code]** ([`resources/local.rs`][redact])

Grenzen des Wegs:

| Grenze | Beleg |
|---|---|
| Nur HTTP/1.1. Kein Ersatz im Body, kein WebSocket, keine signierten Anfragen. | **[Doku]** ([`egress.md`][egress-scope]) |
| Nur die Ports 80 und 443. | **[Code]** ([`egress_credentials.rs`][ports]) |
| Im Standard nur öffentliche IPv4-Ziele. Ein Ziel in einem privaten Netz fällt weg. | **[Code]** ([`egress/mod.rs`][public]) |
| Kein Weg für Datenbank-Protokolle, SSH und Client-Zertifikate. | **[Annahme]**, folgt aus den Zeilen darüber |

### Freigabe

- Exo fragt keinen Menschen, bevor der Proxy einen Wert einsetzt. Die Regel des Secrets entscheidet allein. **[Code]** ([`basic/egress.rs`][resolver-local], [`local.rs`][read-dest])
- Exo kennt eine Rückfrage je **Werkzeugaufruf** mit `always_ask` und `always_allow`. MCP-Werkzeuge fragen im Standard, eingebaute Werkzeuge nicht. **[Doku]** ([`managed-agents.md`][approvals])
- Der Mensch antwortet im Terminal mit `y`, `n` oder `a`, oder ein Client antwortet über HTTP. `a` erlaubt das Werkzeug für die ganze Sitzung. **[Doku]** ([`managed-agents.md`][approvals])
- Eine Ablehnung wird zum Fehler des Werkzeugs. Der Agent arbeitet weiter. **[Doku]**
- Die Rückfrage schützt den Wert nicht. Code in der Sandbox kann den Platzhalter ohne Werkzeugaufruf von Exo nutzen. Die Doku trennt beide Mechanismen ausdrücklich. **[Doku]** ([`egress.md`][egress-approval])
- Der Spike findet keine Biometrie, keine App für ein Gerät und keine Stufen wie dev, test und prod. **[Code]**, Suche im Quelltext

### Backends

- Der Spike findet keinen Code für 1Password, weder über `op` noch über Service Account, Connect oder SDK. Er findet auch kein anderes fremdes Secret-Backend. **[Code]**, Suche im Quelltext
- Ein Wert kommt aus einer Umgebungsvariable, aus einer OAuth-Anmeldung oder aus `gh`. **[Doku]** ([Vaults][doc-vaults])
- Für GitHub ruft Exo `gh auth token` auf dem Rechner auf. **[Code]** ([`github.rs`][github])
- Exo erneuert OAuth-Tokens vor dem Ablauf und nach einer Antwort 401. Andere kurzlebige Zugangsdaten erzeugt Exo nicht. **[Code]** ([`oauth.rs`][oauth], [`egress/mod.rs`][refresh401])

### Entfernte Maschinen

- Nur SmolVM und Firecracker unterstützen Platzhalter. Docker, Apple Container und die gehosteten Sandboxes lehnen sie ab. **[Doku]** ([`egress.md`][egress-other])
- Exo erzeugt und besitzt die Sandbox. Der Proxy unterstützt keine fremde, schon laufende Maschine. **[Doku]** ([`egress.md`][egress-scope])
- Ein allgemeiner CONNECT-Proxy ist als Bibliothek vorhanden. Der Aufrufer sorgt dann selbst für Netzregeln und Anmeldung. Die Weiterleitung von einem entfernten Knoten ist nicht umgesetzt. **[Doku]** ([`egress.md`][egress-hosted])

### Audit

- Exo schreibt Nachrichten, Werkzeugaufrufe und Rückfragen in ein dauerhaftes Ereignis-Log je Thread. **[Doku]** ([Harnesses][doc-harness])
- Der Spike findet kein Ereignis für die Nutzung eines Secrets. Der Proxy schreibt nur Fehler, und nur in das Debug-Log. **[Code]** ([`types.rs`][events], [`egress/mod.rs`][debuglog])
- Der Spike findet keine Hash-Kette oder andere Prüfung auf Änderung. **[Code]**, Suche im Quelltext

### Erweiterungspunkte, Lizenz und Reife

- Das Rust-Trait `EgressCredentialResolver` liefert je Anfrage einen Wert. Es erhält die Sandbox, den Namen und das Ziel mit Methode und Pfad. Eine Ablehnung kann einen Text für den Agent tragen. **[Code]** ([`egress_credentials.rs`][resolver])
- Das Kommandozeilenwerkzeug baut immer den eigenen Resolver ein. Ein fremder Resolver braucht ein eigenes Rust-Programm oder eine Änderung an Exo. **[Code]** ([`native.rs`][wiring])
- Exo bricht den Resolver nach 30 Sekunden ab. Der Wert ist eine Konstante. **[Code]** ([Konstante][timeout-const], [Aufruf][timeout-use])
- Die Lizenz ist MIT. **[Code]** ([`LICENSE`][license])
- Das Repo entstand am 2026-05-20. Es hat kein Release und kein Tag, die Version ist `0.1.0`. Das README nennt die Doku „Under construction“. (GitHub-API und [README][readme], 2027-01-01)
- Der lokale Betrieb braucht keinen Dienst des Anbieters. **[Doku]**

## Abgleich

Die Spalte „Passierschein“ nennt den Stand auf `develop`. Der Weg über das Tailnet ({{ ref("D81") }}) und die App für das Gerät liegen in Entwurfs-PRs ([Stapel bis PR 222](https://github.com/seletz/passierschein/pull/222), [PR 228](https://github.com/seletz/passierschein/pull/228), [Stapel bis PR 237](https://github.com/seletz/passierschein/pull/237), [PR 270](https://github.com/seletz/passierschein/pull/270)).

| Punkt | Exo | Passierschein |
|---|---|---|
| Quelle der Werte | eigener Speicher mit Kopie | 1Password über das Go-SDK, nur im Daemon ({{ ref("D1") }}) |
| Wert vorgehalten | ja, verschlüsselt auf der Platte | nein ({{ ref("D34") }}) |
| Freigabe je Zugriff | keine | Popup mit Touch ID, in prod je Kommando ({{ ref("D7") }}, {{ ref("D63") }}) |
| Freigabe auf einem Gerät | keine | im Entwurf |
| Umgebungen dev, test, prod | keine | Weg, Laufzeit und Bindung je Umgebung ({{ ref("D62") }}) |
| Agent sieht den Wert | nein; Ausnahme: Das Ziel gibt ihn zurück | dev: ja. Sonst im Normalfall nein, technisch möglich ({{ ref("RI13") }}) |
| Bindung an ein Ziel | ja, Origin oder URL | nein, nur an Programm oder Kommando |
| Protokolle | nur HTTPS | jedes Programm, das eine Umgebungsvariable liest ({{ ref("D61") }}) |
| Schwärzen der Ausgabe | keine gefunden | exakter Wert in stdout und stderr ({{ ref("D64") }}) |
| Entfernte Maschine | nur eigene MicroVMs | eigene VMs über das Tailnet, im Entwurf |
| Audit | Ereignisse ohne Nutzung des Secrets | jede Auslieferung, mit Hash-Kette ({{ ref("D36") }}) |

Die beiden Werkzeuge ergänzen sich: Exo beantwortet „Wohin darf der Wert?“. Passierschein beantwortet „Hat der Mensch zugestimmt?“.

**fnox:** Dieser Spike hat fnox nicht untersucht. Nach dem Text von [Issue 275](https://github.com/seletz/passierschein/issues/275) hat auch fnox einen Proxy mit Platzhaltern, dazu rund 30 Provider und ein Panel mit Touch ID. Trifft das zu, deckt fnox die Stärke von Exo ab und liegt näher an der Frage des Eigentümers. Der Befund steht im Bericht zu Issue 275.

## Maßstab für die Varianten

- **R1:** Kein `op`, keine Desktop-Integration, kein SSH-Agent von 1Password. 1Password nur über das Go-SDK mit Service Account.
- **R2:** Ein Wert verlässt den Mac nur nach einer Freigabe.
- **R3:** Der Agent kommt nicht am Menschen vorbei an den Wert. Der Bericht prüft getrennt, ob der Agent den Wert **sieht** und ob er ihn ohne Freigabe **nutzt**.

## Varianten

| Variante | Aufwand | Risiko | R1 | R2 | R3 |
|---|---|---|---|---|---|
| V1 Exo als Unterbau | groß | hoch | erfüllt, aber ohne 1Password | **verletzt** | Wert verborgen, Nutzung **ohne Freigabe** |
| V2 Passierschein als Quelle oder Freigabe für Exo | mittel bis groß | hoch | erfüllt | nur mit eigenem Resolver | nur mit eigenem Resolver |
| V3 Konzept übernehmen | mittel bis groß | mittel | erfüllt | erfüllt | besser als heute, nur HTTP |
| V4 getrennt bleiben | keiner | keines neu | erfüllt | unverändert | unverändert |

Aufwand und Risiko sind **Annahmen**. R2 und R3 folgen aus den Befunden.

### V1: Exo Vaults einbinden oder als Unterbau nutzen

- Exo bietet die Vaults nicht als eigenen Dienst an. Passierschein müsste die ganze Laufzeit übernehmen, oder die Rust-Bibliothek in ein eigenes Programm einbauen.
- Jeder Wert läge als dauerhafte Kopie in Exo. Das widerspricht {{ ref("D1") }} und {{ ref("D34") }}. Eine Rotation in 1Password erreicht die Kopie nicht.
- Der Proxy benutzt den Wert ohne Freigabe. Eine Freigabe beim Import gälte danach unbegrenzt.
- **Security Boundaries:** Der Exo-Prozess wird eine neue vertraute Zone mit allen Werten. Die Zeilen zu Freigabe, Audit und „kein Cache“ verlieren ihre Klasse **enforced**.
- **Von Passierschein bleibt:** die App und das Tailnet, aber ohne Anschluss. Das Kommandozeilenwerkzeug von Exo hat keine Stelle, die vor der Nutzung eines Werts fragt.

### V2: Passierschein als Freigabe-Schicht oder Quelle für Exo

**V2a, Import:** Der Mensch gibt ein Kommando frei, das den Wert in einen Vault von Exo schreibt. Das braucht wenig oder keinen neuen Code (**[Annahme]**). Nach dem Import gilt aber dasselbe wie bei V1. V2a verletzt R2 für jede spätere Nutzung. Der Agent sieht den Wert nicht, nutzt ihn aber ohne Freigabe (R3).

**V2b, Resolver:** Ein eigener `EgressCredentialResolver` fragt je Anfrage den Daemon. Der Daemon fragt den Menschen und liefert den Wert an den Proxy.

- Das ist die einzige Stelle, an der eine Freigabe in Exo passt. Sie erhält Ziel, Methode und Pfad.
- Exo wartet 30 Sekunden. Eine Freigabe darf zwei Minuten dauern ({{ ref("D30") }}). Ohne Änderung an Exo scheitert eine langsame Freigabe.
- Exo fragt je HTTP-Anfrage. Ein Grant mit Laufzeit ist nötig, sonst erscheint ein Popup je Anfrage ({{ ref("RI3") }}).
- Der Eigentümer müsste ein Rust-Programm auf einer Schnittstelle ohne Release pflegen.
- Der Weg hilft nur Agents, die in Exo laufen. Die Agents des Eigentümers laufen heute direkt auf dem Mac oder in eigenen VMs.
- **Security Boundaries:** Der Exo-Prozess erhält Werte und wird eine neue vertraute Zone. Läuft Exo in der VM, verlässt der Wert den Mac. Läuft Exo auf dem Mac, bleibt der Wert bis zum Ziel dort.
- **Von Passierschein bleibt:** alles. Exo käme als weiterer Client dazu.

### V3: Nur das Konzept übernehmen

Der Daemon oder ein eigener Prozess auf dem Mac stellt einen Proxy bereit. Der Agent erhält einen Platzhalter. Der Proxy setzt den Wert nach der Freigabe ein.

Diese Teile lohnen sich:

1. **Platzhalter statt Wert** für HTTP. Der Wert erreicht weder das Kommando noch die VM. Das mindert {{ ref("RI13") }} und {{ ref("RI19") }}.
2. **Ziel je Zugangsdatum.** Die Konfiguration nennt erlaubte Origins. Die Freigabeanfrage zeigt das Ziel als geprüften Fakt.
3. **Zwei getrennte Regeln.** Die Netzregel der VM erweitert nie die Regel eines Zugangsdatums.
4. **Prüfung bei jeder Anfrage.** Ein Widerruf des Grants wirkt sofort, auch für ein laufendes Kommando. Der exec-Weg kann das nicht.
5. **Bindung an die ID, nicht an den Namen.** Ein neues Secret mit altem Namen erbt keinen Zugriff.

Diese Teile übernimmt Passierschein nicht: eigener Speicher für Werte, Vererbung von `global`, Erneuerung von OAuth, Verwaltung von Sandboxes.

Der Proxy braucht keine erzwungene Umleitung, um den Wert zu schützen: Umgeht der Agent den Proxy, sendet er nur den Platzhalter. Eine Umleitung ist nur nötig, um das Netz der VM zu begrenzen. **[Annahme]**, abgeleitet aus dem Aufbau.

Grenzen und Kosten:

- Der Weg ersetzt den exec-Weg nicht. Datenbanken, SSH und Client-Zertifikate brauchen ihn weiter.
- Der Agent handelt während des Grants am erlaubten Ziel mit allen Rechten des Zugangsdatums. Der Proxy schützt den Wert, nicht das Ziel.
- Ein Ziel kann den Wert zurückgeben. Der Proxy muss den exakten Wert in der Antwort maskieren, wie {{ ref("D64") }}. Kodierte Werte bleiben eine Lücke.
- Der Proxy beendet TLS. Er sieht Anfragen und Antworten. Die Angriffsfläche neben dem Zugriff auf 1Password wächst ({{ ref("RI4") }}).
- Die VM oder das Kommando muss der CA des Proxys vertrauen. Der Schlüssel der CA ist ein neues Schutzgut.
- Der Mac muss das Ziel erreichen. Schläft der Mac, scheitert jede Anfrage ({{ ref("RI8") }}).
- {{ ref("D34") }} verbietet einen Cache. Der Daemon liest den Wert dann je Anfrage aus 1Password. Ob Dauer und Grenzen der Abrufe das tragen, ist offen.

**Security Boundaries:** neue Grenze zwischen Agent und Proxy, neue Grenze zwischen Proxy und Ziel. „Der Wert erreicht den Agent nicht“ kann für diesen Weg von **not-provided** auf **enforced** steigen, mit der Ausnahme „das Ziel gibt ihn kodiert zurück“. Lokal bleibt {{ ref("RI5") }}: Ein Prozess desselben Benutzers kann den Daemon selbst angreifen.

**Von Passierschein bleibt:** alles. Der Umfang wächst ({{ ref("RI10") }}).

### V4: Getrennt bleiben

- Passierschein ändert nichts. Die Security Boundaries bleiben.
- {{ ref("RI13") }} und {{ ref("RI19") }} bleiben offen.
- Der Eigentümer kann Exo unabhängig davon für andere Agents nutzen. Diese Werte liegen dann außerhalb von Passierschein.

## Empfehlung

1. **Exo nicht einbinden.** V1 und V2a verletzen R2: Der Agent nutzt den Wert ohne Freigabe, auch wenn er ihn nicht sieht. V2b hilft nur Agents in Exo und hängt an einer Schnittstelle ohne Release.
2. **Das Konzept aus V3 als Kandidaten für einen späteren Designlauf aufnehmen.** Es ist die erste gefundene Maßnahme, die {{ ref("RI19") }} für HTTP wirklich schließt. Es gehört nicht in den laufenden Stand.
3. **Erst den Bericht zu fnox abwarten.** Trägt dessen Proxy den Weg, baut Passierschein keinen eigenen.
4. **Die Freigabe bleibt der Kern von Passierschein.** Exo liefert keinen Ersatz dafür und keine Stelle, an der nur App und Tailnet einhängen.

Exo beantwortet die Ausgangsfrage damit mit Nein: Exo kann den Unterbau nicht liefern, auf dem Passierschein nur noch App und Tailnet ist.

## Vorschläge für das Design-Set

Der Spike legt keine Artefakte an. Er schlägt vor:

- **Gap:** Ob `a38` einen Weg für HTTP erhält, bei dem der Wert den Mac nur zum Ziel verlässt. Bezug: {{ ref("RI19") }}, {{ ref("D62") }}.
- **Gap:** Ob eine Referenz erlaubte Ziele nennt, und ob die Freigabeanfrage sie zeigt. Bezug: {{ ref("D28") }}, {{ ref("D65") }}.
- **Entscheidung, falls V3 kommt:** Ort des Proxys (im Daemon oder als eigener Prozess), Ort und Laufzeit der CA, Bindung eines Grants an ein Ziel.

## Offene Entscheidungen für den Eigentümer

1. Bleibt Exo außen vor (V4), wie empfohlen?
2. Soll V3 als Gap in das Design-Set, oder erst nach dem Bericht zu fnox?
3. Welche Zugangsdaten in test und prod nutzen die Agents über HTTPS, welche über andere Protokolle? Der Anteil entscheidet, ob V3 sich lohnt.
4. Genügt bei HTTP eine Freigabe je Ziel mit Laufzeit, oder braucht prod eine Freigabe je Anfrage?

## Was offen blieb

- Der Spike hat kein Verhalten von Exo gemessen. Ein „nicht gefunden“ beruht auf einer Suche im Quelltext.
- Die Doku nennt keine Preise. Das gehostete Angebot ist nur angekündigt.
- Der Spike hat V3 nicht gebaut. Dauer und Grenzen der Abrufe bei 1Password je Anfrage sind nicht geprüft.
- Der Abgleich mit fnox ruht nur auf dem Text von Issue 275.

[commit]: https://github.com/exoharness/exo/tree/0b920ec580ac41329846f136bdb326b759cf8bdf
[doc-vaults]: https://exoharness.ai/docs/architecture/vaults
[doc-harness]: https://exoharness.ai/docs/architecture/harnesses
[doc-providers]: https://exoharness.ai/docs/agent-definition
[secrets]: https://github.com/exoharness/exo/blob/0b920ec580ac41329846f136bdb326b759cf8bdf/crates/exoharness/src/secrets.rs#L28-L43
[local-aad]: https://github.com/exoharness/exo/blob/0b920ec580ac41329846f136bdb326b759cf8bdf/crates/exoharness/src/vault/local.rs#L269
[keys]: https://github.com/exoharness/exo/blob/0b920ec580ac41329846f136bdb326b759cf8bdf/crates/exoharness/src/secrets/native.rs#L28-L89
[main-default]: https://github.com/exoharness/exo/blob/0b920ec580ac41329846f136bdb326b759cf8bdf/crates/cli/src/main.rs#L484-L492
[remote]: https://github.com/exoharness/exo/blob/0b920ec580ac41329846f136bdb326b759cf8bdf/exoharness/docs/design/remote-server.md?plain=1#L15-L42
[server-get]: https://github.com/exoharness/exo/blob/0b920ec580ac41329846f136bdb326b759cf8bdf/crates/exoharness/src/server.rs#L130-L139
[access-get]: https://github.com/exoharness/exo/blob/0b920ec580ac41329846f136bdb326b759cf8bdf/crates/exoharness/src/basic/access.rs#L154-L157
[placeholder]: https://github.com/exoharness/exo/blob/0b920ec580ac41329846f136bdb326b759cf8bdf/crates/exoharness/src/egress_credentials.rs#L115-L131
[substitute]: https://github.com/exoharness/exo/blob/0b920ec580ac41329846f136bdb326b759cf8bdf/crates/exoharness/src/egress_credentials.rs#L141-L229
[ports]: https://github.com/exoharness/exo/blob/0b920ec580ac41329846f136bdb326b759cf8bdf/crates/exoharness/src/egress_credentials.rs#L382-L385
[resolver]: https://github.com/exoharness/exo/blob/0b920ec580ac41329846f136bdb326b759cf8bdf/crates/exoharness/src/egress_credentials.rs#L29-L62
[policy]: https://github.com/exoharness/exo/blob/0b920ec580ac41329846f136bdb326b759cf8bdf/crates/exoharness/src/credential_policy.rs#L65-L112
[egress-md]: https://github.com/exoharness/exo/blob/0b920ec580ac41329846f136bdb326b759cf8bdf/docs/egress.md?plain=1#L65-L70
[egress-echo]: https://github.com/exoharness/exo/blob/0b920ec580ac41329846f136bdb326b759cf8bdf/docs/egress.md?plain=1#L219-L220
[egress-approval]: https://github.com/exoharness/exo/blob/0b920ec580ac41329846f136bdb326b759cf8bdf/docs/egress.md?plain=1#L155-L157
[egress-hosted]: https://github.com/exoharness/exo/blob/0b920ec580ac41329846f136bdb326b759cf8bdf/docs/egress.md?plain=1#L278-L310
[egress-other]: https://github.com/exoharness/exo/blob/0b920ec580ac41329846f136bdb326b759cf8bdf/docs/egress.md#other-backends
[egress-scope]: https://github.com/exoharness/exo/blob/0b920ec580ac41329846f136bdb326b759cf8bdf/docs/egress.md#current-scope
[redact]: https://github.com/exoharness/exo/blob/0b920ec580ac41329846f136bdb326b759cf8bdf/crates/exoharness/src/resources/local.rs#L825-L828
[public]: https://github.com/exoharness/exo/blob/0b920ec580ac41329846f136bdb326b759cf8bdf/crates/exoharness/src/egress/mod.rs#L89-L97
[refresh401]: https://github.com/exoharness/exo/blob/0b920ec580ac41329846f136bdb326b759cf8bdf/crates/exoharness/src/egress/mod.rs#L567-L594
[debuglog]: https://github.com/exoharness/exo/blob/0b920ec580ac41329846f136bdb326b759cf8bdf/crates/exoharness/src/egress/mod.rs#L916
[timeout-const]: https://github.com/exoharness/exo/blob/0b920ec580ac41329846f136bdb326b759cf8bdf/crates/exoharness/src/egress/mod.rs#L58
[timeout-use]: https://github.com/exoharness/exo/blob/0b920ec580ac41329846f136bdb326b759cf8bdf/crates/exoharness/src/egress/mod.rs#L1288-L1297
[resolver-local]: https://github.com/exoharness/exo/blob/0b920ec580ac41329846f136bdb326b759cf8bdf/crates/exoharness/src/basic/egress.rs#L9-L46
[read-dest]: https://github.com/exoharness/exo/blob/0b920ec580ac41329846f136bdb326b759cf8bdf/crates/exoharness/src/vault/local.rs#L451-L480
[wiring]: https://github.com/exoharness/exo/blob/0b920ec580ac41329846f136bdb326b759cf8bdf/crates/exoharness/src/basic/native.rs#L92-L136
[approvals]: https://github.com/exoharness/exo/blob/0b920ec580ac41329846f136bdb326b759cf8bdf/exoharness/docs/managed-agents.md?plain=1#L314-L349
[github]: https://github.com/exoharness/exo/blob/0b920ec580ac41329846f136bdb326b759cf8bdf/crates/exoharness/src/vault/github.rs#L61-L84
[oauth]: https://github.com/exoharness/exo/blob/0b920ec580ac41329846f136bdb326b759cf8bdf/crates/exoharness/src/vault/local/oauth.rs#L20-L22
[events]: https://github.com/exoharness/exo/blob/0b920ec580ac41329846f136bdb326b759cf8bdf/crates/exoharness/src/types.rs#L593
[license]: https://github.com/exoharness/exo/blob/0b920ec580ac41329846f136bdb326b759cf8bdf/LICENSE
[readme]: https://github.com/exoharness/exo/blob/0b920ec580ac41329846f136bdb326b759cf8bdf/README.md
