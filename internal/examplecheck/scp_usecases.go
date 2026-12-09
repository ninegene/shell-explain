package examplecheck

import "strings"

// Every scp use case connects to a host, so it is reviewed only (notRun). The
// names are generic: user@example.org, user@jump.example.org and myserver.
func init() {
	usecases := []string{
		"scp notes.txt user@example.org:backup/",
		"scp user@example.org:backup/notes.txt .",
		"scp notes.txt todo.txt user@example.org:backup/",
		"scp -r project user@example.org:backup/",
		"scp -r user@example.org:project .",
		"scp notes.txt user@example.org:backup/notes-2026.txt",
		"scp 'user@example.org:logs/*.log' .",
		"scp -P 2222 notes.txt user@example.org:backup/",
		"scp -i ~/.ssh/id_ed25519 notes.txt user@example.org:backup/",
		"scp -J user@jump.example.org notes.txt user@example.org:backup/",
		"scp notes.txt myserver:backup/",
		"scp -p notes.txt user@example.org:backup/",
		"scp -C server.log user@example.org:backup/",
	}
	for _, code := range usecases {
		expected[strings.TrimSpace(code)] = expectation{notRun: true}
	}
}
