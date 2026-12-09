package examplecheck

import "strings"

// The ps use cases run in the fixture folder. A test-only setup writes any
// extra input file, so the page shows the command alone. Each one uses only
// options that GNU, macOS and BusyBox document.
func init() {
	usecases := map[string]expectation{
		`ps`:                {contains: []string{"PID"}},
		`ps -e`:             {contains: []string{"PID"}},
		`ps aux`:            {contains: []string{"PID"}},
		`ps -ef`:            {contains: []string{"PID"}},
		`ps -o pid`:         {contains: []string{"PID"}},
		`ps -e -o pid,comm`: {contains: []string{"PID", "COMM"}},
	}
	for code, want := range usecases {
		expected[strings.TrimSpace(code)] = want
	}
}
