package config

import (
	"errors"
	"fmt"
	"path/filepath"
	"regexp"
	"slices"

	"go.yaml.in/yaml/v4"
)

// Defaults and fixed values of a world (D81, D84, D88).
const (
	// DefaultWorldPort is the port of the node of a world.
	DefaultWorldPort = 8438
	// DefaultVMTag is the tag of the VMs of a world.
	DefaultVMTag = "tag:agent"
	// HostTag is the tag of the node of the daemon in each world.
	HostTag = "tag:a38-host"
	// AssistantTag is the tag of the node of the personal assistant. The
	// daemon never accepts this node (D82).
	AssistantTag = "tag:pa"
	// MaxWorldName is the maximum length of the name of a world.
	MaxWorldName = 32
)

// worldName is the rule for the name of a world. The name is also the name
// of a directory, so it has no dot and no slash.
var worldName = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,31}$`)

// tailnetTag is the form of a tag of a tailnet.
var tailnetTag = regexp.MustCompile(`^tag:[a-zA-Z][a-zA-Z0-9-]{0,62}$`)

// nodeID is the form of the stable ID of a node.
var nodeID = regexp.MustCompile(`^[A-Za-z0-9]{1,64}$`)

// World is one tailnet with VMs of agents. The daemon has its own node in
// each world (D81).
type World struct {
	// Name is the name of the world in a38, freely selected. It is also
	// the name of the directory of the state of the node.
	Name string
	// Port is the TCP port of the node in the tailnet of the world.
	Port int
	// VMTag is the tag that a node must have so that it is a VM (D84).
	VMTag string
	// Environments lists the environments that a request from the world can
	// reach (D88). The default is dev only.
	Environments []Environment
	// Projects lists the projects that a VM of the world can have (D92).
	Projects []string
	// VMs lists the admitted VMs (D87).
	VMs []VM
}

// VM is the assignment of one admitted VM of a world.
type VM struct {
	// NodeID is the stable ID of the node. It is valid only together with
	// the world (D83).
	NodeID string
	// Name is the name that the human gave to the VM.
	Name string
	// Project is the project of each request of the VM (D92).
	Project string
}

type rawWorld struct {
	Name         string    `yaml:"name"`
	Port         yaml.Node `yaml:"port"`
	VMTag        yaml.Node `yaml:"vm_tag"`
	Environments yaml.Node `yaml:"environments"`
	Projects     []string  `yaml:"projects"`
	VMs          []rawVM   `yaml:"vms"`
}

type rawVM struct {
	NodeID  string `yaml:"node_id"`
	Name    string `yaml:"name"`
	Project string `yaml:"project"`
}

// ValidWorldName checks the name of a world. The text completes the
// sentence "the name ...". It does not repeat the name.
func ValidWorldName(name string) error {
	switch {
	case name == "":
		return errors.New("is missing or empty")
	case !worldName.MatchString(name):
		return fmt.Errorf("must have 1 to %d characters: lower-case letters a to z, digits and hyphens, and start with a letter or a digit", MaxWorldName)
	}
	return nil
}

// parseWorlds checks the list of the worlds. cfg has the projects already.
func parseWorlds(raw []rawWorld, cfg *Config, fail func(string, ...any)) []World {
	var worlds []World
	seen := map[string]bool{}
	for i, rw := range raw {
		if err := ValidWorldName(rw.Name); err != nil {
			fail("worlds[%d]: the name %v", i, err)
			continue
		}
		if seen[rw.Name] {
			fail("world %q: the name is in the list more than once", rw.Name)
			continue
		}
		seen[rw.Name] = true
		failWorld := func(format string, args ...any) {
			fail("world %q: %s", rw.Name, fmt.Sprintf(format, args...))
		}
		w := World{Name: rw.Name}
		var err error
		if w.Port, err = intValue(rw.Port, DefaultWorldPort); err != nil {
			failWorld("port: %v", err)
		} else if w.Port < 1 || w.Port > 65535 {
			failWorld("port: the value must be 1 to 65535")
		}
		w.VMTag = parseVMTag(rw.VMTag, failWorld)
		w.Environments = environmentList(rw.Environments, []Environment{EnvDev}, failWorld)
		w.Projects = parseWorldProjects(rw.Projects, cfg, failWorld)
		w.VMs = parseVMs(rw.VMs, w, failWorld)
		worlds = append(worlds, w)
	}
	return worlds
}

// parseVMTag reads the tag of the VMs of a world.
func parseVMTag(n yaml.Node, fail func(string, ...any)) string {
	tag, err := stringValue(n, DefaultVMTag)
	switch {
	case err != nil:
		fail("vm_tag: %v", err)
	case tag == HostTag:
		fail("vm_tag: %q is the tag of the node of the daemon; a VM needs its own tag", tag)
	case tag == AssistantTag:
		fail("vm_tag: %q is the tag of the personal assistant; a VM needs its own tag", tag)
	case !tailnetTag.MatchString(tag):
		fail("vm_tag: the value must be a tag, for example %q", DefaultVMTag)
	}
	return tag
}

// environmentList reads a list of environments. An absent key gives def.
// An empty list is an error: it is not clear if it means the default or
// nothing.
func environmentList(n yaml.Node, def []Environment, fail func(string, ...any)) []Environment {
	if n.Kind == 0 {
		return slices.Clone(def)
	}
	if isEmptyValue(&n) {
		fail("environments: the list is empty; remove the key to get the default %v", def)
		return nil
	}
	var names []string
	if err := n.Decode(&names); err != nil || n.Kind != yaml.SequenceNode {
		fail("environments: the value must be a list of dev, test or prod")
		return nil
	}
	var envs []Environment
	for _, name := range names {
		env := Environment(name)
		switch {
		case !env.Valid():
			fail("environments: %q is not dev, test or prod", name)
		case slices.Contains(envs, env):
			fail("environments: %q is in the list more than once", name)
		default:
			envs = append(envs, env)
		}
	}
	return envs
}

// parseWorldProjects checks the projects of a world (D92).
func parseWorldProjects(raw []string, cfg *Config, fail func(string, ...any)) []string {
	var projects []string
	for _, name := range raw {
		if slices.Contains(projects, name) {
			fail("the project %q is in the list more than once", name)
			continue
		}
		if _, ok := cfg.Project(name); !ok {
			fail("the project %q is not in the project list", name)
			continue
		}
		projects = append(projects, name)
	}
	return projects
}

// parseVMs checks the admitted VMs of the world w. A project outside the
// projects of the world stops the start of the daemon (D92).
func parseVMs(raw []rawVM, w World, fail func(string, ...any)) []VM {
	var vms []VM
	ids, names := map[string]bool{}, map[string]bool{}
	for i, rv := range raw {
		if err := ValidNodeID(rv.NodeID); err != nil {
			fail("vms[%d]: the node ID %v", i, err)
			continue
		}
		if err := checkName(rv.Name); err != nil {
			fail("vms[%d]: the name %v", i, err)
			continue
		}
		if ids[rv.NodeID] {
			fail("the node ID %q is in the list more than once", rv.NodeID)
		}
		if names[rv.Name] {
			fail("the VM name %q is in the list more than once", rv.Name)
		}
		ids[rv.NodeID], names[rv.Name] = true, true
		switch {
		case rv.Project == "":
			fail("VM %q: the project is missing", rv.Name)
		case !slices.Contains(w.Projects, rv.Project):
			fail("VM %q: the project %q is not in the projects of the world", rv.Name, rv.Project)
		}
		vms = append(vms, VM(rv))
	}
	return vms
}

// ValidNodeID checks the stable ID of a node. The text completes the
// sentence "the node ID ...".
func ValidNodeID(id string) error {
	switch {
	case id == "":
		return errors.New("is missing or empty")
	case !nodeID.MatchString(id):
		return errors.New("must have 1 to 64 characters: letters a to z and A to Z and digits")
	}
	return nil
}

// World returns the world with the name.
func (c *Config) World(name string) (World, bool) {
	for _, w := range c.Worlds {
		if w.Name == name {
			return w, true
		}
	}
	return World{}, false
}

// WorldDir returns the directory of the state of the node of a world. The
// state holds the private key of the node.
func (c *Config) WorldDir(name string) string {
	return filepath.Join(c.Paths.WorldsDir, name)
}

// DefaultWorldsDir returns the default directory of the states of the
// nodes: $XDG_STATE_HOME/a38/worlds, or ~/.local/state/a38/worlds.
func DefaultWorldsDir() (string, error) {
	dir, err := stateDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "worlds"), nil
}
