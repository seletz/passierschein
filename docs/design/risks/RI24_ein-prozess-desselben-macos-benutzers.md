---
render_macros: true
id: 'RI24'
titel: 'Ein Prozess desselben macOS-Benutzers trägt ein eigenes Gerät in die Liste ein'
bereich: 'Grenzen und Identität'
lauf: '2.3'
stand: '2026-12-18'
order: 6
headless: true
status: offen
wahrscheinlichkeit: niedrig
auswirkung: hoch
behandlung: [mindern]
register:
  owner: Stefan
---
# RI24 — Ein Prozess desselben macOS-Benutzers trägt ein eigenes Gerät in die Liste ein

{{ design_kopf(page) }}

**Beschreibung:** Die Liste der Geräte gehört dem Benutzer. Ein Prozess dieses Benutzers ändert die Datei und trägt einen eigenen Schlüssel ein. Nach dem nächsten Start gibt dieser Schlüssel Anfragen frei, ohne Touch ID und ohne Menschen.

**Bewertung:** Die Auswirkung ist hoch: Das Ergebnis ist eine gefälschte Freigabe. Ein Prozess desselben Benutzers kann heute schon die Freigabe-App ersetzen ({{ ref("G5") }}, {{ ref("RI5") }}). Neu ist: Der Angriff wirkt dauerhaft, aus der Ferne und in jeder Umgebung, die der Daemon ausliefert ({{ ref("D115") }}).

**Auslöser:** Schreibzugriff auf die Liste der Geräte und ein Knoten im Tailnet der Freigabe.

**Maßnahme:** Der Knoten muss zusätzlich im Tailnet der Freigabe hängen ({{ ref("D105") }}). Das Audit-Log nennt jede Aufnahme und jede Entscheidung eines Geräts ({{ ref("D119") }}). Die Grenzen vor der Freigabe bleiben: prod nur nach Einschalten ({{ ref("D66") }}), Grenze der Welt ({{ ref("D88") }}). Ein Schutz der Liste selbst ist offen ({{ ref("G68") }}).

**Grenze:** Keine dieser Maßnahmen hält einen Prozess desselben Benutzers sicher auf. Die Klasse bleibt **not-provided**.

**Revisit:** mit der Umsetzung von {{ ref("F34") }}.

**Quelle:** Bericht [Freigabe auf einem eigenen Gerät](../../explanation/spikes/80-freigabe-auf-einem-geraet.md) und Bericht „App für die Freigabe auf dem Gerät“ ([Pull Request 199](https://github.com/seletz/passierschein/pull/199)), Risiken (Entwürfe).
