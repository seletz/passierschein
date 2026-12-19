package daemon

// Samples returns the invented requests of the prototype by name.
func Samples() map[string]Request {
	const vault = "beispiel.app.k8s-dev"
	claims := Claims{SessionName: "beispiel-koordinator", Agent: "coding-agent"}
	facts := Facts{World: "welt-a", VMName: "vm-beispiel-1", Project: "beispielprojekt", Environment: "dev",
		NodeID: "nBEISPIEL1", Tags: []string{"tag:agent-vm"}, SessionID: "s-7f3a9c21", Lifetimes: []int64{14400, 7200, 900, 300}}

	cred := Request{ID: "req-credentials", Facts: facts, Claims: claims}
	cred.Facts.Credentials = []Credential{
		{ID: "c1", Vault: vault, Title: "datenbank-dev", Field: "password", Environment: "dev"},
		{ID: "c2", Vault: vault, Title: "objektspeicher-dev", Field: "access-key", Environment: "dev"},
	}
	cred.Claims.Task = "Run the database migration tests"
	cred.Claims.Reason = "The tests need the login for the dev database."

	cmd := Request{ID: "req-command", Facts: facts, Claims: claims}
	cmd.Facts.Environment = "test"
	cmd.Facts.Lifetimes = []int64{1800, 900, 300}
	cmd.Facts.Credentials = []Credential{
		{ID: "c1", Vault: "beispiel.app.k8s-test", Title: "datenbank-test", Field: "password", Environment: "test", Variables: []string{"PGPASSWORD"}},
	}
	cmd.Facts.Command = &Command{
		Program:   "/usr/bin/psql",
		Args:      []string{"-h", "datenbank-test.beispiel.internal", "-U", "beispiel", "-c", "select count(*) from auftrag where status = 'offen'"},
		Directory: "/home/beispiel/develop/beispielprojekt",
		Binding:   "program",
	}
	cmd.Claims.Task = "Count the open orders in test"
	cmd.Claims.Reason = "Check the result of migration 42."

	// A local process asks for more than its grant has.
	dev := Request{ID: "req-deviation", Facts: facts, Claims: claims}
	dev.Facts.World, dev.Facts.VMName, dev.Facts.NodeID, dev.Facts.Tags = "", "", "", nil
	dev.Facts.Process, dev.Facts.Cwd = "/usr/local/bin/coding-agent", "/home/beispiel/develop/beispielprojekt"
	dev.Facts.ExistingGrant = &Grant{ItemCount: 1, Vaults: []string{vault}, ExpiresAt: 1797073200}
	dev.Facts.Credentials = []Credential{
		{ID: "c1", Vault: vault, Title: "suche-dev", Field: "password", Environment: "dev", Deviation: "new_item"},
		{ID: "c2", Account: "beispiel", Vault: "beispiel.web.k8s-dev", Title: "cache-dev", Field: "password", Environment: "dev", Deviation: "new_vault"},
	}
	dev.Claims.Task = "Run the search tests"

	return map[string]Request{"credentials": cred, "command": cmd, "deviation": dev}
}
