---
title: "Spike: Welten und VMs in a38 tui und a38 doctor"
description: "Der Spike zeigt Varianten für die Anzeige der Welten und ihrer VMs, die Aufnahme einer VM, die Änderung einer Zuordnung in a38 tui und die Zeilen je Welt in a38 doctor. Je Entscheidung nennt er eine Empfehlung."
tags:
  - Spike
  - Tailscale
  - a38 tui
---
# Spike: Welten und VMs in `a38 tui` und `a38 doctor`

Stand: 2026-12-12. Bezug: [Issue 183](https://github.com/seletz/passierschein/issues/183), Entscheidungen des Eigentümers in [Issue 181](https://github.com/seletz/passierschein/issues/181), Bericht [Anfrage über das Tailnet](70-anfrage-ueber-das-tailnet.md).

Der Spike entscheidet nichts. Er zeigt Varianten und empfiehlt je Entscheidung genau eine. Die Wahl trifft der Eigentümer. Die Artefakte des Designs entstehen in Issue 183. Dieser Spike ändert kein Artefakt.

## Frage

Der Daemon hängt mit je einem `tsnet`-Knoten in jeder Welt. Ein Agent in einer VM fragt den Daemon direkt an. Der erste Verbindungsversuch einer VM erscheint beim Eigentümer. Der Eigentümer bestätigt ihn über den Admin-Socket oder `a38 tui`. Danach steht die Zuordnung in der Konfiguration. `a38 tui` zeigt die Zuordnung und ändert sie.

Der Spike beantwortet vier Fragen:

1. Wo und wie zeigt `a38 tui` die Welten und ihre VMs?
2. Wie nimmt der Eigentümer in `a38 tui` eine VM auf, ohne versehentlich zu bestätigen?
3. Wie ändert der Eigentümer in `a38 tui` eine Zuordnung: VM umbenennen, Projekte beschränken, VM entfernen?
4. Wie zeigt `a38 doctor` die Welten?

## Was der Spike gebaut hat

Der Wegwerf-Prototyp liegt unter `spikes/ui-welten/` mit eigenem `go.mod`. Er verwendet Bubble Tea, Bubbles und Lip Gloss in den Versionen des Hauptmoduls. Die Datei `theme.go` ist eine Kopie von `internal/tui/theme.go`. Kopfzeile, Reiter, Trennlinien, Fußzeile mit Tastenhinweisen, Markierung `▸` und Farben folgen `a38 tui`.

Jeder Bildschirm ist statisch. Die Tasten haben keine Wirkung außer `q`. Alle Daten sind erfunden: Welten `welt-a` bis `welt-d`, VMs `vm-beispiel-1` bis `vm-beispiel-6`, Projekte `beispielprojekt` und `datenbank-dev`, Tags `tag:agent` und `tag:a38-host`. Der Prototyp tritt keinem Tailnet bei, ruft kein `tailscale` auf und spricht mit keinem Daemon.

Die Bilder entstehen mit `mise run pr:screenshot:tui` bei 120×36 Zeichen, hell und dunkel. Die empfohlenen Varianten gibt es zusätzlich bei 80×24. Diese Seite zeigt die dunklen Bilder. Der Pull Request zeigt beide.

Die Daten zeigen jeden Zustand:

| Welt | Zustand des Knotens | Umgebungen | VMs |
|---|---|---|---|
| `welt-a` | beigetreten | dev, test | 2 aufgenommen, 1 wartet |
| `welt-b` | beigetreten | dev, test, prod | 1 aufgenommen, 1 abgelehnt |
| `welt-c` | Fehler | dev | 1 entfernt |
| `welt-d` | nicht beigetreten | dev | keine |

## Gemeinsame Regeln aller Varianten

- Jeder Zustand hat ein eigenes Wort: `joined`, `NOT JOINED`, `ERROR`, `admitted`, `WAITING`, `rejected`, `removed`. Die Farbe ist nur eine Hilfe, wie in `a38 tui`.
- prod steht in Rot. test und prod tragen den Zusatz `(cmd)`: Beide gelten nur mit Bindung an das Kommando.
- Eine Knoten-ID steht immer mit ihrer Welt. Der Hinweis „counts only in welt-a“ sagt das.
- Die Aufnahme trennt die geprüften Fakten von den Angaben des Agenten, wie das Freigabe-Fenster ([Spike Freigabe-UI](20-freigabe-ui.md)). Geprüft sind Welt, Knoten-ID, Name des Knotens, Tags, Adresse und erster Kontakt. Diese Werte stammen aus `WhoIs` und aus dem Knoten, der die Verbindung annimmt. Die Angaben des Agenten stehen unter „CLAIMS of the agent: NOT verified“.
- Keine Aufnahme hat eine Vorgabe auf „admit“. Die Eingabetaste allein nimmt nie auf.
- Nach der Aufnahme hat die VM kein Projekt. Der Eigentümer setzt die Projekte in der Ansicht der VM. Bis dahin geht keine Anfrage der VM durch.
- Das Entfernen verlangt immer einen zweiten Schritt mit Eingabe.

## Entscheidung 1: Anzeige der Welten und VMs

<div class="grid" markdown>

![1A: eigener Reiter worlds](../../assets/spikes/71-1a-dark.png)

![1B: Abschnitt WORLDS in der Übersicht](../../assets/spikes/71-1b-dark.png)

![1B: Detailansicht einer Welt](../../assets/spikes/71-1b-detail-dark.png)

![1C: flache Tabelle der VMs](../../assets/spikes/71-1c-dark.png)

</div>

| Variante | Aufbau | Stärken | Schwächen |
|---|---|---|---|
| **A** Reiter `4 worlds` | Oben die Liste der Welten, unten die VMs der gewählten Welt. | Welten und VMs haben einen eigenen Ort. Die Übersicht bleibt bei den Kennzahlen des Audit-Logs. Aufnahme und Änderung finden hier ihren Platz. | Ein vierter Reiter. Eine wartende VM sieht der Eigentümer nur in der Kontextzeile, wenn er auf einem anderen Reiter steht. |
| **B** Abschnitt in der Übersicht | Abschnitt `WORLDS` mit einer Zeile je Welt in der Übersicht. `enter` öffnet die Welt mit ihren VMs. | Kein neuer Reiter. Der Zustand der Welten steht auf der ersten Seite. | Die Übersicht wird länger und mischt Konfiguration mit Kennzahlen. Die VMs liegen eine Ebene tiefer. |
| **C** flache Tabelle `4 vms` | Eine Zeile je VM mit Spalte `WORLD`, Filter `world=`, `state=`, `tag=`, `project=`. Die Welten stehen in einer Zeile darüber. | Alle VMs auf einen Blick. Wartende VMs stehen oben. Filter wie im Reiter `events`. | Der Zustand einer Welt hat nur eine Zeile. Bei vielen Welten wird diese Zeile zu lang. Die Welt tritt hinter die VM zurück, obwohl die Knoten-ID nur mit ihr gilt. |

**Empfehlung: A.** Die Welt ist die Einheit des Vertrauens: Knoten, Umgebungen und Gültigkeit der Knoten-ID hängen an ihr. Variante A zeigt die Welt zuerst und die VMs darunter. Sie hält die Übersicht frei für das Audit-Log und passt bei 80×24.

![1A bei 80×24](../../assets/spikes/71-1a-80x24.png)

Bei 80 Spalten entfallen die Spalten `NODE` und `LAST REQUEST` der Welten sowie `TAGS` und `PROJECTS` der VMs.

## Entscheidung 2: Aufnahme einer VM

<div class="grid" markdown>

![2A: Banner über jeder Ansicht](../../assets/spikes/71-2a-dark.png)

![2A: zweiter Schritt im Banner](../../assets/spikes/71-2a-confirm-dark.png)

![2B: modaler Dialog](../../assets/spikes/71-2b-dark.png)

![2C: Eingang waiting mit Detail](../../assets/spikes/71-2c-dark.png)

</div>

| Variante | Schutz gegen Versehen | Stärken | Schwächen |
|---|---|---|---|
| **A** Banner | Großbuchstabe `A`, danach Eingabe des Namens der Welt. `a`, `x` und die Eingabetaste haben keine Wirkung. | Erscheint über jeder Ansicht. Der Eigentümer übersieht die wartende VM nicht. | Geprüfte Fakten und Angaben passen nur in je eine Zeile. Bei 80 Spalten wird beides gekürzt. Das Banner nimmt vier Zeilen jeder Ansicht. |
| **B** modaler Dialog | Eingabe des Namens der VM. „admit“ bleibt gesperrt, bis der Name stimmt. Keine Schaltfläche hat den Fokus. | Aufbau wie das Freigabe-Fenster: geprüfte Fakten oben, Angaben des Agenten im gestrichelten Rahmen, Folgen der Aufnahme darunter. Der Eigentümer entscheidet oder verschiebt mit `esc`. | Unterbricht die Arbeit in `a38 tui`. Mehrere wartende VMs erscheinen nacheinander. |
| **C** Eingang `waiting` | `a` oder `x`, danach `y`. Jede andere Taste bricht ab, auch die Eingabetaste. | Liste mit Verlauf der Entscheidungen. Platz für alle Fakten. Unterbricht nicht. | Ein weiterer Reiter. Der Eigentümer muss den Eingang öffnen. Der zweite Schritt mit `y` schützt schwächer als die Eingabe eines Namens. |

**Empfehlung: B.** Die Aufnahme ist eine Entscheidung über Vertrauen wie eine Freigabe. Variante B zeigt sie im selben Aufbau wie das Freigabe-Fenster und verlangt die Eingabe des Namens. Eine versehentliche Aufnahme braucht damit mehrere gezielte Tasten. Die Variante passt bei 80×24.

![2B bei 80×24](../../assets/spikes/71-2b-80x24.png)

Bei 80×24 entfallen der Rahmen der Angaben, die letzten zwei Angaben und der erklärende Text.

## Entscheidung 3: Änderung einer Zuordnung

<div class="grid" markdown>

![3A: Bearbeitung in der Zeile](../../assets/spikes/71-3a-dark.png)

![3A: Entfernen mit Eingabe](../../assets/spikes/71-3a-remove-dark.png)

![3B: Formular der VM](../../assets/spikes/71-3b-dark.png)

![3B: Entfernen mit Bestätigung](../../assets/spikes/71-3b-remove-dark.png)

</div>

| Variante | Aufbau | Stärken | Schwächen |
|---|---|---|---|
| **A** in der Zeile | `r` benennt um, `p` setzt die Projekte in der Zeile der Tabelle, `tab` ergänzt. `D` markiert die Zeile rot; die Kontextzeile verlangt die Eingabe `remove`. | Schnell. Der Eigentümer bleibt in der Tabelle. | Die Projekte sind ein Text mit Kommas. Ein Tippfehler ergibt ein unbekanntes Projekt. Die Folgen des Entfernens stehen nur in einer Zeile. |
| **B** Formular | Eigene Ansicht der VM: Fakten aus dem Tailnet ohne Bearbeitung, Name, Projekte als Liste mit Kontrollkästchen, Zeile `CHANGES` mit allen Änderungen. `ctrl+s` speichert, `esc` verwirft. `D` öffnet die Bestätigung. | Die Projekte sind eine Auswahl aus der Konfiguration. Kein Tippfehler. Der Eigentümer sieht jede Änderung vor dem Speichern. Die Bestätigung nennt die Folgen des Entfernens und verlangt den Namen der VM. | Ein Schritt mehr. Eine eigene Ansicht. |

**Empfehlung: B.** Eine Änderung schreibt in die Konfiguration und ändert, was eine VM anfragen darf. Variante B zeigt jede Änderung vor dem Speichern und lässt nur bekannte Projekte zu. Die Bestätigung des Entfernens nennt die Folgen. Die Variante passt bei 80×24.

<div class="grid" markdown>

![3B bei 80×24](../../assets/spikes/71-3b-80x24.png)

![3B, Entfernen, bei 80×24](../../assets/spikes/71-3b-remove-80x24.png)

</div>

## Entscheidung 4: `a38 doctor`

<div class="grid" markdown>

![4A: eine Zeile je Welt](../../assets/spikes/71-4a-dark.png)

![4B: ein Block je Welt](../../assets/spikes/71-4b-dark.png)

</div>

| Variante | Aufbau | Stärken | Schwächen |
|---|---|---|---|
| **A** kompakt | Eine Zeile `world <name>` je Welt mit Zustand, Anzahl der VMs je Zustand und Umgebungen. Ein Befund hat `Cause` und `Next step` wie jeder Befund. Dazu je eine Zeile `waiting VMs` und `tsnet log upload`. | Gleiches Format wie jede Prüfung von `a38 doctor`. Passt bei 80 Spalten. `--json` bleibt bei einem Ergebnis je Prüfung. | Keine einzelne VM. Die Bindung von test und prod steht nicht in der Zeile. |
| **B** Block | Eine Zeile je Welt, darunter eingerückt Knoten, Umgebungen mit Bindung, jede VM und der Upload der Logs. | Vollständig. Der Eigentümer sieht jede VM ohne `a38 tui`. | Lang: vier Welten füllen den Bildschirm. Die eingerückten Zeilen sind ein neues Format in `a38 doctor`. Ein Befund geht zwischen den Zeilen unter. |

**Empfehlung: A.** `a38 doctor` prüft und nennt Befunde. Die VMs einzeln zeigt `a38 tui`. Variante A hält das Format der bestehenden Prüfungen und passt bei 80 Spalten.

![4A bei 80×24](../../assets/spikes/71-4a-80x24.png)

## Empfehlung

| Entscheidung | Empfehlung | Grund in einem Satz |
|---|---|---|
| 1 Anzeige | A: Reiter `worlds` | Die Welt ist die Einheit des Vertrauens und steht zuerst; die Übersicht bleibt beim Audit-Log. |
| 2 Aufnahme | B: modaler Dialog | Gleicher Aufbau wie das Freigabe-Fenster und Eingabe des Namens als Schutz. |
| 3 Änderung | B: Formular | Jede Änderung ist vor dem Speichern sichtbar, Projekte nur aus der Konfiguration. |
| 4 `a38 doctor` | A: eine Zeile je Welt | Gleiches Format wie jede Prüfung, passt bei 80 Spalten. |

## Hinweise für den Designlauf

Diese Punkte gehören in den Designlauf von Issue 183. Der Spike legt sie nicht fest.

- `a38 tui` liest bisher nur. Die Ansicht spricht mit keinem Socket des Daemons. Aufnahme und Änderung über `a38 tui` brauchen einen schreibenden Weg über den Admin-Socket.
- Die Aufnahme schreibt in die Konfiguration. Bisher ändert nur der Mensch die Konfiguration (Abschnitt „Umfang“ in Issue 183).
- Der Spike schlägt vor: Eine aufgenommene VM hat zuerst kein Projekt. Die Alternative ist das Projekt aus der Angabe des Agenten. Diese Angabe ist nicht geprüft.
- Der Spike nimmt einen Befehl `a38 world join <welt>` für den Beitritt an. Der Name ist offen.
- Der Spike nimmt an: Eine abgelehnte VM bleibt abgelehnt, bis der Eigentümer die Ablehnung aufhebt. Eine entfernte VM erscheint beim nächsten Verbindungsversuch neu als wartend.

## Offene Punkte

- Die Bilder zeigen statische Bildschirme. Bedienung, Fokus und Zeitverhalten hat der Spike nicht gemessen.
- Die Farben im Bild weichen von einem echten Terminal ab: Der Emulator `pyte` zeigt keine schwache und keine kursive Schrift.
- Mehrere wartende VMs zugleich zeigt der Spike nicht.
