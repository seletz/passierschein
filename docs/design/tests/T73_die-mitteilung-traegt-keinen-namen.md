---
render_macros: true
id: 'T73'
titel: 'Die Mitteilung trägt keinen Namen, keine Zahl und keine Kennung der Anfrage'
bereich: 'Freigabe'
lauf: '2.3'
stand: '2026-12-18'
order: 11
headless: true
status: aktiv
umsetzung: vorhanden
beweist: [F37, D111, D110, D100]
---
# T73 — Die Mitteilung trägt keinen Namen, keine Zahl und keine Kennung der Anfrage

{{ design_kopf(page) }}

**Form:** Go-Test mit einem eigenen Server auf `127.0.0.1` an Stelle des Push-Dienstes. Der Server speichert Kopf und Inhalt. Kein Test spricht mit Apple.

**Schritte:**

1. Eine Anfrage aus `welt-a`, `vm-beispiel`, `beispielprojekt` mit `datenbank-dev` löst eine Mitteilung aus.
2. Eine zweite Anfrage mit anderen Namen und mehr Referenzen löst eine Mitteilung aus.
3. Der Test sucht in Kopf und Inhalt nach Welt, VM, Projekt, Vault, Item, Name der Sitzung, Grund, Anfrage-ID und Name des Knotens.
4. Der Server antwortet mit einem Fehler.

**Erwartung:** 1 und 2 haben denselben Inhalt. 3 findet nichts. Der Kopf nennt das Ende der Gültigkeit gleich der Frist. 4: Die Anfrage wartet weiter am Mac; das Log nennt weder Gerätetoken noch APNs-Schlüssel.

**Scheitert, wenn:** zwei verschiedene Anfragen verschiedene Inhalte ergeben, oder ein Name den Daemon verlässt.

Belegt: {{ ref("F37") }}, {{ ref("D111") }}, {{ ref("D110") }}, {{ ref("D100") }}.
