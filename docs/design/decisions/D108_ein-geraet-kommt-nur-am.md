---
render_macros: true
id: 'D108'
titel: 'Ein Gerät kommt nur am Mac in die Liste, mit Touch ID, Einmalcode und verglichenem Fingerabdruck'
bereich: 'Grenzen und Identität'
lauf: '2.3'
stand: '2026-12-18'
order: 22
headless: true
status: gueltig
use_cases: [UC21]
beleg:
  notiz: zu bestätigen durch Stefan
  annahme: true
---
# D108 — Ein Gerät kommt nur am Mac in die Liste, mit Touch ID, Einmalcode und verglichenem Fingerabdruck

{{ design_kopf(page) }}

**Entscheidung (Annahme):** Der Mensch nimmt ein Gerät nur am Mac auf. Die Aufnahme verlangt zweimal Touch ID in der Freigabe-App.

1. Touch ID öffnet das Fenster der Aufnahme. Der Admin-Socket allein genügt nicht.
2. Die Freigabe-App zeigt einen QR-Code mit der Adresse des Knotens, einem Einmalcode und dem Fingerabdruck des Daemons. Er trägt auch den Auth-Key für den Knoten der App ({{ ref("D121") }}).
3. Der Code gilt fünf Minuten und einmal. Das Gerät weist ihn mit einem HMAC nach und sendet ihn nie ({{ ref("D128") }}). Ein falscher HMAC schließt das Fenster.
4. Das Gerät ist danach eingetragen, aber unbestätigt. Es erhält keine Anfrage.
5. Der Mensch vergleicht den Fingerabdruck des Geräts am Mac und auf dem Gerät. Touch ID bestätigt das Gerät.

Ein Gerät nimmt nie ein anderes Gerät auf.

**Optionen:**

- **Zweimal Touch ID mit Vergleich (Vorschlag).**
- Einmal Touch ID ohne Vergleich: kürzer. Wer den Code abliest, nimmt dann sein eigenes Gerät auf.

**Grenze:** Wer den QR-Code abfotografiert, tritt dem Tailnet bei, gibt aber nichts frei ({{ ref("RI28") }}). Ein Prozess desselben macOS-Benutzers kann die Liste der Geräte in der Datei ändern ({{ ref("RI24") }}, {{ ref("RI5") }}).

**Quelle:** Bericht [Freigabe auf einem eigenen Gerät](../../explanation/spikes/80-freigabe-auf-einem-geraet.md), Abschnitt „Aufnahme des Schlüssels“; Bericht „App für die Freigabe auf dem Gerät“ ([Pull Request 199](https://github.com/seletz/passierschein/pull/199)), Abschnitt „Aufnahme“.
