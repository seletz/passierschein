---
render_macros: true
id: 'D94'
titel: 'Das 1Password-Backend ersetzt einen verlorenen Client des SDK selbst, höchstens einmal je Wartezeit'
bereich: 'Backends'
lauf: '2.2'
stand: '2026-12-18'
order: 14
headless: true
status: gueltig
use_cases: [UC1, UC2]
beleg:
  wer: Stefan
  datum: '2026-12-18'
  quelle: ['#198']
---
# D94 — Das 1Password-Backend ersetzt einen verlorenen Client des SDK selbst, höchstens einmal je Wartezeit

{{ design_kopf(page) }}

**Entscheidung:**

1. **Neuer Client:** Das 1Password-Backend ersetzt einen verlorenen Client des SDK selbst. Ein Neustart des Daemons ist nicht nötig. Die Regel gilt je Konto ({{ ref("D73") }}).
2. **Wartezeit:** Das Backend meldet sich höchstens einmal in 30 Sekunden an. Die Wartezeit gilt nach einer gescheiterten und nach einer gelungenen Anmeldung.
3. **Die Klasse des Fehlers entscheidet:**

| Klasse des Fehlers | Folge für den Client | Grund |
|---|---|---|
| `authentication` | Das Backend verwirft ihn sofort. | 1Password lehnt das Token oder die Sitzung ab. Ein weiterer Aufruf belastet nur das Rate Limit. |
| `sdk_core` (neu) | Das Backend verwirft ihn sofort. | Der Kern des SDK hat den Aufruf abgebrochen. Der Client ist tot. |
| `network`, `timeout`, `unknown`, Abbruch durch den Aufrufer | Das Backend ersetzt ihn beim nächsten Aufruf nach der Wartezeit. Bis dahin nutzt es ihn weiter. | Der Client kann tot sein oder sich erholen. |
| `not_found`, `rate_limit`, `input`, `integration_info`, `platform` | Er bleibt. | Der Client arbeitet, oder ein neuer Client hilft nicht. |

4. **Abgelehntes Token:** Das Konto bleibt gesperrt. Jede Anfrage innerhalb der Wartezeit endet mit `backend_locked` und erreicht 1Password nicht.
5. **Anmeldung scheitert:** Lehnt 1Password das Token ab, verwirft das Backend den alten Client. Scheitert die Anmeldung aus einem anderen Grund, bleibt der alte Client in Gebrauch.
6. **Kennungen bleiben:** Die Bindung der Referenz an Vault, Item und Feld gilt über den Wechsel des Clients hinaus ({{ ref("G30") }}).
7. **Meldung ohne Stack-Trace:** Das Backend bestimmt die Klasse ohne den Stack-Trace, den die WebAssembly-Laufzeit an die Meldung hängt.

Die Anfrage, die den Verlust bemerkt, scheitert. Das Backend wiederholt sie nicht.

**Begründung:** Das SDK meldet sich selbst neu an, wenn seine Sitzung endet. Fehlt in diesem Moment das Netz, oder endet die Zeitgrenze, hält der Kern des SDK eine interne Sperre für immer. Jeder spätere Aufruf dieses Clients scheitert. Ein neuer Client im selben Prozess arbeitet. Das ist mit dem echten Kern des SDK gemessen ([Spike: Sitzung des SDK](../../explanation/spikes/90-sitzung-des-sdk.md)). Der Stack-Trace enthält Namen wie `authenticate_session`. Deshalb meldete das Backend ein fehlendes Netz als abgelehntes Token und riet zu einem neuen Token.

**Verworfen:** Ein neuer Client nach jedem Fehler: Ohne Netz entsteht eine Schleife von Anmeldungen. Ein neuer Client nur nach `sdk_core`: Die Liste der Fehler eines toten Clients ist nicht vollständig bekannt. Ein Ende des Daemons mit Neustart durch launchd: Das beendet alle Grants.

**Quelle:** [Issue 198](https://github.com/seletz/passierschein/issues/198). Vorschlag aus der Entwicklung; Stefan hat ihn am 2026-12-18 im Pull Request bestätigt.
