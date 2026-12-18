---
render_macros: true
id: 'UC25'
titel: 'Der Mensch will auf dem Gerät freigeben und der Mac schläft oder ist aus'
bereich: 'Freigabe'
lauf: '2.3'
stand: '2026-12-18'
order: 5
headless: true
status: aktiv
stufe: 6
---
# UC25 — Der Mensch will auf dem Gerät freigeben und der Mac schläft oder ist aus

{{ design_kopf(page) }}

**Akteure:** Agent in der VM, Daemon auf dem Mac, App auf dem Gerät, Mensch.

**Auslöser:** Ein Agent in einer VM fragt an, und der Mac schläft oder ist aus. Oder der Mac schläft ein, während eine Anfrage wartet.

```mermaid
sequenceDiagram
    autonumber
    participant A as a38 mcp (vm-beispiel)
    participant D as Daemon (Mac)
    participant P as Push-Dienst (APNs)
    participant G as App auf geraet-beispiel
    actor H as Mensch
    alt Mac schläft schon
        A--xD: Anfrage erreicht den Daemon nicht
        Note over A: daemon_unavailable
        Note over G: keine Mitteilung
    else Mac schläft nach der Mitteilung ein
        A->>D: Anfrage
        D-)P: Mitteilung
        P-)G: „Eine Anfrage wartet.“<br/>beispielprojekt
        Note over D: Mac schläft ein
        H->>G: öffnet die App
        G--xD: keine Verbindung
        G-->>H: „Der Mac ist nicht erreichbar.“
    else Mac ist wach und gesperrt
        A->>D: Anfrage
        D-)P: Mitteilung
        P-)G: „Eine Anfrage wartet.“<br/>beispielprojekt
        Note over G,H: weiter mit der Freigabe<br/>auf dem Gerät
    end
```

**Ablauf:**

1. Der Mac schläft: Kein Daemon nimmt die Anfrage an. `a38 mcp` meldet `daemon_unavailable` ({{ ref("UC20") }}). Niemand sendet eine Mitteilung.
2. Der Mac schläft nach der Mitteilung ein: Die App erreicht den Daemon nicht. Sie zeigt „Der Mac ist nicht erreichbar.“ und keine alte Anfrage.
3. Der Mac wacht wieder auf: Der Daemon prüft die Frist mit seiner Uhr. Eine abgelaufene Anfrage endet mit `timeout`. Er nimmt keine späte Entscheidung an.
4. Der Mac ist wach und gesperrt: Die Freigabe läuft wie in {{ ref("UC22") }}. Diesen Fall löst die App.

**Ergebnis:** Ohne wachen Mac gibt es keine Freigabe und keine Auslieferung. Es gibt keinen Ersatzweg, auch nicht über den Personal Assistant ({{ ref("D101") }}).

**Grenze:** Die App beantwortet {{ ref("G9") }} nur für den wachen Mac. Der Daemon bleibt auf macOS ({{ ref("D103") }}).

**Offen:** Eine Freigabe ohne Mac ({{ ref("G70") }}). Verhalten der Knoten nach dem Schlaf ({{ ref("G55") }}). Erkennung der Sperre und Schlaf während einer offenen Anfrage ({{ ref("G69") }}).

**Quelle:** Bericht „App für die Freigabe auf dem Gerät“ ([Pull Request 199](https://github.com/seletz/passierschein/pull/199)), Abschnitt „Wenn der Mac schläft“; Bericht [Freigabe auf einem eigenen Gerät](../../explanation/spikes/80-freigabe-auf-einem-geraet.md), Abschnitt „Was ungelöst bleibt, wenn der Mac schläft“.
