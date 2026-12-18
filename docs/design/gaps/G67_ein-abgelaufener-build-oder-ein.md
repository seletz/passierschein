---
render_macros: true
id: 'G67'
titel: 'Ein abgelaufener Build oder ein abgelaufenes Profil sperrt die Freigabe auf dem Gerät'
bereich: 'Betrieb und Release'
lauf: '2.3'
stand: '2026-12-18'
order: 7
headless: true
type: Gap
kind: design
status: offen
register:
  owner: Stefan
---
# G67 — Ein abgelaufener Build oder ein abgelaufenes Profil sperrt die Freigabe auf dem Gerät

{{ design_kopf(page) }}

Ein Profil gilt höchstens etwa ein Jahr. Danach startet die App nicht mehr. Das Popup am Mac bleibt.

Offene Fragen:

- Wer warnt vor dem Ablauf? Vorschlag: Die App nennt ihr Ablaufdatum bei jeder Verbindung. `a38 doctor` warnt 30 Tage vorher.
- Bleibt der Schlüssel in der Secure Enclave erhalten, wenn Stefan einen neuen Build über den alten installiert?
- Läuft der APNs-Schlüssel oder die Mitgliedschaft ab, und wie zeigt sich das im Daemon?
- Prüft der Daemon die Version der App, wenn sich das Format der Bindung ändert?

**Quelle:** Bericht „App für die Freigabe auf dem Gerät“ ([Pull Request 199](https://github.com/seletz/passierschein/pull/199)), Abschnitt „Aufwand und Betrieb“.
