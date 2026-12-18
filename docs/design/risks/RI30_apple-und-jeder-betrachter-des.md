---
render_macros: true
id: 'RI30'
titel: 'Apple und jeder Betrachter des Sperrbildschirms lesen Welt oder Projekt und die Zahl der Anfragen'
bereich: 'Freigabe'
lauf: '2.3'
stand: '2026-12-18'
order: 7
headless: true
status: akzeptiert
wahrscheinlichkeit: hoch
auswirkung: mittel
behandlung: [mindern, akzeptieren]
beleg:
  wer: Stefan
  datum: '2026-12-18'
  notiz: Antwort auf Frage A4; die Frage nannte die Folge
register:
  owner: Stefan
---
# RI30 — Apple und jeder Betrachter des Sperrbildschirms lesen Welt oder Projekt und die Zahl der Anfragen

{{ design_kopf(page) }}

**Beschreibung:** Die Mitteilung trägt die Zahl der wartenden Anfragen und Welt oder Projekt im Klartext ({{ ref("D111") }}). Apple liest sie mit. Der Sperrbildschirm und die Uhr zeigen sie jedem, der das Gerät sieht.

**Bewertung:** Das Ereignis tritt mit jeder Mitteilung ein. Die Auswirkung ist mittel: Der Name einer Welt oder eines Projekts kann einen Kunden nennen. Kein Secret-Wert, keine Referenz und kein Kommando verlässt das Tailnet.

**Auslöser:** Eine Mitteilung auf einem gesperrten, geteilten, gespiegelten oder verlorenen Gerät ({{ ref("UC24") }}).

**Maßnahme:** Genau ein Name je Mitteilung, sonst keine Angabe ({{ ref("D135") }}). Der Mensch wählt in der Konfiguration neutrale Namen für Welten. Er kann in den Einstellungen des Geräts die Vorschau auf dem Sperrbildschirm ausschalten; das ändert nichts an der Sicht von Apple.

**Akzeptiert:** Stefan wählte am 2026-12-18 auf der Entscheidungsseite zu Frage A4 „Fester Text, Zahl und Welt oder Projekt.“ Die Frage nannte den Klartext bei Apple und den Sperrbildschirm.

**Quelle:** Bericht „App für die Freigabe auf dem Gerät“ ([Pull Request 199](https://github.com/seletz/passierschein/pull/199)), Abschnitt „Was in der Mitteilung stehen darf“.
