---
render_macros: true
id: 'D139'
titel: 'Ein wartender Versuch läuft ab, und der Mensch kann ihn verwerfen'
bereich: 'Betrieb und Release'
lauf: '2.2'
stand: '2026-12-18'
order: 15
headless: true
status: gueltig
use_cases: [UC19]
beleg:
  quelle: ['#205']
  notiz: zu bestätigen durch Stefan
  annahme: true
---
# D139 — Ein wartender Versuch läuft ab, und der Mensch kann ihn verwerfen

{{ design_kopf(page) }}

**Entscheidung (Annahme):** Ein wartender Versuch ({{ ref("D87") }}) endet auf drei Wegen: durch die Aufnahme, durch Ablauf oder durch das Verwerfen. Der Eigentümer bestätigt das oder wählt eine Alternative.

1. **Ablauf:** Der Versuch verlässt die Liste 24 Stunden nach dem ersten Versuch. Weitere Versuche verlängern die Zeit nicht. Danach wartet die VM mit ihrem nächsten Versuch neu.
2. **Verwerfen:** Der Mensch verwirft einen Versuch mit `a38 world discard` oder im Dialog von `a38 tui`. Der Platz ist sofort frei. Der Befehl läuft nur über den Admin-Socket ({{ ref("D85") }}).
3. **Abgelehnt:** Der Daemon merkt sich die verworfene VM 24 Stunden als `rejected`. In dieser Zeit wartet sie nicht neu. `a38 world vms` und der Reiter der Welten zeigen sie mit dem Ende der Zeit. Der Mensch kann sie trotzdem aufnehmen.
4. **Speicher:** Beides liegt nur im Speicher. Ein Neustart des Daemons vergisst es, wie in {{ ref("D91") }} Punkt 5. Je Welt warten höchstens 16 VMs. Je Welt merkt sich der Daemon höchstens 64 abgelehnte VMs; die älteste weicht.
5. **Antwort:** Die VM erhält in jedem Fall dieselbe Antwort `peer_rejected`. Sie erfährt nicht, ob der Mensch sie verworfen hat.

**Verhältnis zu {{ ref("D91") }}:** {{ ref("D91") }} Punkt 5 nennt die feste Obergrenze und das Ende durch einen Neustart. Diese Entscheidung ergänzt zwei Wege ohne Neustart und ersetzt {{ ref("D91") }} nicht.

**Grenze:** Wer im Tailnet viele Knoten mit dem Tag der VMs anlegt, füllt die Liste immer wieder. Der Mensch verwirft dann jeden Versuch einzeln. Gegen viele Knoten hilft nur die Verwaltung des Tailnets.

**Alternativen:**

- Der älteste Versuch weicht einem neuen. Dann verdrängt ein Fremder den Versuch, den der Mensch gerade prüft.
- Die Ablehnung steht in der Konfiguration und gilt auf Dauer. Dann braucht sie einen eigenen Schlüssel und einen Befehl zum Aufheben.

**Begründung:** Ohne Ablauf sperren 16 alte Versuche die Aufnahme bis zum Neustart des Daemons, und der Neustart beendet alle Grants ({{ ref("D49") }}). 24 Stunden lassen Zeit bis zum nächsten Arbeitstag.

**Quelle:** [Issue 205](https://github.com/seletz/passierschein/issues/205), Befund der unabhängigen Prüfung. Annahme aus der Entwicklung.
