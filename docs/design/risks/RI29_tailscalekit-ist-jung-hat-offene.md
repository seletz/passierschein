---
render_macros: true
id: 'RI29'
titel: 'TailscaleKit ist jung, hat offene Fehler auf iOS und erhält Korrekturen nur mit einem neuen Build der App'
bereich: 'Betrieb und Release'
lauf: '2.3'
stand: '2026-12-18'
order: 3
headless: true
status: offen
wahrscheinlichkeit: mittel
auswirkung: mittel
behandlung: [mindern]
register:
  owner: Stefan
---
# RI29 — TailscaleKit ist jung, hat offene Fehler auf iOS und erhält Korrekturen nur mit einem neuen Build der App

{{ design_kopf(page) }}

**Beschreibung:** Die App enthält den Code von Tailscale selbst. Ein Fehler darin sperrt die Freigabe auf dem Gerät. Eine Sicherheitskorrektur erreicht das Gerät erst, wenn die CI neu baut und Stefan den Build installiert. Im Standard sendet der Code Logs an Tailscale.

**Bewertung:** Die Wahrscheinlichkeit ist mittel: Ein Fehler nach dem Anhalten der App ist offen gemeldet ({{ ref("G73") }}). Die Auswirkung ist mittel: Das Popup am Mac bleibt, aber eine Lücke im Knoten bleibt länger offen.

**Auslöser:** Eine Sicherheitskorrektur in `tailscale.com`, eine neue Version von iOS oder ein Bau ohne `ts_omit_logtail`.

**Maßnahme:** Eigener Bau aus einem festen Commit ohne Upload von Logs ({{ ref("D104") }}, {{ ref("D117") }}); {{ ref("T85") }} prüft die fehlende Adresse. Neuer Knoten je Öffnen ({{ ref("D122") }}). Rückfall auf die App von Tailscale. Ein eigenes Tailnet begrenzt den Schaden ({{ ref("D105") }}).

**Revisit:** nach dem Test am echten Gerät und bei jeder Sicherheitskorrektur in Tailscale.

**Quelle:** Bericht „App für die Freigabe auf dem Gerät“ ([Pull Request 199](https://github.com/seletz/passierschein/pull/199)), Abschnitt „Was der eigene Knoten kostet“.
