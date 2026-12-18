---
render_macros: true
id: 'D138'
titel: 'Eine neue Sitzung einer VM ersetzt ihre alte Sitzung mit demselben Namen'
bereich: 'Grenzen und Identität'
lauf: '2.2'
stand: '2026-12-18'
order: 20
headless: true
status: gueltig
use_cases: [UC17]
beleg:
  quelle: ['#205']
  notiz: zu bestätigen durch Stefan
  annahme: true
---
# D138 — Eine neue Sitzung einer VM ersetzt ihre alte Sitzung mit demselben Namen

{{ design_kopf(page) }}

**Entscheidung (Annahme):** Meldet sich eine VM mit dem Namen einer Sitzung, die sie schon hat, beendet der Daemon die alte Sitzung. Der Eigentümer bestätigt das oder wählt die Alternative.

1. **Gilt für:** Sitzungen derselben VM, also derselben Welt mit derselben Knoten-ID ({{ ref("D83") }}). Lokale Sitzungen behalten die Regel aus {{ ref("D25") }}: Beide Sitzungen enden mit `session_name_conflict`. Eine Sitzung ohne Namen ersetzt keine andere.
2. **Reihenfolge:** Zuerst enden die Verbindung, die offenen Anfragen und die Grants der alten Sitzung ({{ ref("D33") }}). Erst danach beginnt die neue Sitzung. Sie erbt keinen Grant. Der Daemon wartet höchstens 5 Sekunden auf das Ende.
3. **Audit-Log:** Das Ende der alten Grants steht dort wie bei jedem anderen Ende einer Sitzung.

**Folge:** Zwei laufende Agents in derselben VM mit demselben Namen verdrängen sich gegenseitig. `a38 mcp` verbindet sich beim nächsten Aufruf neu. Jeder Wechsel kostet die Grants, und der Mensch sieht neue Freigabeanfragen. Die Logzeile `session started` nennt die Zahl der ersetzten Sitzungen. Agents in derselben VM brauchen deshalb verschiedene Namen.

**Alternative:** Die Regel aus {{ ref("D25") }} gilt auch in der VM. Dann blockiert eine VM nach einem Abbruch sich selbst: Der Daemon bemerkt eine verschwundene VM erst nach 2 Minuten.

**Begründung:** Eine VM verschwindet im Alltag ohne Abmeldung, zum Beispiel bei einem Neustart oder wenn ihr Netz wechselt. Die alte Sitzung ist dann tot, aber der Daemon kann das nicht erkennen. Agents in derselben VM haben ohnehin dieselbe Identität ({{ ref("UC17") }}); der Ersatz gibt keinem mehr Rechte.

**Quelle:** [Issue 205](https://github.com/seletz/passierschein/issues/205), Befund der unabhängigen Prüfung. Annahme aus der Entwicklung.
