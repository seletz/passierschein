---
render_macros: true
id: 'UC23'
titel: 'Der Mensch lehnt eine Anfrage auf dem Gerät ab oder reagiert nicht'
bereich: 'Freigabe'
lauf: '2.3'
stand: '2026-12-18'
order: 4
headless: true
status: aktiv
stufe: 6
---
# UC23 — Der Mensch lehnt eine Anfrage auf dem Gerät ab oder reagiert nicht

{{ design_kopf(page) }}

**Verhältnis zu {{ ref("UC4") }}:** {{ ref("UC4") }} stammt aus dem eingefrorenen Designlauf 1. Dieser Use Case ergänzt {{ ref("UC4") }} um das Gerät.

**Akteure:** Mensch, App auf dem Gerät, Daemon, Agent.

**Auslöser:** Die App zeigt eine Anfrage, und der Mensch will sie nicht freigeben. Oder der Mensch reagiert nicht.

**Vorbedingung:** Wie {{ ref("UC22") }}.

```mermaid
sequenceDiagram
    autonumber
    participant A as Agent
    participant D as Daemon
    participant G as App auf geraet-beispiel
    actor H as Mensch
    D-->>G: Anfrage, vom Daemon signiert
    G-->>H: Fakten und Angaben des Agents
    alt Ablehnung
        H->>G: „Ablehnen“
        G->>D: Bindung mit „Ablehnen“,<br/>Signatur ohne Biometrie
        D->>D: Signatur, Einmalwert, Anfrage prüfen
        Note over D: Audit: Ablehnung, Gerät
        D->>D: Popup am Mac schließen
        D-->>A: Fehler denied
    else Teilauswahl
        H->>G: Teil ausgewählt, 1 s halten,<br/>Face ID oder Touch ID
        G->>D: Bindung mit dem Umfang und Signatur
        Note over D: Audit: Entscheidung, Grant, Auslieferung
        D-->>A: Werte für die Auswahl,<br/>denied für den Rest
    else keine Reaktion
        Note over D: Frist läuft ab<br/>Audit: Ablauf
        D-->>A: Fehler timeout
        D-->>G: abgelaufen
    end
```

**Ablauf:**

1. Die App zeigt die Anfrage.
2. Der Mensch tippt „Ablehnen“. Das geht sofort und ohne Face ID oder Touch ID. Die App signiert die Ablehnung mit dem Schlüssel ohne Biometrie ({{ ref("D123") }}).
3. Der Daemon prüft Signatur und Bindung ({{ ref("D107") }}). Die erste gültige Entscheidung gilt ({{ ref("D114") }}).
4. Der Agent erhält `denied` ({{ ref("D35") }}). Das Popup am Mac schließt sich.
5. Reagiert der Mensch nicht, endet die Anfrage mit `timeout` ({{ ref("D113") }}).

**Abweichungen:**

- Der Mensch wischt die Mitteilung weg oder schließt die App: Das ist keine Entscheidung. Die Anfrage wartet bis zu ihrer Frist.
- Die Ablehnung hat keine gültige Signatur: Der Daemon verwirft sie. Die Anfrage wartet weiter. Ein fremder Knoten beendet so keine Anfrage.
- Eine Ablehnung aus der Mitteilung selbst gibt es nicht. Der Mensch sieht zuerst die Fakten ({{ ref("D111") }}).

**Ergebnis:** Der Daemon liefert nichts aus. Das Audit-Log nennt Gerät und Entscheidung ({{ ref("D119") }}).

**Quelle:** Bericht [Freigabe auf einem eigenen Gerät](../../explanation/spikes/80-freigabe-auf-einem-geraet.md), Abschnitt „Wie der Daemon prüft“; Bericht „App für die Freigabe auf dem Gerät“ ([Pull Request 199](https://github.com/seletz/passierschein/pull/199)), Abschnitt „Signatur“.
