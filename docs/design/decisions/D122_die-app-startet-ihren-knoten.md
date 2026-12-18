---
render_macros: true
id: 'D122'
titel: 'Die App startet ihren Knoten bei jedem Öffnen neu und schließt ihn im Hintergrund'
bereich: 'Oberflächen'
lauf: '2.3'
stand: '2026-12-18'
order: 14
headless: true
status: gueltig
use_cases: [UC22, UC25]
beleg:
  notiz: zu bestätigen durch Stefan
  annahme: true
---
# D122 — Die App startet ihren Knoten bei jedem Öffnen neu und schließt ihn im Hintergrund

{{ design_kopf(page) }}

**Entscheidung (Annahme):** Der Knoten der App lebt nur, solange die App im Vordergrund ist.

1. Geht die App in den Hintergrund, schließt sie den Knoten.
2. Bei jedem Öffnen startet sie einen neuen Knoten aus dem gespeicherten Zustand. Sie nutzt nie einen Knoten von vor dem Anhalten.
3. Kehrt das Schließen nicht zurück, wartet die App nicht darauf.
4. Die App setzt selbst eine Zeitgrenze für die Verbindung. Danach zeigt sie „Keine Verbindung“.
5. Im Hintergrund braucht die App keinen Knoten. Die Mitteilung kommt über Apple ({{ ref("D110") }}).

**Begründung:** iOS hält eine App im Hintergrund an und entzieht ihre Sockets. Nutzer melden, dass sich der Knoten danach nicht erholt ([Tailscale Issue 21353](https://github.com/tailscale/tailscale/issues/21353), offen). Nur ein neuer Knoten hilft. Der Neustart kostet wenig: auf dem Mac 0,4 bis 1,6 Sekunden je nach Umlaufzeit, unterwegs geschätzt eine bis drei Sekunden.

**Option:** Den Knoten behalten und nur bei einem Fehler neu starten. Das spart Zeit, hängt aber am offenen Fehler.

**Offen:** Ob der neue Knoten neben dem alten sauber läuft ({{ ref("G73") }}).

**Quelle:** Bericht „App für die Freigabe auf dem Gerät“ ([Pull Request 199](https://github.com/seletz/passierschein/pull/199)), Abschnitte „Start und Dauer“ und „Verhalten im Hintergrund“.
