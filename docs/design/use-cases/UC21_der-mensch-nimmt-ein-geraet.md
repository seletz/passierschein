---
render_macros: true
id: 'UC21'
titel: 'Der Mensch nimmt ein Gerät für die Freigabe am Mac auf'
bereich: 'Betrieb und Release'
lauf: '2.3'
stand: '2026-12-18'
order: 5
headless: true
status: aktiv
stufe: 6
---
# UC21 — Der Mensch nimmt ein Gerät für die Freigabe am Mac auf

{{ design_kopf(page) }}

**Akteure:** Mensch, Freigabe-App am Mac, Daemon, App auf dem Gerät, Secure Enclave des Geräts, Push-Dienst von Apple.

**Auslöser:** Der Mensch will Anfragen auf einem eigenen Gerät freigeben.

**Vorbedingung:** Der Daemon läuft mit dem Knoten der Freigabe ({{ ref("D105") }}). Die App ist auf dem Gerät installiert ({{ ref("D116") }}). Der Mensch hat im Tailnet der Freigabe einen einmaligen Auth-Key für das Gerät erzeugt ({{ ref("D121") }}). Der Mensch sitzt am Mac.

```mermaid
sequenceDiagram
    autonumber
    actor H as Mensch
    participant F as Freigabe-App (Mac)
    participant D as Daemon
    participant G as App auf geraet-beispiel
    participant E as Secure Enclave
    participant P as Push-Dienst (APNs)
    H->>D: Aufnahme starten<br/>(a38 tui oder Admin-Socket)
    D->>F: Ansicht „Gerät aufnehmen“
    H->>F: Auth-Key eingeben, Touch ID
    F-->>D: bestätigt
    Note over D: Audit: Aufnahme geöffnet
    D-->>F: QR-Code: Auth-Key, Knoten,<br/>Code (5 min, einmal), Fingerabdruck des Daemons
    H->>G: QR-Code scannen
    G->>G: Knoten tritt dem Tailnet bei,<br/>Auth-Key verwerfen
    G->>E: Schlüssel der Freigabe (nur Biometrie)<br/>und Schlüssel ohne Biometrie anlegen
    E-->>G: zwei öffentliche Schlüssel
    G->>P: für Mitteilungen anmelden
    P-->>G: Gerätetoken
    G->>D: öffentliche Schlüssel, HMAC mit dem Code,<br/>Gerätetoken
    D->>D: WhoIs, HMAC prüfen, Code verbrauchen
    Note over D: Audit: Gerät eingetragen, unbestätigt
    D-->>G: öffentlicher Schlüssel des Daemons
    G->>G: mit dem Fingerabdruck<br/>aus dem QR-Code vergleichen
    D->>F: Fingerabdruck des Geräts
    H->>H: vergleicht Gerät und Mac
    H->>F: Name und Touch ID
    F-->>D: bestätigt
    Note over D: Audit: Gerät bestätigt
```

**Ablauf:**

1. Der Mensch startet die Aufnahme in `a38 tui` oder über den Admin-Socket. Der Daemon startet die Freigabe-App mit der Ansicht für die Aufnahme ({{ ref("D6") }}).
2. Der Mensch gibt den Auth-Key für das Gerät ein und bestätigt mit Touch ID. Erst danach öffnet der Daemon das Fenster der Aufnahme ({{ ref("D108") }}).
3. Die Freigabe-App zeigt einen QR-Code. Der Code darin gilt fünf Minuten und einmal.
4. Der Mensch scannt den QR-Code mit der App. Der Knoten der App tritt dem Tailnet bei ({{ ref("D121") }}). Die App legt den Schlüssel der Freigabe ({{ ref("D106") }}) und den Schlüssel ohne Biometrie ({{ ref("D123") }}) in der Secure Enclave an.
5. Die App meldet sich für Mitteilungen an. Sie sendet beide öffentlichen Schlüssel, einen HMAC darüber und das Gerätetoken an den Daemon. Den Code sendet sie nie ({{ ref("D128") }}).
6. Der Daemon prüft den HMAC und verbraucht den Code. Er speichert das Gerät als unbestätigt.
7. Die App prüft den Schlüssel des Daemons gegen den Fingerabdruck aus dem QR-Code.
8. Der Mensch vergleicht den Fingerabdruck des Geräts auf beiden Bildschirmen. Er vergibt einen Namen und bestätigt mit Touch ID.
9. Das Gerät gibt ab jetzt Anfragen frei ({{ ref("UC22") }}).

**Abweichungen:**

- Touch ID am Mac scheitert: Der Daemon öffnet kein Fenster.
- Der HMAC ist falsch, oder der Code ist verbraucht oder abgelaufen: Der Daemon lehnt ab. Ein falscher HMAC schließt das Fenster. Der Mensch beginnt neu.
- Der Auth-Key ist ungültig oder verbraucht: Der Knoten der App tritt nicht bei. Die App nennt den Grund, nie den Schlüssel. Der Mensch erzeugt einen neuen.
- Die Fingerabdrücke sind verschieden: Der Mensch bestätigt nicht. Der Daemon verwirft den Eintrag mit dem Ende des Fensters.
- Der Mensch verbietet Mitteilungen auf dem Gerät: Die Aufnahme gelingt. Die App nennt die Folge: Der Mensch muss sie selbst öffnen.
- Der Mensch hat iPhone und iPad: Jedes Gerät hat einen eigenen Schlüssel und eine eigene Aufnahme.
- Die Biometrie des Geräts ändert sich später: Der Schlüssel wird ungültig. Der Mensch nimmt das Gerät neu auf.

**Ergebnis:** Der Daemon kennt Name, Knoten-ID, öffentliche Schlüssel und Gerätetoken des Geräts. Die privaten Schlüssel bleiben auf dem Gerät. Der Auth-Key ist verbraucht und nirgends gespeichert.

**Offen:** Wie der Knoten der App auf einem echten Gerät arbeitet ({{ ref("G64") }}). Wo der Daemon Schlüssel und Liste der Geräte ablegt ({{ ref("G68") }}).

**Quelle:** Bericht [Freigabe auf einem eigenen Gerät](../../explanation/spikes/80-freigabe-auf-einem-geraet.md), Abschnitt „Aufnahme des Schlüssels“; Bericht „App für die Freigabe auf dem Gerät“ ([Pull Request 199](https://github.com/seletz/passierschein/pull/199)), Abschnitt „Aufnahme“.
