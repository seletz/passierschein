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
  notiz: zu bestätigen durch Stefan
  annahme: true
---
# D116 — Die App kommt aus Xcode für den Test und danach Ad hoc auf das Gerät, mit dem Konto der Developer ID

{{ design_kopf(page) }}

**Entscheidung (Annahme):** Die App kommt in zwei Schritten auf das Gerät (Fragen A7 und A8).

1. Für den ersten Test installiert Stefan die App aus Xcode auf einem registrierten Gerät.
2. Für den Betrieb installiert er einen Build mit einem Ad-hoc-Profil.

Beide Schritte nutzen das Entwicklerkonto, das schon die Developer ID der Freigabe-App trägt.

**Optionen für die Verteilung (A7):**

| Option | Ablauf | Bewertung |
|---|---|---|
| **Xcode, dann Ad hoc (Vorschlag)** | höchstens etwa ein Jahr | ruhig; Installation von Hand |
| TestFlight, interne Tester | 90 Tage je Build | Update ohne Kabel; alle 90 Tage ein Build; App Store Connect weist TailscaleKit heute ab |
| App Store | keiner | Prüfung durch Apple; nicht sinnvoll für einen Benutzer |

**Optionen für das Konto (A8):** **Konto der Developer ID (Vorschlag)**; eigenes Konto. Ein kostenloses Konto scheidet aus, weil es keine Mitteilungen erlaubt.

**Voraussetzung:** Das Framework aus dem Spike verlangt iOS 18.1 oder neuer.

**Offen:** Ein abgelaufenes Profil sperrt die App ({{ ref("G67") }}).

**Quelle:** Bericht „App für die Freigabe auf dem Gerät“ ([Pull Request 199](https://github.com/seletz/passierschein/pull/199)), Abschnitt „Aufwand und Betrieb“.
