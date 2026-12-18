---
render_macros: true
id: 'T61'
titel: 'Nach einem Verlust der Verbindung liefert der Daemon ohne Neustart wieder aus'
bereich: 'Backends'
lauf: '2.2'
stand: '2026-12-18'
order: 11
headless: true
status: aktiv
umsetzung: vorhanden
beweist: [F12, D94]
---
# T61 — Nach einem Verlust der Verbindung liefert der Daemon ohne Neustart wieder aus

{{ design_kopf(page) }}

**Form:** Unit-Test mit gefälschtem SDK und gefälschter Uhr, für ein Konto und für den Weg über mehrere Konten.

**Schritte:**

1. Ein Aufruf gelingt. Danach scheitert der Client mit einer Meldung, die mit dem echten Kern des SDK aufgezeichnet ist: toter Client, kein Netz, Zeitgrenze, unbekannte Meldung.
2. Die Wartezeit vergeht, und der nächste Aufruf folgt.
3. 1Password lehnt das Token ab. 100 Sekunden lang folgt jede Sekunde ein Aufruf.
4. Der Client meldet `not_found` oder das Rate Limit.
5. Das Netz fehlt auch bei der neuen Anmeldung.
6. Mehrere Aufrufe finden gleichzeitig einen verlorenen Client.
7. Der Daemon fragt den Zustand der Konten während des Verlusts und danach ab.

**Erwartung:** 2 baut genau einen neuen Client und liefert den Wert. 3 führt zu höchstens vier Anmeldungen, und der abgelehnte Client erhält keinen weiteren Aufruf. 4 behält den Client. 5 behält den alten Client bis zur nächsten Anmeldung. 6 baut einen Client. 7 zeigt `unreachable` ohne Netz, nicht `locked`, und danach `ok`. Kein Fehler und keine Zeile im Log enthält den Text des SDK.

**Scheitert, wenn:** der Daemon einen toten Client behält, sich in einer Schleife anmeldet, oder ein fehlendes Netz als abgelehntes Token meldet.

Belegt: {{ ref("F12") }}, {{ ref("D94") }}.
