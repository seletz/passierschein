---
title: Spikes
description: "Experimente, die eine offene Frage des Designs klären."
---
# Spikes

Ein Spike klärt eine offene Frage mit einer Recherche oder einem Experiment.
Das Ergebnis ist ein Bericht mit einer Empfehlung. Die Entscheidung trifft
das Design-Set. Der Code eines Spikes liegt unter `spikes/` und ist
Wegwerfcode.

| Bericht | Frage | Stand |
|---|---|---|
| [1Password-Go-SDK](10-1password-sdk.md) | Desktop-Integration oder Service Account? | aus der Doku; Praxistest offen |
| [Freigabe-UI](20-freigabe-ui.md) | Aufbau des Popups und Verhalten unter OmniWM | Entwurf des Popups für das MVP abgenommen; Praxistest offen |
| [Signatur der Swift-App](30-signatur-swift-app.md) | quill oder `codesign` und `notarytool`? | ohne Developer ID; Praxistest offen |
| [Zugang der VMs über Tailscale](40-tailscale-vm-zugang.md) | Identität der VM und Beschränkung des Zugriffs | aus der Doku; Entscheidung und Praxistest offen |
| [Token im Schlüsselbund](50-token-im-schluesselbund.md) | Wie schützt der Schlüsselbund das Token des Service Accounts vor anderen Prozessen? | gemessen ohne Developer ID; Entscheidung und Praxistest offen |
| [Hardened Runtime und WebAssembly](60-hardened-runtime-wasm.md) | Warum stirbt das signierte a38 beim ersten Zugriff auf 1Password? | Ursache belegt; Interpreter gemessen (Anmeldung 63,9 s); Entitlement empfohlen |
| [Anfrage über das Tailnet](70-anfrage-ueber-das-tailnet.md) | Wie fragt ein Agent in einer VM über das Tailnet seiner Welt an, ohne dass der Personal Assistant Rechte erhält? | gemessen mit Test-Tailnets im Prozess; Entscheidung und Test im echten Tailnet offen |
| [Welten und VMs in `a38 tui` und `a38 doctor`](71-ui-welten-und-vms.md) | Wie zeigt `a38 tui` Welten und VMs, wie nimmt der Eigentümer eine VM auf und ändert eine Zuordnung, wie zeigt `a38 doctor` die Welten? | Varianten als Bilder mit Wegwerf-Prototyp; Wahl des Eigentümers offen |
| [Freigabe auf einem eigenen Gerät](80-freigabe-auf-einem-geraet.md) | Wie gibt der Eigentümer eine Anfrage auf einem eigenen Gerät frei, wenn er nicht am Mac sitzt? | Prüfung mit Passkey in Software gemessen; Entscheidung und Test mit echtem Gerät offen |
| [App für die Freigabe auf dem Gerät](81-app-fuer-die-freigabe-auf-dem-geraet.md) | Native App oder installierte Web-App für die Freigabe auf dem Gerät, und welchen Weg nimmt eine Mitteilung? | Signaturformat, Bytes der Mitteilung und Start eines eigenen Tailnet-Knotens gemessen; native App empfohlen; Entscheidung und Test mit echtem Gerät offen |
| [Sitzung des 1Password-SDK](90-sitzung-des-sdk.md) | Warum erholt sich `a38 serve` nach einem Verlust der Verbindung erst nach einem Neustart? | Ursache mit dem echten Kern des SDK gemessen; Bestätigung durch das Log des Eigentümers offen |
