---
render_macros: true
id: 'D131'
titel: 'Der Abschnitt device_approval schaltet den Knoten der Freigabe ein'
bereich: 'Betrieb und Release'
lauf: '2.3'
stand: '2026-12-18'
order: 17
headless: true
status: gueltig
use_cases: [UC21, UC22]
beleg:
  quelle: ['#223']
  notiz: zu bestätigen durch Stefan
  annahme: true
redaktion:
  - {datum: '2026-12-18', issue: '#223'}
---
# D131 — Der Abschnitt device_approval schaltet den Knoten der Freigabe ein

{{ design_kopf(page) }}

**Entscheidung (Annahme):** Der Abschnitt `device_approval` der Konfiguration schaltet den Knoten der Freigabe ein ({{ ref("D105") }}). Ohne den Abschnitt startet kein Knoten.

- Der Knoten heißt `a38-freigabe`. Sein Port ist `8439`. `device_approval.port` ändert ihn.
- `a38 device join` tritt dem Tailnet einmal bei. Der Befehl folgt den Regeln von `a38 world join` ({{ ref("D124") }}).
- `a38 device status` zeigt den Zustand. Der Daemon liefert ihn über den Admin-Socket, getrennt von den Welten.
- Der Zustand liegt unter `paths.device_dir/node`. Der Standard ist `$XDG_STATE_HOME/a38/device-approval`, ohne die Variable `~/.local/state/a38/device-approval`.
- Die Liste der Geräte steht unter `device_approval.devices`. Ein Eintrag nennt Name, Knoten-ID, beide öffentlichen Schlüssel und die Art der Bestätigung.
- Der Abschnitt hat keinen Schlüssel für Umgebungen: Ein Gerät gibt jede Umgebung frei ({{ ref("D115") }}). Ein unbekannter Schlüssel verhindert den Start.
- Das Protokoll des Geräts ist HTTP mit JSON auf diesem Knoten. Es hat drei Aufgaben: Aufnahme, Abholen, Entscheidung.
- Ein Knoten mit dem Tag eines Daemons, einer VM oder des Assistenten ist nie ein Gerät, auch wenn die Liste ihn nennt.
- Jede Ablehnung hat dieselbe Antwort. Den Grund nennt nur das Log des Daemons.

**Begründung:** Der Abschnitt steht neben `worlds`, weil der Knoten der Freigabe keine Welt ist. Die App braucht für HTTP keine eigene Bibliothek. WireGuard verschlüsselt die Verbindung.

**Alternativen:**

- Ein Eintrag in `worlds` mit einer Kennung. Eine Verwechslung gibt dann einer VM den Listener der Freigabe.
- Zeilen mit JSON wie am Agent-Socket. Die beiden Protokolle sind dann leichter zu verwechseln.

**Quelle:** [Issue 223](https://github.com/seletz/passierschein/issues/223), Umsetzung von Schritt 1.
