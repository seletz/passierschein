---
render_macros: true
id: 'T84'
titel: 'Auf einem echten Gerät verlangt der Schlüssel Biometrie ohne Gerätecode'
bereich: 'Oberflächen'
lauf: '2.3'
stand: '2026-12-18'
order: 9
headless: true
status: aktiv
umsetzung: zu-bauen
beweist: [F38, D106, D104, D122, D103]
---
# T84 — Auf einem echten Gerät verlangt der Schlüssel Biometrie ohne Gerätecode

{{ design_kopf(page) }}

**Form:** Test von Hand durch Stefan mit einem echten Gerät, erfundenen Daten und dem Fake-Backend. Ein Protokoll hält das Ergebnis fest.

**Schritte:**

1. Stefan nimmt das Gerät mit dem Auth-Key aus dem QR-Code auf und gibt eine Anfrage mit Biometrie frei.
2. Stefan bricht die Biometrie ab, bis das System sie sperrt.
3. Stefan richtet eine neue Biometrie ein und öffnet die App.
4. Auf dem Gerät ist ein anderes Tailnet aktiv, oder die App von Tailscale fehlt. Stefan tippt eine Mitteilung an.
5. Stefan misst die Zeit von der Anfrage bis zur Mitteilung, vom Antippen bis zur Anzeige und bis zur Entscheidung, im WLAN und im Mobilfunk.
6. Das Gerät ist 1 Minute, 10 Minuten und eine Nacht gesperrt. Stefan öffnet danach die App.
7. Stefan sucht den Zustand des Knotens in einer Sicherung des Geräts.

**Erwartung:** 1: Go prüft die Signatur der Secure Enclave. 2 bietet nie den Gerätecode als Ersatz an. 3 macht den Schlüssel ungültig. 4 erreicht den Daemon. 5 liefert Messwerte für Frist und Zeitpunkt der Mitteilung. 6 verbindet sich jedes Mal neu. 7 findet keinen Zustand.

**Scheitert, wenn:** der Gerätecode eine Freigabe erlaubt, oder die App die App von Tailscale braucht.

Belegt: {{ ref("F38") }}, {{ ref("D106") }}, {{ ref("D104") }}, {{ ref("D122") }}, {{ ref("D103") }}.
