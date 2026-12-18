---
render_macros: true
id: 'T85'
titel: 'Die CI baut die App für iOS ohne Signatur und ohne Geheimnis'
bereich: 'Betrieb und Release'
lauf: '2.3'
stand: '2026-12-18'
order: 8
headless: true
status: aktiv
umsetzung: zu-bauen
beweist: [F39, D117, D116, D104]
---
# T85 — Die CI baut die App für iOS ohne Signatur und ohne Geheimnis

{{ design_kopf(page) }}

**Form:** Task in der CI und Prüfung des Workflows.

**Schritte:**

1. Der Task baut die App für den Simulator und führt ihre Tests aus.
2. Der Test liest den Workflow und sucht nach Geheimnissen für iOS und APNs.
3. Der Test listet die Dateien eines Release.
4. Der Test sucht die Adresse `log.tailscale.com` im gebauten TailscaleKit.

**Erwartung:** 1 gelingt ohne Zertifikat und Profil. 2 findet keines. 3 enthält keine App für iOS. 4 findet nichts.

**Scheitert, wenn:** der Bau in der CI ein Geheimnis braucht, oder die App Logs an Tailscale sendet.

Belegt: {{ ref("F39") }}, {{ ref("D117") }}, {{ ref("D116") }}, {{ ref("D104") }}.
