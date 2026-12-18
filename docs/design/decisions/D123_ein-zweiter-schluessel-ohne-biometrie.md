---
render_macros: true
id: 'D123'
titel: 'Ein zweiter Schlüssel ohne Biometrie holt Anfragen ab und lehnt ab, gibt aber nie frei'
bereich: 'Grenzen und Identität'
lauf: '2.3'
stand: '2026-12-18'
order: 24
headless: true
status: gueltig
use_cases: [UC22, UC23, UC21]
beleg:
  notiz: zu bestätigen durch Stefan
  annahme: true
---
# D123 — Ein zweiter Schlüssel ohne Biometrie holt Anfragen ab und lehnt ab, gibt aber nie frei

{{ design_kopf(page) }}

**Entscheidung (Annahme):** Jedes Gerät hat zwei Schlüssel in der Secure Enclave. Der zweite verlangt keine Biometrie.

| Handlung | Schlüssel mit Biometrie ({{ ref("D106") }}) | Schlüssel ohne Biometrie |
|---|---|---|
| Anfrage abholen | – | ja |
| ablehnen | – | ja |
| freigeben | ja | **nie** |

- Der Daemon gibt eine Anzeige nur gegen eine Signatur des bestätigten Geräts heraus. Die Knoten-ID allein genügt nicht.
- Beim Abholen signiert die App eine frische Zufallszahl des Daemons. Eine alte Signatur scheitert.
- Jede Verwendung hat eine eigene Kennung in der signierten Nachricht. Eine Signatur zum Abholen gilt nie als Ablehnung.
- Beide öffentlichen Schlüssel kommen mit der Aufnahme zum Daemon. Der Fingerabdruck am Mac deckt beide ab.

**Optionen:**

| Option | Folge |
|---|---|
| **R2: zweiter Schlüssel zum Abholen und Ablehnen (Vorschlag)** | Ablehnen ist der leichtere Weg. Wer das entsperrte Gerät hält, lehnt ab, gibt aber nicht frei. |
| R1: ein Schlüssel mit Biometrie für alles | Jeder Abruf und jede Ablehnung verlangt Face ID oder Touch ID. Das fördert blindes Bestätigen. |
| Abholen nur mit der Knoten-ID | Wer den Zustand des Knotens kopiert, liest Namen offener Anfragen ({{ ref("RI27") }}). |

**Begründung:** Der Zustand des Knotens ist eine Datei im Klartext. Ablehnen liefert nichts aus und muss leicht sein. Der Prototyp hat R2 gemessen: Eine Freigabe mit dem Schlüssel ohne Biometrie scheitert.

**Quelle:** Bericht 83 „Prototyp der Geräte-App“ ([Pull Request 219](https://github.com/seletz/passierschein/pull/219)), Abschnitt „Wahl 3“; Bericht „App für die Freigabe auf dem Gerät“ ([Pull Request 199](https://github.com/seletz/passierschein/pull/199)), Abschnitt „Ablage und Beitritt“.
