package examplecheck

import "strings"

// The kill use cases run in the fixture folder. A test-only setup writes any
// extra input file, so the page shows the command alone. Each one uses only
// options that GNU, macOS and BusyBox document.
func init() {
	usecases := map[string]expectation{
		`{ sleep 5 & kill -STOP $!; kill -CONT $!; kill $!; wait $!; } 2> /dev/null; echo done`:    {output: "done\n"},
		`{ sleep 5 & kill -HUP $!; wait $!; } 2> /dev/null; echo done`:                             {output: "done\n"},
		`{ sleep 5 & echo $! > pid.txt; kill "$(cat pid.txt)"; wait $!; } 2> /dev/null; echo done`: {output: "done\n"},
		`kill -l`: {contains: []string{"TERM"}},
	}
	for code, want := range usecases {
		expected[strings.TrimSpace(code)] = want
	}
}
