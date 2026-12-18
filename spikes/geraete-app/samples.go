package geraeteapp

// Samples returns the invented requests of the prototype by name.
func Samples() map[string]Request {
	const vault = "beispiel.app.k8s-dev"
	claims := Claims{SessionName: "beispiel-koordinator", Agent: "coding-agent"}
	facts := Facts{World: "welt-a", VMName: "vm-beispiel-1", Project: "beispielprojekt", Environment: "dev",
		SessionID: "s-7f3a9c21", Lifetimes: []int64{14400, 7200, 900, 300}}

	cred := Request{ID: "req-credentials", Facts: facts, Claims: claims}
	cred.Facts.Credentials = []Credential{
		{ID: "c1", Vault: vault, Title: "datenbank-dev", Field: "password"},
		{ID: "c2", Vault: vault, Title: "objektspeicher-dev", Field: "access-key"},
	}
	cred.Claims.Task = "Run the database migration tests"
	cred.Claims.Reason = "The tests need the login for the dev database."

	cmd := Request{ID: "req-command", Facts: facts, Claims: claims}
	cmd.Facts.Environment = "test"
	cmd.Facts.Lifetimes = []int64{1800, 900, 300}
	cmd.Facts.Credentials = []Credential{
		{ID: "c1", Vault: "beispiel.app.k8s-test", Title: "datenbank-test", Field: "password", Variable: "PGPASSWORD"},
	}
	cmd.Facts.Command = &Command{
		Program:   "/usr/bin/psql",
		Args:      []string{"-h", "datenbank-test.beispiel.internal", "-U", "beispiel", "-c", "select count(*) from auftrag where status = 'offen'"},
		Directory: "/home/beispiel/develop/beispielprojekt",
		Binding:   "program",
	}
	cmd.Claims.Task = "Count the open orders in test"
	cmd.Claims.Reason = "Check the result of migration 42."

	return map[string]Request{"credentials": cred, "command": cmd}
}
