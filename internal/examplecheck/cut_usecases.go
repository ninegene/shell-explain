package examplecheck

import "strings"

// The cut use cases run in the fixture folder. A test-only setup writes any
// extra input file, so the page shows the command alone. Each one uses only
// options that GNU, macOS and BusyBox document.
func init() {
	usecases := map[string]expectation{
		`tail -n +2 data.csv | cut -d, -f1`:    {output: "apple\nbanana\ncherry\n"},
		`cut -d, -f1 data.csv | sort`:          {output: "apple\nbanana\ncherry\nname\n"},
		`cut -c2-4 notes.txt`:                  {output: "ld \neco\nhir\nour\nift\n"},
		`cut -d' ' -f1 notes.txt`:              {output: "old\nsecond\nthird\nfourth\nfifth\n"},
		`cut -d: -f1 users.txt`:                {setup: "printf 'root:x:0\\nann:x:1\\n' > users.txt", output: "root\nann\n"},
		`printf 'a\tb\tc\n' | cut -f2`:         {output: "b\n"},
		`echo '2026-12-08 10:30' | cut -c1-10`: {output: "2026-12-08\n"},
	}
	for code, want := range usecases {
		expected[strings.TrimSpace(code)] = want
	}
}
