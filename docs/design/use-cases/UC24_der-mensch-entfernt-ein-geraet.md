---
render_macros: true
id: 'UC24'
titel: 'Der Mensch entfernt ein Gerät oder verliert es'
bereich: 'Betrieb und Release'
lauf: '2.3'
stand: '2026-12-18'
order: 6
headless: true
status: aktiv
stufe: 6
---
# UC24 — Der Mensch entfernt ein Gerät oder verliert es

{{ design_kopf(page) }}

**Akteure:** Mensch, `a38 tui`, Daemon, Admin-Konsole des Tailnets.

**Auslöser:** Der Mensch braucht ein Gerät nicht mehr, wechselt es oder verliert es.

**Vorbedingung:** Das Gerät ist aufgenommen ({{ ref("UC21") }}).

### Entfernen am Mac

```mermaid
sequenceDiagram
    autonumber
    actor H as Mensch
    participant T as a38 tui
    participant D as Daemon
    participant G as App auf geraet-beispiel
    participant K as Admin-Konsole<br/>des Tailnets
    H->>T: Geräte ansehen
    T->>D: Liste über den Admin-Socket
    D-->>T: Name, Fingerabdruck, Aufnahme,<br/>letzte Entscheidung
    H->>T: geraet-beispiel entfernen
    T->>D: Entfernen über den Admin-Socket
    D->>D: Schlüssel und Gerätetoken löschen,<br/>offene Einmalwerte verwerfen
    D->>D: Grants beenden,<br/>die das Gerät freigab
    Note over D: Audit: Gerät entfernt, Widerruf
    D-->>T: entfernt
    G->>D: spätere Entscheidung
    D-->>G: Ablehnung, unbekanntes Gerät
    H->>K: Knoten der App entfernen
```

1. Der Mensch wählt das Gerät in `a38 tui` oder über den Admin-Socket und entfernt es ({{ ref("D120") }}).
2. Der Daemon löscht Schlüssel und Gerätetoken. Das Gerät erhält keine Mitteilung mehr.
3. Der Daemon beendet jeden Grant, den das Gerät freigab.
4. Der Mensch entfernt den Knoten der App in der Admin-Konsole des Tailnets. `a38 tui` erinnert daran.

### Verlust unterwegs

```mermaid
sequenceDiagram
    autonumber
    actor H as Mensch
    participant K as Admin-Konsole<br/>des Tailnets
    participant G as verlorenes Gerät
    participant D as Daemon
    participant T as a38 tui
    H->>K: Knoten der App entfernen<br/>(von einem anderen Rechner)
    G--xD: keine Verbindung mehr
    Note over G: Mitteilung zeigt weiter<br/>Zahl und Welt oder Projekt
    H->>T: später am Mac: Gerät entfernen
    T->>D: Entfernen über den Admin-Socket
    Note over D: Audit: Gerät entfernt, Widerruf
    H->>T: Entscheidungen des Geräts prüfen
```

1. Der Mensch entfernt den Knoten der App in der Admin-Konsole des Tailnets. Das geht von jedem Rechner. Das Gerät erreicht den Daemon danach nicht mehr.
2. Am Mac entfernt der Mensch das Gerät wie oben.
3. Der Mensch prüft im Audit-Log die Entscheidungen des Geräts ({{ ref("D119") }}). Hat das Gerät etwas Fremdes freigegeben, rotiert er die betroffenen Zugangsdaten ({{ ref("RI11") }}).

**Abweichungen:**

- Der Dieb kennt den Gerätecode: Er richtet eine eigene Biometrie ein. Der Schlüssel wird dadurch ungültig ({{ ref("D106") }}, Annahme bis zum Test am Gerät: {{ ref("G72") }}).
- Der Mensch wechselt das Gerät: Der Schlüssel zieht nicht um. Er nimmt das neue Gerät auf ({{ ref("UC21") }}) und entfernt das alte.
- Das verlorene Gerät erhält bis zum Entfernen am Mac weiter Mitteilungen. Der Sperrbildschirm zeigt Zahl und Welt oder Projekt ({{ ref("RI30") }}).
- Das letzte Gerät ist entfernt: Der Daemon sendet keine Mitteilungen mehr. Es gilt wieder die Frist ohne Gerät ({{ ref("D113") }}).

**Ergebnis:** Das Gerät gibt nichts mehr frei. Ein schon ausgelieferter Wert bleibt beim Agent ({{ ref("RI11") }}).

**Offen:** Ob es eine Sperre unterwegs ohne Admin-Konsole braucht ({{ ref("G66") }}).

**Quelle:** Bericht [Freigabe auf einem eigenen Gerät](../../explanation/spikes/80-freigabe-auf-einem-geraet.md) und Bericht „App für die Freigabe auf dem Gerät“ ([Pull Request 199](https://github.com/seletz/passierschein/pull/199)), jeweils Abschnitte zu Gaps und Risiken; Vorschlag des Designlaufs.
