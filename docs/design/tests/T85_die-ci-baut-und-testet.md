---
render_macros: true
id: 'T85'
titel: 'Die CI baut und testet die App ohne Geheimnis und signiert sie nur in einem geschützten Job'
bereich: 'Betrieb und Release'
lauf: '2.3'
stand: '2026-12-18'
order: 8
headless: true
status: aktiv
umsetzung: zu-bauen
beweist: [F39, D117, D137, D116, D104]
---
# T85 — Die CI baut und testet die App ohne Geheimnis und signiert sie nur in einem geschützten Job

{{ design_kopf(page) }}

**Form:** Task in der CI und Prüfung des Workflows.

**Schritte:**

1. Der Task für Pull Requests baut die App für den Simulator und führt ihre Tests aus.
2. Der Test liest die Workflows und sucht nach Geheimnissen für iOS und APNs.
3. Der geschützte Job signiert einen Build. Der Test prüft Signatur, Profil und Kennung der App.
4. Der Test listet die Dateien eines Release.
5. Der Test sucht die Adresse `log.tailscale.com` im gebauten TailscaleKit.

**Erwartung:** 1 gelingt ohne Zertifikat und Profil. 2 findet Geheimnisse für iOS nur im geschützten Job und nirgends einen APNs-Schlüssel. 3 gelingt; das Log nennt kein Geheimnis. 4 enthält keine App für iOS. 5 findet nichts.

**Scheitert, wenn:** ein Pull Request ein Geheimnis erhält, oder die App Logs an Tailscale sendet.

Belegt: {{ ref("F39") }}, {{ ref("D117") }}, {{ ref("D137") }}, {{ ref("D116") }}, {{ ref("D104") }}.
