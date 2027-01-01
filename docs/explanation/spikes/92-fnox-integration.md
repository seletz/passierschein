---
title: "Spike: fnox integrieren"
description: "Der Spike liest den Quelltext von fnox 1.59.0 und prüft, ob Passierschein fnox integrieren und selbst nur die Freigabe-App und den Weg über das Tailnet liefern kann."
render_macros: true
tags:
  - Spike
  - Sicherheit
  - 1Password
---
# Spike: fnox integrieren

Stand: 2027-01-01. Bezug: [Issue 275](https://github.com/seletz/passierschein/issues/275). Gegenstand: [fnox](https://github.com/jdx/fnox) v1.59.0 vom 2026-12-31, Commit `62e51a4`, Lizenz MIT.

Der Spike entscheidet nichts. Er vergleicht Varianten und nennt die Entscheidungen für den Eigentümer.

Der Spike hat den Quelltext von fnox nur gelesen. Er hat fnox nicht gebaut, nicht installiert und nicht ausgeführt. Er hat kein 1Password, keinen Schlüsselbund und kein Touch ID benutzt. Es gibt keinen Wegwerfcode.

## Frage

Kann Passierschein fnox integrieren und selbst nur die Freigabe-App (macOS, iPhone und iPad) und den Weg über das Tailnet liefern?

Zwei Regeln des Eigentümers gelten für jede Variante:

- **Regel 1Password:** Zugriff nur über das Go-SDK mit dem Token eines Service Accounts ({{ ref("D1") }}, {{ ref("D39") }}). Kein `op`, auch nicht lesend. Keine Desktop-Integration. Kein SSH-Agent von 1Password.
- **Grundsatz Mensch:** Der Agent kommt als derselbe Benutzer nicht am Menschen vorbei an den Wert.

## Kennzeichen der Aussagen

- **[Quelltext]** Der Quelltext von fnox v1.59.0 oder von Passierschein belegt die Aussage. Datei und Zeile stehen dabei.
- **[Doku]** Die Dokumentation von fnox, ein Pull Request oder das Design-Set belegt die Aussage.
- **[Annahme]** Ableitung ohne Beleg.

Kein Befund ist gemessen.

## Ergebnis

**Nein, nicht in dieser Aufteilung.** Drei Befunde tragen die Antwort:

1. **[Quelltext]** fnox liest 1Password nur mit `op` ([`providers/onepassword.rs:265-290`](https://github.com/jdx/fnox/blob/v1.59.0/crates/fnox-core/src/providers/onepassword.rs#L265-L290)). Das verstößt gegen die Regel 1Password, auch mit dem Token eines Service Accounts.
2. **[Quelltext]** Die Freigabe mit Touch ID gehört zu genau einem Provider: dem Schlüsselbund mit `touch_id = true` ([`keychain/provider.rs:173-246`](https://github.com/jdx/fnox/blob/v1.59.0/crates/fnox-core/src/providers/keychain/provider.rs#L173-L246)). Sie ist keine Schicht vor allen Providern. Für `fnox mcp` ist sie gesperrt ([`commands/mcp.rs:31-33`](https://github.com/jdx/fnox/blob/v1.59.0/src/commands/mcp.rs#L31-L33), [`providers/mod.rs:409-423`](https://github.com/jdx/fnox/blob/v1.59.0/crates/fnox-core/src/providers/mod.rs#L409-L423)).
3. **[Quelltext]** fnox hat keine Stelle, an der eine fremde Freigabe vor jedem Lesen entscheidet. Der einzige passende Anschluss ist ein eigener Provider, zum Beispiel als Lua-Plugin.

| Variante | Regel 1Password | Grundsatz Mensch | Aufwand | Bewertung |
|---|---|---|---|---|
| V1: fnox als Backend hinter dem Daemon | verletzt für 1Password; eingehalten für andere Quellen | wie heute, wenn der Daemon die Konfiguration von fnox besitzt | mittel | kein Nutzen, solange 1Password die einzige Quelle ist |
| V2: Passierschein als Provider in fnox | eingehalten | wie heute; fnox bringt neue Kopien des Werts | klein bis mittel | möglich als Zusatz, kein Ersatz |
| V3: Beitrag zu fnox, Passierschein einstellen | verletzt, bis fnox einen Provider ohne `op` hat | schwächer als heute | groß, Annahme durch fnox offen | nicht empfohlen |
| V4: getrennt bleiben, Ideen übernehmen | eingehalten | wie heute; ein Proxy verbessert ihn | je Idee eigen | **Empfehlung** |

Der Aufwand ist eine Schätzung im Vergleich der Varianten. Er ist keine Zeitangabe.

## Befund: fnox

### a) Daemon

Der Daemon ist ein Cache. Er ist kein Broker.

- **Inhalt:** **[Quelltext]** Er hält aufgelöste Werte im Klartext im Speicher, je Secret mit zwei Laufzeiten ([`src/daemon.rs:129-139`](https://github.com/jdx/fnox/blob/v1.59.0/src/daemon.rs#L129-L139), [`src/daemon.rs:180-190`](https://github.com/jdx/fnox/blob/v1.59.0/src/daemon.rs#L180-L190)). Er ist im Standard aus ([`src/daemon.rs:1583-1586`](https://github.com/jdx/fnox/blob/v1.59.0/src/daemon.rs#L1583-L1586)). Ohne `cache_ttl` bleibt ein Wert bis zum Ende des Prozesses (**[Doku]** [`guide/daemon.md`](https://github.com/jdx/fnox/blob/v1.59.0/docs/guide/daemon.md)).
- **Socket:** **[Quelltext]** Unix-Socket `0600` im Verzeichnis `0700`, mit Prüfung von Besitzer und symbolischen Links ([`src/daemon.rs:3123-3224`](https://github.com/jdx/fnox/blob/v1.59.0/src/daemon.rs#L3123-L3224)).
- **Gegenseite:** **[Quelltext]** Beide Seiten prüfen nur die Benutzer-ID mit `getpeereid` ([`src/peer.rs:33-43`](https://github.com/jdx/fnox/blob/v1.59.0/crates/fnox-client/src/peer.rs#L33-L43), [`src/peer.rs:78-87`](https://github.com/jdx/fnox/blob/v1.59.0/crates/fnox-client/src/peer.rs#L78-L87)). Es gibt keine Prüfung von Prozess, Signatur oder Sitzung.
- **Protokoll:** **[Quelltext]** Eine Zeile JSON je Anfrage, höchstens 16 MiB ([`src/wire.rs:20-21`](https://github.com/jdx/fnox/blob/v1.59.0/crates/fnox-client/src/wire.rs#L20-L21), [`src/daemon.rs:1744-1792`](https://github.com/jdx/fnox/blob/v1.59.0/src/daemon.rs#L1744-L1792)). Die Anfragen heißen unter anderem `ResolveBatch`, `ResolveOne`, `StoreResolved`, `Clear` und `Shutdown` ([`src/wire.rs:62-81`](https://github.com/jdx/fnox/blob/v1.59.0/crates/fnox-client/src/wire.rs#L62-L81)).
- **Macht des Clients:** **[Quelltext]** Der Client sendet Arbeitsverzeichnis, Pfad der Konfiguration und Umgebung ([`src/wire.rs:83-102`](https://github.com/jdx/fnox/blob/v1.59.0/crates/fnox-client/src/wire.rs#L83-L102)). Der Daemon übernimmt alle drei für die Anfrage ([`src/daemon.rs:1891-1906`](https://github.com/jdx/fnox/blob/v1.59.0/src/daemon.rs#L1891-L1906), [`src/daemon.rs:3252-3281`](https://github.com/jdx/fnox/blob/v1.59.0/src/daemon.rs#L3252-L3281)). Mit `non_interactive` löst der Daemon den Wert selbst auf ([`src/daemon.rs:2207-2209`](https://github.com/jdx/fnox/blob/v1.59.0/src/daemon.rs#L2207-L2209)). Ein Client kann ihn so ein Plugin oder ein Programm aus seinem eigenen `PATH` starten lassen (**[Annahme]**, abgeleitet, nicht ausgeführt).
- **Rückfrage an den Menschen:** **[Quelltext]** Der Daemon fragt nie. Fehlt ein Wert, antwortet er mit `ResolveInForeground`. Dann löst das aufrufende `fnox` den Wert auf und legt ihn im Cache ab ([`src/daemon.rs:1915-1926`](https://github.com/jdx/fnox/blob/v1.59.0/src/daemon.rs#L1915-L1926), [`src/daemon.rs:599-689`](https://github.com/jdx/fnox/blob/v1.59.0/src/daemon.rs#L599-L689)).
- **Grenze laut fnox:** **[Doku]** Jeder Prozess des Benutzers darf Werte aus dem Cache anfragen ([`guide/daemon.md:215`](https://github.com/jdx/fnox/blob/v1.59.0/docs/guide/daemon.md?plain=1#L215)). Der Socket gehört nicht auf einen anderen Host ([`guide/daemon.md:213`](https://github.com/jdx/fnox/blob/v1.59.0/docs/guide/daemon.md?plain=1#L213)).

### b) Sync

- **Format:** **[Quelltext]** `fnox sync` verschlüsselt jeden Wert mit einem Provider und schreibt ihn in das Feld `sync` der Konfiguration, mit `--local-file` in `fnox.local.toml` ([`commands/sync.rs:14-28`](https://github.com/jdx/fnox/blob/v1.59.0/src/commands/sync.rs#L14-L28), [`commands/sync.rs:585-612`](https://github.com/jdx/fnox/blob/v1.59.0/src/commands/sync.rs#L585-L612)). Danach liest fnox die Kopie und fragt die Quelle nicht mehr ([`src/secret_resolver.rs:1120-1122`](https://github.com/jdx/fnox/blob/v1.59.0/crates/fnox-core/src/secret_resolver.rs#L1120-L1122)).
- **Schlüssel:** **[Quelltext]** Der Provider `age` nimmt age-Schlüssel, SSH-Schlüssel und Programme `age-plugin-*` ([`providers/age.rs:380-440`](https://github.com/jdx/fnox/blob/v1.59.0/crates/fnox-core/src/providers/age.rs#L380-L440)). **[Doku]** Secure Enclave, TPM, YubiKey und FIDO2 laufen über diese Programme. Für YubiKey und FIDO2 gibt es auch eigene Provider ([`guide/sync.md`](https://github.com/jdx/fnox/blob/v1.59.0/docs/guide/sync.md)).
- **Ohne Netz:** **[Doku]** Mit einem lokalen Schlüssel braucht das Lesen kein Netz.
- **Widerruf:** **[Doku]** Ein Entzug der Rechte im Tresor macht die Kopie nicht ungültig. Nur die Rotation beim Dienst hilft ([`guide/security.md:9`](https://github.com/jdx/fnox/blob/v1.59.0/docs/guide/security.md?plain=1#L9)).

Passierschein hat mit Absicht keinen Cache ({{ ref("D34") }}). Sync passt nicht dazu.

### c) `Fnox.app` und das Freigabe-Panel

Die App ist ein signierter Helfer für den Schlüsselbund. macOS gibt einen Eintrag mit Biometrie nur einem Programm in einem App-Bundle mit passender Berechtigung.

- **Auslöser:** **[Quelltext]** Jedes Lesen eines Eintrags aus dem Provider `keychain` mit `touch_id = true`. fnox liest die Einträge nacheinander, also mit einem Dialog je Secret ([`keychain/provider.rs:288-308`](https://github.com/jdx/fnox/blob/v1.59.0/crates/fnox-core/src/providers/keychain/provider.rs#L288-L308)). Es gibt keine Freigabe je Sitzung und kein Bündel.
- **Konfiguration:** **[Quelltext]** Nur der Schlüssel `touch_id` des Providers ([`providers/keychain.toml:12-13`](https://github.com/jdx/fnox/blob/v1.59.0/crates/fnox-core/providers/keychain.toml#L12-L13)).
- **Ablauf:** **[Quelltext]** Das CLI startet `Fnox.app`, prüft dessen Signatur vor und nach dem Start und erhält den Wert über stdout ([`keychain/touch_id.rs:409-477`](https://github.com/jdx/fnox/blob/v1.59.0/crates/fnox-core/src/providers/keychain/touch_id.rs#L409-L477)). Der Helfer prüft die Signatur seines Elternprozesses ([`src/main.rs:29-51`](https://github.com/jdx/fnox/blob/v1.59.0/src/main.rs#L29-L51)). Der Wert geht danach an den Prozess `fnox`, der gefragt hat.
- **Biometrie:** **[Quelltext]** `LAPolicyDeviceOwnerAuthenticationWithBiometrics` ohne Ersatz durch ein Passwort ([`src/authorization.mm:44-67`](https://github.com/jdx/fnox/blob/v1.59.0/crates/fnox-core/native/touch-id/src/authorization.mm#L44-L67)). Der Eintrag selbst verlangt die aktuell registrierten Finger ([`providers/keychain_touch_id.mm:331-335`](https://github.com/jdx/fnox/blob/v1.59.0/crates/fnox-core/src/providers/keychain_touch_id.mm#L331-L335)).
- **Anzeige:** **[Quelltext]** Secret, Kommando, Projekt und Zweck. Kommando, Projekt und Zweck tragen den Zusatz „unverified“ ([`src/approval-prompt.mm:942-955`](https://github.com/jdx/fnox/blob/v1.59.0/crates/fnox-core/native/touch-id/src/approval-prompt.mm#L942-L955)).
- **Ablehnung:** **[Quelltext]** Abbruch, Fehler oder das Ende des Aufrufers brechen das Lesen ab; der Wert bleibt im Schlüsselbund ([`providers/keychain_touch_id.mm:233-241`](https://github.com/jdx/fnox/blob/v1.59.0/crates/fnox-core/src/providers/keychain_touch_id.mm#L233-L241), [`src/approval-prompt.mm:1486-1491`](https://github.com/jdx/fnox/blob/v1.59.0/crates/fnox-core/native/touch-id/src/approval-prompt.mm#L1486-L1491)). Danach gilt `if_missing`: Im Standard warnt `fnox exec` und startet das Kommando ohne die Variable. Nur `if_missing = "error"` bricht ab (**[Doku]** [`guide/missing-secrets.md:7-12`](https://github.com/jdx/fnox/blob/v1.59.0/docs/guide/missing-secrets.md?plain=1#L7-L12)).
- **Release 1.59.0:** **[Doku]** [PR 1490](https://github.com/jdx/fnox/pull/1490) ändert nur den Fokus. Touch ID startet jetzt ohne Klick. Den Schutz gibt es seit [PR 1140](https://github.com/jdx/fnox/pull/1140).

| Weg | Freigabe-Panel | Beleg |
|---|---|---|
| `fnox get`, `fnox exec` | ja, je Lesen | **[Quelltext]** [`keychain/provider.rs:173-246`](https://github.com/jdx/fnox/blob/v1.59.0/crates/fnox-core/src/providers/keychain/provider.rs#L173-L246) |
| Daemon | Ein Eintrag mit `touch_id` kommt nie in den Cache. | **[Quelltext]** [`providers/mod.rs:914-927`](https://github.com/jdx/fnox/blob/v1.59.0/crates/fnox-core/src/providers/mod.rs#L914-L927) |
| `fnox mcp` | nein, der Aufruf scheitert | **[Quelltext]** [`commands/mcp.rs:31-33`](https://github.com/jdx/fnox/blob/v1.59.0/src/commands/mcp.rs#L31-L33), [`providers/mod.rs:416-421`](https://github.com/jdx/fnox/blob/v1.59.0/crates/fnox-core/src/providers/mod.rs#L416-L421) |
| `fnox proxy run` | nur beim Start, danach nicht mehr | **[Quelltext]** [`commands/proxy.rs:484`](https://github.com/jdx/fnox/blob/v1.59.0/src/commands/proxy.rs#L484), [`commands/proxy.rs:564-566`](https://github.com/jdx/fnox/blob/v1.59.0/src/commands/proxy.rs#L564-L566) |
| Shell-Integration | nein | **[Quelltext]** [`commands/hook_env.rs:48-50`](https://github.com/jdx/fnox/blob/v1.59.0/src/commands/hook_env.rs#L48-L50) |
| 1Password und alle anderen Provider | nein; es gilt nur, was der Provider selbst fragt | **[Quelltext]** Suche nach `touch_id` im Repo |

**Umgehung durch einen Prozess desselben Benutzers:**

- Der Eintrag selbst ist gut geschützt. Ein fremdes Programm hat die Zugriffsgruppe nicht, und der Schlüsselbund verlangt Biometrie. Ein stilles Lesen ist nicht möglich (**[Annahme]** aus dem Quelltext und der Zusage von macOS).
- Ein Agent kann `fnox get` selbst starten. Der Mensch sieht dann ein echtes Panel und entscheidet.
- **Lücke:** Die Sperre des Caches prüft nur den Provider des Secrets und seiner Sync-Kopie ([`src/daemon.rs:2656-2672`](https://github.com/jdx/fnox/blob/v1.59.0/src/daemon.rs#L2656-L2672)). Liegt ein age-Schlüssel hinter Touch ID, landen die damit entschlüsselten Werte bei eingeschaltetem Daemon im Cache. Danach liest jeder Prozess des Benutzers sie ohne Freigabe. **[Doku]** fnox empfiehlt dafür `daemon_cache = false` an beiden Providern ([`guide/daemon.md:205`](https://github.com/jdx/fnox/blob/v1.59.0/docs/guide/daemon.md?plain=1#L205)).

**Freigabe von einem anderen Gerät:** nein. **[Quelltext]** Das Panel nutzt `LAContext` auf demselben Mac. Der Spike fand keinen Code für Push, Passkeys oder ein zweites Gerät.

### d) Backends

- **Schnittstelle:** **[Quelltext]** Das Trait `Provider` verlangt nur `get_secret`. Sammelabruf, Schreiben, Verschlüsseln und Suchen sind optional ([`providers/mod.rs:232-344`](https://github.com/jdx/fnox/blob/v1.59.0/crates/fnox-core/src/providers/mod.rs#L232-L344)). v1.59.0 beschreibt 30 Provider unter [`fnox-core/providers`](https://github.com/jdx/fnox/tree/v1.59.0/crates/fnox-core/providers).
- **Lua-Plugins:** **[Quelltext]** Ein Plugin liefert `get` und optional `get_batch`, `put`, `encrypt` und `test` ([`lua/mod.rs:206-251`](https://github.com/jdx/fnox/blob/v1.59.0/crates/fnox-core/src/providers/lua/mod.rs#L206-L251)). Es darf HTTP-Anfragen senden und Programme starten, auch über `sh -c` ([`lua/host.rs:316-392`](https://github.com/jdx/fnox/blob/v1.59.0/crates/fnox-core/src/providers/lua/host.rs#L316-L392)). Es gibt keine Sandbox. **[Doku]** Ein Plugin läuft mit den Rechten des Benutzers ([`providers/lua.md:101`](https://github.com/jdx/fnox/blob/v1.59.0/docs/providers/lua.md?plain=1#L101)).
- **Schlüsselbund ohne `touch_id`:** **[Quelltext]** normales Lesen über die Bibliothek `keyring` ([`keychain/provider.rs:248-286`](https://github.com/jdx/fnox/blob/v1.59.0/crates/fnox-core/src/providers/keychain/provider.rs#L248-L286)).

Der Provider für 1Password im Einzelnen:

| Punkt | Befund |
|---|---|
| Zugang | **[Quelltext]** Er startet `op` aus dem `PATH`: `op read` für ein Secret, `op inject` für mehrere ([`providers/onepassword.rs:265-290`](https://github.com/jdx/fnox/blob/v1.59.0/crates/fnox-core/src/providers/onepassword.rs#L265-L290), [`providers/onepassword.rs:323-349`](https://github.com/jdx/fnox/blob/v1.59.0/crates/fnox-core/src/providers/onepassword.rs#L323-L349), [`providers/onepassword.rs:414-428`](https://github.com/jdx/fnox/blob/v1.59.0/crates/fnox-core/src/providers/onepassword.rs#L414-L428)). |
| Weitere Aufrufe von `op` | **[Quelltext]** `op whoami`, `op environment` und `op item list` ([`providers/onepassword.rs:446-455`](https://github.com/jdx/fnox/blob/v1.59.0/crates/fnox-core/src/providers/onepassword.rs#L446-L455), [`providers/onepassword.rs:100-146`](https://github.com/jdx/fnox/blob/v1.59.0/crates/fnox-core/src/providers/onepassword.rs#L100-L146), [`onepassword/discovery.rs:11-16`](https://github.com/jdx/fnox/blob/v1.59.0/crates/fnox-core/src/providers/onepassword/discovery.rs#L11-L16)) |
| Service Account | **[Quelltext]** Das Token kommt aus der Konfiguration oder der Umgebung. fnox gibt es `op` als Umgebungsvariable ([`providers/onepassword.rs:51-57`](https://github.com/jdx/fnox/blob/v1.59.0/crates/fnox-core/src/providers/onepassword.rs#L51-L57), [`providers/onepassword.rs:723-727`](https://github.com/jdx/fnox/blob/v1.59.0/crates/fnox-core/src/providers/onepassword.rs#L723-L727)). |
| Desktop-Integration | **[Doku]** Ohne Token gilt die Sitzung von `op`, auch die der Desktop-App ([`providers/1password.md`](https://github.com/jdx/fnox/blob/v1.59.0/docs/providers/1password.md)). |
| Connect, SDK | **[Quelltext]** Keine Fundstelle in `crates/` und `src/`. |
| Schreiben | **[Doku]** nein, nur lesend ([`providers/1password.md:7`](https://github.com/jdx/fnox/blob/v1.59.0/docs/providers/1password.md?plain=1#L7)) |

**[Annahme]** Ein Provider ohne `op` ist in Rust nicht einfach. Unter den öffentlichen Repos von 1Password stehen SDKs für Go, Python und JavaScript, keines für Rust.

### e) Proxy, Leases und MCP

**Proxy mit Platzhaltern.** Das ist die stärkste Idee in fnox.

- **[Doku]** Der Agent erhält nur einen Platzhalter. Ein lokaler HTTPS-Proxy setzt den echten Wert ein, wenn Domain, Methode, Pfad und Header zu einer Regel passen ([`guide/proxy.md`](https://github.com/jdx/fnox/blob/v1.59.0/docs/guide/proxy.md)).
- **[Quelltext]** Der Code steht unter [`src/proxy`](https://github.com/jdx/fnox/tree/v1.59.0/src/proxy); die Prüfung je Anfrage in `authorize` ([`proxy/policy.rs:587`](https://github.com/jdx/fnox/blob/v1.59.0/src/proxy/policy.rs#L587)).
- **[Doku]** Ohne Sandbox schützt der Proxy nicht gegen einen Prozess desselben Benutzers ([`guide/proxy.md:338`](https://github.com/jdx/fnox/blob/v1.59.0/docs/guide/proxy.md?plain=1#L338)). Mit `--sandbox` erreicht das Kommando nur den Proxy. **[Quelltext]** Auf macOS sperrt ein Profil von `sandbox-exec` das Netz und den Schlüsselbund ([`sandbox/mod.rs:1711-1741`](https://github.com/jdx/fnox/blob/v1.59.0/src/sandbox/mod.rs#L1711-L1741)).
- **[Doku]** Grenzen: nur HTTPS auf Port 443, nur ein Header oder ein Parameter je Regel ([`guide/proxy.md:291-297`](https://github.com/jdx/fnox/blob/v1.59.0/docs/guide/proxy.md?plain=1#L291-L297)). Eine Datenbankverbindung deckt er nicht ab.

**Leases.** **[Doku]** Ein Lease ist ein kurzlebiger Zugang, zum Beispiel für GitHub, Kubernetes oder Vault ([`guide/leases.md`](https://github.com/jdx/fnox/blob/v1.59.0/docs/guide/leases.md)). Ein Lease begrenzt den Schaden nach der Auslieferung. **[Quelltext]** Ohne Provider zum Verschlüsseln speichert fnox die Zugangsdaten eines Leases im Klartext auf der Platte ([`src/lease.rs:575-577`](https://github.com/jdx/fnox/blob/v1.59.0/crates/fnox-core/src/lease.rs#L575-L577), [`src/lease.rs:609`](https://github.com/jdx/fnox/blob/v1.59.0/crates/fnox-core/src/lease.rs#L609)). Diesen Teil übernimmt Passierschein nicht.

**MCP.** **[Quelltext]** `get_secret` gibt im Standard den Wert als Antwort zurück ([`mcp/tools.rs:64-101`](https://github.com/jdx/fnox/blob/v1.59.0/src/mcp/tools.rs#L64-L101)). `exec` schwärzt exakte Werte in der Ausgabe ([`mcp/tools.rs:319-338`](https://github.com/jdx/fnox/blob/v1.59.0/src/mcp/tools.rs#L319-L338)). Der erste Aufruf löst alle erlaubten Secrets auf einmal auf und behält sie für die Sitzung ([`mcp/server.rs:123-135`](https://github.com/jdx/fnox/blob/v1.59.0/src/mcp/server.rs#L123-L135)). Eine Begründung des Agents gibt es dabei nicht. Passierschein ist hier weiter.

**Weiterleitung über SSH.** **[Quelltext]** `fnox forward serve` beantwortet Anfragen eines anderen Hosts nach einer festen Liste von Namen ([`commands/forward.rs:320-388`](https://github.com/jdx/fnox/blob/v1.59.0/src/commands/forward.rs#L320-L388)). Die Rückfrage eines Providers erscheint auf dem eigenen Rechner. Das ist die nächste Entsprechung zum Weg über das Tailnet. Es fehlen die Identität der VM und die Freigabe je Anfrage.

### f) Erweiterungspunkte

| Stelle | Kann eine fremde Freigabe einhängen? |
|---|---|
| Lua-Plugin als Provider | **Ja, für die eigenen Secrets.** Das Plugin fragt Passierschein und erhält den Wert erst nach der Freigabe. Es sieht nur die Referenz, nicht das Kommando (**[Quelltext]** [`lua/mod.rs:253-258`](https://github.com/jdx/fnox/blob/v1.59.0/crates/fnox-core/src/providers/lua/mod.rs#L253-L258)). |
| `create_command` eines Leases | **Ja, mit Umweg.** fnox startet ein Programm mit `sh -c` und liest JSON (**[Quelltext]** [`lease_backends/command.rs:39-49`](https://github.com/jdx/fnox/blob/v1.59.0/crates/fnox-core/src/lease_backends/command.rs#L39-L49)). Das Ergebnis landet im Cache der Leases. |
| `auth_command` | **Nein.** fnox bietet es nur nach einem Anmeldefehler im Terminal an (**[Quelltext]** [`src/auth_prompt.rs:93-122`](https://github.com/jdx/fnox/blob/v1.59.0/crates/fnox-core/src/auth_prompt.rs#L93-L122)). |
| Protokoll des Daemons | **Nein.** Es liefert nur aus dem Cache oder löst auf. Es kennt keine Entscheidung. |
| Protokoll von `forward` | **Teilweise.** Ein eigener Server könnte hinter dem Socket stehen. Das Protokoll ist intern und an eine Version gebunden (**[Quelltext]** [`commands/forward.rs:297-305`](https://github.com/jdx/fnox/blob/v1.59.0/src/commands/forward.rs#L297-L305)). |
| `fnox-core` als Bibliothek | **Nur aus Rust.** `Fnox::discover` und `get` (**[Quelltext]** [`src/library.rs:18-31`](https://github.com/jdx/fnox/blob/v1.59.0/crates/fnox-core/src/library.rs#L18-L31)). Aus Go braucht das cgo. Der Build von `a38` ist statisch ohne cgo. |
| Hook vor jedem Lesen | **Gibt es nicht.** Der Spike fand keine Stelle im Code und keinen Schlüssel der Konfiguration. |
| Beitrag zum Projekt | **Offen.** **[Doku]** Eine größere Änderung beginnt mit einer Diskussion und kann abgelehnt werden ([`docs/contributing.md:16-24`](https://github.com/jdx/fnox/blob/v1.59.0/docs/contributing.md?plain=1#L16-L24)). |

## Befund: Passierschein heute

Zwei Punkte waren im Vergleich als ungeprüft markiert. Beide sind vorhanden:

- **Schwärzen: ja.** `a38 mcp` ersetzt auf dem exec-Weg jeden exakten Wert in stdout und stderr durch `[masked:<NAME>]` (**[Quelltext]** `internal/mcp/mask.go:55`, `internal/mcp/run.go:99`; {{ ref("D64") }}). Einen kodierten Wert erkennt es nicht. Das gilt auch für fnox.
- **Audit-Log: ja.** SQLite mit Hash-Kette (**[Quelltext]** `internal/audit/audit.go`, `internal/audit/sqlite/store.go:42`; {{ ref("D36") }}). Der Daemon schreibt den Eintrag vor dem Lesen des Werts (`internal/broker/deliver.go:77` und `:91`). Ohne Eintrag liefert er nichts aus.

| Punkt | fnox 1.59.0 | Passierschein |
|---|---|---|
| Freigabe durch den Menschen | je Lesen, nur Einträge im Schlüsselbund mit `touch_id` | je Bündel, vor jeder Auslieferung ohne gültigen Grant ({{ ref("D7") }}) |
| Anzeige | Kommando und Projekt, als ungeprüft markiert | geprüfte Fakten getrennt von den Angaben des Agents ({{ ref("D4") }}) |
| Regeln je Umgebung | Profile; keine Pflicht zur Freigabe | dev, test und prod mit eigenem Weg ({{ ref("D62") }}, {{ ref("D63") }}) |
| Audit-Log | JSON-Zeilen, im Standard aus; ein Schreibfehler stoppt das Lesen nicht (**[Doku]** [`guide/audit.md:60`](https://github.com/jdx/fnox/blob/v1.59.0/docs/guide/audit.md?plain=1#L60)) | immer an, Hash-Kette, ohne Eintrag keine Auslieferung |
| Freigabe vom Gerät | nein | Entwurf, Pull Requests [214](https://github.com/seletz/passierschein/pull/214), [228](https://github.com/seletz/passierschein/pull/228) bis [237](https://github.com/seletz/passierschein/pull/237) und [270](https://github.com/seletz/passierschein/pull/270) |
| Weg aus der VM | SSH-Weiterleitung und Proxy über SSH | Entwurf über das Tailnet, Stapel bis [PR 222](https://github.com/seletz/passierschein/pull/222) |
| Quellen | 30 Provider | 1Password |
| Proxy, Leases, Sandbox | ja | nein |

**Ehrlicher Stand zum Grundsatz Mensch:** Passierschein erfüllt ihn lokal heute nicht vollständig. Die Stufen 1 bis 4 isolieren nicht ({{ ref("RI5") }}). Ein Prozess desselben Benutzers kann den Daemon angreifen. Das Token liegt im Schlüsselbund. Dessen Schutz gegen andere Programme beginnt erst mit der Signatur mit Developer ID ({{ ref("D51") }}, {{ ref("G5") }}). „Wie heute“ in den Varianten meint diesen Stand.

## Varianten

### V1: fnox als Backend hinter dem Daemon

Der Daemon ruft `fnox get` als Kindprozess auf. Ein Einbinden als Bibliothek scheidet wegen cgo aus.

- **Regel 1Password:** verletzt, sobald fnox 1Password liest. Der Aufruf von `op` wandert nur in ein Kind des Daemons. Ohne 1Password ist die Regel eingehalten.
- **Grundsatz Mensch:** wie heute, unter einer Bedingung. Der Daemon braucht eine eigene Konfiguration von fnox, eine feste Umgebung und `--no-daemon`. Eine `fnox.toml` aus dem Projekt ist verboten: Der Agent könnte darin ein Plugin eintragen, und der Daemon würde es starten.
- **Security Boundaries:** Die Grenze B3 erhält ein zweites Programm mit eigener Lieferkette. Der Wert läuft über eine Pipe.
- **Lücke in der Schnittstelle:** `Backend` verlangt `Vaults`, `Resolve` und `Read` mit Vault, Item und Feld (`internal/backend/backend.go:65`). fnox kennt Namen aus einer Konfiguration. Die Anzeige geprüfter Namen braucht eine Abbildung.
- **Bleibt von Passierschein:** alles. Nur weitere Quellen kommen dazu.
- **Aufwand:** mittel. **Risiko:** mittel; fnox erscheint oft und ändert viel.

### V2: Passierschein als Provider in fnox

Ein Lua-Plugin fragt den Daemon von Passierschein. Der Daemon zeigt die Freigabe, liest 1Password mit dem SDK und gibt den Wert an `fnox`.

- **Regel 1Password:** eingehalten. fnox sieht 1Password nicht.
- **Grundsatz Mensch:** wie heute für das Lesen. Nach der Freigabe liegt der Wert im Prozess `fnox` in der Zone des Agents. Neu sind drei Orte für Kopien: der Daemon von fnox, die Sitzung von `fnox mcp` und `fnox sync`. Die Sperre `daemon_cache = false` steht in einer Datei, die der Agent ändern kann. Ein Widerruf erreicht diese Kopien nicht.
- **Security Boundaries:** Nur dev passt ohne neue Entscheidung. `fnox get` gibt den Wert aus. Für test und prod verbietet {{ ref("D62") }} eine Auslieferung an den Agent.
- **Was fehlt:** Passierschein hat keinen Befehl, der einen Wert an ein Programm gibt. Er wäre ein neuer Weg der Auslieferung. Das Plugin kennt das Kommando nicht, also fehlt es in der Freigabeanfrage.
- **Bleibt von Passierschein:** alles. fnox ist ein weiterer Client.
- **Aufwand:** klein für das Plugin, mittel mit dem neuen Befehl und den Regeln. **Risiko:** mittel.

**Die stärkste Form** ist `fnox proxy run --sandbox` mit diesem Plugin. Der Wert liegt dann nur im Prozess des Proxys außerhalb der Sandbox. Der Agent sieht den Platzhalter. Die Freigabe gilt aber für den ganzen Lauf, nicht je Anfrage. `a38 mcp` erreicht den Daemon aus der Sandbox nicht (**[Annahme]**, abgeleitet aus der Sperre des Netzes).

**Eine Freigabe vor den vorhandenen Providern von fnox trägt nicht.** fnox hat dafür keinen Hook. Mit einem Hook bliebe der Zugang trotzdem beim Agent: Er startet `op`, liest den age-Schlüssel oder nimmt eine andere Konfiguration. Die Freigabe schützt nur, wenn der Prozess hinter ihr den Zugang allein hält.

### V3: Beitrag zu fnox, Passierschein einstellen

Passierschein trägt die Freigabe vom Gerät und den Weg über das Tailnet zu fnox bei.

- **Regel 1Password:** verletzt. fnox braucht zuerst einen Provider ohne `op`.
- **Grundsatz Mensch:** schwächer als heute. Bei fnox hat jeder Prozess des Benutzers den Zugang zur Quelle. Die Änderung braucht einen Daemon, der die Zugänge allein hält. Das ist ein anderes Programm als der heutige Cache.
- **Verlust:** Bündel, Grants, Regeln je Umgebung, Audit-Log mit Sperre, geprüfte Fakten, App und Tailnet in Go und Swift.
- **Annahme durch das Projekt:** offen. **[Annahme]** Eine App für iPhone und iPad mit eigener Signatur und Push passt schlecht in den Umfang eines CLI.
- **Bleibt von Passierschein:** nichts Eigenes.
- **Aufwand:** groß. **Risiko:** hoch; der Zeitplan liegt bei anderen.

### V4: getrennt bleiben und Ideen übernehmen

- **Regel 1Password und Grundsatz Mensch:** unverändert eingehalten wie heute.
- **Idee 1, Proxy mit Platzhaltern:** Der Proxy läuft im Daemon auf dem Mac. Der Mensch gibt „dieser Zugang für diese Domain, Methode und diesen Pfad“ frei. Der Wert verlässt den Daemon nur zum Zieldienst. Das verkleinert {{ ref("RI13") }}. Für VMs ist der Nutzen am größten: {{ ref("RI19") }} entsteht, weil der Wert in die VM geht. Mit dem Proxy geht er nicht mehr dorthin.
- **Idee 2, Leases:** Der Daemon liefert einen kurzlebigen Zugang statt des dauerhaften. Das verkleinert {{ ref("RI11") }}.
- **Kosten des Proxys:** eine eigene Zertifizierungsstelle je Lauf, geprüfte Regeln für Pfade und neue Angriffsfläche im Daemon. Er deckt nur HTTPS ab. Der exec-Weg bleibt für Datenbanken nötig.
- **Lizenz:** MIT erlaubt das Übernehmen mit Hinweis. fnox ist in Rust geschrieben. Passierschein übernimmt also Regeln und Testfälle, keinen Code.
- **Aufwand:** Proxy groß, Leases mittel je Dienst. Beides ist einzeln entscheidbar. **Risiko:** klein, solange nichts davon die Versionen 0.4.0 und 0.5.0 verschiebt.

## Empfehlung

**V4.** Passierschein bleibt eigenständig. fnox ist ein Werkzeug zum Laden von Secrets. Passierschein ist ein Broker, der den Zugang allein hält und den Menschen fragt. Die Freigabe-App und der Weg über das Tailnet wirken nur, weil der Daemon dahinter den Zugang allein hält. Ohne diesen Daemon schützt die App nichts.

Reihenfolge:

1. Den Tailnet-Stapel und den Geräte-Stapel wie geplant abschließen. fnox ersetzt keinen Teil davon.
2. Danach ein Spike zum Proxy mit Platzhaltern im Daemon, zuerst für VMs.
3. Leases erst, wenn ein Dienst mit dauerhaftem Zugang das braucht.
4. V2 nur bei Bedarf: wenn ein Projekt schon fnox nutzt und dev-Secrets aus Passierschein braucht.

V1 wird erst interessant, wenn Secrets außerhalb von 1Password dazukommen.

## Offene Entscheidungen für den Eigentümer

1. **Richtung:** Bleibt Passierschein eigenständig (V4)?
2. **Proxy:** Soll ein Spike den Proxy mit Platzhaltern im Daemon prüfen? Wenn ja: zuerst für VMs oder zuerst lokal?
3. **fnox als Client (V2):** Gibt es Projekte mit fnox, die das brauchen? Ohne Bedarf entfällt V2.
4. **Weitere Quellen (V1):** Bleibt 1Password die einzige Quelle?
5. **Kontakt zu fnox:** Soll eine Diskussion im Projekt nach einem Hook für fremde Freigaben fragen? Das verpflichtet zu nichts.

### Vorschlag für Design-Artefakte

Der Spike hat keine Artefakte angelegt. Nach der Entscheidung passen:

- eine Entscheidung „Passierschein integriert fnox nicht und bleibt der einzige Halter des Zugangs“,
- ein Gap „Auslieferung über einen Proxy mit Platzhaltern“, mit Bezug zu {{ ref("RI13") }} und {{ ref("RI19") }},
- ein Gap „Kurzlebige Zugänge statt dauerhafter Werte“, mit Bezug zu {{ ref("RI11") }},
- nur bei V2 ein Gap „Auslieferung an ein fremdes Werkzeug“.

## Grenzen des Spikes

- Kein Befund ist gemessen. Das Verhalten von `Fnox.app`, Daemon und Sandbox ist aus Quelltext und Dokumentation abgeleitet.
- Der Spike hat den Quelltext gezielt gelesen, nicht vollständig. „Keine Fundstelle“ beruht auf einer Textsuche.
- Die Signatur der veröffentlichten Programme von fnox ist nicht geprüft.
- Die offenen Pull Requests von Passierschein kennt der Spike nur aus ihrer Beschreibung.
- fnox ändert sich schnell: Zwischen 1.56.0 und 1.59.0 liegen drei Tage. Die Zeilen gelten nur für v1.59.0.
