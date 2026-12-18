---
render_macros: true
id: 'UC20'
titel: 'Ein Agent in der VM fragt an und der Knoten wird abgelehnt oder die Welt ist nicht bereit'
bereich: 'Anfrage und Bündelung'
lauf: '2.2'
stand: '2026-12-18'
order: 3
headless: true
status: aktiv
stufe: 5
redaktion:
  - {datum: '2026-12-18', issue: '#183'}
---
# UC20 — Ein Agent in der VM fragt an und der Knoten wird abgelehnt oder die Welt ist nicht bereit

{{ design_kopf(page) }}

**Verhältnis zu {{ ref("UC14") }}:** {{ ref("UC14") }} stammt aus dem eingefrorenen Designlauf 1. Dieser Use Case ergänzt {{ ref("UC14") }} um die Fälle des Wegs über das Tailnet ({{ ref("D81") }}). Die Fälle aus {{ ref("UC14") }} gelten weiter.

**Akteure:** Agent in der VM, `a38 mcp`, Daemon, Mensch.

**Auslöser:** Ein Agent in der VM fragt an. Der Knoten der Welt ist nicht erreichbar, oder der Daemon lehnt den Knoten der VM ab.

**Ablauf:**

1. `a38 mcp` oder der Daemon erkennt den Fall.
2. Der Agent erhält einen Fehler mit einem stabilen Code ({{ ref("D35") }}):

    | Fall | Code | Freigabeanfrage |
    |---|---|---|
    | Der Knoten der Welt antwortet nicht: Daemon aus, Mac schläft, Knoten nicht gestartet | `daemon_unavailable` von `a38 mcp` | nein |
    | `WhoIs` kennt die Quelladresse nicht | Ablehnung des Knotens | nein |
    | Knoten ohne Tag, mit anderem Tag (etwa `tag:pa`) oder geteilt | Ablehnung des Knotens | nein |
    | Tag stimmt, aber keine Zuordnung in dieser Welt | Ablehnung des Knotens, offene Aufnahme ({{ ref("UC19") }}) | nein |
    | Zugangsdatum außerhalb der Grenze der Welt | `not_allowed` ({{ ref("D88") }}) | nein |

3. Die Policy der Welt lässt einen fremden Knoten meist gar nicht durch. Dann erreicht keine Verbindung den Daemon.
4. Der Mensch sucht die Ursache mit `a38 doctor` und `a38 tui` ({{ ref("G56") }}).

**Code der Ablehnung:** Der Bericht schlägt einen eigenen Code wie `peer_rejected` vor. Der Code und seine Meldung entstehen mit {{ ref("F28") }}. Die Meldung nennt den Grund ohne Werte. Sie nennt nicht, welche Knoten-IDs zugeordnet sind.

**Ergebnis:** Der Daemon liefert nichts aus. Es gibt keinen Ersatzweg, auch nicht über den Personal Assistant ({{ ref("D82") }}). Die Fehlermeldung enthält keinen Secret-Wert.

**Offen:** Ob die Ablehnung eines Knotens ein Ereignis im Audit-Log ist ({{ ref("G60") }}). Was der Agent nach dem Schlaf des Mac sieht ({{ ref("G55") }}).
