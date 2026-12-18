---
render_macros: true
id: 'T67'
titel: 'Eine gültige Freigabe auf dem Gerät liefert genau den signierten Umfang aus'
bereich: 'Freigabe'
lauf: '2.3'
stand: '2026-12-18'
order: 6
headless: true
status: aktiv
umsetzung: vorhanden
beweist: [F35, D98, D107]
---
# T67 — Eine gültige Freigabe auf dem Gerät liefert genau den signierten Umfang aus

{{ design_kopf(page) }}

**Form:** Go-Test mit Fake-Backend, einem Gerät in Software (P-256-Schlüssel im Test) und einer Uhr des Tests. `WhoIs` ist eine Funktion des Tests.

**Schritte:**

1. Ein Bündel enthält zwei Referenzen aus `beispiel.app.k8s-dev`: `datenbank-dev/username` und `datenbank-dev/password`.
2. Das Gerät holt die Anfrage ab und signiert eine Freigabe nur für `datenbank-dev/password`.
3. Der Test sucht die erfundenen Werte in der Nachricht an das Gerät, im Log und im Audit-Log.
4. Der Daemon bietet Laufzeiten an. Das Gerät signiert eine kürzere Laufzeit als die Konfiguration.
5. Das Gerät signiert eine Laufzeit, die der Daemon nicht angeboten hat.
6. Der Test ändert die Laufzeit nach der Signatur.
7. Das Gerät signiert Bindungen mit einer Referenz außerhalb der Anfrage, mit einer doppelten Referenz und mit leerem Umfang.

**Erwartung:** 2 vergibt einen Grant für genau eine Referenz. Der Agent erhält einen Wert und für den Rest `denied`. 3 findet keinen Wert. 4 vergibt einen Grant mit der kürzeren Laufzeit. 5, 6 und 7 enden je mit einer Ablehnung ohne Grant.

**Scheitert, wenn:** der Grant mehr als den signierten Umfang enthält oder länger als die signierte Laufzeit gilt, oder ein Wert das Gerät, ein Log oder das Audit-Log erreicht.

Belegt: {{ ref("F35") }}, {{ ref("D98") }}, {{ ref("D107") }}.
