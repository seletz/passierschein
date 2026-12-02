---
render_macros: true
id: 'T52'
titel: 'Der exec-Weg liefert Werte aus zwei Konten und endet bei einem gesperrten Konto ohne Wert'
bereich: 'Backends'
lauf: '2.0'
stand: '2026-12-02'
order: 10
headless: true
status: aktiv
umsetzung: vorhanden
beweist: [F25, D73]
---
# T52 — Der exec-Weg liefert Werte aus zwei Konten und endet bei einem gesperrten Konto ohne Wert

{{ design_kopf(page) }}

**Form:** Go-Test im Broker mit einem Fake-Backend, das die Konten der Konfiguration kennt und ein Konto sperren kann (`TestExecTwoAccounts` in `internal/broker`). Kein Test nutzt ein echtes Konto.

**Schritte:**

1. Zwei Konten `privat` und `firma`. Ein `request_exec` nennt je eine Referenz aus beiden Konten.
2. Das Konto `firma` ist gesperrt. Derselbe `request_exec` läuft. Der Test wiederholt den Fall mit dem gesperrten Konto `privat` und mit vertauschter Reihenfolge der Referenzen.
3. Das Konto `firma` sperrt erst nach der Freigabe, vor dem Lesen.
4. Das Konto `firma` ist gesperrt. Ein `request_exec` nennt nur eine Referenz aus `privat`.

**Erwartung:** 1 liefert beide Werte an das Kommando. 2 endet mit `backend_locked` und mit derselben Meldung wie `request_credentials` mit denselben Referenzen und demselben gesperrten Konto. Es gibt keine Freigabeanfrage, kein Lesen, keinen Grant und keinen Wert; das Audit-Log hat ein Ereignis der Art Fehler. 3 endet mit `backend_locked` ohne Wert. 4 liefert den Wert von `privat`.

**Scheitert, wenn:** ein Wert aus `privat` ausgeliefert wird, obwohl ein Konto der Anfrage gesperrt ist, oder wenn ein gesperrtes Konto einen Vault eines anderen Kontos sperrt.

Belegt: {{ ref("F25") }}, {{ ref("D73") }}.
