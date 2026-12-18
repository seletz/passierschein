---
render_macros: true
id: 'G59'
titel: 'Policy je Welt und Neustart ohne Beitrittsschlüssel sind nur in einem echten Tailnet prüfbar'
bereich: 'Grenzen und Identität'
lauf: '2.2'
stand: '2026-12-18'
order: 11
headless: true
type: Gap
kind: design
status: offen
redaktion:
  - {datum: '2026-12-18', issue: '#183'}
register:
  owner: Stefan
---
# G59 — Policy je Welt und Neustart ohne Beitrittsschlüssel sind nur in einem echten Tailnet prüfbar

{{ design_kopf(page) }}

Der Spike lief nur gegen einen Testserver im Testprozess. Der Testserver verteilt eine Paketregel, die alles erlaubt. Er verlangt den Auth-Key bei jeder Anmeldung. Mehrere Aussagen von {{ ref("D81") }}, {{ ref("D84") }} und {{ ref("D86") }} sind deshalb nur im echten Tailnet prüfbar. Nur Stefan führt diesen Test aus.

Zu prüfen:

- Ein Knoten des Daemons startet nach dem Beitritt ohne Schlüssel aus dem Zustand ({{ ref("D86") }}).
- Die Policy je Welt mit `tag:agent` → `tag:a38-host:<port>` und dem Abschnitt `tests` lässt nur die VMs durch.
- Der Knoten von `pa` und die Geräte des Menschen erreichen den Knoten des Daemons nicht.
- Drei Knoten des Daemons laufen neben dem Tailscale-Client des Mac.
- Das Verhalten nach dem Schlaf und ohne Internet ({{ ref("G55") }}).
- Ein geteilter Knoten wird abgelehnt.
- Die Schritte aus dem [Testplan von Spike 40](../../explanation/spikes/40-tailscale-vm-zugang.md#testplan).

Offene Frage: Wann läuft der Test, und welcher Bericht schließt diesen Gap?

**Quelle:** Bericht [Anfrage über das Tailnet](../../explanation/spikes/70-anfrage-ueber-das-tailnet.md), Offene Punkte; Stefan am 2026-12-12 in [Issue 181](https://github.com/seletz/passierschein/issues/181): Tests im echten Tailnet durch den Eigentümer.
