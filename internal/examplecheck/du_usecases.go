package examplecheck

import "strings"

// The du use cases run in the fixture folder. A test-only setup writes any
// extra input file, so the page shows the command alone. Each one uses only
// options that GNU, macOS and BusyBox document.
func init() {
	usecases := map[string]expectation{
		`du -sh logs`:              {contains: []string{"logs"}},
		`du -sk logs`:              {contains: []string{"logs"}},
		`du -sk logs | cut -f1`:    {matches: "^[0-9]+\n$"},
		`du -h notes.txt`:          {contains: []string{"notes.txt"}},
		`du -a logs`:               {contains: []string{"logs/server.log"}},
		`du -d 1 .`:                {contains: []string{"./logs"}},
		`du -ch notes.txt app.log`: {contains: []string{"total"}},
		`du -sk * | sort -rn`:      {contains: []string{"logs", "notes.txt"}},
	}
	for code, want := range usecases {
		expected[strings.TrimSpace(code)] = want
	}
}
