---
render_macros: true
id: 'T89'
titel: 'Ein Tippen oder ein zu kurzes Halten gibt auf dem Gerät nichts frei'
bereich: 'Oberflächen'
lauf: '2.3'
stand: '2026-12-18'
order: 11
headless: true
status: aktiv
umsetzung: zu-bauen
beweist: [F38, D127, D123]
---
# T89 — Ein Tippen oder ein zu kurzes Halten gibt auf dem Gerät nichts frei

{{ design_kopf(page) }}

**Form:** UI-Test der App im Simulator mit Schlüsseln in Software und einem Stub des Daemons. Kein Test löst Face ID oder Touch ID aus.

**Schritte:**

1. Der Test setzt ein Häkchen und tippt „Freigeben“.
2. Der Test hält „Freigeben“ eine halbe Sekunde und lässt los.
3. Der Test beginnt das Halten vor 1,5 Sekunden nach der Anzeige.
4. Der Test hält „Freigeben“ ohne Häkchen eine Sekunde.
5. Der Test hält „Freigeben“ mit Häkchen eine Sekunde.
6. Der Test tippt bei einer neuen Anfrage sofort „Ablehnen“.

**Erwartung:** 1 bis 4 senden nichts. 5 sendet genau eine Freigabe. 6 sendet sofort eine Ablehnung, ohne Halten und ohne Biometrie.

**Scheitert, wenn:** eine Freigabe ohne vollständiges Halten entsteht, oder die Ablehnung eine Wartezeit hat.

Belegt: {{ ref("F38") }}, {{ ref("D127") }}, {{ ref("D123") }}.
