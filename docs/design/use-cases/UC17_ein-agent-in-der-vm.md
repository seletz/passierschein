---
render_macros: true
id: 'UC17'
titel: 'Ein Agent in der VM fordert Zugangsdaten über das Tailnet seiner Welt an'
bereich: 'Grenzen und Identität'
lauf: '2.2'
stand: '2026-12-18'
order: 2
headless: true
status: aktiv
stufe: 5
redaktion:
  - {datum: '2026-12-18', issue: '#183'}
---
# UC17 — Ein Agent in der VM fordert Zugangsdaten über das Tailnet seiner Welt an

{{ design_kopf(page) }}

**Verhältnis zu {{ ref("UC13") }}:** {{ ref("UC13") }} stammt aus dem eingefrorenen Designlauf 1 und lässt den Transport offen. Dieser Use Case ergänzt {{ ref("UC13") }} für den Weg über das Tailnet ({{ ref("D81") }}). Wo beide sich unterscheiden, gilt dieser Use Case.

**Akteure:** Agent in der VM, `a38 mcp` in der VM, Knoten der Welt im Daemon, Daemon, Mensch.

**Auslöser:** Der Agent läuft in einer VM einer Welt und braucht Zugangsdaten.

**Vorbedingung:** Die Welt ist eingerichtet, und ihr Knoten läuft ({{ ref("UC18") }}). Die VM ist aufgenommen ({{ ref("UC19") }}). `a38 mcp` kennt Adresse und Port des Knotens der Welt als Startwert.

```mermaid
sequenceDiagram
    autonumber
    participant A as Agent in vm-beispiel
    participant M as a38 mcp (VM)
    participant N as Knoten von welt-a<br/>(im Daemon)
    participant D as Daemon
    actor H as Mensch
    A->>M: request_credentials oder<br/>run_with_credentials
    M->>N: TCP über das Tailnet von welt-a<br/>tag:agent → tag:a38-host:8438
    N->>D: Verbindung angenommen
    D->>N: WhoIs(Quelladresse)
    N-->>D: Knoten-ID, Tags, Sharer
    D->>D: Welt = annehmender Knoten<br/>Tag, Sharer, Zuordnung prüfen
    D->>D: Projekt und Name der VM<br/>aus der Zuordnung
    D->>D: Grenze der Welt, Policy,<br/>Weg je Umgebung
    Note over D: Audit: Anfrage (way, world,<br/>node_id, vm_name, tags)
    D->>H: Freigabeanfrage<br/>geprüft: Welt, VM, Projekt
    H-->>D: Auswahl und Touch ID
    Note over D: Audit: Entscheidung, Grant, Auslieferung
    D-->>M: Antwort wie lokal
    M-->>A: MCP-Antwort
```

**Ablauf:**

1. Der Agent ruft `request_credentials` oder `run_with_credentials` auf.
2. `a38 mcp` verbindet sich über das Tailnet mit dem Knoten der Welt. Die Policy der Welt erlaubt nur diese Verbindung.
3. Der Knoten nimmt an. Der Daemon fragt `WhoIs` und prüft Tag, Sharer und Zuordnung ({{ ref("D84") }}). Die Welt ist der Knoten, der annahm ({{ ref("D83") }}).
4. Der Daemon nimmt Projekt und Namen der VM aus der Zuordnung ({{ ref("D92") }}). Er vergibt die Kennung der Sitzung ({{ ref("D25") }}).
5. Der Daemon prüft die Grenze der Umgebungen der Welt ({{ ref("D88") }}), die Policy ({{ ref("D28") }}) und den Weg je Umgebung ({{ ref("D62") }}).
6. Weiter wie {{ ref("UC1") }} oder {{ ref("UC15") }}: Bündel, Freigabeanfrage, Touch ID, Grant, Auslieferung. Die Freigabeanfrage zeigt Welt und VM als geprüfte Fakten.
7. Jedes Ereignis im Audit-Log nennt Weg, Welt, Knoten-ID, Namen der VM und Tags ({{ ref("D90") }}).

**Abweichungen:**

- Der Knoten wird abgelehnt, oder die Welt ist nicht bereit: {{ ref("UC20") }}.
- Ein Zugangsdatum liegt außerhalb der Grenze der Welt: `not_allowed` ohne Freigabeanfrage ({{ ref("D88") }}).
- Die Welt nennt test: Ein Grant hat die Bindung `command`. Jedes neue Kommando braucht eine Freigabe.
- Der Agent nennt eine andere Welt: Der Daemon prüft trotzdem die Welt des Knotens ({{ ref("D4") }}).

**Ergebnis:** Der Agent erhält die Zugangsdaten wie lokal. Die VM enthält kein Werkzeug von 1Password ({{ ref("D2") }}). Der Personal Assistant ist nicht beteiligt ({{ ref("D82") }}).

**Grenze:** Die VM ist die Sitzung ({{ ref("D81") }}). Zwei Agents in derselben VM haben dieselbe Identität. Ein Agent mit Root-Recht kopiert den Knotenschlüssel der VM ({{ ref("RI17") }}). Beim exec-Weg erreicht der Wert die VM ({{ ref("RI19") }}). Was der Agent erlebt, wenn der Mac schläft, ist offen ({{ ref("G55") }}, {{ ref("G9") }}).
