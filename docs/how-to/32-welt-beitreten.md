---
title: Einer Welt beitreten
description: "Eine Welt (Tailnet mit VMs) in a38 eintragen, dem Tailnet mit einem Auth-Key über stdin beitreten und den Knoten des Daemons prüfen."
render_macros: true
tags:
  - Thema/Betrieb
---
# Einer Welt beitreten

Eine Welt ist ein Tailnet mit VMs, in denen Agents laufen.
Der Daemon bekommt in dieser Welt einen eigenen Knoten ({{ ref("UC18") }}).
Der Knoten nimmt nur VMs an, die in der Konfiguration unter `vms` dieser Welt stehen ({{ ref("D84") }}).

## Voraussetzungen

- Die Policy des Tailnets kennt `tag:a38-host`.
- Du hast einen Auth-Key mit `tag:a38-host` für genau eine Nutzung.

## Schritte

1. Trage die Welt in die Konfiguration ein:

    ```yaml
    worlds:
      - name: welt-a
        projects: [beispielprojekt]
    ```

2. Prüfe die Datei mit `a38 config validate`.
3. Tritt der Welt bei:

    ```sh
    a38 world join welt-a
    ```

    Füge den Auth-Key ein und drücke die Eingabetaste. Das Terminal zeigt ihn nicht.

4. Starte den Daemon neu. Er liest die Konfiguration nur beim Start.
5. Prüfe den Knoten mit `a38 world status`. Der Zustand ist `joined`.
6. Widerrufe den Auth-Key in der Verwaltung des Tailnets.

Gib den Schlüssel nie als Argument an. Er steht sonst in der Prozessliste und im Verlauf der Shell.

## VM aufnehmen

1. Melde `a38 mcp` in der VM an ([Anmelden in einer VM](22-mcp-server-anmelden.md#anmelden-in-einer-vm)) und starte eine Anfrage. Der Daemon weist sie ab und merkt sich die VM.
2. Zeige die wartenden VMs mit `a38 world vms`.
3. Vergleiche die Knoten-ID mit der Verwaltung des Tailnets. Den Namen setzt der Knoten selbst.
4. Nimm die VM auf:

    ```sh
    a38 world admit welt-a nBeispiel1CNTRL --name vm-beispiel --project beispielprojekt
    ```

5. Wiederhole die Anfrage in der VM.

Unter macOS geht die Aufnahme auch in `a38 tui`: Öffne den Reiter `4 worlds`, wähle die VM und drücke `enter`. Tippe den Namen, wähle das Projekt und bestätige mit `ctrl+s`.

Kennst du die VM nicht, verwirf den Versuch:

```sh
a38 world discard welt-a nBeispiel1CNTRL
```

Die VM wartet dann 24 Stunden lang nicht neu ({{ ref("D139") }}).
In `a38 tui` öffnest du dafür den Dialog der VM und drückst `ctrl+d`, dann `ctrl+s`.
Ohne Antwort verlässt ein Versuch die Liste nach 24 Stunden.

`a38 world remove` entfernt eine VM. Entferne den Knoten danach auch in der Verwaltung des Tailnets.

## Beitritt wiederholen

`a38 world join` überschreibt keinen Zustand.
Entferne zuerst den alten Knoten in der Verwaltung des Tailnets.
Lösche dann das Verzeichnis der Welt unter `paths.worlds_dir` und wiederhole den Beitritt.
Wer dieses Verzeichnis kopiert, tritt als Knoten des Daemons auf ({{ ref("G57") }}).
