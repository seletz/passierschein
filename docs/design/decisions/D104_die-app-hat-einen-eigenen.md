---
render_macros: true
id: 'D104'
titel: 'Die App hat einen eigenen Knoten im Tailnet und hängt nicht von der App von Tailscale ab'
bereich: 'Grenzen und Identität'
lauf: '2.3'
stand: '2026-12-18'
order: 20
headless: true
status: gueltig
use_cases: [UC22, UC21, UC24]
beleg:
  notiz: zu bestätigen durch Stefan
  annahme: true
---
# D104 — Die App hat einen eigenen Knoten im Tailnet und hängt nicht von der App von Tailscale ab

{{ design_kopf(page) }}

**Entscheidung (Annahme):** Die App enthält einen eigenen Knoten des Tailnets. Das Mittel ist TailscaleKit aus `libtailscale`. Die Annahme folgt der Tendenz von Stefan.

**Stand der Antworten:** Stefan hat am 2026-12-18 zu Frage A9 „Die App von Tailscale auf dem Gerät“ gewählt. Zwei Minuten später schrieb er zu Frage A10, dass er tendenziell unabhängig von der App von Tailscale sein will. Die zweite Aussage passt zu seinem Wunsch in [Issue 197](https://github.com/seletz/passierschein/issues/197). Beide Antworten widersprechen sich. Stefan bestätigt den Weg noch.

- Die App von Tailscale darf auf dem Gerät fehlen, aus sein oder in einem anderen Tailnet aktiv sein.
- Der Knoten braucht kein VPN des Geräts. Er läuft im Prozess der App.
- Der Knoten hat eine eigene Knoten-ID. Der Mensch entfernt ihn einzeln aus dem Tailnet ({{ ref("UC24") }}).
- Der Build sendet keine Logs an Tailscale. Das Mittel ist ein eigener Bau der Go-Bibliothek mit `ts_omit_logtail`, wie in {{ ref("D89") }}. TailscaleKit selbst hat keinen Schalter dafür.
- Der Zustand des Knotens liegt in einer Datei der App. Die Datei hat die Schutzklasse `complete` und fehlt in jeder Sicherung.

**Was der Spike belegt:** Der Knoten trägt nach Quelltext und Messung auf dem Mac. Er startet dort in 0,4 Sekunden aus dem Zustand. Der Spike hat ihn nicht auf iOS ausgeführt.

**Optionen:**

| Option | Vorteil | Nachteil |
|---|---|---|
| **Eigener Knoten in der App (Vorschlag)** | unabhängig vom aktiven Tailnet des Geräts; kein zweites VPN | rund 20 MB mehr Code; Beitritt je Gerät; Korrekturen von Tailscale nur mit neuem Build ({{ ref("RI29") }}) |
| App von Tailscale | kleinster Aufwand | nur ein Tailnet aktiv; die App erreicht den Daemon oft nicht |

**Rückfall:** Scheitert der eigene Knoten am echten Gerät, nutzt die App die App von Tailscale. Knoten der Freigabe, Schlüssel und Signaturen bleiben gleich. {{ ref("D121") }} und {{ ref("D122") }} entfallen dann.

**Grenze:** Der Knotenschlüssel steht im Klartext in der Datei. TailscaleKit kennt keinen Weg in den Schlüsselbund ({{ ref("RI27") }}).

**Offen:** Verhalten auf einem echten Gerät ({{ ref("G64") }}, {{ ref("G73") }}).

**Quelle:** Wunsch von Stefan am 2026-12-18 in [Issue 197](https://github.com/seletz/passierschein/issues/197); Bericht „App für die Freigabe auf dem Gerät“ ([Pull Request 199](https://github.com/seletz/passierschein/pull/199)), Abschnitt „Tailnet und Herkunft“.
