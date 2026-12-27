package config

import (
	"fmt"
	"strconv"
)

// Template returns the content of a new configuration file: each value
// has its default, and short comments say what it does. The file loads
// without an error; it names no account, no vault and no project yet.
func Template() ([]byte, error) {
	socketDir, err := DefaultSocketDir()
	if err != nil {
		return nil, err
	}
	auditFile, err := DefaultAuditFile()
	if err != nil {
		return nil, err
	}
	worldsDir, err := DefaultWorldsDir()
	if err != nil {
		return nil, err
	}
	deviceDir, err := DefaultDeviceDir()
	if err != nil {
		return nil, err
	}
	tokenFile, err := DefaultAccountTokenFile("firma")
	if err != nil {
		return nil, err
	}
	text := fmt.Sprintf(`# Configuration of a38. Written by "a38 config init".
# Reference: docs/reference/80-befehle-fuer-den-menschen.md and the
# package documentation of internal/config.
# The daemon reads this file once at its start. After a change, restart it.
version: %d

# The vaults that a38 can see. A vault that is not in this list does not
# exist for a38. Each vault names its 1Password account (backend.onepassword.accounts
# below); there is no default account.
# Add one with: a38 config vault add NAME --environment dev --account ACCOUNT
vaults: []

# The projects. A session belongs to a project through the working
# directory of the agent. A project can use only the vaults it names.
# Add one with: a38 config project add NAME --path DIR --vault VAULT
projects: []

# The delivery ways, the lifetime of a grant and the binding of a grant for
# each environment. The human can choose a shorter lifetime in the popup,
# never a longer one. The fixed rules: mcp only for dev; prod only with the
# lifetime 0s and the binding command; test never with the binding none.
# Binding: none (any command), program (same program), command (same
# program, arguments and working directory). The lifetime 0s in dev or
# test means: each command needs its own approval, as in prod.
environments:
  dev:
    delivery: [mcp, exec]
    grant_lifetime: 4h
    binding: none
  test:
    delivery: [exec]
    grant_lifetime: 30m
    binding: program
  prod:
    # prod is off. Set "delivery: [exec]" to allow it. Each command in
    # prod needs its own approval.
    delivery: []
    grant_lifetime: 0s
    binding: command

# The limits of the exec way. output_limit is for each stream.
exec:
  default_timeout: 2m
  max_timeout: 10m
  output_limit: 64KiB

# Requests of one session within the window go into one popup.
bundle:
  window: 3s
  max_entries: %d

# The rules for the name of a session.
session_name:
  max_length: %d
  allowed_characters: %s

# The sockets and the audit log. The defaults follow XDG_STATE_HOME.
paths:
  socket_dir: %s
  audit_file: %s
  # The state of the node of each world. It holds the private key of the node.
  worlds_dir: %s
  # The state of the approval on an own device. It holds private keys.
  device_dir: %s
  # The approval app. Without it, "a38 serve" searches next to its own binary.
  # ui_app: /path/to/Passierschein.app/Contents/MacOS/Passierschein

# The worlds: the tailnets with VMs of agents. The daemon has its own node
# in each world. Without a world, it starts no node. Add a world here, then
# join it one time with: a38 world join NAME
# A project is for VMs only if the list projects of the world names it.
# Example:
#   worlds:
#     - name: welt-a
#       port: %d
#       vm_tag: %s
#       environments: [dev]
#       projects: [beispielprojekt]
worlds: []

# The approval on an own device. Without this section, it is off. The daemon
# has a node for it in a tailnet of its own, without a VM. Join it one time
# with: a38 device join
# node_owner is "tag" (the node has %s) or "user" (the node has no
# tag and belongs to you, for a tailnet that connects only your own devices).
# The daemon writes the list "devices" itself.
# Example:
#   device_approval:
#     port: %d
#     node_owner: %s

# The 1Password accounts. Each account has its own service account and
# token. The daemon reads the token of an account from the macOS keychain
# (store it with: a38 config onepassword-token set --account NAME). For
# development and CI, an account can use token_source: file; the daemon
# then reads token_file (mode 0600).
# Add one with: a38 config account add NAME
# Example:
#   accounts:
#     - name: privat
#       token_source: %s
#     - name: firma
#       token_source: file
#       token_file: %s
backend:
  onepassword:
    accounts: []
`, FileVersion, DefaultBundleMaxEntries, DefaultSessionNameMaxLength,
		strconv.Quote(DefaultSessionNameCharacters), TildePath(socketDir), TildePath(auditFile), TildePath(worldsDir), TildePath(deviceDir),
		DefaultWorldPort, DefaultVMTag, HostTag, DefaultDevicePort, NodeOwnerTag,
		DefaultTokenSource, TildePath(tokenFile))
	return []byte(text), nil
}
