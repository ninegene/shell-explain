package examplecheck

import "strings"

// The df use cases run in the fixture folder. A test-only setup writes any
// extra input file, so the page shows the command alone. Each one uses only
// options that GNU, macOS and BusyBox document.
func init() {
	usecases := map[string]expectation{
		`df -h`:                               {contains: []string{"Filesystem"}},
		`df -h .`:                             {contains: []string{"Filesystem"}},
		`df -Pk .`:                            {contains: []string{"Filesystem"}},
		`df -h notes.txt`:                     {contains: []string{"Filesystem"}},
		`df -Pk . | awk 'NR == 2 {print $5}'`: {contains: []string{"%"}},
		`df -Pk . | awk 'NR == 2 {print $4}'`: {matches: "^[0-9]+\n$"},
	}
	for code, want := range usecases {
		expected[strings.TrimSpace(code)] = want
	}
}
