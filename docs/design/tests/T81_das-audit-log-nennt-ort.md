---
render_macros: true
id: 'T81'
titel: 'Das Audit-Log nennt Ort, Gerät und Bindung jeder Entscheidung in der Hash-Kette'
bereich: 'Audit'
lauf: '2.3'
stand: '2026-12-18'
order: 4
headless: true
status: aktiv
umsetzung: teilweise
beweist: [F40, D119]
---
# T81 — Das Audit-Log nennt Ort, Gerät und Bindung jeder Entscheidung in der Hash-Kette

{{ design_kopf(page) }}

**Form:** Go-Test mit Fake-Backend, einem Gerät in Software (P-256-Schlüssel im Test) und einer Uhr des Tests. `WhoIs` ist eine Funktion des Tests.

**Schritte:**

1. Je eine Anfrage wird am Mac und auf dem Gerät entschieden.
2. Ein Gerät wird aufgenommen und entfernt.
3. Ein fremder Schlüssel sendet 100 Entscheidungen.
4. Der Test prüft die gespeicherte Signatur gegen die gespeicherte Bindung.
5. Der Test ändert den Namen des Geräts in einem Eintrag und ruft `a38 audit verify` auf.
6. Der Test sucht Gerätetoken, APNs-Schlüssel und Werte im Audit-Log.

**Erwartung:** 1 nennt `mac` oder `device` mit Name und Fingerabdruck. 2 ergibt je ein Ereignis. 3 füllt das Audit-Log nicht mit 100 Einträgen. 4 gelingt. 5 meldet den Bruch der Kette. 6 findet nichts.

**Scheitert, wenn:** eine Entscheidung keinem Ort zugeordnet ist, oder ein Feld außerhalb der Hash-Kette liegt.

Belegt: {{ ref("F40") }}, {{ ref("D119") }}.
