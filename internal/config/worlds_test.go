package config

import (
	"fmt"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// worldFile returns a configuration file with the block worlds.
func worldFile(worlds string) string {
	return `version: 1
backend:
  onepassword:
    accounts:
      - name: privat
vaults:
  - name: beispiel.app.k8s-dev
    environment: dev
    account: privat
projects:
  - name: beispielprojekt
    paths: [/tmp/beispielprojekt]
    vaults: [beispiel.app.k8s-dev]
  - name: zweites-projekt
    paths: [/tmp/zweites-projekt]
    vaults: [beispiel.app.k8s-dev]
` + worlds
}

// F27, D81, D88, D92: a world has defaults for the port, the tag of the VMs
// and the environments; each value can be set.
func TestWorlds(t *testing.T) {
	cfg, err := Parse([]byte(worldFile(`worlds:
  - name: welt-a
  - name: welt-b
    port: 9000
    vm_tag: tag:beispiel-agent
    environments: [dev, test]
    projects: [beispielprojekt]
    vms:
      - node_id: nBeispiel1CNTRL
        name: vm-beispiel
        project: beispielprojekt
`)))
	if err != nil {
		t.Fatal(err)
	}
	want := []World{
		{Name: "welt-a", Port: 8438, VMTag: "tag:agent", Environments: []Environment{EnvDev}},
		{Name: "welt-b", Port: 9000, VMTag: "tag:beispiel-agent", Environments: []Environment{EnvDev, EnvTest},
			Projects: []string{"beispielprojekt"},
			VMs:      []VM{{NodeID: "nBeispiel1CNTRL", Name: "vm-beispiel", Project: "beispielprojekt"}}},
	}
	if !reflect.DeepEqual(cfg.Worlds, want) {
		t.Errorf("Worlds = %+v\nwant %+v", cfg.Worlds, want)
	}
	if _, ok := cfg.World("welt-b"); !ok {
		t.Error("World(welt-b) is not found")
	}
	if _, ok := cfg.World("welt-c"); ok {
		t.Error("World(welt-c) is found")
	}
}

// D81: a configuration without worlds has none.
func TestWorldsAbsent(t *testing.T) {
	cfg, err := Parse([]byte(worldFile("")))
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.Worlds) != 0 {
		t.Errorf("Worlds = %+v, want none", cfg.Worlds)
	}
}

// D83: two worlds can have a VM with the same node ID.
func TestWorldsSameNodeID(t *testing.T) {
	vm := `
    projects: [beispielprojekt]
    vms:
      - {node_id: nBeispiel1CNTRL, name: vm-beispiel, project: beispielprojekt}
`
	if _, err := Parse([]byte(worldFile("worlds:\n  - name: welt-a" + vm + "  - name: welt-b" + vm))); err != nil {
		t.Fatal(err)
	}
}

func TestWorldsRejects(t *testing.T) {
	const vm = "{node_id: n1CNTRL, name: vm-beispiel, project: beispielprojekt}"
	tests := []struct {
		name, worlds, want string
	}{
		{"no name", "  - port: 8438\n", "worlds[0]: the name is missing or empty"},
		{"name is a path", "  - name: ../welt\n", "worlds[0]: the name must have"},
		{"name with upper case", "  - name: Welt\n", "worlds[0]: the name must have"},
		{"name twice", "  - name: welt-a\n  - name: welt-a\n", `world "welt-a": the name is in the list more than once`},
		{"port zero", "  - {name: welt-a, port: 0}\n", `world "welt-a": port: the value must be 1 to 65535`},
		{"port too large", "  - {name: welt-a, port: 65536}\n", `world "welt-a": port: the value must be 1 to 65535`},
		{"port is text", "  - {name: welt-a, port: acht}\n", `world "welt-a": port: the value must be a whole number`},
		{"tag without prefix", "  - {name: welt-a, vm_tag: agent}\n", `world "welt-a": vm_tag: the value must be a tag`},
		{"tag of the daemon", "  - {name: welt-a, vm_tag: \"tag:a38-host\"}\n", `world "welt-a": vm_tag: "tag:a38-host" is the tag of the node of the daemon`},
		{"tag of the personal assistant", "  - {name: welt-a, vm_tag: \"tag:pa\"}\n", `world "welt-a": vm_tag: "tag:pa" is the tag of the personal assistant`},
		{"environments empty", "  - {name: welt-a, environments: []}\n", `world "welt-a": environments: the list is empty`},
		{"environments null", "  - {name: welt-a, environments: }\n", `world "welt-a": environments: the list is empty`},
		{"environment unknown", "  - {name: welt-a, environments: [stage]}\n", `world "welt-a": environments: "stage" is not dev, test or prod`},
		{"environment twice", "  - {name: welt-a, environments: [dev, dev]}\n", `world "welt-a": environments: "dev" is in the list more than once`},
		{"project unknown", "  - {name: welt-a, projects: [fremd]}\n", `world "welt-a": the project "fremd" is not in the project list`},
		{"project twice", "  - {name: welt-a, projects: [beispielprojekt, beispielprojekt]}\n", `world "welt-a": the project "beispielprojekt" is in the list more than once`},
		{"vm without node id", "  - name: welt-a\n    projects: [beispielprojekt]\n    vms: [{name: vm, project: beispielprojekt}]\n", `world "welt-a": vms[0]: the node ID is missing or empty`},
		{"vm node id with space", "  - name: welt-a\n    projects: [beispielprojekt]\n    vms: [{node_id: \"n 1\", name: vm, project: beispielprojekt}]\n", `world "welt-a": vms[0]: the node ID must have`},
		{"vm without name", "  - name: welt-a\n    projects: [beispielprojekt]\n    vms: [{node_id: n1, project: beispielprojekt}]\n", `world "welt-a": vms[0]: the name is missing or empty`},
		{"vm node id twice", "  - name: welt-a\n    projects: [beispielprojekt]\n    vms: [" + vm + ", {node_id: n1CNTRL, name: zwei, project: beispielprojekt}]\n", `world "welt-a": the node ID "n1CNTRL" is in the list more than once`},
		{"vm name twice", "  - name: welt-a\n    projects: [beispielprojekt]\n    vms: [" + vm + ", {node_id: n2CNTRL, name: vm-beispiel, project: beispielprojekt}]\n", `world "welt-a": the VM name "vm-beispiel" is in the list more than once`},
		{"vm project outside the world", "  - name: welt-a\n    projects: [zweites-projekt]\n    vms: [" + vm + "]\n", `world "welt-a": VM "vm-beispiel": the project "beispielprojekt" is not in the projects of the world`},
		{"vm without project", "  - name: welt-a\n    projects: [beispielprojekt]\n    vms: [{node_id: n1, name: vm}]\n", `world "welt-a": VM "vm": the project is missing`},
		{"unknown key", "  - {name: welt-a, auth_key: x}\n", "auth_key"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Parse([]byte(worldFile("worlds:\n" + tt.worlds)))
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("Parse() error = %v\nwant it to contain %q", err, tt.want)
			}
		})
	}
}

// G57: the state of the nodes has its own directory below the state
// directory, one directory for each world.
func TestWorldDir(t *testing.T) {
	state := t.TempDir()
	t.Setenv("XDG_STATE_HOME", state)
	cfg, err := Parse([]byte(worldFile("worlds: [{name: welt-a}]\n")))
	if err != nil {
		t.Fatal(err)
	}
	if got, want := cfg.WorldDir("welt-a"), filepath.Join(state, "a38", "worlds", "welt-a"); got != want {
		t.Errorf("WorldDir() = %q, want %q", got, want)
	}
	dir := t.TempDir()
	cfg, err = Parse([]byte(worldFile(fmt.Sprintf("paths: {worlds_dir: %q}\n", dir))))
	if err != nil {
		t.Fatal(err)
	}
	if got, want := cfg.WorldDir("welt-a"), filepath.Join(dir, "welt-a"); got != want {
		t.Errorf("WorldDir() = %q, want %q", got, want)
	}
}
