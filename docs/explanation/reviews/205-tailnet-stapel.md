---
title: "Review: Tailnet-Stapel"
description: "Unabhängige Prüfung der sechs PRs für Anfragen aus VMs über das Tailnet: zwölf Befunde mit Szenario, Beleg und heutigem Stand."
render_macros: true
tags:
  - Sicherheit
  - Tailscale
---
# Review: Tailnet-Stapel

Prüfung: 2026-12-18. Stand der Befunde: 2026-12-25. Bezug: [Issue 205](https://github.com/seletz/passierschein/issues/205).

Ein zweiter Agent hat den Stapel unabhängig von der Entwicklung geprüft. Er hat den Code gelesen und Tests am obersten Commit des Stapels ausgeführt ([`80ef8d7`](https://github.com/seletz/passierschein/commit/80ef8d7)). Gegenstand waren sechs PRs:

| PR | Inhalt |
|---|---|
| [215](https://github.com/seletz/passierschein/pull/215) | Knoten je Welt und Beitritt über stdin |
| [216](https://github.com/seletz/passierschein/pull/216) | Identität einer VM aus `WhoIs` |
| [218](https://github.com/seletz/passierschein/pull/218) | Aufnahme einer VM über den Admin-Socket |
| [220](https://github.com/seletz/passierschein/pull/220) | Umgebungen je Welt und Felder im Audit-Log |
| [221](https://github.com/seletz/passierschein/pull/221) | Welten in `a38 tui` und `a38 doctor` |
| [222](https://github.com/seletz/passierschein/pull/222) | `a38 mcp` in der VM |

## Ergebnis

Kein Befund verhindert den Merge. Die Prüfung fand keinen Weg, auf dem eine VM

- einen Wert eines anderen Projekts, einer anderen Welt oder einer anderen Umgebung erhält,
- einen Admin-Befehl ausführt oder
- vor ihrer Aufnahme bedient wird.

Die Prüfung fand auch kein Leck des Beitrittsschlüssels, des Knotenschlüssels oder eines Werts.

Fünf Befunde sollten vor dem Einsatz behoben werden, sieben sind Hinweise. Der Stand am Code des Stapels:

| Nr. | Befund | Art | Stand |
|---|---|---|---|
| [1](#befund-1) | Eine verschwundene VM behält Sitzung und Grants | Mangel | teilweise behoben, [Issue 265](https://github.com/seletz/passierschein/issues/265) |
| [2](#befund-2) | Eine VM blockiert eine fremde Sitzung über deren Namen | Mangel | behoben |
| [3](#befund-3) | Eine VM hält beliebig viele Verbindungen ohne `hello` | Mangel | behoben |
| [4](#befund-4) | Ein abgelehnter Knoten füllt das Log | Mangel | behoben |
| [5](#befund-5) | {{ ref("T56") }} beweist die Sperre der Aufnahme nicht | Mangel | behoben |
| [6](#befund-6) | 16 wartende VMs sperren die Aufnahme einer Welt | Hinweis | behoben |
| [7](#befund-7) | Der Test auf einen Listener des Betriebssystems ist auf macOS blind | Hinweis | behoben |
| [8](#befund-8) | Das Popup nennt das Kommando einer VM nicht als Angabe | Hinweis | offen, [Issue 264](https://github.com/seletz/passierschein/issues/264) |
| [9](#befund-9) | `a38 audit verify` nimmt fremden Inhalt in der Spalte `tailnet` an | Hinweis | behoben |
| [10](#befund-10) | Ein VM-Name in Anführungszeichen lässt sich nicht ändern | Hinweis | behoben |
| [11](#befund-11) | Ein abgebrochener Beitritt lässt einen Knotenschlüssel zurück | Hinweis | behoben |
| [12](#befund-12) | Ein Knoten eines Tailnets, für das der Daemon freigegeben ist | Hinweis | behoben, im echten Tailnet nicht geprüft |

## Mängel

### Befund 1: Eine verschwundene VM behält Sitzung und Grants { #befund-1 }

**Szenario:** Eine aufgenommene VM hat eine Sitzung mit einem Grant. Die VM wird ausgeschaltet, auf einen Snapshot zurückgesetzt oder verliert ihr Netz. Der Daemon erhält kein Ende der Verbindung. Danach kehrt die VM mit demselben Namen der Sitzung zurück.

**Folge:** Die alte Sitzung und ihr Grant blieben bestehen. Jede Anfrage der neuen Sitzung endete mit `session_name_conflict`. Nach {{ ref("D33") }} endet ein Grant mit der Verbindung.

**Beleg:** Test-Tailnet im Testprozess. 40 Sekunden nach dem Ende der VM zeigte `a38 grants list` den Grant noch an. Der Standard von `tsnet` hält eine tote Verbindung über zwei Stunden; das steht im Quelltext von Tailscale und ist nicht gemessen.

**Stand:** Teilweise behoben. Eine ruhende Sitzung endet mit ihrem Grant nach 2 Minuten (gemessen: 2m0s). Wartet beim Verschwinden noch eine Antwort des Daemons auf ihre Bestätigung, endet die Verbindung erst nach 15m25s (gemessen). Dieser Rest ist offen, [Issue 265](https://github.com/seletz/passierschein/issues/265).

- Der Daemon setzt die Prüfung der Verbindung auf 30 Sekunden Ruhe und 10 Sekunden Abstand ([`cce8b58`](https://github.com/seletz/passierschein/commit/cce8b58)). Test: `TestNodeFindsVanishedPeer`.
- Eine zurückgekehrte VM ersetzt ihre alte Sitzung sofort ([`7078f6e`](https://github.com/seletz/passierschein/commit/7078f6e), {{ ref("D138") }}, Annahme). Tests: `TestWorldSessionReplacesOwnOldSession`, `TestNodeEndsConnectionOfVanishedPeer`.

### Befund 2: Eine VM blockiert eine fremde Sitzung über deren Namen { #befund-2 }

**Szenario:** Eine lokale Sitzung arbeitet. Eine aufgenommene VM meldet sich mit demselben Namen. Die Namen sind leicht zu erraten.

**Folge:** Jede Anfrage der lokalen Sitzung endete mit `session_name_conflict`, solange die VM verbunden war. {{ ref("D25") }} nimmt das zwischen lokalen Sitzungen in Kauf und stammt aus der Zeit vor den VMs.

**Beleg:** Test mit einer lokalen Sitzung und einer VM.

**Stand:** Behoben ([`cce8b58`](https://github.com/seletz/passierschein/commit/cce8b58), {{ ref("D132") }}, Annahme). Ein gleicher Name ist nur zwischen lokalen Sitzungen ein Konflikt. Tests: `TestWorldSessionNameOfOtherOrigin`, `TestRegistryConflict`.

### Befund 3: Eine VM hält beliebig viele Verbindungen ohne `hello` { #befund-3 }

**Szenario:** Eine VM öffnet Verbindungen und sendet nichts.

**Folge:** Der Daemon behielt jede Verbindung mit ihrem Speicher. Es gab weder eine Frist noch eine Grenze.

**Beleg:** Nach 8 Sekunden ohne `hello` hielt der Daemon 100 von 100 Verbindungen.

**Stand:** Behoben. Beide Werte sind Annahmen.

- Eine VM hat 10 Sekunden für `hello` ([`cce8b58`](https://github.com/seletz/passierschein/commit/cce8b58)). Test: `TestWorldHelloTimeout`.
- Eine VM hat höchstens 32 Verbindungen ([`0b13219`](https://github.com/seletz/passierschein/commit/0b13219)). Tests: `TestVMConnectionLimit`, `TestWorldTooManyConnections`.

**Bewusst nicht geändert:** Der lokale Agent-Socket hat weiter keine Frist und keine Grenze. Dort verbinden sich nur Prozesse des eigenen Benutzers.

### Befund 4: Ein abgelehnter Knoten füllt das Log { #befund-4 }

**Szenario:** Ein nicht aufgenommener Knoten verbindet sich in einer Schleife. Dafür braucht er nur die Policy des Tailnets.

**Folge:** Das Log des Daemons wuchs mit jedem Versuch.

**Beleg:** 50 Versuche schrieben 50 Zeilen.

**Stand:** Behoben.

- Das Log nennt je Welt, Knoten und Grund eine Ablehnung in der Minute, dazu die Zahl der ausgelassenen ([`cce8b58`](https://github.com/seletz/passierschein/commit/cce8b58)). Tests: `TestWorldRejectedLog`, `TestLogLimit`.
- Für die Sitzungen einer aufgenommenen VM gilt eine Grenze von 10 je Minute ([`7078f6e`](https://github.com/seletz/passierschein/commit/7078f6e)). Das Audit-Log ist nicht betroffen. Test: `TestWorldSessionLog`.

Kommt kein weiteres Ereignis, fehlt die letzte Zahl der ausgelassenen Zeilen.

### Befund 5: {{ ref("T56") }} beweist die Sperre der Aufnahme nicht { #befund-5 }

**Szenario:** Der Test hatte keine Konfigurationsdatei. Ein Befehl für die Aufnahme endet dann auch bei einer wirklichen Ausführung mit `invalid_request`. Genau diese Antwort erwartete der Test.

**Folge:** Der Test hätte eine VM nicht bemerkt, die sich selbst aufnimmt. Der Code war richtig: Das Agent-Protokoll enthält den Befehl nicht.

**Beleg:** Derselbe Befehl gab im selben Aufbau auch über den Admin-Socket `invalid_request`.

**Stand:** Behoben ([`0b13219`](https://github.com/seletz/passierschein/commit/0b13219)). `TestWorldRejectsAdmin` hat eine Konfigurationsdatei und eine wartende VM. Datei und Liste bleiben unverändert, und derselbe Befehl wirkt über den Admin-Socket.

## Hinweise

### Befund 6: 16 wartende VMs sperren die Aufnahme einer Welt { #befund-6 }

**Szenario:** 16 verschiedene Knoten mit dem Tag der VMs fragen an, zum Beispiel kurzlebige VMs. Niemand nimmt sie auf.

**Folge:** Eine neue VM kam nicht mehr in die Liste, bis der Daemon neu startete. Der Mensch konnte keinen Versuch verwerfen.

**Beleg:** Nach 16 alten Versuchen endete die Aufnahme einer neuen VM mit `not_found`.

**Stand:** Behoben ([`83a4bc3`](https://github.com/seletz/passierschein/commit/83a4bc3), in `a38 tui` [`a105775`](https://github.com/seletz/passierschein/commit/a105775), {{ ref("D139") }}, Annahme). Ein Versuch läuft nach 24 Stunden ab. Der Mensch kann ihn verwerfen. Tests: `TestWaitingVMExpires`, `TestDiscardVM`, `TestWorldAdmission`, `TestDiscardForm`.

**Bewusst nicht geändert:** Die Grenze von 16 bleibt ({{ ref("D139") }}). Wer viele Knoten mit dem Tag der VMs hat, kann die Plätze wieder füllen. Der Mensch sieht diese Knoten und kann sie verwerfen.

### Befund 7: Der Test auf einen Listener des Betriebssystems ist auf macOS blind { #befund-7 }

**Szenario:** Der Test belegte den Port nur auf `127.0.0.1`. macOS erlaubt das auch, wenn ein anderer Listener den Port auf allen Adressen hat.

**Folge:** Der Test hätte einen solchen Listener nicht bemerkt. Der Code öffnet keinen.

**Beleg:** Ein Listener auf `0.0.0.0` und ein zweiter auf `127.0.0.1` mit demselben Port liefen gleichzeitig.

**Stand:** Behoben ([`1bb6333`](https://github.com/seletz/passierschein/commit/1bb6333)). `TestNodeListens` belegt den Port auf beiden Adressen ({{ ref("T56") }}).

### Befund 8: Das Popup nennt das Kommando einer VM nicht als Angabe { #befund-8 }

**Szenario:** Eine VM fragt über den exec-Weg an. Programm und Verzeichnis sind Angaben der VM ({{ ref("D88") }}, {{ ref("D92") }}).

**Folge:** Das Popup zeigt sie wie bei einem lokalen Kommando, mit dem Hinweis „a38 mcp starts exactly this program with these arguments“.

**Beleg:** Durch Lesen gefunden.

**Stand:** Offen, [Issue 264](https://github.com/seletz/passierschein/issues/264). Der Hinweis in `PopupView.swift` ist für jede Herkunft gleich. Den Wortlaut entscheidet der Eigentümer.

### Befund 9: `a38 audit verify` nimmt fremden Inhalt in der Spalte `tailnet` an { #befund-9 }

**Szenario:** Jemand ändert in der Datei des Audit-Logs die Spalte `tailnet`, ohne ein Feld aus {{ ref("D90") }} zu ändern. Er ergänzt zum Beispiel einen unbekannten Schlüssel.

**Folge:** `a38 audit verify` meldete keinen Fehler. Keine Ausgabe von a38 zeigte den Inhalt.

**Beleg:** Zwei Änderungen der Spalte blieben unbemerkt: ein Objekt ohne Felder an einem lokalen Eintrag und ein unbekannter Schlüssel an einem Eintrag einer VM.

**Stand:** Behoben ([`301e8ed`](https://github.com/seletz/passierschein/commit/301e8ed), {{ ref("D126") }}). Der Text der Spalte muss genau der Form entsprechen, die a38 schreibt. Tests: `TestVMRoundTrip`, `TestVerifyFindsTailnetObjectOnLocalEntry`.

### Befund 10: Ein VM-Name in Anführungszeichen lässt sich nicht ändern { #befund-10 }

**Szenario:** Der Mensch nimmt eine VM mit dem Namen `'q'` auf und ändert sie danach.

**Folge:** Die Änderung endete mit einem irreführenden Fehler. Die Datei blieb unverändert.

**Beleg:** Test mit elf sperrigen Namen. Zehn davon ließen sich ändern.

**Stand:** Behoben ([`0b13219`](https://github.com/seletz/passierschein/commit/0b13219)). Tests: `TestEditVMs`, `TestEditVMsKeepsName`.

### Befund 11: Ein abgebrochener Beitritt lässt einen Knotenschlüssel zurück { #befund-11 }

**Szenario:** `a38 world join` endet durch `SIGKILL` oder einen Stromausfall.

**Folge:** Ein temporäres Verzeichnis mit dem Schlüssel des Knotens kann stehen bleiben. Es hat den Modus 0700.

**Beleg:** Durch Lesen gefunden, nicht durch einen Test.

**Stand:** Behoben ([`1bb6333`](https://github.com/seletz/passierschein/commit/1bb6333)). Der nächste Beitritt entfernt solche Verzeichnisse, wenn sie älter als eine Stunde sind. Bis dahin bleiben sie stehen. Test: `TestJoinRemovesOldTemporaryDirectory`.

### Befund 12: Ein Knoten eines Tailnets, für das der Daemon freigegeben ist { #befund-12 }

**Szenario:** Der Knoten des Daemons ist für ein anderes Tailnet freigegeben. Ein Knoten von dort verbindet sich. Tailscale kennzeichnet ihn mit `ShareeNode`; der Code prüfte nur `Sharer`.

**Folge:** Der Daemon erkannte den Knoten nicht als fremd. Der Knoten brauchte trotzdem das Tag der VMs und die Aufnahme durch den Menschen.

**Beleg:** Durch Lesen gefunden, nicht durch einen Test.

**Stand:** Behoben ([`cce8b58`](https://github.com/seletz/passierschein/commit/cce8b58)). Der Daemon lehnt beide Kennzeichen ab. Test: `TestPeerNode`. Was `WhoIs` für einen solchen Knoten wirklich liefert, zeigt nur ein echtes Tailnet ({{ ref("G59") }}).

## Beweise und Regressionstests

Die Prüfung hat ihre Befunde mit eigenen Tests belegt. Die meisten scheiterten absichtlich und liegen deshalb nicht im Repo. Jeder Beweis hat heute einen normalen Test:

| Beweis der Prüfung | Test im Repo | Testfall |
|---|---|---|
| Verschwundene VM | `TestNodeFindsVanishedPeer`, `TestWorldSessionReplacesOwnOldSession` | ohne eigene Nummer, {{ ref("D33") }} und {{ ref("D138") }} |
| VM blockiert lokale Sitzung | `TestWorldSessionNameOfOtherOrigin` | ohne eigene Nummer, {{ ref("D132") }} |
| Verbindungen ohne `hello` | `TestWorldHelloTimeout`, `TestVMConnectionLimit` | ohne eigene Nummer, {{ ref("D84") }} |
| Logzeilen je Ablehnung | `TestWorldRejectedLog` | ohne eigene Nummer, {{ ref("G60") }} |
| Volle Warteliste | `TestWaitingVMExpires`, `TestDiscardVM` | {{ ref("T57") }} |
| Aufnahme durch die VM | `TestWorldRejectsAdmin` | {{ ref("T56") }} |
| Entfernen während einer wartenden Anfrage | `TestRemoveVMEndsWaitingRequest` (neu) | {{ ref("T57") }} |
| Listener auf allen Adressen | `TestNodeListens` | {{ ref("T56") }} |
| Sperrige VM-Namen | `TestEditVMsKeepsName` (neu) | {{ ref("T57") }} |
| Änderung der Spalte `tailnet` | `TestVMRoundTrip` (ergänzt), `TestVerifyFindsTailnetObjectOnLocalEntry`, `TestVerifyFindsVMFieldsOnLocalEntry` (neu) | {{ ref("T59") }} |

Die neuen Tests stehen in [`16c67a0`](https://github.com/seletz/passierschein/commit/16c67a0) und [`33d4bc1`](https://github.com/seletz/passierschein/commit/33d4bc1).

## Geprüft ohne Befund

| Bereich | Inhalt | Methode |
|---|---|---|
| Identität | Welt aus dem annehmenden Knoten, Schlüssel aus Welt und Knoten-ID, gleiche Knoten-ID in zwei Tailnets, verbotene Tags, Name der VM nur aus der Konfiguration | gelesen, vorhandene Tests |
| Reihenfolge | `WhoIs`, Tag, Freigabe und Aufnahme vor dem ersten gelesenen Byte | gelesen |
| Projekt und Umgebung | Projekt aus der Zuordnung, Grenze der Welt auf beiden Wegen, gemischte Anfragen, Bindung `command`, kein Wert aus test oder prod in einer MCP-Antwort | gelesen, vorhandene Tests |
| Admin-Befehle | Das Agent-Protokoll enthält keinen; der Listener einer Welt erreicht den Admin-Teil nicht | gelesen |
| Entfernen und Ändern | Grants enden; eine wartende Anfrage endet ohne Wert | eigener Test mit Race Detector, vorhandene Tests |
| Beitrittsschlüssel | Nur über stdin; in keinem Argument, Fehler, Log oder Zustand | gelesen, mit dem Quelltext von `tsnet` verglichen, vorhandene Tests |
| Log | Kein Wert, kein Schlüssel und kein ungeprüfter Name eines Knotens in den neuen Zeilen | gelesen |
| Schreiben der Konfiguration | Sperre, Vergleich vor dem Schreiben und vor dem Umbenennen, gleicher Modus, kein Schreiben über einen Link | gelesen, vorhandene Tests |
| Audit-Log | Alte Dateien bleiben gültig; jede Änderung eines Felds aus {{ ref("D90") }} fällt auf | eigener Test, vorhandene Tests |
| Ende des Daemons | Listener, Verbindungen und Knoten enden; eine Welt ohne Start hält die anderen nicht auf | gelesen, vorhandene Tests |
| linux-Build | Kein Paket für 1Password, Schlüsselbund, LaunchAgent oder TUI | `scripts/linux-deps-check.sh`, Build |

## Nicht geprüft

- Ein echtes Tailnet: Policy, Neustart ohne Schlüssel, Schlaf des Mac, Freigabe eines Knotens ({{ ref("G55") }}, {{ ref("G59") }}).
- `scripts/tsnet-check.sh`, `govulncheck`, die Swift-Tests und die Tests der Pakete für `tui`, `doctor` und `mcp`. Die Prüfung hat diese Änderungen nur gelesen.
- Jeder PR für sich. Die Tests liefen nur am obersten Commit des Stapels.
- Der Text des Designs. Die bekannten Gaps {{ ref("G74") }} und {{ ref("G75") }} sind keine Befunde dieser Prüfung.
- Eine VM mit vielen Sitzungen kann die einzige Warteschlange der Freigaben ({{ ref("D30") }}) füllen und lokale Anfragen verzögern. Das ist nicht belegt. Die Grenze von 32 Verbindungen aus Befund 3 beschränkt es.
