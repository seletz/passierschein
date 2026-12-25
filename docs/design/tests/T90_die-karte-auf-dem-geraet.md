---
render_macros: true
id: 'T90'
titel: 'Die Karte auf dem Gerät zeigt Fakten, ungekürztes Kommando und Angaben auf derselben Seite'
bereich: 'Oberflächen'
lauf: '2.3'
stand: '2026-12-18'
order: 12
headless: true
status: aktiv
umsetzung: teilweise
beweist: [F38, D129, D136]
---
# T90 — Die Karte auf dem Gerät zeigt Fakten, ungekürztes Kommando und Angaben auf derselben Seite

{{ design_kopf(page) }}

**Form:** UI-Test der App im Simulator auf iPhone und iPad mit Schlüsseln in Software und einem Stub des Daemons. Kein Test löst Face ID oder Touch ID aus.

**Schritte:**

1. Der Stub bietet eine Anfrage nach Zugangsdaten an.
2. Der Stub bietet je ein Kommando für test und prod mit langen Argumenten und zwei Variablen an.
3. Der Test vergleicht Kommando, Fakten und Angaben auf der Karte mit der Anfrage.
4. Der Test setzt nur eines der zwei Häkchen und hält „Freigeben“.

**Erwartung:** Geprüfte Fakten stehen über den Angaben des Agents und sind als geprüft gekennzeichnet. Das Kommando ist vollständig. test und prod sind hervorgehoben; prod zeigt „nur dieses Kommando, einmal“ ohne Wahl der Laufzeit. Kein Häkchen ist gesetzt. 4 sendet nichts.

**Scheitert, wenn:** die Karte etwas kürzt, eine Angabe des Agents als geprüft zeigt oder ein Kommando ohne alle Häkchen freigibt.

Belegt: {{ ref("F38") }}, {{ ref("D129") }}, {{ ref("D136") }}.
