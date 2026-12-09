package examplecheck

import "strings"

// The gzip use cases run in the base fixture (app.log, notes.txt, logs/). Those
// that read a compressed file get it from a test-only setup, so the page shows
// the command alone. Each uses only options that GNU gzip and the macOS gzip
// document; they were not run on BusyBox.
func init() {
	const packed = "gzip app.log"
	usecases := map[string]expectation{
		"gzip -9 -k app.log && ls app.log*":                           {output: "app.log\napp.log.gz\n"},
		"gzip app.log notes.txt && ls *.gz":                           {output: "app.log.gz\nnotes.txt.gz\n"},
		"grep ERROR app.log | gzip > errors.gz && gzip -dc errors.gz": {output: "ERROR broken\n"},
		"gzip -d app.log.gz && ls app.log*":                           {setup: packed, output: "app.log\n"},
		"gzip -dk app.log.gz && ls app.log*":                          {setup: packed, output: "app.log\napp.log.gz\n"},
		"gzip -dc app.log.gz":                                         {setup: packed, output: "INFO ready\nERROR broken\nerror small\nexample.org\n"},
		"gzip -t app.log.gz && echo ok":                               {setup: packed, output: "ok\n"},
		"gzip -f app.log && ls app.log*":                              {setup: "gzip -k app.log", output: "app.log.gz\n"},
	}
	for code, want := range usecases {
		expected[strings.TrimSpace(code)] = want
	}
}
