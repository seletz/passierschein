---
render_macros: true
id: 'RI25'
titel: 'Ein verlorenes oder kompromittiertes Gerät gibt Anfragen frei oder zeigt falsche Fakten'
bereich: 'Grenzen und Identität'
lauf: '2.3'
stand: '2026-12-18'
order: 7
headless: true
status: offen
wahrscheinlichkeit: niedrig
auswirkung: hoch
behandlung: [mindern]
register:
  owner: Stefan
---
# RI25 — Ein verlorenes oder kompromittiertes Gerät gibt Anfragen frei oder zeigt falsche Fakten

{{ design_kopf(page) }}

**Beschreibung:** Zwei Fälle sind möglich. Ein Dieb hat das Gerät. Oder Schadcode läuft auf dem Gerät und zeigt andere Fakten, als die App signiert.

**Bewertung:** Im ersten Fall schützt die Biometrie. Der Gerätecode allein genügt nicht, wenn die Annahme aus {{ ref("D106") }} trägt. Im zweiten Fall schützt nichts in `a38`: Der Mensch sieht nicht, was er signiert. Der Umfang bleibt auf die echte Anfrage begrenzt, sie kann aber prod betreffen ({{ ref("D115") }}). Wer das entsperrte Gerät hält, kann Anfragen lesen und ablehnen, aber nicht freigeben ({{ ref("D123") }}).

**Auslöser:** Verlust, Zwang oder ein Gerät ohne Updates.

**Maßnahme:** Schlüssel nur mit aktueller Biometrie ({{ ref("D106") }}). Entfernen mit sofortiger Wirkung ({{ ref("D120") }}). prod nur für ein einzelnes Kommando ({{ ref("D136") }}). Keine Referenz und kein Kommando auf dem Sperrbildschirm ({{ ref("D135") }}). Prüfung der Entscheidungen im Audit-Log ({{ ref("D119") }}).

**Revisit:** nach dem Test am echten Gerät ({{ ref("G72") }}).

**Quelle:** Bericht [Freigabe auf einem eigenen Gerät](../../explanation/spikes/80-freigabe-auf-einem-geraet.md), Abschnitt „Wer was kann“; Bericht „App für die Freigabe auf dem Gerät“ ([Pull Request 199](https://github.com/seletz/passierschein/pull/199)), Abschnitt „Anzeige“.
