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
  wer: Stefan
  datum: '2026-12-18'
---
# D102 — Die App für die Freigabe auf dem Gerät ist eine native App für iPhone und iPad

{{ design_kopf(page) }}

**Entscheidung:** Die App ist eine native App in SwiftUI. Dieselbe App läuft auf iPhone und iPad.

**Begründung:** Nur die native App erfüllt den Kern von {{ ref("D31") }} auf dem Gerät: Biometrie ohne Ersatz. Der Schlüssel bleibt in der Secure Enclave eines Geräts. Das Repository hat Swift, Tests und eine Signatur schon.

**Verworfen:** Eine installierte Web-App des Daemons: Ihr Passkey fällt auf den Gerätecode zurück und liegt auch auf dem Mac. Erst Web-App, dann native App: Die schwächere der zwei Prüfungen bestimmt die Sicherheit.

**Quelle:** Bericht „App für die Freigabe auf dem Gerät“ ([Pull Request 199](https://github.com/seletz/passierschein/pull/199)), Abschnitte „Vergleich“ und „Empfehlung“. Antwort von Stefan am 2026-12-18 auf der Entscheidungsseite, Frage A1.
