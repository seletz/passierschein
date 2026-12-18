---
render_macros: true
id: 'D111'
titel: 'Die Mitteilung hat einen festen Text ohne Namen, Zahl und Kennung'
bereich: 'Freigabe'
lauf: '2.3'
stand: '2026-12-18'
order: 15
headless: true
status: gueltig
use_cases: [UC22]
beleg:
  notiz: zu bestätigen durch Stefan
  annahme: true
---
# D111 — Die Mitteilung hat einen festen Text ohne Namen, Zahl und Kennung

{{ design_kopf(page) }}

**Entscheidung (Annahme):** Die Mitteilung zeigt nur „Eine Anfrage wartet.“ (Frage A4).

- Der Daemon sendet nur den Schlüssel des Textes. Der Text liegt in der App.
- Die Nachricht nennt keine Welt, keine VM, kein Projekt, keine Referenz, keine Zahl und keine Anfrage-ID.
- Ein Tippen öffnet die App. Die App holt die wartende Anfrage beim Daemon ab.
- Die Mitteilung hat keinen Knopf zum Freigeben oder Ablehnen. Der Mensch sieht zuerst die Fakten.

**Optionen:**

| Option | Folge |
|---|---|
| **Fester Text (Vorschlag)** | Kein Name verlässt das Tailnet oder steht auf dem Sperrbildschirm. |
| dazu die Zahl der Zugangsdaten | Apple und jeder Betrachter sehen den Umfang. |
| dazu Welt oder Projekt | Der Mensch schätzt die Dringlichkeit ein; Apple und jeder Betrachter sehen den Namen. |

**Begründung:** APNs liest den Inhalt. Der Sperrbildschirm zeigt ihn jedem, der das Gerät sieht.

**Quelle:** Bericht „App für die Freigabe auf dem Gerät“ ([Pull Request 199](https://github.com/seletz/passierschein/pull/199)), Abschnitt „Was in der Mitteilung stehen darf“.
