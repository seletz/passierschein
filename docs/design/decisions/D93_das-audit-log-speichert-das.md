---
render_macros: true
id: 'D93'
titel: 'Das Audit-Log speichert das Konto je Referenz in der kanonischen Form a38-audit-v3'
bereich: 'Audit'
lauf: '2.1'
stand: '2026-12-18'
order: 5
headless: true
status: gueltig
use_cases: [UC1, UC6, UC8]
beleg:
  wer: Stefan
  datum: '2026-12-18'
  quelle: ['#118']
---
# D93 — Das Audit-Log speichert das Konto je Referenz in der kanonischen Form a38-audit-v3

{{ design_kopf(page) }}

**Entscheidung:** Diese Entscheidung ist eine Annahme. Sie schließt die Fragen aus {{ ref("G52") }} vorläufig. Der Eigentümer bestätigt sie oder wählt die Erweiterung von `a38-audit-v2`.

1. **Konto je Referenz:** Jedes Ereignis mit einem Vault speichert je Referenz das Konto des Vaults ({{ ref("D74") }}). Die Liste der Konten folgt der Reihenfolge der Referenzen. Ein Bündel mit Vaults aus zwei Konten nennt so beide Konten.
2. **Konto je Variable:** Beim exec-Weg speichert jede Variable des Kommandos das Konto ihrer Referenz ({{ ref("D65") }}).
3. **Quelle:** Der Daemon nimmt das Konto aus der Konfiguration ({{ ref("D70") }}), nie aus der Anfrage des Agents. Er setzt das Konto an einer Stelle, unmittelbar vor dem Schreiben des Eintrags.
4. **Form `a38-audit-v3`:** Ein Eintrag mit mindestens einem Konto nutzt die kanonische Form `a38-audit-v3`. Die Form enthält alle Felder von `a38-audit-v2` in derselben Reihenfolge. Ein fehlendes Kommando und eine fehlende Ausführung stehen als leerer Text wie in `a38-audit-v2`. Danach folgen zwei Felder:
    - Feld 24: der Text `accounts`, die Zahl der Konten und je Referenz das Konto;
    - Feld 25: die Zahl der Variablen des Kommandos und je Variable das Konto, ohne Kommando die Zahl 0.
5. **Einträge ohne Konto:** Ein Eintrag ohne Konto behält seine Form `a38-audit-v1` oder `a38-audit-v2`. Das gilt für jeden Eintrag aus der Zeit vor den Konten und für das Fake-Backend. Ihre Hashes bleiben gültig.
6. **Prüfung:** `a38 audit verify` erkennt die Form am Versionstext des Eintrags. Eine Änderung des Kontos bricht die Kette.
7. **Ablage:** Die Datei braucht keine neue Spalte. Das Konto steht im JSON der Referenzen und im JSON des Kommandos. Eine ältere Datei liest sich ohne Umbau.
8. **Auswertung:** `a38 audit list` und `a38 tui` zeigen das Konto. Die Auswertung verbirgt ein Konto nie, auch nicht bei einem verborgenen Eintrag ({{ ref("G51") }}).

**Begründung:** Ein neuer Versionstext ändert die Hashes der älteren Einträge nicht. Die Form `a38-audit-v2` bleibt so, wie sie geschrieben ist. Das Konto je Referenz deckt ein Bündel aus zwei Konten ab. Der Zusatz am Ende hält die Felder von `a38-audit-v2` an ihrer Stelle; der Wechsel auf die Erweiterung von `a38-audit-v2` ändert nur die Wahl des Versionstexts.

**Quelle:** [Issue 118](https://github.com/seletz/passierschein/issues/118), {{ ref("G52") }}. Annahme aus der Entwicklung. Der Eigentümer war nicht erreichbar und hat das autonome Weiterarbeiten mit sinnvollen Annahmen erlaubt (Koordinator, 2026-12-12).
