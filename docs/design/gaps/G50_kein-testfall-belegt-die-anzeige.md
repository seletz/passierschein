---
render_macros: true
id: 'G50'
titel: 'Kein Testfall belegt die Anzeige je Umgebung und die Auswertung der Felder des exec-Wegs'
bereich: 'Oberflächen'
lauf: '2.0'
stand: '2026-12-12'
order: 4
headless: true
type: Gap
kind: design
status: vertagt
beleg:
  wer: Stefan
  datum: '2026-12-12'
  notiz: ein eigener Testfall im nächsten Designlauf
register:
  owner: Stefan
---
# G50 — Kein Testfall belegt die Anzeige je Umgebung und die Auswertung der Felder des exec-Wegs

{{ design_kopf(page) }}

{{ ref("D66") }} legt fest: `a38 doctor` und `a38 tui` zeigen je Umgebung Weg, Laufzeit und Bindung. {{ ref("D65") }} und {{ ref("F23") }} legen fest: Die Auswertung des Audit-Logs zeigt die Felder des exec-Wegs und das Ereignis „Ausführung“. Kein Testfall prüft diese Anzeige. {{ ref("T37") }} prüft nur das Laden der Konfiguration. {{ ref("T38") }} prüft nur die Einträge des Audit-Logs, nicht ihre Darstellung. {{ ref("F13") }} (`a38 tui`) hat keinen eigenen Testfall.

Die Umsetzung in [Issue 100](https://github.com/seletz/passierschein/issues/100) ordnet ihre Tests deshalb {{ ref("T37") }} (Anzeige je Umgebung) und {{ ref("T38") }} (Auswertung der Felder) zu. Die Tests nennen dieses Gap im Kommentar.

**Vorschlag:** Ein neuer Testfall im nächsten Designlauf prüft:

1. `a38 doctor` nennt je Umgebung Weg, Laufzeit und Bindung, mit den Standards und mit einer geänderten Konfiguration.
2. `a38 tui` zeigt dieselben Werte in der Übersicht.
3. `a38 audit list`, `a38 audit stats` und `a38 tui` zeigen Weg, Kommando und den Ausgang einer Ausführung. Die Angaben von `a38 mcp` stehen getrennt von den geprüften Fakten.
4. Ein Steuerzeichen in einem Argument erreicht das Terminal nicht.

Offene Fragen:

- Erhält die Anzeige einen eigenen Testfall, oder erweitert ein neuer Designlauf {{ ref("T37") }} und {{ ref("T38") }}?
- Wo in `a38 tui` steht die Anzeige je Umgebung? Das Design nennt keinen Ort. Die Umsetzung zeigt eine Zeile `ENV` in der Übersicht.
- Wie kennzeichnet die Anzeige, dass die Werte aus der Konfigurationsdatei stammen und nicht vom Daemon? Die Umsetzung zeigt in `a38 tui` das Wort `file` am Anfang der Zeile `ENV` und in `a38 doctor` eine Zeile `NOTE` vor den Werten. Der Status des Daemons nennt die Werte nicht; das Protokoll bleibt unverändert.

**Quelle:** Umsetzung von [Issue 100](https://github.com/seletz/passierschein/issues/100), 2026-12-02.

**Entscheidung (Stefan, 2026-12-12, [Pull Request 164](https://github.com/seletz/passierschein/pull/164)):**

- Ein eigener Testfall kommt im nächsten Designlauf. Bis dahin bleiben die Tests bei {{ ref("T37") }} und {{ ref("T38") }}. Das Gap ist bis zum nächsten Designlauf vertagt.
- Stefan nimmt die Anzeige ab, wie sie gebaut ist. Das beantwortet die Frage nach dem Ort: eine Zeile `ENV` in der Übersicht von `a38 tui`. Das beantwortet auch die Frage nach der Kennzeichnung: das Wort `file` in `a38 tui` und die Zeile `NOTE` in `a38 doctor`.
