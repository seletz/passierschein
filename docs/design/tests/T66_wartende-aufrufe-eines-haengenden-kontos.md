---
render_macros: true
id: 'T66'
titel: 'Wartende Aufrufe eines hängenden Kontos stehen nicht vor den Aufrufen der anderen Konten'
bereich: 'Backends'
lauf: '2.2'
stand: '2026-12-18'
order: 12
headless: true
status: aktiv
umsetzung: vorhanden
beweist: [F25]
---
# T66 — Wartende Aufrufe eines hängenden Kontos stehen nicht vor den Aufrufen der anderen Konten

{{ design_kopf(page) }}

**Form:** Go-Tests mit einem gefälschten SDK, dessen Clients einen Kern teilen. Kein echtes Token, kein echtes Konto.

| Test | Paket |
|---|---|
| `TestHangingAccountDoesNotQueueInSharedCore`, `TestWaitingCallEndsOutsideTheSDK`, `TestNextCallAfterFailureComesLater` | `internal/backend/onepassword` |

**Schritte:**

1. Drei Aufrufe an das Konto `firma` hängen.
2. Das gesunde Konto `privat` startet einen Aufruf.
3. Der erste hängende Aufruf endet.
4. Die Zeit eines Aufrufs endet, während er auf einen früheren Aufruf desselben Clients wartet.
5. Ein Aufruf scheitert, und der nächste Aufruf desselben Clients folgt.

**Erwartung:** Vom Konto `firma` ist höchstens ein Aufruf im SDK. Nach 3 antwortet `privat`, obwohl zwei Aufrufe von `firma` noch warten. Der Aufruf aus 4 endet mit dem Fehler seiner Frist und erreicht das SDK nicht. In 5 erreicht der nächste Aufruf das SDK erst nach einer Pause von 10 ms.

**Scheitert, wenn:** ein gesundes Konto auf alle wartenden Aufrufe eines hängenden Kontos wartet.

**Grenze:** Der Test belegt {{ ref("D78") }} nicht. Ein einzelner hängender Aufruf hält ein gesundes Konto weiter auf ({{ ref("G62") }}).

Belegt: {{ ref("F25") }}.
