---
render_macros: true
id: 'D125'
titel: 'a38 startet keinen Knoten, wenn eine Umgebungsvariable einen Schlüssel oder einen Koordinationsserver für tsnet setzt'
bereich: 'Grenzen und Identität'
lauf: '2.2'
stand: '2026-12-18'
order: 18
headless: true
status: gueltig
use_cases: [UC18]
beleg:
  quelle: ['#205']
  notiz: zu bestätigen durch Stefan
  annahme: true
---
# D125 — a38 startet keinen Knoten, wenn eine Umgebungsvariable einen Schlüssel oder einen Koordinationsserver für tsnet setzt

{{ design_kopf(page) }}

**Entscheidung (Annahme):** `a38` startet keinen Knoten und führt keinen Beitritt aus, wenn eine dieser Umgebungsvariablen einen Wert hat: `TS_AUTHKEY`, `TS_AUTH_KEY`, `TS_CLIENT_SECRET`, `TS_CLIENT_ID`, `TS_ID_TOKEN`, `TS_AUDIENCE`, `TS_CONTROL_URL`. Die Meldung nennt den Namen der Variablen, nie den Wert.

Dasselbe gilt für ein Binary ohne den Build-Tag `ts_omit_logtail` ({{ ref("D89") }}). Es startet keinen Knoten, weil `tsnet` sonst Logs an Tailscale sendet.

**Begründung:** `tsnet` liest diese Variablen selbst. Ein Schlüssel aus der Umgebung verstößt gegen {{ ref("D86") }}. Ein anderer Koordinationsserver vergibt beliebige Identitäten; damit fällt die Prüfung aus {{ ref("D84") }}. `a38` löscht die Variable nicht still, denn der Mensch soll die Ursache sehen.

**Folge:** Nur der Knoten der Welt startet nicht. Der Daemon und der lokale Agent-Socket laufen weiter.

**Quelle:** [Issue 205](https://github.com/seletz/passierschein/issues/205), Umsetzung von Schritt 1.
