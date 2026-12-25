---
render_macros: true
id: 'D130'
titel: 'a38 mcp in der VM nimmt die Adresse des Daemons als Startwert und liest keine Konfigurationsdatei'
bereich: 'Grenzen und Identität'
lauf: '2.2'
stand: '2026-12-18'
order: 19
headless: true
status: gueltig
use_cases: [UC17]
beleg:
  quelle: ['#205']
  notiz: zu bestätigen durch Stefan
  annahme: true
---
# D130 — a38 mcp in der VM nimmt die Adresse des Daemons als Startwert und liest keine Konfigurationsdatei

{{ design_kopf(page) }}

**Entscheidung (Annahme):** `a38 mcp` in der VM bekommt die Adresse des Knotens seiner Welt als Startwert ({{ ref("D81") }}, {{ ref("UC17") }}). Der Eigentümer bestätigt die Namen oder wählt andere.

1. **Quelle:** Das Argument `--address HOST:PORT` gilt vor der Umgebungsvariable `A38_ADDRESS`. Das Muster entspricht dem Namen der Sitzung ({{ ref("D25") }}).
2. **Form:** Host und Port sind Pflicht. Der Host ist eine Adresse oder ein Name im Tailnet. Eine falsche Form beendet `a38 mcp` beim Start mit Exit-Code 2.
3. **Keine Konfigurationsdatei:** Mit einer Adresse liest `a38 mcp` keine Konfigurationsdatei. In der VM liegt keine.
4. **Lokaler Daemon:** `--config` wählt den Daemon auf demselben Rechner und gilt vor `A38_ADDRESS`. `--config` und `--address` zusammen sind ein Fehler.
5. **Arbeitsverzeichnis:** Die Prüfung aus {{ ref("D64") }} entfällt in `a38 mcp`, wie {{ ref("D92") }} es für die VM vorsieht.

**Alternativen:** Eine kleine Konfigurationsdatei in der VM. Oder eine Suche nach dem Knoten mit `tag:a38-host` über den Tailscale-Client der VM; `a38 mcp` hängt dann von dessen Schnittstelle ab.

**Grenze:** `a38 mcp` prüft nicht, wer unter der Adresse antwortet. Die Verbindung hat außerhalb des Tailnets keine Verschlüsselung. Die Adresse muss deshalb zum Tailnet der Welt gehören.

**Begründung:** Die Adresse ist der einzige Wert, den `a38 mcp` in der VM braucht. Projekt, Name der VM und Umgebungen kennt der Daemon aus geprüften Fakten.

**Quelle:** [Issue 205](https://github.com/seletz/passierschein/issues/205). Annahme aus der Entwicklung.
