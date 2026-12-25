---
render_macros: true
id: 'D128'
titel: 'Das Gerät weist den Einmalcode der Aufnahme mit einem HMAC über seine Schlüssel nach und sendet ihn nie'
bereich: 'Grenzen und Identität'
lauf: '2.3'
stand: '2026-12-18'
order: 25
headless: true
status: gueltig
use_cases: [UC21]
beleg:
  notiz: zu bestätigen durch Stefan
  annahme: true
---
# D128 — Das Gerät weist den Einmalcode der Aufnahme mit einem HMAC über seine Schlüssel nach und sendet ihn nie

{{ design_kopf(page) }}

**Entscheidung (Annahme):** Der Einmalcode geht nie über das Netz. Die App sendet einen HMAC-SHA-256 über ihre beiden öffentlichen Schlüssel ({{ ref("D123") }}).

- Der Einmalcode ist der Schlüssel des HMAC. Er ist 128 Bit lang und zufällig. Die App erhält ihn nur aus dem QR-Code ({{ ref("D108") }}).
- Die Nachricht trägt eine eigene Kennung für die Aufnahme und danach beide Schlüssel in fester Länge und Reihenfolge.
- Der Daemon rechnet den HMAC nach und vergleicht in fester Zeit. Er lehnt zwei gleiche Schlüssel ab.
- Danach sendet der Daemon eine signierte Quittung mit beiden Fingerabdrücken des Geräts. Die App prüft seinen Schlüssel gegen den QR-Code.

**Optionen:**

| Option | Folge |
|---|---|
| **HMAC über beide Schlüssel (Vorschlag)** | Ein Knoten in der Mitte kann keinen eigenen Schlüssel unterschieben. Der Prototyp hat das gemessen. |
| Code im Klartext senden | Einfacher. Wer die Nachricht abfängt, kennt den Code und nimmt damit seinen eigenen Schlüssel auf. |

**Begründung:** Der Nachweis bindet den Code an genau diese Schlüssel. Er braucht nur die Standardbibliothek.

**Grenze:** Der HMAC schützt nicht, wenn jemand den QR-Code selbst sieht ({{ ref("RI28") }}). Deshalb bleiben der Vergleich des Fingerabdrucks und das zweite Touch ID nötig. Der HMAC deckt Name und Gerätetoken nicht ab.

**Quelle:** Bericht 83 „Prototyp der Geräte-App“ ([Pull Request 219](https://github.com/seletz/passierschein/pull/219)), Abschnitt „Was sich gegenüber Bericht 81 ändert“.
