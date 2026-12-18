---
title: "Spike: Wartezeit des MCP-Clients"
description: "Der Spike misst, wie lange Claude Code auf die Antwort eines MCP-Werkzeugs wartet und was a38 mcp und der Daemon sehen, wenn der Client aufgibt. Er trägt die Frist von fünf Minuten (Entscheidung 113)."
render_macros: true
tags:
  - Spike
  - MCP
---
# Spike: Wartezeit des MCP-Clients

Stand: 2026-12-18. Bezug: [Issue 232](https://github.com/seletz/passierschein/issues/232), Gaps @@Gap 36@@ und Gap 63, Entwurf der Entscheidung Entscheidung 113 im Designlauf zu [Issue 207](https://github.com/seletz/passierschein/issues/207) ([Pull Request 214](https://github.com/seletz/passierschein/pull/214)).

Der Spike ändert das Design-Set nicht. Gap 63 und Entscheidung 113 stehen noch nicht im Design-Set von `develop`; die Fragen dazu stehen in Pull Request 214.

Jede Aussage nennt ihre Quelle: **gemessen**, **Dokumentation** oder **Annahme**.

## Aufbau

- Ein Wegwerf-Server `wait-server` (Go SDK v1.9.1, stdio) bietet ein Werkzeug `wait`. Es antwortet nach `delay_seconds`, mit oder ohne Fortschrittsmeldung alle 30 Sekunden. Es schreibt Zeitstempel für Beginn, jede Meldung, das Ende des Kontexts und die Antwort. Der Code liegt unter `spikes/mcp-wartezeit/`, die Logs unter `spikes/mcp-wartezeit/messwerte/`.
- Der Client ist der echte Claude Code 2.1.352 (`claude -p --mcp-config <Datei> --strict-mcp-config --model haiku --no-session-persistence`). Jeder Lauf ruft das Werkzeug einmal auf. Die Konfiguration liegt im Scratch-Ordner. Es gab neun Läufe (sieben der Tabelle, ein Vorlauf, ein Lauf für Frage 2).
- Für Frage 2 laufen `a38 serve --backend fake --ui script` und `a38 mcp` mit eigenen Sockets, eigener Konfiguration und eigenem Audit-Log in einem Temp-Ordner. Die Freigabe ist ein Skript, das nie entscheidet. Kein Dienst, keine Datei und kein Token des Eigentümers waren beteiligt.
- Alle Läufe waren stdio. Ein Lauf mit HTTP ist nicht Teil des Spikes (a38 mcp läuft nur über stdio).

## Ergebnis in Kürze

1. **Claude Code wartet mindestens zehn Minuten** auf ein stdio-Werkzeug, ohne Fortschrittsmeldung und ohne Einstellung (gemessen). Fünf Minuten sind sicher.
2. Die Grenze setzt der Mensch **je Server** mit `timeout`. Sie gilt für den ganzen Aufruf. **Eine Fortschrittsmeldung verlängert sie nicht** (gemessen).
3. Gibt der Client auf, **zieht der Daemon die wartende Freigabe zurück**. Es kommt kein Ergebnis mehr an (gemessen, mit der Freigabe als Skript).
4. Andere Clients haben **kürzere Standardwerte**: Codex 60 Sekunden, Gemini CLI 10 Minuten (Dokumentation, nicht gemessen). Der Wert von Codex bricht schon die heutigen zwei Minuten.
5. Empfehlung: **Warten, ohne neuen Weg.** Die fünf Minuten gelten sofort; die Anleitung nennt die Einstellung für Codex.

## Frage 1: Wie lange wartet der Client?

### Gemessen mit Claude Code 2.1.352

| Lauf | Verzögerung | Fortschritt | `timeout` des Servers | Ergebnis |
|---|---|---|---|---|
| R1 | 120 s | nein | keiner | Antwort nach 120 s angekommen |
| R2 | 300 s | nein | keiner | Antwort nach 300 s angekommen |
| R3 | 600 s | nein | keiner | Antwort nach 600 s angekommen |
| R4 | 300 s | ja, alle 30 s | keiner | Antwort nach 300 s angekommen |
| R5 | 600 s | ja, alle 30 s | keiner | Antwort nach 600 s angekommen |
| R6 | 180 s | nein | 90 s | Abbruch nach 90 s |
| R7 | 180 s | ja, alle 30 s | 90 s | Abbruch nach 90 s, trotz drei Meldungen |

- **Standardwert:** Es gab bis 10 Minuten keinen Abbruch (R3, R5). Die Grenze ist größer als 10 Minuten. Mehr misst der Spike nicht (gemessen).
- **Einstellbarer Wert:** `timeout` im Eintrag des Servers wirkt auf die Sekunde genau (R6, R7; gemessen).
- **Abbruch:** Der Client meldet dem Server den Abbruch. Der Server sieht den Grund `request cancelled by the peer: SdkError: Request timed out` und das Ende seines Kontexts. Der Agent erhält den Fehlertext, in R6 „The tool timed out after 90s.“ (gemessen).
- Der Fehlertext eines Abbruchs nennt „no response or progress“ und schlägt `CLAUDE_CODE_MCP_TOOL_IDLE_TIMEOUT` vor. R7 zeigt: Mit `timeout` am Server gilt die Grenze trotz Fortschritt als Obergrenze des ganzen Aufrufs.

### Dokumentation

| Aussage | Quelle |
|---|---|
| Claude Code: `MCP_TOOL_TIMEOUT` ohne Angabe „about 28 hours“ (100000000 ms). | [Umgebungsvariablen von Claude Code](https://code.claude.com/docs/en/env-vars) |
| Claude Code: `timeout` je Server (mindestens 1000 ms) begrenzt den ganzen Aufruf „even while the server reports progress“ und geht vor `MCP_TOOL_TIMEOUT`. | [MCP in Claude Code](https://code.claude.com/docs/en/mcp), Abschnitt „Time limits on MCP tool calls“ |
| Claude Code: Ein Aufruf ohne Antwort und ohne Fortschritt scheitert nach 30 Minuten (stdio) und nach 5 Minuten (HTTP, SSE, WebSocket, claude.ai). | dieselbe Seite |
| Codex CLI: `tool_timeout_sec`, Standard **60** Sekunden. | [Codex, MCP](https://developers.openai.com/codex/mcp) (leitet auf learn.chatgpt.com weiter) |
| Gemini CLI: `timeout` je Server, Ausführung eines Werkzeugs Standard **600 000 ms** (10 Minuten). | [Gemini CLI, MCP-Server](https://github.com/google-gemini/gemini-cli/blob/main/docs/tools/mcp-server.md) |
| MCP-Spezifikation: Eine Seite „MAY“ die Uhr bei einer Fortschrittsmeldung neu starten und „SHOULD“ immer eine Höchstdauer erzwingen. Bei Ablauf „SHOULD“ der Sender `notifications/cancelled` senden. | [Lifecycle, Timeouts](https://modelcontextprotocol.io/specification/2025-06-18/basic/lifecycle) |

Die Seiten von Claude Code widersprechen sich bei `MCP_TIMEOUT`: Die Seite zu MCP nennt es die 60-Sekunden-Grenze für HTTP-Server, die Seite zu den Variablen nennt es die Grenze für den Start. Das berührt `a38 mcp` nicht, weil dieses stdio nutzt.

Das SDK für TypeScript und Python hat der Spike nicht gelesen. Die Antwort der Seiten nannte dessen Standardwerte nicht. Das ist offen und betrifft Clients, die auf diesen SDKs bauen.

## Frage 2: Was sieht `a38 mcp`, was der Daemon?

Aufbau: Claude Code ruft `request_credentials` für `op://passierschein.dev/datenbank-dev/password` (Fake-Backend) auf. Das `timeout` des Servers ist 30 s. Die Freigabe ist ein Skript, das die Anfrage liest und nie entscheidet. Alle Zeiten sind UTC.

| Zeit | Ort | Ereignis |
|---|---|---|
| 17:46:30 | Daemon | Sitzung beginnt, Audit-Eintrag `request` |
| 17:46:33 | Daemon | Bündel nach dem Fenster von 3 s, Audit-Eintrag `bundle`, das Skript der Freigabe startet |
| 17:47:00 | `a38 mcp` | `the connection to the daemon failed: context canceled`; `a38 mcp` schließt die Verbindung zum Daemon |
| 17:47:00 | Daemon | `session ended` |
| 17:47:02 | Daemon | Audit-Eintrag `expiry` mit `detail: session_ended` und der Nummer der Freigabeanfrage |

- **`a38 mcp`** sieht ein abgebrochenes `context` und beendet die Anfrage. Es schickt nichts mehr (gemessen).
- **Der Daemon** sieht das Ende der Sitzung. Er beendet die wartende Freigabeanfrage. Es entsteht weder ein Grant noch eine Auslieferung noch ein Eintrag `timeout` oder `denial` (gemessen). Der Prozess des Freigabe-Skripts endete; sein Kindprozess `sleep` blieb als Waise zurück. Das ist ein Artefakt des Testskripts.
- Gibt der Mensch **danach** frei, findet die Freigabe keine Anfrage mehr. Der Spike prüft das nicht mit der echten App, nur mit dem Skript. **Annahme:** Die App schließt das Popup, wenn der Daemon `Approve` abbricht. Der Vorschlag „die App zeigt Zurückgezogen“ aus Gap 63 hängt davon ab und braucht einen Test mit der App oder dem Gerät.
- Für `run_with_credentials` misst der Spike nichts. Es gelten dieselben Wege bis zur Auslieferung. **Annahme:** Bricht der Client erst nach der Auslieferung ab, läuft das Kommando von `a38 mcp` ohne Aufpasser. Die Frage steht in @@Gap 36@@ („Prozessgruppe beenden und `exec_result` mit Zeitablauf melden“) und bleibt offen.

## Frage 3: Verlängert eine Fortschrittsmeldung die Wartezeit?

- **Claude Code mit `timeout` am Server:** Nein (R7, gemessen; Dokumentation bestätigt es).
- **Claude Code ohne `timeout`:** Die Grenze liegt über 10 Minuten. Die Meldung ändert nichts (R4, R5 verhalten sich wie R2, R3; gemessen).
- **Leerlauf-Grenze von Claude Code:** Fortschritt setzt die Leerlauf-Grenze zurück (Dokumentation: 30 Minuten bei stdio). Der Spike misst das nicht; es bräuchte einen Lauf über 30 Minuten.
- **Andere Clients:** Die Seiten von Codex und Gemini nennen keine Wirkung einer Fortschrittsmeldung. Die Spezifikation erlaubt sie nur („MAY“).
- `a38 mcp` sendet heute keine Fortschrittsmeldung (gelesen im Code von `internal/mcp`). Der Client sendet ein `progressToken` mit (gemessen: `token=2`), also kann der Server melden.

## Frage 4: Welcher Weg trägt fünf Minuten?

| Weg | Claude Code | Codex (Standard) | Gemini CLI (Standard) | Aufwand |
|---|---|---|---|---|
| Warten, nichts ändern | trägt (gemessen) | bricht nach 60 s (Dokumentation) | trägt (Dokumentation) | keiner |
| Warten mit Fortschrittsmeldung | wie oben; verlängert keine Obergrenze | keine Wirkung belegt | keine Wirkung belegt | gering |
| Sofort „wartet“ antworten, über `grant_status` nachfragen | trägt | trägt | trägt | neuer Zustand im Protokoll, neue Regeln im Skill |

- Der Weg „sofort antworten“ trägt in jedem Client, ändert aber das Protokoll von {{ ref("D41") }} und die Regeln des Agents. Der Spike sieht dafür keinen Grund, solange der Client mit den Standardwerten wartet.
- Heute bricht Codex mit dem Standard schon die Freigabe von zwei Minuten ab. Fünf Minuten ändern das nicht, sie machen es nur häufiger sichtbar. **Annahme:** Das ist kein neues Problem von Entscheidung 113.
- **Ableitung, nicht gemessen:** Es gibt höchstens eine Freigabeanfrage zur gleichen Zeit ({{ ref("D30") }}). Ein zweiter Aufruf einer anderen Sitzung wartet zuerst auf die erste Anfrage und dann auf die eigene. Mit fünf Minuten sind das im ungünstigen Fall zehn Minuten. Claude Code trägt das (R3), Gemini grenzwertig, Codex nicht.

## Empfehlung

### Entscheidung 113, Beginn der fünf Minuten

Die Annahme „Bis zur Klärung bleibt es bei zwei Minuten“ ist nicht nötig. Die andere Option „Die fünf Minuten gelten sofort“ ist für den Client des Eigentümers belegt (gemessen mit Claude Code). Empfohlen:

1. Die fünf Minuten gelten sofort, ohne Vorbehalt für Claude Code.
2. Die Anleitung zur Anmeldung des MCP-Servers ([MCP-Server anmelden](../../how-to/22-mcp-server-anmelden.md)) nennt die Einstellung für Codex: `tool_timeout_sec` mindestens 330 (Annahme: fünf Minuten plus Sicherheit) in `[mcp_servers.a38]`. Für Gemini genügt der Standard bis 10 Minuten; das `timeout` von Claude Code nur setzen, wenn es kleiner als 330 000 ms ist.
3. `a38 mcp` bleibt beim Warten. Der Skill sagt dem Agent, dass die Antwort bis zu fünf Minuten dauern kann.

**Nicht belegt, deshalb offen für den Eigentümer:** Ob der Eigentümer unterwegs ausschließlich Claude Code nutzt. Nutzt er Codex, ist die Einstellung Pflicht.

### Gap 36, Zeitgrenze für lange Werkzeugaufrufe

- Frage 1 (Claude Code): beantwortet, gemessen (mindestens 10 Minuten; einstellbar mit `timeout`).
- Frage 3 (Passt `2m`?): ja für Claude Code (gemessen); Codex mit dem Standard nein (Dokumentation).
- Frage 2 (`a38 mcp` beim Abbruch): für `request_credentials` beantwortet (Verbindung schließen, der Daemon zieht zurück). Für `run_with_credentials` nach der Auslieferung offen.
- Vorschlag: Gap 36 mit einem Verweis auf diesen Bericht schließen und den Teil nach der Auslieferung als neuen kleinen Gap führen, oder Gap 36 offen lassen, bis dieser Teil gemessen ist.

### Gap 63, fünf Minuten

- Frage 1 (bricht ein Client vor fünf Minuten ab): Claude Code nein (gemessen); Codex mit dem Standard ja (Dokumentation).
- Frage 2 (Anfrage nach Abbruch): Der Daemon zieht sie zurück (gemessen mit Skript). Die Anzeige „Zurückgezogen“ in der App ist offen.
- Frage 3 (Antwort „wartet“): Nicht nötig, solange der Client wartet. Ohne Bedarf kein neuer Weg.
- Frage 4 (Wartezeit weiterer Bündel): abgeleitet, höchstens zehn Minuten; nicht gemessen.
- Frage 5 (reichen fünf Minuten): nicht Sache dieses Spikes (Testfall 84 im Designlauf zu Issue 207).
- Vorschlag: Gap 63 bleibt offen, bis die Anzeige „Zurückgezogen“ und der Test am Gerät vorliegen. Die Fragen 1 und 3 sind beantwortet.

## Grenzen des Spikes

- Ein Client (Claude Code 2.1.352), stdio, ein Lauf je Zelle. Keine Wiederholungen, kein Lauf über 10 Minuten, keine Leerlauf-Grenze von 30 Minuten.
- Das Modell war `haiku`. Das Modell ist für die Wartezeit des Werkzeugs ohne Wirkung; die Läufe zeigen, dass es das Werkzeug einmal aufrief.
- Die Freigabe war ein Skript, nicht die App. Aussagen zum Popup sind Annahmen.
- Codex und Gemini CLI wurden nicht gestartet. Ihre Werte stammen aus der Dokumentation und können von der installierten Version abweichen.
- Der Spike liest die Quelltexte der Clients nicht.
