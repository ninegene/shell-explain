package examplecheck

import "strings"

// The lsof use cases run in the fixture folder. A test-only setup writes any
// extra input file, so the page shows the command alone. Each one uses only
// options that GNU, macOS and BusyBox document.
func init() {
	usecases := map[string]expectation{
		`lsof -p $$`:                  {contains: []string{"COMMAND"}},
		`lsof -t -p $$`:               {matches: "^[0-9]+\n$"},
		`lsof -i -P -n | grep LISTEN`: {notRun: true},
		`lsof +D /var/log`:            {notRun: true},
		`lsof -u alice`:               {notRun: true},
	}
	for code, want := range usecases {
		expected[strings.TrimSpace(code)] = want
	}
}
