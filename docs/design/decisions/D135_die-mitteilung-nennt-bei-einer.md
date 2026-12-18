---
render_macros: true
id: 'D135'
titel: 'Die Mitteilung nennt bei einer Anfrage aus einer Welt die Welt, sonst das Projekt, und zählt alle wartenden Bündel'
bereich: 'Freigabe'
lauf: '2.3'
stand: '2026-12-18'
order: 21
headless: true
status: gueltig
use_cases: [UC22]
beleg:
  notiz: zu bestätigen durch Stefan
  annahme: true
---
# D135 — Die Mitteilung nennt bei einer Anfrage aus einer Welt die Welt, sonst das Projekt, und zählt alle wartenden Bündel

{{ design_kopf(page) }}

**Entscheidung (Annahme):** {{ ref("D111") }} legt die drei Angaben fest. Diese Entscheidung füllt sie.

| Angabe | Inhalt |
|---|---|
| fester Text | „Eine Anfrage wartet.“ oder „2 Anfragen warten.“ |
| Zahl | das Bündel an der Reihe und alle Bündel in der Warteschlange ({{ ref("D30") }}), beim Senden gezählt |
| Name bei einer Anfrage aus einer Welt | die Welt |
| Name bei einer lokalen Anfrage | das Projekt; eine lokale Anfrage hat keine Welt ({{ ref("D88") }}) |

- Der Name gehört zum Bündel an der Reihe. Er stammt aus der Konfiguration oder der Zuordnung des Daemons, nie aus einer Angabe des Agents.
- Der Daemon sendet den Schlüssel des Textes, die Zahl und den Namen. Der Satz liegt in der App.
- Der Daemon entfernt Steuerzeichen aus dem Namen und kürzt ihn auf 64 Zeichen.
- Die Mitteilung nennt nie VM, Referenz, Vault, Kommando, Umgebung, Grund, Sitzung oder Anfrage-ID.
- Eine neue Anfrage in der Warteschlange ändert eine gesendete Mitteilung nicht ({{ ref("D112") }}).

**Optionen:**

| Option | Folge |
|---|---|
| **Welt, sonst Projekt (Vorschlag)** | Genau ein Name verlässt das Tailnet. |
| immer das Projekt | Auch das Projekt einer VM steht bei Apple. |
| Welt und Projekt | Der Mensch ordnet die Anfrage genauer ein. Zwei Namen verlassen das Tailnet. |

**Begründung:** Die Antwort lautet „Welt oder Projekt“. Sie sagt nicht, wann welcher Name gilt.

**Quelle:** Vorschlag des Designlaufs zu Frage A4.
