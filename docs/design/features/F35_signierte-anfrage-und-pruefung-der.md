---
render_macros: true
id: 'F35'
titel: 'Signierte Anfrage und Prüfung der Entscheidung eines Geräts im Daemon'
bereich: 'Freigabe'
lauf: '2.3'
stand: '2026-12-18'
order: 4
headless: true
status: aktiv
stufe: 6
umsetzung: vorhanden
implementiert: [D98, D107, D106, D123, D109]
use_cases: [UC22, UC23]
---
# F35 — Signierte Anfrage und Prüfung der Entscheidung eines Geräts im Daemon

{{ design_kopf(page) }}

Der Daemon gibt eine Anfrage nur gegen die Signatur ohne Biometrie heraus. Er signiert sie für genau ein Gerät und vergibt den Einmalwert. Er prüft die Entscheidung in der festgelegten Reihenfolge und vergibt danach den Grant für den signierten Umfang und die signierte Laufzeit. Ein Gerät in Software dient dem Test ohne Apple und ohne echtes Gerät. Die Prüfung nutzt nur die Standardbibliothek von Go.

Setzt auf: Freigabe-Schnittstelle ({{ ref("F4") }}), Grants ({{ ref("F5") }}), Knoten der Freigabe ({{ ref("F33") }}).

Setzt um: {{ ref("D98") }}, {{ ref("D107") }}, {{ ref("D106") }}, {{ ref("D123") }}, {{ ref("D109") }}.
