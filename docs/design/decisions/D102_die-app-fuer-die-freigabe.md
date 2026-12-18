---
render_macros: true
id: 'D102'
titel: 'Die App für die Freigabe auf dem Gerät ist eine native App für iPhone und iPad'
bereich: 'Oberflächen'
lauf: '2.3'
stand: '2026-12-18'
order: 12
headless: true
status: gueltig
use_cases: [UC22, UC21]
beleg:
  notiz: zu bestätigen durch Stefan
  annahme: true
---
# D102 — Die App für die Freigabe auf dem Gerät ist eine native App für iPhone und iPad

{{ design_kopf(page) }}

**Entscheidung (Annahme):** Die App ist eine native App in SwiftUI. Dieselbe App läuft auf iPhone und iPad. Stefan hat diese Tendenz genannt, aber nicht entschieden (Frage A1).

**Optionen:**

| Option | Vorteil | Nachteil |
|---|---|---|
| **Native App (Vorschlag)** | Schlüssel in der Secure Enclave, nur Biometrie, Schlüssel bleibt auf einem Gerät | zweite Plattform, Entwicklerkonto, Verteilung |
| Installierte Web-App | keine Verteilung, Update mit dem Daemon | Passkey fällt auf den Gerätecode zurück; Widerspruch zu {{ ref("D31") }}; Passkey liegt auch auf dem Mac |
| Erst Web-App, dann native App | frühere Freigabe unterwegs | zwei Prüfungen im Daemon; die schwächere bestimmt die Sicherheit |

**Begründung:** Nur die native App erfüllt den Kern von {{ ref("D31") }} auf dem Gerät: Biometrie ohne Ersatz. Das Repository hat Swift, Tests und eine Signatur schon.

**Folge bei anderer Wahl:** Knoten, Aufnahme, Bindung und Frist bleiben. {{ ref("D106") }}, {{ ref("D103") }}, {{ ref("D116") }} und {{ ref("D117") }} entfallen oder ändern sich.

**Quelle:** Bericht „App für die Freigabe auf dem Gerät“ ([Pull Request 199](https://github.com/seletz/passierschein/pull/199)), Abschnitte „Vergleich“ und „Empfehlung“. Tendenz von Stefan in [Issue 184](https://github.com/seletz/passierschein/issues/184).
