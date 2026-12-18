---
render_macros: true
id: 'F38'
titel: 'App für iPhone und iPad mit Schlüssel in der Secure Enclave und eigenem Knoten'
bereich: 'Oberflächen'
lauf: '2.3'
stand: '2026-12-18'
order: 9
headless: true
status: aktiv
stufe: 6
umsetzung: zu-bauen
implementiert: [D102, D103, D104, D121, D122, D123, D128, D106, D129, D127, D118]
use_cases: [UC21, UC22, UC23, UC25]
---
# F38 — App für iPhone und iPad mit Schlüssel in der Secure Enclave und eigenem Knoten

{{ design_kopf(page) }}

Die App scannt den QR-Code der Aufnahme, tritt dem Tailnet bei, legt die Schlüssel an und meldet sich für Mitteilungen an. Sie startet ihren eigenen Knoten bei jedem Öffnen neu, holt die wartende Anfrage ab, prüft die Signatur des Daemons und zeigt geprüfte Fakten und Angaben des Agents getrennt. Sie signiert eine Freigabe nach dem Halten und nach Face ID oder Touch ID. Sie signiert eine Ablehnung sofort mit dem Schlüssel ohne Biometrie. Ohne Verbindung zeigt sie „Der Mac ist nicht erreichbar.“ und keine alte Anfrage. Sie speichert keine Anfrage auf Dauer. Eine App für watchOS gehört nicht dazu.

Setzt auf: signierte Anfrage ({{ ref("F35") }}), Mitteilung ({{ ref("F37") }}), gemeinsamer Swift-Code der Freigabe-App ({{ ref("F11") }}).

Setzt um: {{ ref("D102") }}, {{ ref("D103") }}, {{ ref("D104") }}, {{ ref("D121") }}, {{ ref("D122") }}, {{ ref("D123") }}, {{ ref("D128") }}, {{ ref("D106") }}, {{ ref("D129") }}, {{ ref("D127") }}, {{ ref("D118") }}.
