---
title: "Security Boundaries, Nachtrag Tailnet"
description: "Nachtrag zu den Security Boundaries: die Grenze B4 für Anfragen aus VMs über das Tailnet ihrer Welt (Weg O1)."
render_macros: true
weight: 7
tags:
  - Thema/Sicherheit
---
# Security Boundaries, Nachtrag Tailnet

Diese Seite ergänzt [Security Boundaries](50-security-boundaries.md) und den
[Nachtrag Lauf 2](51-security-boundaries-nachtrag-lauf-2.md). Die Seite aus
Designlauf 1 ist eingefroren. Ihr Text ändert sich nicht. Dieser Nachtrag gilt
an den genannten Stellen vor ihr. Er trägt keine eigene Nummer. Die Klassen
sind dieselben: **enforced**, **inherited**, **not-provided**.

**Stand:** Designlauf 2, [Issue 183](https://github.com/seletz/passierschein/issues/183).
Stefan hat {{ ref("D81") }} bis {{ ref("D90") }} am 2026-12-12 entschieden.
{{ ref("D91") }} und {{ ref("D92") }} sind Annahmen. Die Testfälle
{{ ref("T53") }} bis {{ ref("T60") }} sind zu bauen. Eine Klasse
**enforced** gilt erst, wenn ihr Testfall grün ist.

## Was dieser Nachtrag ersetzt

| Stelle auf der Seite aus Lauf 1 | Neue Aussage |
|---|---|
| Grenze B4, Transport „offen (Stufe 5)“ | Je Welt ein `tsnet`-Knoten des Daemons mit `tag:a38-host`; die VM mit `tag:agent` verbindet sich direkt ({{ ref("D81") }}). |
| Tabelle „B4 Zugang aus der VM“ | Die Tabelle [B4 über das Tailnet](#b4-uber-das-tailnet) ersetzt sie. |
| B1: „Die Sitzung und die Herkunft bestimmt der Daemon“ über Peer-Daten | Über das Tailnet bestimmt der Daemon die Herkunft mit `WhoIs` und dem annehmenden Knoten ({{ ref("D83") }}, {{ ref("D84") }}). Das Projekt folgt aus der Zuordnung der VM ({{ ref("D92") }}, Annahme). |
| B1: „Der Daemon unterscheidet Sitzungen in der VM.“ **not-provided** (bis Stufe 5) | Bleibt **not-provided**. Tailscale kennt keinen Prozess. Die VM ist die Sitzung ({{ ref("D81") }}). |
| B6: „Nur der Mensch ändert die Konfiguration.“ | Siehe [B6 Konfiguration](#b6-konfiguration). |

## Zonen

Die Zonen bleiben. Zwei Ergänzungen:

- Das Tailnet einer Welt mit dem Koordinationsserver von Tailscale ist ein
  externer Dienst wie Z4. Er ist vertraut für die Identität der Knoten.
- Der Personal Assistant ist keine Zone von `a38`. Er ist ein Prozess
  desselben macOS-Benutzers ({{ ref("D82") }}, {{ ref("RI18") }}).

## Neues Schutzgut

| Schutzgut | Schutzziel |
|---|---|
| Zustand der Knoten je Welt | Vertraulichkeit: Nur der Daemon tritt mit diesem Knoten in der Welt auf. |

## B4 über das Tailnet

| Maßnahme | Klasse | Mechanismus | Nachweis |
|---|---|---|---|
| Die VM enthält keine Werkzeuge von 1Password. | inherited | Aufbau der VM ({{ ref("D2") }}); linux-Build ohne Backend ({{ ref("D42") }}) | {{ ref("T13") }}, {{ ref("T60") }} |
| Nur eine aufgenommene VM der Welt erreicht den Agent-Endpunkt. | inherited und enforced | Policy je Welt `tag:agent` → `tag:a38-host:<port>`; im Daemon Tag, kein Sharer, Paar aus Welt und Knoten-ID in der Zuordnung ({{ ref("D84") }}) | {{ ref("T54") }}; Policy: {{ ref("G59") }} |
| Der Endpunkt ist vor anderen Geräten und Prozessen geschützt. | enforced | Listener von `tsnet`, kein Listener des Betriebssystems; Ablehnung jedes Knotens ohne Tag ({{ ref("D84") }}, {{ ref("D85") }}) | {{ ref("T54") }}, {{ ref("T56") }} |
| Die Welt einer Anfrage bestimmt der Daemon. | enforced | Die Welt ist der annehmende Knoten; die Angabe des Agents steht getrennt ({{ ref("D83") }}) | {{ ref("T55") }} |
| Die VM erreicht nur den Agent-Endpunkt, nie den Admin-Socket. | enforced | Der Listener bedient nur das Agent-Protokoll ({{ ref("D85") }}, {{ ref("D44") }}). | {{ ref("T56") }} |
| Eine VM bestätigt ihre Aufnahme nicht selbst. | enforced | Bestätigung nur über Admin-Socket oder `a38 tui` ({{ ref("D85") }}, {{ ref("D87") }}) | {{ ref("T56") }}, {{ ref("T57") }} |
| Der Daemon kennt die VM. | enforced | Knoten-ID und Tags aus `WhoIs`; Name aus der Zuordnung ({{ ref("D84") }}, {{ ref("D87") }}) | {{ ref("T54") }}, {{ ref("T59") }} |
| Der Personal Assistant erhält keinen Wert und keine Entscheidung. | enforced | kein Weg zu `pa`; der Knoten von `pa` wird abgelehnt ({{ ref("D82") }}, {{ ref("D84") }}) | {{ ref("T54") }} |
| Eine Welt erreicht nur ihre Umgebungen. | enforced | Grenze je Welt, Standard dev ({{ ref("D88") }}) | {{ ref("T58") }} |
| Der Beitrittsschlüssel bleibt nicht zurück. | enforced | einmal über stdin, verworfen ({{ ref("D86") }}) | {{ ref("T53") }} |
| `tsnet` sendet keine Logs an Tailscale. | enforced | Build-Tag `ts_omit_logtail` ({{ ref("D89") }}) | {{ ref("T60") }} |
| Die Identität eines Knotens ist echt. | inherited | Koordinationsserver von Tailscale; optional Tailnet Lock | – |
| Der Daemon unterscheidet Sitzungen in der VM. | **not-provided** | Tailscale kennt keinen Prozess; die VM ist die Sitzung ({{ ref("D81") }}). | – |
| Der Knotenschlüssel der VM bleibt in der VM. | **not-provided** | Ein Agent mit Root-Recht kopiert den Zustand von `tailscaled` ({{ ref("RI17") }}). | – |
| Ein Wert aus test oder prod bleibt außerhalb der VM. | **not-provided** | Der exec-Weg startet das Kommando in der VM ({{ ref("RI19") }}). | – |
| Der Zustand der Knoten des Daemons ist geschützt. | **not-provided** | Datei `0600`; ein Prozess desselben Benutzers liest sie ({{ ref("RI18") }}, {{ ref("G57") }}). | – |

## B6 Konfiguration

| Maßnahme | Klasse | Mechanismus | Nachweis |
|---|---|---|---|
| Nur der Mensch ändert die Konfiguration. | **not-provided** | Die Datei gehört dem Benutzer ({{ ref("RI5") }}, {{ ref("RI18") }}). Neu: Der Daemon schreibt die Zuordnung einer VM nach der Bestätigung des Menschen selbst ({{ ref("D91") }}, Annahme). Der Daemon schreibt, entscheidet aber nicht. Ein Fehler im Daemon kann die Datei ändern ({{ ref("RI4") }}). Lokal erreicht ein Prozess desselben Benutzers den Admin-Socket und kann eine Aufnahme bestätigen. | – |
| Eine Zuordnung entsteht nur nach einer Bestätigung. | enforced | offene Aufnahme, Bestätigung über Admin-Socket oder `a38 tui` ({{ ref("D87") }}) | {{ ref("T57") }} |

## Was offen bleibt

- Entfernen einer VM und Abbilder ({{ ref("G54") }}).
- Verhalten nach dem Schlaf des Mac ({{ ref("G55") }}); eine Freigabe ohne Mac bleibt vertagt ({{ ref("G9") }}).
- Ort und Schutz des Zustands der Knoten ({{ ref("G57") }}).
- Version von `tailscale.com` und Befunde von `govulncheck` ({{ ref("G58") }}, {{ ref("RI16") }}).
- Test im echten Tailnet ({{ ref("G59") }}).

**Quelle:** [Issue 183](https://github.com/seletz/passierschein/issues/183),
[Issue 181](https://github.com/seletz/passierschein/issues/181), Bericht
[Anfrage über das Tailnet](../explanation/spikes/70-anfrage-ueber-das-tailnet.md),
Abschnitt O1.
