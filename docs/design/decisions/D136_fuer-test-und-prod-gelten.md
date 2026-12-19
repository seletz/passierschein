---
render_macros: true
id: 'D136'
titel: 'Für test und prod gelten auf dem Gerät dieselben Regeln wie am Mac, und die App zeigt Umgebung und ganzes Kommando'
bereich: 'Grants und Auslieferung'
lauf: '2.3'
stand: '2026-12-18'
order: 18
headless: true
status: gueltig
use_cases: [UC22, UC23]
beleg:
  notiz: zu bestätigen durch Stefan
  annahme: true
---
# D136 — Für test und prod gelten auf dem Gerät dieselben Regeln wie am Mac, und die App zeigt Umgebung und ganzes Kommando

{{ design_kopf(page) }}

**Entscheidung (Annahme):** Das Gerät lockert keine Regel der Umgebung. Der Daemon erzwingt sie, nicht die App.

| Umgebung | Regel auf dem Gerät |
|---|---|
| dev | Grant mit Laufzeit, wie am Mac ({{ ref("D63") }}) |
| test | nur exec-Weg; Bindung an das Programm, aus einer Welt an das Kommando ({{ ref("D62") }}, {{ ref("D63") }}, {{ ref("D88") }}) |
| prod | nur exec-Weg und nur nach Einschalten; „nur dieses Kommando, einmal“ ({{ ref("D63") }}, {{ ref("D66") }}, {{ ref("D76") }}) |

- Die signierte Anzeige trägt Umgebung, Programm, alle Argumente, Arbeitsverzeichnis, Variablen und Art der Freigabe ({{ ref("D65") }}, {{ ref("D107") }}). Der Hash der Anzeige bindet die Entscheidung an genau dieses Kommando.
- Die App hebt test und prod hervor und kürzt das Kommando nie ({{ ref("D129") }}).
- Bei prod gibt es keine Wahl der Laufzeit. Die Bindung trägt die Laufzeit 0. Der Daemon lehnt jeden anderen Wert ab.
- Ein gemischtes Bündel folgt der strengsten Umgebung ({{ ref("D62") }}).
- Geste, Wartezeit und Biometrie sind in jeder Umgebung gleich ({{ ref("D127") }}, {{ ref("D106") }}).

**Optionen:**

| Option | Folge |
|---|---|
| **Dieselben Regeln wie am Mac (Vorschlag)** | Eine Regel für beide Orte. Der kleine Bildschirm bleibt ein Risiko ({{ ref("RI21") }}). |
| zusätzliche Hürde für test und prod | Zum Beispiel: Halten erst, wenn die Karte bis zum Ende gerollt ist. Mehr Schutz, aber ungeprüft ({{ ref("G79") }}). |

**Begründung:** {{ ref("D115") }} öffnet alle Umgebungen. Die Antwort nennt keine eigene Regel für test und prod. Die vorhandenen Regeln gelten deshalb unverändert.

**Quelle:** Vorschlag des Designlaufs zu Frage A12.
