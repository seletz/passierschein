---
render_macros: true
id: 'G61'
titel: 'Welche kanonische Form des Audit-Logs die Felder des Tailnet-Wegs trägt, ist offen'
bereich: 'Audit'
lauf: '2.2'
stand: '2026-12-18'
order: 7
headless: true
type: Gap
kind: design
status: offen
redaktion:
  - {datum: '2026-12-18', issue: '#183'}
register:
  owner: Stefan
---
# G61 — Welche kanonische Form des Audit-Logs die Felder des Tailnet-Wegs trägt, ist offen

{{ design_kopf(page) }}

{{ ref("D90") }} nimmt die Felder `way`, `world`, `node_id`, `vm_name` und `tags` in die Hash-Kette auf ({{ ref("D37") }}). {{ ref("D90") }} nennt keine kanonische Form und keinen Versionstext für diese Einträge.

Pull Request 185 baut für das Konto im Audit-Log eine neue kanonische Form mit dem Versionstext `a38-audit-v3`. Dort ist sie eine Annahme. Der Versionstext `a38-audit-v3` ist damit vergeben. Die Felder des Tailnet-Wegs können diese Form nicht stillschweigend erweitern.

Optionen:

- **Eigene Form nach v3:** Ein Eintrag mit Feldern des Tailnet-Wegs nutzt eine eigene, spätere Form, etwa `a38-audit-v4`. Ein lokaler Eintrag behält seine Form.
- **Gemeinsame Form mit optionalen Feldern:** Eine Form trägt Konto und Felder des Tailnet-Wegs. Fehlt ein Feld, steht es nicht in der kanonischen Form.

Bedingung für jede Option: Ein Eintrag ohne Felder des Tailnet-Wegs behält seine Form. Das gilt für jeden bestehenden Eintrag und für jede lokale Anfrage über den Unix-Socket. `a38 audit verify` prüft eine bestehende Kette danach unverändert.

Offene Fragen:

- Welche Option gilt?
- Hängt die Antwort davon ab, ob Stefan die Form aus Pull Request 185 bestätigt?
- Braucht `way: unix` einen Platz in der kanonischen Form, oder fehlt das Feld bei einer lokalen Anfrage ganz?

**Quelle:** Hinweis des Koordinators zu [Pull Request 188](https://github.com/seletz/passierschein/pull/188), Abgleich mit Pull Request 185.
