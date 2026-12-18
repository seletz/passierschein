---
render_macros: true
id: 'RI26'
titel: 'Die zweite Plattform bindet Pflege und fällt ohne Pflege aus'
bereich: 'Betrieb und Release'
lauf: '2.3'
stand: '2026-12-18'
order: 2
headless: true
status: offen
wahrscheinlichkeit: hoch
auswirkung: niedrig
behandlung: [mindern]
register:
  owner: Stefan
---
# RI26 — Die zweite Plattform bindet Pflege und fällt ohne Pflege aus

{{ design_kopf(page) }}

**Beschreibung:** Die App braucht neue Builds, Profile, Geräte und Anpassungen an neue Versionen von iOS. Dazu kommt der Code von Tailscale in der App. {{ ref("RI10") }} beschreibt das Wachstum des Projekts.

**Bewertung:** Die Wahrscheinlichkeit ist hoch. Die Auswirkung ist niedrig: Fällt die App aus, bleibt das Popup am Mac.

**Auslöser:** Ein abgelaufenes Profil ({{ ref("G67") }}), eine neue Version von iOS oder eine Sicherheitskorrektur in Tailscale.

**Maßnahme:** Eine kleine App ohne eigene Policy. Gemeinsamer Swift-Code mit der Freigabe-App. Bau, Tests und Signatur in der CI ({{ ref("D117") }}). Keine App für watchOS ({{ ref("D118") }}).

**Revisit:** nach dem ersten Wechsel des Profils.

**Quelle:** Bericht „App für die Freigabe auf dem Gerät“ ([Pull Request 199](https://github.com/seletz/passierschein/pull/199)), Risiken (Entwürfe).
