---
render_macros: true
id: 'D116'
titel: 'Die App kommt aus Xcode für den Test und danach Ad hoc auf das Gerät, mit dem Konto der Developer ID'
bereich: 'Betrieb und Release'
lauf: '2.3'
stand: '2026-12-18'
order: 15
headless: true
status: gueltig
use_cases: [UC21]
beleg:
  wer: Stefan
  datum: '2026-12-18'
---
# D116 — Die App kommt aus Xcode für den Test und danach Ad hoc auf das Gerät, mit dem Konto der Developer ID

{{ design_kopf(page) }}

**Entscheidung:** Die App kommt in zwei Schritten auf das Gerät.

1. Für den Test kommt die App aus Xcode direkt auf ein registriertes Gerät.
2. Danach kommt sie als Build mit einem Ad-hoc-Profil. Die CI signiert diesen Build ({{ ref("D117") }}).

Beide Schritte nutzen das Entwicklerkonto, das schon die Developer ID der Freigabe-App trägt.

**Veröffentlichung:** Veröffentlicht Stefan die App, kommt sie öffentlich über TestFlight. Der Weg ist nicht entworfen ({{ ref("G81") }}).

**Voraussetzung:** Das Framework aus dem Spike verlangt iOS 18.1 oder neuer.

**Offen:** Ein abgelaufenes Profil sperrt die App ({{ ref("G67") }}).

**Verworfen:** Ad hoc von Anfang an. TestFlight vor einer Veröffentlichung: Jeder Build läuft nach 90 Tagen ab. Ein eigenes Entwicklerkonto.

**Quelle:** Bericht „App für die Freigabe auf dem Gerät“ ([Pull Request 199](https://github.com/seletz/passierschein/pull/199)), Abschnitt „Aufwand und Betrieb“. Antwort von Stefan am 2026-12-18 auf der Entscheidungsseite, Fragen A7 und A8; Anmerkung zu A7: „TestFlight wenn wir veröffentlichen, public.“.
