# UI spike: worlds and VMs

This folder contains throwaway code for issue #183.
It is not production code. Do not use it in the product.

The program shows static screens of `a38 tui` and the output of
`a38 doctor` for worlds (tailnets) and their VMs. All data is invented
(`welt-a` to `welt-d`, `vm-beispiel-1` to `vm-beispiel-6`,
`beispielprojekt`, `datenbank-dev`). The program never joins a tailnet,
never runs `tailscale` and never talks to a daemon. The keys do nothing
except `q`.

`theme.go` is a copy of `internal/tui/theme.go`, so that the screens look
like `a38 tui`. The TUI libraries have the versions of the main module.

## Use

```sh
cd spikes/ui-welten
go build -o /tmp/uiwelten .
/tmp/uiwelten --screen 2b
```

Screens: `1a 1b 1b-detail 1c` (worlds and VMs), `2a 2a-confirm 2b 2c`
(admission of a VM), `3a 3a-remove 3b 3b-remove` (change of an
assignment), `4a 4b` (`a38 doctor`).

Screenshots (from the root of the repository, with `mise run pr:screenshot:tui`):

```sh
python3 spikes/ui-welten/shots.py /tmp/uiwelten /tmp/shots
```

The report is in `docs/explanation/spikes/71-ui-welten-und-vms.md`.
