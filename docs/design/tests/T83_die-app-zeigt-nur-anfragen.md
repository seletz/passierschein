---
render_macros: true
id: 'T83'
titel: 'Die App zeigt nur Anfragen mit gültiger Signatur des Daemons für dieses Gerät'
bereich: 'Oberflächen'
lauf: '2.3'
stand: '2026-12-18'
order: 8
headless: true
status: aktiv
umsetzung: zu-bauen
beweist: [F38, D107, D102]
---
# T83 — Die App zeigt nur Anfragen mit gültiger Signatur des Daemons für dieses Gerät

{{ design_kopf(page) }}

**Form:** Swift-Test der App-Logik ohne Fenster, mit einem Schlüssel in Software. Kein Test löst Face ID oder Touch ID aus.

**Schritte:**

1. Die App erhält eine gültige Anfrage.
2. Die App erhält eine Anfrage mit einem geänderten Fakt.
3. Die App erhält eine Anfrage für ein anderes Gerät.
4. Die App erhält eine Anfrage mit dem Schlüssel eines anderen Daemons.
5. Die Verbindung bricht ab, während eine Anfrage sichtbar ist.
6. Go prüft eine Entscheidung, die der Swift-Test signiert hat.

**Erwartung:** 1 zeigt Fakten und Angaben getrennt, ohne gesetztes Häkchen. 2 bis 4 zeigen eine Warnung und keinen Knopf zum Freigeben. 5 entfernt die Anfrage und zeigt „Der Mac ist nicht erreichbar.“ 6 gelingt.

**Scheitert, wenn:** die App Fakten ohne gültige Signatur zeigt.

Belegt: {{ ref("F38") }}, {{ ref("D107") }}, {{ ref("D102") }}.
