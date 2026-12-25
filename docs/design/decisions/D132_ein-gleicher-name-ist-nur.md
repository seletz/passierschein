---
render_macros: true
id: 'D132'
titel: 'Ein gleicher Name ist nur zwischen Sitzungen derselben Herkunft ein Konflikt'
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
# D132 — Ein gleicher Name ist nur zwischen Sitzungen derselben Herkunft ein Konflikt

{{ design_kopf(page) }}

**Entscheidung (Annahme):** Ein gleicher Name der Sitzung ist nur dann ein Konflikt, wenn beide Sitzungen dieselbe Herkunft haben. Der Eigentümer bestätigt das oder wählt einen gemeinsamen Namensraum.

1. **Herkunft:** Alle lokalen Sitzungen haben eine gemeinsame Herkunft. Jede VM ist eine eigene Herkunft; der Schlüssel ist die Welt mit der Knoten-ID ({{ ref("D83") }}).
2. **Gleiche Herkunft:** Zwischen lokalen Sitzungen gilt {{ ref("D25") }} unverändert. Die Anfragen beider Sitzungen enden mit `session_name_conflict`. Innerhalb einer VM ersetzt die neue Sitzung die alte ({{ ref("D138") }}).
3. **Verschiedene Herkunft:** Beide Sitzungen arbeiten weiter. Die Freigabeanfrage und das Audit-Log nennen bei einer VM die Welt und den Namen der VM als geprüfte Fakten. Der Mensch unterscheidet die Sitzungen daran.

**Verhältnis zu {{ ref("D25") }}:** {{ ref("D25") }} nimmt in Kauf, dass eine Sitzung eine andere blockiert, indem sie deren Namen nennt. Die Entscheidung stammt aus der Zeit vor den VMs. Diese Entscheidung engt sie für die VMs ein und ersetzt sie nicht.

**Alternative:** Ein gemeinsamer Namensraum. Dann blockiert eine aufgenommene VM jede lokale Sitzung und jede VM einer anderen Welt, deren Namen sie errät.

**Begründung:** Eine VM ist weniger vertrauenswürdig als ein lokaler Agent. Sie soll die Arbeit außerhalb der VM nicht anhalten können. Der Name trägt keinen Grant; die Trennung gibt deshalb keinen Zugriff.

**Quelle:** [Issue 205](https://github.com/seletz/passierschein/issues/205), Befund der unabhängigen Prüfung. Annahme aus der Entwicklung.
