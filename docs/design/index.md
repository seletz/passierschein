---
title: Design
description: "Das Design-Set von Passierschein: Security Boundaries, Use Cases, Entscheidungen, Features, Testfälle, Gaps und Risiken."
icon: lucide/drafting-compass
weight: 50
render_macros: true
---
# Design

Das Design-Set beschreibt, was Passierschein leistet und warum. Es entsteht
vor dem Code. Das Werkzeug `dg-register` vergibt die Nummern und prüft das
Set.

**Stand:** Designlauf 1 „Design bis MVP“ ist eingefroren. Stefan hat das
Design am 2026-11-11 im Review abgenommen. Der Lauf ist seit dem 2026-11-11
eingefroren ([Issue 2](https://github.com/seletz/passierschein/issues/2)).
Designlauf 2 „Nachträge aus der Entwicklung des MVP“ ist offen
([Issue 13](https://github.com/seletz/passierschein/issues/13)). Er hat vier
Teilstände:

- **Teilstand 2.0, Nachträge aus den Stufen 1 bis 3:** Entscheidungen
  {{ ref("D49") }} bis {{ ref("D59") }}, Testfälle {{ ref("T29") }} bis
  {{ ref("T31") }}, Gaps {{ ref("G21") }} bis {{ ref("G34") }}.
- **Teilstand 2.1, `0.3.0` vor dem Praxistest** (exec-Weg, App-Icon,
  mehrere Konten): Use Cases {{ ref("UC15") }} und {{ ref("UC16") }},
  Entscheidungen {{ ref("D60") }} bis {{ ref("D80") }}, Features
  {{ ref("F21") }} bis {{ ref("F26") }}, Testfälle {{ ref("T32") }} bis
  {{ ref("T52") }}, Gaps {{ ref("G35") }} bis {{ ref("G49") }}, Risiken
  {{ ref("RI13") }} und {{ ref("RI14") }}.
- **Teilstand 2.2, Weg über das Tailnet, nicht Teil von `0.3.0`**
  ([Issue 183](https://github.com/seletz/passierschein/issues/183)): Use
  Cases {{ ref("UC17") }} bis {{ ref("UC20") }}, Entscheidungen
  {{ ref("D81") }} bis {{ ref("D92") }}, Features {{ ref("F27") }} bis
  {{ ref("F32") }}, Testfälle {{ ref("T53") }} bis {{ ref("T60") }}, Gaps
  {{ ref("G53") }} bis {{ ref("G61") }}, Risiken {{ ref("RI15") }} bis
  {{ ref("RI19") }}.
- **Nachtrag zu `0.3.0` im Teilstand 2.2**
  ([Issue 198](https://github.com/seletz/passierschein/issues/198)):
  Entscheidungen {{ ref("D94") }} und {{ ref("D95") }}, Testfälle
  {{ ref("T61") }} und {{ ref("T62") }}, Gap {{ ref("G62") }}.
- **Teilstand 2.3, Freigabe auf einem eigenen Gerät, nicht Teil von `0.3.0`**
  ([Issue 207](https://github.com/seletz/passierschein/issues/207)): Use
  Cases {{ ref("UC21") }} bis {{ ref("UC25") }}, Entscheidungen
  {{ ref("D98") }} bis {{ ref("D123") }},
  {{ ref("D127") }} bis {{ ref("D129") }} und {{ ref("D135") }} bis
  {{ ref("D137") }}, Features {{ ref("F33") }} bis
  {{ ref("F40") }}, Testfälle {{ ref("T67") }} bis {{ ref("T90") }}, Gaps
  {{ ref("G63") }} bis {{ ref("G73") }} und {{ ref("G79") }} bis {{ ref("G81") }} und {{ ref("G88") }}, Risiken
  {{ ref("RI20") }} bis {{ ref("RI30") }}.

Ein Artefakt aus der Zeit vor dem 2026-12-02 trägt im Feld `lauf` den Wert
2.0, auch wenn es zu Teilstand 2.1 gehört. `dg-register` ändert das Feld
`lauf` eines bestehenden Artefakts nicht
([Issue 117](https://github.com/seletz/passierschein/issues/117)). Die
Liste nennt die Zuordnung. Ein neues Artefakt erhält 2.3. Nach dem
Praxistest von `0.3.0` friert Lauf 2 ein.

**Eingefroren heißt:** Der Text eines Artefakts eines eingefrorenen Laufs ändert sich
nicht mehr. Findet die Entwicklung einen Fehler im Design, oder wirft Stefan
bei einer Abnahme eine Entscheidung um, entsteht in einem neuen Lauf eine
neue Entscheidung. Die alte Entscheidung erhält den Status „ersetzt“. Der
Status bleibt änderbar: `dg-register set` schließt zum Beispiel einen offenen
Gap eines eingefrorenen Laufs. Der Text des Gaps bleibt gleich.

## Lesereihenfolge

1. [Security Boundaries](50-security-boundaries.md): Zonen, Grenzen und
   Maßnahmen. Diese Seite ist das Bedrohungsmodell. Der
   [Nachtrag Lauf 2](51-security-boundaries-nachtrag-lauf-2.md) nennt den
   exec-Weg und die Auslieferung außerhalb von dev. Der
   [Nachtrag Tailnet](52-security-boundaries-nachtrag-tailnet.md) nennt die
   Grenze B4 für Anfragen aus VMs über das Tailnet. Der
   [Nachtrag Gerät](53-security-boundaries-nachtrag-geraet.md) nennt die
   Grenzen B9 und B10 für die Freigabe auf einem eigenen Gerät.
2. [Use Cases](use-cases/index.md): Ablauf je Akteur. Der Hauptablauf ist
   {{ ref("UC1") }}.
3. [Entscheidungen](decisions/index.md)
4. [Features](features/index.md)
5. [Testfälle](tests/index.md)
6. [Gaps](gaps/index.md)
7. [Risiken](risks/index.md)

## Familien

| Familie | Bereich |
|---|---|
| UC | {{ ref("UC1") }}–{{ ref("UC25") }} |
| D | {{ ref("D1") }}–{{ ref("D137") }} |
| F | {{ ref("F1") }}–{{ ref("F40") }} |
| T | {{ ref("T1") }}–{{ ref("T90") }} |
| G | {{ ref("G1") }}–{{ ref("G88") }} |
| RI | {{ ref("RI1") }}–{{ ref("RI30") }} |

## Bestätigt und angenommen

Eine Entscheidung hat eine von zwei Herkünften:

- **Bestätigt:** {{ ref("D1") }} bis {{ ref("D22") }} stammen aus der
  Projektnotiz vom 2026-11-11. Stefan hat sie getroffen.
- **Im Review abgenommen:** {{ ref("D23") }} bis {{ ref("D47") }} sind
  Vorschläge dieses Designlaufs. Stefan hat sie am 2026-11-11 abgenommen,
  mit den Ausnahmen der nächsten Zeile.
- **Annahme:** Die Seite zeigt eine Annahme mit dem Zusatz „(Annahme)“.
  Offen ist {{ ref("D29") }} (bleibt Annahme bis zum Praxistest).
- **Im Review neu entstanden:** {{ ref("D48") }} (eine Störung des Daemons
  sperrt die Auslieferung global).
- **Im Review neu gefasst:** {{ ref("D12") }} und {{ ref("D47") }}. Die
  Konfiguration nennt die Vaults und ihre Umgebung ausdrücklich. Der Daemon
  vergleicht keine Namensmuster.
- **Aus der Projektnotiz, wieder offen:** {{ ref("D3") }} (Transport in die
  VM).
- **In Lauf 2 bestätigt:** {{ ref("D60") }} bis {{ ref("D68") }} (exec-Weg
  und Auslieferung je Umgebung für `0.3.0`). Stefan hat sie am 2026-11-15
  mit dem [Pull Request 94](https://github.com/seletz/passierschein/pull/94)
  bestätigt. Sie ersetzen {{ ref("D10") }}, {{ ref("D24") }}, {{ ref("D32") }}
  und {{ ref("D41") }}.
- **In Lauf 2 bestätigt:** {{ ref("D69") }} (App-Icon: stilisierter
  Reisepass). Stefan hat den Entwurf am 2026-11-15 im
  [Pull Request 109](https://github.com/seletz/passierschein/pull/109)
  gewählt.
- **In Lauf 2 für mehrere 1Password-Konten:** {{ ref("D70") }} hat Stefan am
  2026-11-15 entschieden: Jeder Vault nennt sein Konto. {{ ref("D71") }} bis
  {{ ref("D75") }} kommen aus
  [Issue 88](https://github.com/seletz/passierschein/issues/88); Stefan hat
  sie am 2026-11-16 in PR 114 bestätigt. {{ ref("D72") }} ersetzt {{ ref("D51") }}.
- **Aus der Umsetzung des exec-Wegs, bestätigt:** {{ ref("D76") }} (Laufzeit
  0 in jeder Umgebung) und {{ ref("D77") }} (drei Auslegungen im Daemon).
  Stefan hat sie am 2026-11-16 zum
  [Pull Request 115](https://github.com/seletz/passierschein/pull/115)
  bestätigt. Sie ergänzen {{ ref("D61") }}, {{ ref("D63") }} und
  {{ ref("D65") }}.
- **In Lauf 2 vorgeschlagen, wartet auf Stefan:** {{ ref("D78") }} (Status je
  1Password-Konto, schließt {{ ref("G45") }}) und {{ ref("D79") }} (Tokens beim
  Start nebeneinander lesen) aus
  [Issue 119](https://github.com/seletz/passierschein/issues/119). Beide sind
  Annahmen, bis Stefan sie bestätigt.
- **Weg über das Tailnet:** {{ ref("D81") }} bis {{ ref("D90") }} hat Stefan
  am 2026-12-12 in [Issue 181](https://github.com/seletz/passierschein/issues/181)
  entschieden. {{ ref("D91") }} (der Daemon schreibt die Zuordnung einer VM)
  und {{ ref("D92") }} (Projekt aus der Zuordnung) sind Annahmen, bis Stefan
  sie bestätigt.
- **Freigabe auf einem eigenen Gerät:** {{ ref("D98") }} bis {{ ref("D101") }} hat
  Stefan am 2026-12-18 in
  [Issue 184](https://github.com/seletz/passierschein/issues/184) und
  [Issue 197](https://github.com/seletz/passierschein/issues/197)
  entschieden. Am selben Tag hat er auf der Entscheidungsseite
  {{ ref("D102") }}, {{ ref("D103") }}, {{ ref("D110") }} bis {{ ref("D113") }} und {{ ref("D115") }}
  bis {{ ref("D118") }} entschieden. {{ ref("D103") }} öffnet {{ ref("D53") }} nur für die
  App auf dem Gerät. {{ ref("D113") }} ändert nur die Frist aus {{ ref("D30") }}, und nur
  mit einem aufgenommenen Gerät. Der Rest beider Entscheidungen gilt weiter.
- **Freigabe auf einem eigenen Gerät, wartet auf Stefan:** {{ ref("D104") }} bis
  {{ ref("D109") }}, {{ ref("D114") }}, {{ ref("D119") }} bis {{ ref("D123") }}, {{ ref("D127") }} bis
  {{ ref("D129") }} und {{ ref("D135") }} bis {{ ref("D137") }} sind Annahmen, bis Stefan sie
  bestätigt. Zwei davon würden gültige Entscheidungen ersetzen:
  {{ ref("D106") }} würde {{ ref("D7") }} und {{ ref("D31") }} ersetzen, {{ ref("D109") }} würde
  {{ ref("D40") }} ersetzen. Die alten Entscheidungen bleiben bis dahin gültig.

Drei Entscheidungen ruhen auf Spikes: {{ ref("D39") }} (1Password-SDK),
{{ ref("D31") }} und {{ ref("D45") }} (Freigabe-UI), {{ ref("D46") }}
(Signatur der Swift-App). Kein Spike hat 1Password oder die echte
Developer ID benutzt. Die offenen Praxistests stehen in {{ ref("G3") }},
{{ ref("G4") }} und {{ ref("G5") }}.

## Umfang des MVP

Das MVP umfasst die Stufen 1 bis 3 ({{ ref("D23") }}). Das Feld `stufe` an
Use Cases und Features nennt die Stufe des Stufenplans:

| Stufe | Inhalt | Meilenstein |
|---|---|---|
| 1 | lokal mit Fake-Backend und Fake-UI | M1 |
| 2 | Freigabe-App in Swift | M2 |
| 3 | echtes 1Password-Backend | M3 |
| 4 | Hook gegen den direkten Aufruf von `op` | M4 |
| 5 | Agents in der VM | M5 |
| 6 | Freigabe auf einem eigenen Gerät | M6 |

Das MVP isoliert nicht ({{ ref("RI5") }}). Es macht Freigaben
nachvollziehbar.

## Was mit Absicht fehlt

- **Szenarien** gibt es nicht. Das Set hat noch keine Durchläufe mit Daten,
  aus denen ein Szenario entsteht.
- **Release Scope** hat keine eigene Seite. Der Umfang steht im Feld `stufe`.

## Regeln

- Eine Nummer entsteht nur über `dg-register reserve` oder `dg-register neu`.
- Den Status ändert nur `dg-register set`.
- Ein Verweis auf ein Artefakt nutzt das Makro `ref`.

Die Schritte stehen in der Anleitung
[Design-Artefakt anlegen](../how-to/94-design-artefakt-anlegen.md). Die
Läufe stehen in `docs/design/laeufe.yaml`. Die Vergabedateien der Nummern
stehen unter `docs/design/register/`.
