---
render_macros: true
id: 'UC18'
titel: 'Der Mensch richtet eine Welt ein'
bereich: 'Betrieb und Release'
lauf: '2.2'
stand: '2026-12-18'
order: 3
headless: true
status: aktiv
stufe: 5
redaktion:
  - {datum: '2026-12-18', issue: '#183'}
---
# UC18 — Der Mensch richtet eine Welt ein

{{ design_kopf(page) }}

**Akteure:** Mensch, Admin-Konsole des Tailnets, `a38`, Daemon.

**Auslöser:** Der Mensch will Agents in den VMs einer Welt an `a38` anbinden.

**Vorbedingung:** Der Mensch verwaltet das Tailnet der Welt. Die VMs der Welt tragen `tag:agent`. Der Daemon läuft auf dem Mac ({{ ref("UC11") }}).

```mermaid
sequenceDiagram
    autonumber
    actor H as Mensch
    participant K as Admin-Konsole<br/>des Tailnets
    participant C as Konfiguration
    participant B as a38 (Beitritt)
    participant D as Daemon
    H->>K: tagOwners, Regel tag:agent →<br/>tag:a38-host:8438, tests
    H->>K: einmaligen Auth-Key<br/>mit tag:a38-host erzeugen
    K-->>H: Auth-Key
    H->>C: Welt eintragen: Name, Port,<br/>Tag der VMs, Umgebungen, Projekte
    H->>B: Beitritt für welt-a
    B->>H: Schlüssel über stdin (ohne Echo)
    H->>B: Auth-Key
    B->>K: Beitritt des Knotens
    K-->>B: Knoten mit tag:a38-host
    B->>B: Zustand schreiben,<br/>Schlüssel verwerfen
    H->>D: Neustart
    D->>D: Knoten von welt-a<br/>aus dem Zustand starten
    H->>D: a38 doctor
    D-->>H: Zustand je Welt
    H->>K: Auth-Key widerrufen
```

**Ablauf:**

1. Der Mensch ergänzt die Policy des Tailnets: Besitzer von `tag:a38-host`, eine Regel `tag:agent` → `tag:a38-host:<port>` und einen Abschnitt `tests` ([Spike 40](../../explanation/spikes/40-tailscale-vm-zugang.md)).
2. Der Mensch erzeugt einen einmaligen Auth-Key mit `tag:a38-host` und kurzer Laufzeit.
3. Der Mensch trägt die Welt in die Konfiguration ein: Name, Port, Tag der VMs, Umgebungen ({{ ref("D88") }}) und Projekte ({{ ref("D92") }}). Im Standard erreicht die Welt nur dev.
4. Der Mensch startet den Beitritt und gibt den Auth-Key über stdin ein ({{ ref("D86") }}). `a38` zeigt ihn nicht.
5. Der Knoten tritt bei und trägt `tag:a38-host`. `a38` schreibt den Zustand und verwirft den Schlüssel.
6. Der Mensch startet den Daemon neu ({{ ref("D49") }}). Der Daemon startet den Knoten der Welt aus dem Zustand ({{ ref("D81") }}).
7. Der Mensch prüft die Welt mit `a38 doctor` ({{ ref("G56") }}).
8. Der Mensch widerruft den Auth-Key in der Admin-Konsole. Der Widerruf entfernt den Knoten nicht.

**Abweichungen:**

- Der Schlüssel ist ungültig oder abgelaufen: Der Beitritt scheitert. Die Meldung nennt den Grund, nie den Schlüssel.
- stdin ist leer: Der Beitritt bricht ohne Zustand ab.
- Die Welt fehlt in der Konfiguration: Der Beitritt lehnt ab.
- Die Welt hat schon einen Zustand: Der Beitritt bricht ab. Er überschreibt keinen Zustand.

**Ergebnis:** Der Knoten der Welt läuft im Daemon mit `tag:a38-host`. Kein Schlüssel liegt auf dem Mac. Noch ist keine VM aufgenommen ({{ ref("UC19") }}).

**Offen:** Wo der Zustand liegt und wer den Beitritt ausführt ({{ ref("G57") }}). Ob der Neustart ohne Schlüssel im echten Tailnet gelingt und die Policy greift ({{ ref("G59") }}). Was `a38 doctor` je Welt zeigt ({{ ref("G56") }}).
