---
render_macros: true
id: 'G89'
titel: 'Ohne Tag erkennt der Daemon den Knoten des Personal Assistant nicht mehr'
bereich: 'Grenzen und Identität'
lauf: '2.3'
stand: '2026-12-28'
order: 17
headless: true
type: Gap
kind: design
status: offen
register:
  owner: Stefan
---
# G89 — Ohne Tag erkennt der Daemon den Knoten des Personal Assistant nicht mehr

{{ design_kopf(page) }}

{{ ref("D101") }} verlangt: Der Daemon lehnt den Knoten des Personal Assistant als fremden Knoten ab. Ein Merkmal dafür ist `tag:pa`. Läuft der Knoten der Freigabe ohne Tag ({{ ref("D141") }}), hängen im selben Tailnet oft nur Knoten ohne Tag. Auch der Knoten des Personal Assistant trägt dann keines.

**Was ihn weiter ausschließt:**

1. Seine Knoten-ID steht nicht in der Liste der Geräte. Der Daemon antwortet auf jede Nachricht mit derselben Ablehnung.
2. Ein neues Gerät braucht ein offenes Fenster und den Einmalcode. Das Fenster öffnet nur Touch ID am Mac ({{ ref("D108") }}).
3. Der Mensch vergleicht den Fingerabdruck und bestätigt mit Touch ID.
4. Eine Entscheidung braucht eine Signatur mit dem Schlüssel des Geräts ({{ ref("D106") }}).

**Was fehlt:**

- Nimmt der Mensch den Knoten des Personal Assistant irrtümlich auf, hält ihn kein Tag mehr auf. Es bleibt der Vergleich des Fingerabdrucks.
- Der Daemon erkennt den Versuch nicht als den des Personal Assistant. Das Log nennt nur die Knoten-ID und den Grund `not a device`.
- Der Personal Assistant läuft unter demselben macOS-Benutzer wie der Daemon. Er kann die Liste der Geräte in der Datei ändern ({{ ref("RI24") }}). Das gilt mit und ohne Tag. `a38 doctor` meldet ein Gerät ohne Bestätigung im Audit-Log.

Offene Fragen für den Eigentümer:

1. Genügen Liste, Aufnahme und Signatur für {{ ref("D101") }}, wenn das Tag fehlt?

    | Option | Folge |
    |---|---|
    | **1. Ja (gebaut, Vorschlag für den ersten Test)** | Kein weiterer Aufwand. Das Tag war nur eine zusätzliche Schranke. |
    | 2. Eine Liste gesperrter Knoten-IDs in der Konfiguration | Schützt vor der irrtümlichen Aufnahme. Der Eigentümer pflegt die Liste. |
    | 3. `node_owner: user` nur für den Test, danach ein eigenes Tailnet nach {{ ref("D105") }} | Das Tag gilt wieder. Es kostet ein weiteres Tailnet. |

2. Darf der Daemon Knoten eines anderen Nutzers ablehnen, bevor er die Liste prüft? Heute lehnt er sie über die Liste ab. Bei offenem Fenster erreichen sie die Aufnahme, wenn die Policy sie durchlässt.

**Quelle:** Anweisung des Eigentümers vom 2026-12-27, übermittelt vom Koordinator; [Issue 223](https://github.com/seletz/passierschein/issues/223).
