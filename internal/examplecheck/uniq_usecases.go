package examplecheck

import "strings"

// The uniq use cases run in the fixture folder. A test-only setup writes any
// extra input file, so the page shows the command alone. Each one uses only
// options that GNU, macOS and BusyBox document.
func init() {
	usecases := map[string]expectation{
		`sort fruit.txt | uniq -c | sort -rn | head -n 1`: {output: "3 apple\n", spaces: true},
		`sort fruit.txt | uniq | wc -l | tr -d ' '`:       {output: "3\n"},
		`uniq -i case.txt`:    {setup: "printf 'a\\nA\\nb\\n' > case.txt", output: "a\nb\n"},
		`uniq -f 1 pairs.txt`: {setup: "printf 'x a\\ny a\\nz b\\n' > pairs.txt", output: "x a\nz b\n"},
		`sort fruit.txt | uniq > unique.txt && cat unique.txt`: {output: "apple\nbanana\ncherry\n"},
	}
	for code, want := range usecases {
		expected[strings.TrimSpace(code)] = want
	}
}
