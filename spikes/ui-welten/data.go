package main

// All data in this file is invented. No world, node, address or project
// exists. The names follow the rules for test data of the repository.

// world is one tailnet with the tsnet node of the daemon.
type world struct {
	Name     string
	Node     string // name of the tsnet node of the daemon
	NodeTags string
	State    string // joined, not joined, error
	Reason   string // finding for "not joined" and "error"
	Envs     []env
	VMs      []vm
}

// env is one allowed environment of a world.
type env struct {
	Name    string // dev, test, prod
	Binding string // binding of the environment
	Source  string // "default" or "config"
}

// vm is one VM of a world, as the tailnet and the configuration know it.
type vm struct {
	Name      string
	NodeID    string
	Addr      string
	Tags      string
	State     string // admitted, waiting, rejected, removed
	Projects  string
	Last      string // last request
	FirstSeen string
}

var worlds = []world{
	{
		Name: "welt-a", Node: "a38-welt-a", NodeTags: "tag:a38-host", State: "joined",
		Envs: []env{{"dev", "none", "default"}, {"test", "command", "config"}},
		VMs: []vm{
			{"vm-beispiel-1", "nA1b2C3d4CNTRL", "100.101.0.11", "tag:agent", "admitted", "beispielprojekt", "12-12 10:42", "12-10 09:03"},
			{"vm-beispiel-2", "nE5f6G7h8CNTRL", "100.101.0.12", "tag:agent", "admitted", "beispielprojekt, datenbank-dev", "12-12 09:15", "12-10 09:20"},
			{"vm-beispiel-3", "nJ9k1L2m3CNTRL", "100.101.0.13", "tag:agent", "waiting", "-", "-", "12-12 10:51"},
		},
	},
	{
		Name: "welt-b", Node: "a38-welt-b", NodeTags: "tag:a38-host", State: "joined",
		Envs: []env{{"dev", "none", "default"}, {"test", "command", "config"}, {"prod", "command", "config"}},
		VMs: []vm{
			{"vm-beispiel-4", "nN4p5Q6r7CNTRL", "100.102.0.21", "tag:agent", "admitted", "beispielprojekt", "12-11 17:30", "12-01 14:02"},
			{"vm-beispiel-5", "nS8t9U1v2CNTRL", "100.102.0.22", "tag:agent", "rejected", "-", "-", "12-11 16:12"},
		},
	},
	{
		Name: "welt-c", Node: "a38-welt-c", NodeTags: "tag:a38-host", State: "error",
		Reason: "the coordination server does not answer (12-12 10:40)",
		Envs:   []env{{"dev", "none", "default"}},
		VMs: []vm{
			{"vm-beispiel-6", "nW3x4Y5z6CNTRL", "100.103.0.31", "tag:agent", "removed", "-", "12-05 11:08", "11-28 08:44"},
		},
	},
	{
		Name: "welt-d", Node: "a38-welt-d", NodeTags: "tag:a38-host", State: "not joined",
		Reason: "no join key given yet: a38 world join welt-d",
		Envs:   []env{{"dev", "none", "default"}},
	},
}

// waitingVM is the first connection attempt that the owner must decide.
var waitingVM = worlds[0].VMs[2]

// claims are the statements of a38 mcp in the VM. The daemon does not
// verify them.
var claims = [][2]string{
	{"Host name", "vm-beispiel-3"},
	{"Session", "beispielprojekt-feature"},
	{"Agent", "coding agent"},
	{"Project", "beispielprojekt"},
	{"Reason", "needs the dev database for the tests"},
}
