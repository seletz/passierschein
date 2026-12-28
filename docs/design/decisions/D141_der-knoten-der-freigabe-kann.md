---
render_macros: true
id: 'D141'
titel: 'Der Knoten der Freigabe kann ohne Tag dem Nutzer gehören'
bereich: 'Grenzen und Identität'
lauf: '2.3'
stand: '2026-12-28'
order: 27
headless: true
status: gueltig
use_cases: [UC21, UC22]
beleg:
  quelle: ['#223']
  notiz: 'zu bestätigen durch Stefan; Quelle: Anweisung vom 2026-12-27'
  annahme: true
---
# D141 — Der Knoten der Freigabe kann ohne Tag dem Nutzer gehören

{{ design_kopf(page) }}

**Entscheidung (Annahme):** Der Schlüssel `device_approval.node_owner` legt fest, wem der Knoten der Freigabe im Tailnet gehört.

- `tag` ist der Standard. Der Knoten trägt `tag:a38-host`, wie bisher ({{ ref("D105") }}, {{ ref("D131") }}).
- `user` lässt den Knoten ohne Tag beitreten und laufen. Er gehört dann dem Nutzer, der den Auth-Key erzeugt hat.
- Der Schlüssel gilt nur für den Knoten der Freigabe. Der Knoten einer Welt trägt immer sein Tag ({{ ref("D81") }}). `node_owner` in einer Welt verhindert den Start.
- Mit `user` ist jedes Tag am Knoten ein Fehler. Der Beitritt bricht dann ab und hinterlässt keinen Zustand. Ein laufender Knoten meldet den Zustand `error`.
- Ein Wechsel zwischen `tag` und `user` verlangt einen neuen Beitritt.
- `a38 device join`, `a38 device status`, `a38 doctor`, `a38 config validate` und `a38 config show` nennen die Betriebsart. `join` und `validate` nennen auch den passenden Auth-Key, `doctor` nennt ihn, wenn der Beitritt fehlt.

**Unverändert:** Der Daemon prüft jede Verbindung mit `WhoIs`. Er lehnt unbekannte und geteilte Knoten und die verbotenen Tags ab. Danach zählt nur die Liste der bestätigten Geräte. Die Aufnahme verlangt Einmalcode, Vergleich des Fingerabdrucks und zweimal Touch ID ({{ ref("D108") }}).

**Anlass:** Der Eigentümer nutzt für den ersten Test ein vorhandenes Tailnet. Dessen Policy verbindet nur die eigenen Geräte eines Nutzers. Ein Knoten mit Tag gehört keinem Nutzer, die Regel lässt das Gerät dann nicht durch. Der Eigentümer ändert die Policy nicht.

**Verhältnis zu {{ ref("D105") }} und {{ ref("D131") }}:** Beide bleiben gültig. Diese Entscheidung ergänzt eine Option. Das vorhandene Tailnet ist dort die Option TN2.

**Preis gegenüber dem Tag:**

- Jeder Knoten desselben Nutzers erreicht den Port, wenn die Policy eigene Geräte verbindet. Er sieht keine Anfrage und entscheidet nichts, erreicht aber den HTTP-Server vor der Ablehnung.
- Das Tag des Personal Assistant ist kein verlässliches Merkmal mehr ({{ ref("G89") }}).
- Der Knoten des Daemons ist selbst ein eigenes Gerät. Wer seinen Zustand kopiert, erreicht alles, was die Policy eigenen Geräten erlaubt.
- Auch der Auth-Key des Geräts im QR-Code trägt dann kein Tag. Wer den QR-Code zuerst nutzt, tritt als eigenes Gerät des Nutzers bei ({{ ref("RI28") }}). Dieselbe Folge hat eine Kopie des Zustands vom Gerät ({{ ref("RI27") }}).
- Der Knotenschlüssel läuft ab, im Standard nach 180 Tagen. Danach ist ein neuer Beitritt nötig, oder der Eigentümer schaltet den Ablauf für den Knoten in der Admin-Konsole ab.

**Alternativen:**

| Option | Vorteil | Nachteil |
|---|---|---|
| **Schlüssel `node_owner` mit Standard `tag` (gebaut)** | Bestehende Konfigurationen bleiben gleich. Die Schwächung ist sichtbar. | eine Betriebsart mehr |
| Nur `tag`, dazu eine Regel in der Policy | engste Policy | Der Eigentümer will die Policy dieses Tailnets nicht ändern. |
| Eigenes Tailnet nur für die Freigabe | nur Daemon und Geräte darin | eine Anmeldung und ein Tailnet mehr |
| Knoten ohne Tag bei fehlendem Tag still annehmen | kein Schlüssel in der Konfiguration | Ein falscher Auth-Key fällt nicht auf. |

**Quelle:** Anweisung des Eigentümers vom 2026-12-27, übermittelt vom Koordinator; [Issue 223](https://github.com/seletz/passierschein/issues/223).
