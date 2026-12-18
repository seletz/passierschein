---
render_macros: true
id: 'D121'
titel: 'Der Knoten der App tritt dem Tailnet mit einem einmaligen Auth-Key aus dem QR-Code der Aufnahme bei'
bereich: 'Grenzen und Identität'
lauf: '2.3'
stand: '2026-12-18'
order: 23
headless: true
status: gueltig
use_cases: [UC21]
beleg:
  notiz: zu bestätigen durch Stefan
  annahme: true
---
# D121 — Der Knoten der App tritt dem Tailnet mit einem einmaligen Auth-Key aus dem QR-Code der Aufnahme bei

{{ design_kopf(page) }}

**Entscheidung (Annahme):** Der QR-Code der Aufnahme trägt einen Auth-Key des Tailnets der Freigabe. Der Knoten der App tritt damit einmal bei.

- Stefan erzeugt den Auth-Key in der Admin-Konsole des Tailnets. Der Auth-Key gilt einmal und kurz, ist vorab genehmigt und trägt einen eigenen Tag, etwa `tag:a38-geraet`.
- Stefan gibt den Auth-Key in der Ansicht der Aufnahme ein. Die Eingabe bleibt verdeckt.
- Der Daemon und die App verwerfen den Auth-Key nach dem Beitritt oder mit dem Ende des Fensters. Er steht nie in Konfiguration, Zustand, Log, Audit-Log oder einer Fehlermeldung.
- Ein späterer Start des Knotens braucht keinen Auth-Key.
- Der Auth-Key nimmt kein Gerät auf. Das tun nur Einmalcode, Fingerabdruck und Touch ID ({{ ref("D108") }}).

**Verhältnis zu {{ ref("D86") }}:** {{ ref("D86") }} verbietet, den Beitrittsschlüssel einer Welt anzuzeigen. Der QR-Code zeigt hier einen anderen Schlüssel, aber er zeigt ihn. Das ist eine Ausnahme nur für das Gerät. {{ ref("D86") }} bleibt für die Knoten des Daemons unverändert.

**Optionen:**

| Option | Vorteil | Nachteil |
|---|---|---|
| **Auth-Key im QR-Code (Vorschlag)** | ein Scan; mit Tag läuft der Knotenschlüssel nicht ab | Der Schlüssel ist kurz auf dem Bildschirm sichtbar ({{ ref("RI28") }}). |
| Anmeldung im Browser in der App | kein Schlüssel auf dem Bildschirm | Der Knoten trägt die Identität des Benutzers. Er läuft im Standard nach 180 Tagen ab. |

**Quelle:** Bericht „App für die Freigabe auf dem Gerät“ ([Pull Request 199](https://github.com/seletz/passierschein/pull/199)), Abschnitt „Ablage und Beitritt“.
