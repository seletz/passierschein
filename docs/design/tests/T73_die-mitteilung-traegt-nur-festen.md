---
render_macros: true
id: 'T73'
titel: 'Die Mitteilung trägt nur festen Text, Zahl und Welt oder Projekt, sonst keine Angabe der Anfrage'
bereich: 'Freigabe'
lauf: '2.3'
stand: '2026-12-18'
order: 11
headless: true
status: aktiv
umsetzung: vorhanden
beweist: [F37, D111, D135, D110, D100]
---
# T73 — Die Mitteilung trägt nur festen Text, Zahl und Welt oder Projekt, sonst keine Angabe der Anfrage

{{ design_kopf(page) }}

**Form:** Go-Test mit einem eigenen Server auf `127.0.0.1` an Stelle des Push-Dienstes. Der Server speichert Kopf und Inhalt. Kein Test spricht mit Apple.

**Schritte:**

1. Eine Anfrage aus `welt-a`, `vm-beispiel`, `beispielprojekt` mit `datenbank-dev` löst eine Mitteilung aus.
2. Eine lokale Anfrage aus `beispielprojekt` löst eine Mitteilung aus, während zwei weitere Bündel warten.
3. Der Test sucht in Kopf und Inhalt nach VM, Vault, Item, Umgebung, Kommando, Name der Sitzung, Grund, Anfrage-ID und Name des Knotens.
4. Der Name eines Projekts enthält Steuerzeichen und ist länger als 64 Zeichen.
5. Der Server antwortet mit einem Fehler.

**Erwartung:** 1 nennt die Zahl 1 und `welt-a`, nicht das Projekt. 2 nennt die Zahl 3 und `beispielprojekt`. 3 findet nichts. 4 sendet den Namen gekürzt und ohne Steuerzeichen. Der Kopf nennt das Ende der Gültigkeit gleich der Frist. 5: Die Anfrage wartet weiter am Mac; das Log nennt weder Gerätetoken noch APNs-Schlüssel.

**Scheitert, wenn:** eine andere Angabe als Text, Zahl und Welt oder Projekt den Daemon verlässt.

Belegt: {{ ref("F37") }}, {{ ref("D111") }}, {{ ref("D135") }}, {{ ref("D110") }}, {{ ref("D100") }}.
