---
render_macros: true
id: 'UC22'
titel: 'Der Mensch gibt eine Anfrage auf einem eigenen Gerät frei'
bereich: 'Freigabe'
lauf: '2.3'
stand: '2026-12-18'
order: 3
headless: true
status: aktiv
stufe: 6
---
# UC22 — Der Mensch gibt eine Anfrage auf einem eigenen Gerät frei

{{ design_kopf(page) }}

**Verhältnis zu {{ ref("UC1") }}:** {{ ref("UC1") }} gilt weiter. Dieser Use Case ersetzt darin nur den Schritt der Freigabe, wenn der Mensch nicht am Mac sitzt.

**Akteure:** Agent, Daemon, Push-Dienst von Apple, App auf dem Gerät, Mensch.

**Auslöser:** Ein Agent fragt Zugangsdaten an. Der Mensch sitzt nicht am Mac.

**Vorbedingung:** Der Mac ist wach. Mindestens ein Gerät ist aufgenommen ({{ ref("UC21") }}). Das Bündel darf aus jeder Umgebung stammen ({{ ref("D115") }}).

```mermaid
sequenceDiagram
    autonumber
    participant A as Agent
    participant D as Daemon
    participant P as Push-Dienst (APNs)
    participant G as App auf geraet-beispiel
    participant E as Secure Enclave
    actor H as Mensch
    A->>D: Anfrage
    D->>D: Sitzung, Policy, Bündel,<br/>Regeln der Umgebung
    Note over D: Audit: Anfrage, Bündel
    D->>D: Popup am Mac zeigen
    Note over D: Mac gesperrt: sofort<br/>sonst nach 20 s ohne Antwort
    D-)P: fester Text, Zahl, Welt oder Projekt,<br/>gültig bis zur Frist
    P-)G: Mitteilung
    G-->>H: „Eine Anfrage wartet.“<br/>beispielprojekt
    H->>G: öffnet die App
    G->>G: eigenen Knoten neu starten
    G->>D: Anfrage abholen (Tailnet),<br/>Signatur ohne Biometrie
    D-->>G: Anzeige, Frist, Einmalwert,<br/>vom Daemon signiert
    G->>G: Signatur des Daemons prüfen
    G-->>H: geprüfte Fakten und<br/>Angaben des Agents getrennt
    H->>G: Häkchen, Laufzeit,<br/>nach 1,5 s „Freigeben“ 1 s halten
    G->>E: Bindung signieren
    H->>E: Face ID oder Touch ID
    E-->>G: Signatur
    G->>D: Bindung und Signatur
    D->>D: Gerät, Signatur, Einmalwert, Anfrage,<br/>Hash, Frist, 1,5 s, Umfang, Laufzeit prüfen
    Note over D: Audit: Entscheidung, Grant
    D->>D: Popup am Mac schließen,<br/>Werte lesen
    Note over D: Audit: Auslieferung
    D-->>A: Antwort wie lokal
```

**Ablauf:**

1. Der Agent fragt an. Der Daemon prüft und bündelt wie in {{ ref("UC1") }} oder {{ ref("UC17") }}.
2. Der Daemon zeigt das Popup am Mac. Er sendet die Mitteilung sofort, wenn der Mac gesperrt ist, sonst nach 20 Sekunden ohne Antwort ({{ ref("D112") }}).
3. Die Mitteilung nennt die Zahl der wartenden Anfragen und Welt oder Projekt ({{ ref("D111") }}, {{ ref("D135") }}). Der Mensch tippt sie an. Die App öffnet sich.
4. Die App startet ihren Knoten neu ({{ ref("D122") }}). Sie holt die Anfrage beim Daemon ab und weist sich mit dem Schlüssel ohne Biometrie aus ({{ ref("D123") }}). Sie prüft die Signatur des Daemons ({{ ref("D107") }}).
5. Die App zeigt eine Karte: oben die geprüften Fakten, darunter die Angaben des Agents, am Ende die Auswahl ({{ ref("D4") }}, {{ ref("D129") }}). Kein Häkchen ist gesetzt.
6. Der Mensch wählt die Zugangsdaten und bei Bedarf eine kürzere Laufzeit aus. Er hält „Freigeben“ eine Sekunde ({{ ref("D127") }}). Er bestätigt einmal mit Face ID oder Touch ID ({{ ref("D106") }}).
7. Der Daemon prüft die Entscheidung. Er nimmt die erste gültige Entscheidung und schließt das Popup am Mac ({{ ref("D114") }}).
8. Der Daemon vergibt den Grant, liest die Werte und liefert sie an den Agent aus.

**Abweichungen:**

- Der Mensch lehnt ab: {{ ref("UC23") }}.
- Der Mac hat schon entschieden: Die App zeigt „Schon entschieden“. Sie sendet nichts.
- Die Frist ist abgelaufen: Der Agent erhält `timeout`. Die App zeigt „Abgelaufen“ ({{ ref("D113") }}).
- Das Bündel enthält test oder prod: Die Karte hebt die Umgebung hervor und zeigt das ganze Kommando. Bei prod gilt die Freigabe nur für dieses Kommando, ohne Wahl der Laufzeit ({{ ref("D136") }}).
- Die Mitteilung kommt nicht an: Der Mensch öffnet die App selbst. Sonst läuft die Frist ab.
- Die Signatur des Daemons ist ungültig: Die App zeigt keine Fakten und keinen Knopf zum Freigeben.
- Der Daemon lehnt die Entscheidung ab: Die Anfrage wartet weiter bis zu ihrer Frist.
- Der Knoten der App verbindet sich nicht: Die App bricht nach einer festen Zeit ab und zeigt „Keine Verbindung“. Der Mensch versucht es erneut.
- Der Knoten arbeitet, aber der Daemon antwortet nicht: {{ ref("UC25") }}.

**Ergebnis:** Der Agent erhält die freigegebenen Werte. Das Gerät hat keinen Wert erhalten ({{ ref("D34") }}). Das Audit-Log nennt das Gerät ({{ ref("D119") }}).

**Grenze:** Ein kompromittiertes Gerät zeigt andere Fakten, als es signiert ({{ ref("RI25") }}). Der Personal Assistant ist nicht beteiligt ({{ ref("D101") }}).

**Quelle:** Bericht „App für die Freigabe auf dem Gerät“ ([Pull Request 199](https://github.com/seletz/passierschein/pull/199)), Abschnitt „Eine Freigabe mit Mitteilung“.
