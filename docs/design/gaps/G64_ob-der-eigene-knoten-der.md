---
render_macros: true
id: 'G64'
titel: 'Ob der eigene Knoten der App auf einem echten Gerät trägt, ist nicht gemessen'
bereich: 'Grenzen und Identität'
lauf: '2.3'
stand: '2026-12-18'
order: 12
headless: true
type: Gap
kind: design
status: offen
register:
  owner: Stefan
---
# G64 — Ob der eigene Knoten der App auf einem echten Gerät trägt, ist nicht gemessen

{{ design_kopf(page) }}

{{ ref("D104") }} nimmt einen eigenen Knoten in der App an. Der Spike hat ihn nur auf dem Mac gegen einen Testserver gemessen. Auf iOS hat er den Bau geprüft, nicht den Betrieb.

Offene Fragen:

- Wie lange dauert es vom Antippen der Mitteilung bis zur Anzeige, im WLAN und im Mobilfunk? Der Bericht schätzt eine bis drei Sekunden.
- Erreicht die App den Daemon, während die App von Tailscale in einem anderen Tailnet aktiv ist?
- Bleibt der Zustand mit der Schutzklasse `complete` nutzbar, und fehlt er in der Sicherung?
- Genügt die Ausnahme in der App für HTTP ohne öffentliches Zertifikat? Ein Zertifikat bringt den Namen des Knotens in ein öffentliches Log.
- Reicht `libtailscale` später einen eigenen Speicher durch, damit der Knotenschlüssel in den Schlüsselbund des Geräts kommt? Oder pflegt `a38` dafür einen eigenen Zusatz?
- Wie folgt der Bau neuen Commits von `libtailscale`? Das Projekt hat keine Versionen ({{ ref("G58") }}).

Scheitert der Knoten, gilt der Rückfall aus {{ ref("D104") }}.

**Quelle:** [Issue 197](https://github.com/seletz/passierschein/issues/197), Kommentar von Stefan vom 2026-12-18; Bericht „App für die Freigabe auf dem Gerät“ ([Pull Request 199](https://github.com/seletz/passierschein/pull/199)), Abschnitt „Tailnet und Herkunft“.
