---
render_macros: true
id: 'T93'
titel: 'a38 config nennt nach einer Änderung den Neustart und bei einem Link den fertigen Befehl'
bereich: 'Betrieb und Release'
lauf: '2.2'
stand: '2026-12-26'
order: 8
headless: true
status: aktiv
umsetzung: vorhanden
beweist: [F15, D55]
---
# T93 — a38 config nennt nach einer Änderung den Neustart und bei einem Link den fertigen Befehl

{{ design_kopf(page) }}

**Form:** Test der Befehle im Prozess des Tests, mit Dateien in einem temporären Verzeichnis.

**Schritte:**

1. Jeder Befehl von `a38 config`, der ein Konto, einen Vault oder ein Projekt ändert, läuft einmal.
2. Die Konfigurationsdatei ist ein symbolischer Link. Der Pfad kommt aus `--config` oder aus `A38_CONFIG`. Das Ziel hat ein Leerzeichen im Pfad.
3. Eine Shell führt den Befehl aus der Fehlermeldung von 2 aus.

**Erwartung:**

- In 1 nennt der Hinweis `a38 service restart` für den Dienst und den Neustart von `a38 serve` im Terminal. Er sagt, dass alle Grants enden und dass ein laufendes `a38 mcp` keinen Neustart braucht.
- In 2 endet der Befehl mit 1. Die Meldung nennt Link und Ziel und den fertigen Befehl mit `--config`. Der Link und das Ziel bleiben unverändert.
- In 3 gelingt die Änderung am Ziel, und der Link bleibt ein Link.

**Scheitert, wenn:** der Mensch das Ziel selbst suchen muss oder der gezeigte Befehl nicht läuft.

Belegt: {{ ref("F15") }}, {{ ref("D55") }}.
