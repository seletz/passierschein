---
render_macros: true
id: 'T86'
titel: 'Ein Knoten ohne gültige Signatur des Geräts erhält keine Anzeige'
bereich: 'Grenzen und Identität'
lauf: '2.3'
stand: '2026-12-18'
order: 12
headless: true
status: aktiv
umsetzung: vorhanden
beweist: [F35, D123]
---
# T86 — Ein Knoten ohne gültige Signatur des Geräts erhält keine Anzeige

{{ design_kopf(page) }}

**Form:** Go-Test mit Fake-Backend, einem Gerät in Software (P-256-Schlüssel im Test) und einer Uhr des Tests. `WhoIs` ist eine Funktion des Tests.

**Schritte:**

1. Das bestätigte Gerät holt eine Anfrage mit frischer Signatur ab.
2. Ein Client mit der Knoten-ID des Geräts, aber ohne Schlüssel, holt die Anfrage ab.
3. Der Test wiederholt die Signatur aus 1.
4. Das Gerät signiert eine Freigabe mit dem Schlüssel ohne Biometrie.

**Erwartung:** 1 erhält die Anzeige. 2 und 3 enden mit einer Ablehnung, die keinen Namen nennt. 4 endet ohne Grant.

**Scheitert, wenn:** die Knoten-ID allein zum Lesen genügt, oder der Schlüssel ohne Biometrie eine Anfrage freigibt.

Belegt: {{ ref("F35") }}, {{ ref("D123") }}.
