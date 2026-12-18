---
render_macros: true
id: 'UC19'
titel: 'Der Mensch nimmt eine VM in eine Welt auf und entfernt sie'
bereich: 'Betrieb und Release'
lauf: '2.2'
stand: '2026-12-18'
order: 4
headless: true
status: aktiv
stufe: 5
redaktion:
  - {datum: '2026-12-18', issue: '#183'}
---
# UC19 — Der Mensch nimmt eine VM in eine Welt auf und entfernt sie

{{ design_kopf(page) }}

**Akteure:** Agent in der VM, `a38 mcp`, Daemon, Mensch, `a38 tui`.

**Auslöser:** Eine neue VM der Welt fragt zum ersten Mal an. Oder der Mensch braucht eine VM nicht mehr.

**Vorbedingung:** Die Welt ist eingerichtet ({{ ref("UC18") }}). Die VM hängt mit `tag:agent` im Tailnet der Welt.

### Aufnahme

```mermaid
sequenceDiagram
    autonumber
    participant M as a38 mcp (neue VM)
    participant D as Daemon<br/>(Knoten von welt-a)
    participant C as Konfiguration
    participant T as a38 tui
    actor H as Mensch
    M->>D: erste Anfrage über das Tailnet
    D->>D: WhoIs: tag:agent,<br/>Knoten-ID nicht zugeordnet
    D->>D: offene Aufnahme merken<br/>(Welt, Knoten-ID, Tags, Zeit)
    D-->>M: Ablehnung, keine Freigabeanfrage
    H->>T: offene Aufnahmen ansehen
    T->>D: Liste über den Admin-Socket
    D-->>T: welt-a, Knoten-ID, Tags,<br/>Name des Knotens (Angabe)
    H->>H: Knoten-ID mit der<br/>Admin-Konsole vergleichen
    H->>T: bestätigen: Name vm-beispiel,<br/>Projekt beispielprojekt
    T->>D: Bestätigung über den Admin-Socket
    D->>C: Zuordnung schreiben
    D->>D: Zuordnung anwenden
    M->>D: nächste Anfrage
    D->>D: Zuordnung passt
    Note over D,H: weiter wie eine Anfrage über das Tailnet
```

1. `a38 mcp` in der neuen VM fragt an. Der Daemon lehnt ab und merkt sich den Versuch als offene Aufnahme ({{ ref("D84") }}, {{ ref("D87") }}).
2. Der Mensch öffnet `a38 tui` oder fragt den Admin-Socket. Er sieht Welt, Knoten-ID, Tags, den Namen des Knotens als Angabe und den Zeitpunkt.
3. Der Mensch vergleicht die Knoten-ID mit der Admin-Konsole des Tailnets. Der Name des Knotens ist kein Beweis.
4. Der Mensch bestätigt. Er vergibt den Namen der VM und wählt ein Projekt der Welt ({{ ref("D92") }}).
5. Die Zuordnung steht danach in der Konfiguration ({{ ref("D87") }}). Nach {{ ref("D91") }} schreibt der Daemon sie und wendet sie ohne Neustart an.
6. Der Agent fragt erneut an. Weiter wie {{ ref("UC17") }}.

### Ändern und Entfernen

1. Der Mensch wählt in `a38 tui` eine Zuordnung. `a38 tui` zeigt Welt, Knoten-ID, Name und Projekt.
2. Der Mensch ändert Name oder Projekt, oder er entfernt die Zuordnung.
3. Die Konfiguration nennt danach die neue Zuordnung. Nach {{ ref("D91") }} beendet das Entfernen die Verbindungen und Grants der VM sofort.
4. Der Mensch entfernt den Knoten auch in der Admin-Konsole des Tailnets. Sonst bleibt der Knoten im Tailnet, und der Daemon lehnt ihn nur ab.

**Abweichungen:**

- Der Mensch bestätigt nicht: Die offene Aufnahme bleibt bis zum Neustart des Daemons. Jede Anfrage der VM endet mit einer Ablehnung.
- Die Konfigurationsdatei hat sich seit dem Start geändert: Der Daemon schreibt nicht und meldet den Konflikt ({{ ref("D91") }}).
- Dieselbe Knoten-ID ist in einer anderen Welt zugeordnet: kein Konflikt; das Paar aus Welt und Knoten-ID zählt ({{ ref("D83") }}).
- Der Versuch kommt über die Verbindung einer VM: Eine VM bestätigt nie selbst ({{ ref("D85") }}).

**Ergebnis:** Die VM ist der Welt mit Name und Projekt zugeordnet, oder sie ist entfernt. Die Konfiguration nennt den Stand. `a38 tui` zeigt ihn.

**Offen:** Ob der erste Versuch zusätzlich eine Meldung außerhalb von `a38 tui` auslöst, was ein Abbild einer VM mit der Zuordnung macht und ob eine Zuordnung abläuft ({{ ref("G54") }}).
