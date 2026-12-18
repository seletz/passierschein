---
render_macros: true
id: 'G74'
titel: 'T60 sucht eine Zeichenkette, die der linux-Build auch ohne Upload von Logs enthält'
bereich: 'Betrieb und Release'
lauf: '2.2'
stand: '2026-12-18'
order: 7
headless: true
type: Gap
kind: design
status: offen
register:
  owner: Stefan
---
# G74 — T60 sucht eine Zeichenkette, die der linux-Build auch ohne Upload von Logs enthält

{{ design_kopf(page) }}

{{ ref("T60") }} sucht in Schritt 2 die Zeichenkette `log.tailscale.com` in beiden Binaries und erwartet keinen Fund.

Gemessen mit `tailscale.com` v1.106.7: Das Binary für darwin/arm64 enthält die Zeichenkette mit dem Build-Tag `ts_omit_logtail` nicht. Das Binary für linux/amd64 enthält sie trotz des Build-Tags. Sie stammt aus einem Vergleich in `net/tlsdial/tlsdial.go`, der nur in einer Testumgebung von Tailscale wirkt. Der Upload fehlt in beiden Binaries.

`scripts/tsnet-check.sh` sucht deshalb zwei andere Zeichenketten: `https://log.tailscale.com` und `tailnode.log.tailscale.io`. Beide stehen in einem Binary ohne den Build-Tag und fehlen mit dem Build-Tag. Das Skript prüft beides.

Offene Frage: Übernimmt {{ ref("T60") }} die beiden Zeichenketten?

**Quelle:** [Issue 205](https://github.com/seletz/passierschein/issues/205), Umsetzung von Schritt 1.
