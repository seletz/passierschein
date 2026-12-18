---
render_macros: true
id: 'D92'
titel: 'Das Projekt einer Anfrage aus der VM folgt aus der Zuordnung der VM, und eine Welt nennt die Projekte, die sie erreicht'
bereich: 'Grenzen und Identität'
lauf: '2.2'
stand: '2026-12-18'
order: 17
headless: true
status: gueltig
use_cases: [UC17, UC19]
beleg:
  notiz: zu bestätigen durch Stefan
  annahme: true
redaktion:
  - {datum: '2026-12-18', issue: '#183'}
---
# D92 — Das Projekt einer Anfrage aus der VM folgt aus der Zuordnung der VM, und eine Welt nennt die Projekte, die sie erreicht

{{ design_kopf(page) }}

**Entscheidung (Annahme):** Eine Anfrage aus der VM hat keine Peer-Daten eines Unix-Sockets und kein Arbeitsverzeichnis auf dem Mac ({{ ref("D25") }}, {{ ref("D49") }}). Diese Entscheidung schlägt vor:

1. Eine Welt nennt die Projekte, die ihre VMs nutzen dürfen.
2. Jede Zuordnung einer VM nennt genau ein Projekt aus dieser Liste. Der Mensch wählt es bei der Bestätigung ({{ ref("D87") }}).
3. Der Daemon nimmt das Projekt einer Anfrage aus der Zuordnung der VM. Die Allowlist des Projekts gilt unverändert ({{ ref("D28") }}).
4. Eine Zuordnung mit einem Projekt außerhalb der Liste der Welt ist ein Fehler der Konfiguration. Der Daemon startet dann nicht ({{ ref("D49") }}).
5. Das Arbeitsverzeichnis und der Pfad des Programms beim exec-Weg sind in der VM Angaben von `a38 mcp`. Der Daemon prüft sie nicht gegen die Pfade des Projekts auf dem Mac. Die Prüfung aus {{ ref("D64") }} entfällt für eine Anfrage aus der VM.

Beispiel der Konfiguration. Die Namen der Schlüssel sind ein Vorschlag:

```yaml
worlds:
  - name: welt-a
    port: 8438
    vm_tag: tag:agent
    environments: [dev]
    projects: [beispielprojekt]
    vms:
      - node_id: nBeispiel1CNTRL
        name: vm-beispiel
        project: beispielprojekt
```

**Begründung:** Das Projekt muss ein geprüfter Fakt sein. In der VM gibt es kein geprüftes Arbeitsverzeichnis. Die Zuordnung hat der Mensch bestätigt; sie ist deshalb ein geprüfter Fakt. Eine Liste je Welt verhindert, dass eine VM einer Welt das Projekt einer anderen Welt nennt.

**Offen:** Ob eine VM mehrere Projekte bedienen darf. Der Vorschlag nennt genau eines.

**Quelle:** [Issue 183](https://github.com/seletz/passierschein/issues/183), Punkt „Zuordnung einer Welt zu Projekten“. Bericht [Anfrage über das Tailnet](../../explanation/spikes/70-anfrage-ueber-das-tailnet.md), Abschnitt „Mehrere Tailnets in einem Prozess“. Vorschlag des Designlaufs; Stefan bestätigt ihn.
