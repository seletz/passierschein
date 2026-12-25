package config

import (
	"strings"
	"testing"
)

// worldsFile is a configuration with comments that an edit must keep.
const worldsFile = `version: 1
vaults:
  - {name: beispiel.app.k8s-dev, environment: dev, account: privat}
projects:
  - name: beispielprojekt
    paths: [/tmp/a38-test/beispielprojekt]
    vaults: [beispiel.app.k8s-dev]
  - name: anderesprojekt
    paths: [/tmp/a38-test/anderesprojekt]
    vaults: [beispiel.app.k8s-dev]
backend:
  onepassword:
    accounts:
      - name: privat

# The worlds.
worlds:
  - name: welt-a # first
    projects: [beispielprojekt, anderesprojekt]
    # Comment at the end of welt-a.

  - name: welt-b
    projects: [beispielprojekt]
    vms:
      # The build VM.
      - node_id: nBeispiel1CNTRL
        name: vm-beispiel # checked by hand
        project: beispielprojekt
    port: 8439
  - {name: welt-c, projects: [beispielprojekt]}
`

// T57 (steps 3 and 5), D91: a change of a VM changes only its lines.
func TestEditVMs(t *testing.T) {
	newVM := VM{NodeID: "nBeispiel2CNTRL", Name: "vm-neu", Project: "beispielprojekt"}
	oldLines := "      - node_id: nBeispiel1CNTRL\n        name: vm-beispiel # checked by hand\n        project: beispielprojekt\n"
	for _, tt := range []struct {
		name     string
		edit     func([]byte) (Edit, error)
		from, to string
	}{
		{"add to a world without the key",
			func(d []byte) (Edit, error) { return AddVM(d, "welt-a", newVM) },
			"    projects: [beispielprojekt, anderesprojekt]\n",
			"    projects: [beispielprojekt, anderesprojekt]\n    vms:\n      - node_id: nBeispiel2CNTRL\n        name: vm-neu\n        project: beispielprojekt\n"},
		{"add to a list",
			func(d []byte) (Edit, error) { return AddVM(d, "welt-b", newVM) },
			oldLines, oldLines + "      - node_id: nBeispiel2CNTRL\n        name: vm-neu\n        project: beispielprojekt\n"},
		{"same node ID in another world",
			func(d []byte) (Edit, error) {
				return AddVM(d, "welt-a", VM{NodeID: "nBeispiel1CNTRL", Name: "vm-beispiel", Project: "anderesprojekt"})
			},
			"    projects: [beispielprojekt, anderesprojekt]\n",
			"    projects: [beispielprojekt, anderesprojekt]\n    vms:\n      - node_id: nBeispiel1CNTRL\n        name: vm-beispiel\n        project: anderesprojekt\n"},
		{"rename",
			func(d []byte) (Edit, error) {
				return UpdateVM(d, "welt-b", VM{NodeID: "nBeispiel1CNTRL", Name: "vm-anders", Project: "beispielprojekt"})
			},
			"name: vm-beispiel # checked by hand", "name: vm-anders # checked by hand"},
		{"rename from a name with quotation marks",
			func(d []byte) (Edit, error) {
				e, err := UpdateVM(d, "welt-b", VM{NodeID: "nBeispiel1CNTRL", Name: "'q' \"r\" \\", Project: "beispielprojekt"})
				if err != nil {
					return e, err
				}
				return UpdateVM(e.Data, "welt-b", VM{NodeID: "nBeispiel1CNTRL", Name: "vm-anders", Project: "beispielprojekt"})
			},
			"name: vm-beispiel # checked by hand", "name: vm-anders # checked by hand"},
		{"rename from a name in single quotation marks",
			func(d []byte) (Edit, error) {
				e, err := UpdateVM(d, "welt-b", VM{NodeID: "nBeispiel1CNTRL", Name: "'q'", Project: "beispielprojekt"})
				if err != nil {
					return e, err
				}
				return UpdateVM(e.Data, "welt-b", VM{NodeID: "nBeispiel1CNTRL", Name: "vm-anders", Project: "beispielprojekt"})
			},
			"name: vm-beispiel # checked by hand", "name: vm-anders # checked by hand"},
		{"remove the last one",
			func(d []byte) (Edit, error) { return RemoveVM(d, "welt-b", "nBeispiel1CNTRL") },
			"    vms:\n      # The build VM.\n" + oldLines, "    vms: []\n      # The build VM.\n"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.edit([]byte(worldsFile))
			if err != nil {
				t.Fatal(err)
			}
			if want := strings.Replace(worldsFile, tt.from, tt.to, 1); string(got.Data) != want {
				t.Errorf("file =\n%s\nwant\n%s", got.Data, want)
			}
		})
	}
}

// T57 (steps 3 and 5), D91: a name that looks like other YAML stays the same
// text, and a38 can edit it again.
func TestEditVMsKeepsName(t *testing.T) {
	for _, name := range []string{strings.Repeat("vm beispiel ", 15) + "x", "yes", "0x1F", "1e5", "a: b", "a #b", "- x", "*a", "ä ö", "'q'", `"q"`} {
		t.Run(name, func(t *testing.T) {
			vm := VM{NodeID: "12345", Name: name, Project: "beispielprojekt"}
			check := func(step string, e Edit, err error, want VM) []byte {
				t.Helper()
				if err != nil {
					t.Fatalf("%s: %v", step, err)
				}
				cfg, err := Parse(e.Data)
				if err != nil {
					t.Fatalf("%s: %v", step, err)
				}
				if w, _ := cfg.World("welt-a"); len(w.VMs) != 1 || w.VMs[0] != want {
					t.Fatalf("%s: VMs = %+v, want %+v", step, w.VMs, want)
				}
				if w, _ := cfg.World("welt-b"); len(w.VMs) != 1 || w.VMs[0].Name != "vm-beispiel" {
					t.Fatalf("%s: the VMs of the other world changed: %+v", step, w.VMs)
				}
				return e.Data
			}
			e, err := AddVM([]byte(worldsFile), "welt-a", vm)
			data := check("add", e, err, vm)
			other := VM{NodeID: vm.NodeID, Name: "vm-neu", Project: vm.Project}
			e, err = UpdateVM(data, "welt-a", other)
			data = check("rename", e, err, other)
			e, err = UpdateVM(data, "welt-a", vm)
			check("rename back", e, err, vm)
		})
	}
}

// T57, D92: a change that breaks a rule writes nothing.
func TestEditVMsRejects(t *testing.T) {
	vm := func(id, name, project string) VM { return VM{NodeID: id, Name: name, Project: project} }
	for _, tt := range []struct {
		name string
		edit func([]byte) (Edit, error)
		want string
	}{
		{"unknown world", func(d []byte) (Edit, error) { return AddVM(d, "welt-z", vm("n2", "vm", "beispielprojekt")) }, "is not in the list"},
		{"node admitted already", func(d []byte) (Edit, error) {
			return AddVM(d, "welt-b", vm("nBeispiel1CNTRL", "vm", "beispielprojekt"))
		}, "already"},
		{"name in use", func(d []byte) (Edit, error) { return AddVM(d, "welt-b", vm("n2", "vm-beispiel", "beispielprojekt")) }, "more than once"},
		{"project outside the world", func(d []byte) (Edit, error) { return AddVM(d, "welt-b", vm("n2", "vm", "anderesprojekt")) }, "not in the projects of the world"},
		{"wrong node ID", func(d []byte) (Edit, error) { return AddVM(d, "welt-b", vm("n 2\n", "vm", "beispielprojekt")) }, "node ID"},
		{"name with a line break", func(d []byte) (Edit, error) { return AddVM(d, "welt-b", vm("n2", "vm\nport: 1", "beispielprojekt")) }, "name"},
		{"world in flow style", func(d []byte) (Edit, error) { return AddVM(d, "welt-c", vm("n2", "vm", "beispielprojekt")) }, "by hand"},
		{"update of an unknown VM", func(d []byte) (Edit, error) { return UpdateVM(d, "welt-a", vm("n2", "vm", "beispielprojekt")) }, "not admitted"},
		{"remove an unknown VM", func(d []byte) (Edit, error) { return RemoveVM(d, "welt-a", "n2") }, "not admitted"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.edit([]byte(worldsFile))
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("error = %v, want it to contain %q", err, tt.want)
			}
			if got.Data != nil {
				t.Error("the edit returned data")
			}
		})
	}
}
