---
render_macros: true
id: 'D95'
titel: 'a38 mcp erkennt eine beendete Verbindung vor dem Senden und verbindet sich im selben Aufruf neu'
bereich: 'Oberflächen'
lauf: '2.2'
stand: '2026-12-18'
order: 11
headless: true
status: gueltig
use_cases: [UC1]
beleg:
  wer: Stefan
  datum: '2026-12-18'
  quelle: ['#198']
---
# D95 — a38 mcp erkennt eine beendete Verbindung vor dem Senden und verbindet sich im selben Aufruf neu

{{ design_kopf(page) }}

**Entscheidung:**

1. `a38 mcp` prüft vor jeder Anfrage, ob der Daemon die Verbindung beendet hat.
2. Ist sie beendet, verbindet sich `a38 mcp` im selben Aufruf neu und sendet dann die Anfrage.
3. Endet die Verbindung, während eine Anfrage offen ist, endet der Aufruf mit `daemon_unavailable`. `a38 mcp` sendet diese Anfrage nicht erneut.
4. Ist der Daemon nicht erreichbar, endet der Aufruf wie bisher mit `daemon_unavailable`.

Eine neue Verbindung bleibt eine neue Sitzung ohne Grants ({{ ref("D33") }}). Der Mensch entscheidet neu.

**Begründung:** `a38 mcp` bemerkte das Ende der Verbindung bisher erst beim Senden. Deshalb scheiterte nach jedem Neustart des Daemons die erste Anfrage, und der Agent soll bei `daemon_unavailable` anhalten. In Schritt 2 ist noch nichts gesendet, also entsteht keine doppelte Anfrage. In Schritt 3 kann der Daemon die Anfrage schon kennen.

Diese Entscheidung ändert die Annahme in {{ ref("G32") }}: Nicht erst der nächste, sondern schon derselbe Aufruf baut die neue Verbindung auf. Die Frage in {{ ref("G32") }}, ob `a38 mcp` sich beenden soll, bleibt offen.

**Quelle:** [Issue 198](https://github.com/seletz/passierschein/issues/198), Beobachtung im Betrieb. Vorschlag aus der Entwicklung; Stefan hat ihn am 2026-12-18 im Pull Request bestätigt.
