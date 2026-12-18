---
render_macros: true
id: 'G72'
titel: 'Das Verhalten von Schlüssel, Biometrie und Mitteilung ist auf keinem echten Gerät geprüft'
bereich: 'Oberflächen'
lauf: '2.3'
stand: '2026-12-18'
order: 5
headless: true
type: Gap
kind: design
status: offen
register:
  owner: Stefan
---
# G72 — Das Verhalten von Schlüssel, Biometrie und Mitteilung ist auf keinem echten Gerät geprüft

{{ design_kopf(page) }}

Die Berichte belegen das Verhalten von iOS aus der Dokumentation. Kein Spike hat ein echtes Gerät, ein Entwicklerkonto oder den Push-Dienst benutzt.

Nur ein Test von Stefan beantwortet diese Fragen ({{ ref("T84") }}):

- Verlangt der Schlüssel Biometrie, ohne den Gerätecode anzubieten?
- Macht eine neue Biometrie den Schlüssel wirklich ungültig?
- Prüft Go die Signatur der echten Secure Enclave?
- Nimmt der Push-Dienst die Nachricht an, und wie lange dauert es bis zur Anzeige?
- Durchbricht die Mitteilung den Fokus, und soll sie das?
- Leitet das System die Mitteilung an die Uhr weiter?

Scheitert der erste Punkt, trägt {{ ref("D106") }} nicht. Stefan entscheidet dann neu.

**Quelle:** Bericht [Freigabe auf einem eigenen Gerät](../../explanation/spikes/80-freigabe-auf-einem-geraet.md) und Bericht „App für die Freigabe auf dem Gerät“ ([Pull Request 199](https://github.com/seletz/passierschein/pull/199)), jeweils Abschnitt „Offene Punkte“.
