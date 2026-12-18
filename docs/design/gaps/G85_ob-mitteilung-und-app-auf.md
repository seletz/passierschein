---
render_macros: true
id: 'G85'
titel: 'Ob Mitteilung und App auf dem Gerät dieselbe Sprache haben, ist offen'
bereich: 'Oberflächen'
lauf: '2.3'
stand: '2026-12-19'
order: 7
headless: true
type: Gap
kind: design
status: offen
register:
  owner: Stefan
---
# G85 — Ob Mitteilung und App auf dem Gerät dieselbe Sprache haben, ist offen

{{ design_kopf(page) }}

Der Daemon sendet nur den Schlüssel des Textes. iOS wählt den Satz aus der App in der Sprache des Geräts ({{ ref("D135") }}). Die App hat den Satz deutsch und englisch. Die Oberfläche der App ist nur englisch. Auf einem deutschen Gerät führt eine deutsche Mitteilung deshalb in eine englische App.

Am Mac gilt: Das Popup ist englisch, der Dialog von Touch ID folgt der Sprache des Systems ({{ ref("G34") }}). Für das Gerät gibt es keine Entscheidung.

**Gebaut ist:** Mitteilung in der Sprache des Geräts, App englisch. Das Protokoll hängt nicht von der Wahl ab.

Offene Frage für den Eigentümer: Welche Sprache haben Mitteilung und App?

| Option | Folge |
|---|---|
| **1. Mitteilung in der Sprache des Geräts, App englisch (gebaut, Vorschlag)** | Dieselbe Regel wie am Mac. Auf einem deutschen Gerät stehen zwei Sprachen. |
| 2. Beide in der Sprache des Geräts | Eine Sprache je Gerät. Jeder Text der App braucht eine Übersetzung. Popup am Mac und App unterscheiden sich dann. |
| 3. Beide englisch | Eine Sprache überall. {{ ref("D135") }} nennt deutsche Sätze und braucht einen neuen Text. |

**Quelle:** [Issue 223](https://github.com/seletz/passierschein/issues/223); Pull Request 228, Abschnitt „Unklar im Format“, Punkt 8.
