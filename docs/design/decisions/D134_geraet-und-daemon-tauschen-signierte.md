---
render_macros: true
id: 'D134'
titel: 'Gerät und Daemon tauschen signierte JSON-Nachrichten mit festem Format'
bereich: 'Grenzen und Identität'
lauf: '2.3'
stand: '2026-12-18'
order: 26
headless: true
status: gueltig
use_cases: [UC21, UC22, UC23]
beleg:
  quelle: ['#223']
  notiz: zu bestätigen durch Stefan
  annahme: true
---
# D134 — Gerät und Daemon tauschen signierte JSON-Nachrichten mit festem Format

{{ design_kopf(page) }}

**Entscheidung (Annahme):** Das Protokoll zwischen Gerät und Daemon hat das Format der Referenz [Protokoll des Geräts](../../reference/87-protokoll-des-geraets.md). Es folgt dem Prototyp, soweit {{ ref("D107") }}, {{ ref("D114") }}, {{ ref("D123") }} und {{ ref("D128") }} nichts anderes verlangen.

1. **Gerät:** Der Daemon erkennt das Gerät an der Knoten-ID. Der Pfad nennt es nicht.
2. **Zufallszahl:** Sie gilt eine Minute und einmal. Das Gerät holt sie mit einem eigenen Aufruf.
3. **Einmalwerte:** Jedes Abholen ergibt einen neuen Einmalwert. Je Gerät sind höchstens 16 offen; der älteste entfällt zuerst.
4. **Fehler:** Das Gerät erhält nur einen festen Code. „Schon entschieden“ und „Abgelaufen“ haben eigene Codes. Jeder andere Grund steht nur im Log und im Audit-Log.
5. **Ablehnung im Audit-Log:** Von vielen gleichen Versuchen eines Knotens schreibt der Daemon den 1., 10., 100. und so weiter. Nach zehn Minuten zählt er neu ({{ ref("D119") }}).

**Alternative:** Die Zufallszahl steht in der Antwort auf das vorige Abholen. Das spart einen Aufruf, braucht aber einen Zustand in der App.

**Begründung:** Die App und der Daemon entstehen getrennt. Beide brauchen eine Beschreibung. Ein genauer Grund in der Antwort hilft einem Angreifer mehr als dem Menschen.

**Quelle:** [Issue 223](https://github.com/seletz/passierschein/issues/223), Bericht 83 „Prototyp der Geräte-App“ ([Pull Request 219](https://github.com/seletz/passierschein/pull/219)). Annahme aus der Entwicklung.
