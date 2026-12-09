package examplecheck

import "strings"

// The tar use cases run in the base fixture (app.log, notes.txt, logs/). Those that
// read an archive get it from a test-only setup, so the page shows the command alone.
// Each uses only options that GNU tar, bsdtar (macOS) and BusyBox tar share. Listings
// that differ in columns or in the "./" prefix are checked with contains.
func init() {
	const (
		plain = "tar -cf logs.tar logs"
		gz    = "tar -czf logs.tgz logs"
	)
	usecases := map[string]expectation{
		"tar -cf backup.tar app.log notes.txt && tar -tf backup.tar": {output: "app.log\nnotes.txt\n"},
		"tar -tf logs.tar":                                                 {setup: plain, output: "logs/\nlogs/server.log\n"},
		"tar -tvf logs.tar":                                                {setup: plain, contains: []string{"logs/server.log"}},
		"tar -xf logs.tar && ls logs":                                      {setup: plain + " && rm -r logs", output: "server.log\n"},
		"tar -xzf logs.tgz && ls logs":                                     {setup: gz + " && rm -r logs", output: "server.log\n"},
		"tar -xf logs.tar logs/server.log && cat logs/server.log":          {setup: plain + " && rm -r logs", output: "ERROR broken\n"},
		"tar -xOf logs.tar logs/server.log":                                {setup: plain, output: "ERROR broken\n"},
		"tar -cf contents.tar -C logs . && tar -tf contents.tar":           {contains: []string{"./server.log"}},
		`tar -czf "backup-$(date +%F).tgz" logs && ls backup-*.tgz`:        {contains: []string{"backup-20", ".tgz"}},
		"mkdir copy && tar -cf - logs | tar -xf - -C copy && ls copy/logs": {output: "server.log\n"},
		"tar -tzf logs.tgz > /dev/null && echo ok":                         {setup: gz, output: "ok\n"},
		"tar -czf backup.tgz app.log notes.txt && tar -tzf backup.tgz":     {output: "app.log\nnotes.txt\n"},
		"mkdir restore && tar -xf logs.tar -C restore && ls restore/logs":  {setup: plain, output: "server.log\n"},
	}
	for code, want := range usecases {
		expected[strings.TrimSpace(code)] = want
	}
}
