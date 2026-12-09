package examplecheck

import "strings"

// The sort use cases run in the fixture folder. A test-only setup writes any
// extra input file, so the page shows the command alone. Each one uses only
// options that GNU, macOS and BusyBox document.
func init() {
	usecases := map[string]expectation{
		`sort -n nums.txt | head -n 1`:                       {output: "1\n"},
		`sort -rn nums.txt | head -n 3`:                      {output: "33\n10\n9\n"},
		`sort -f mixed.txt`:                                  {setup: "printf 'b\\nA\\nC\\n' > mixed.txt", output: "A\nb\nC\n"},
		`sort -c fruit.txt || echo not sorted`:               {contains: []string{"not sorted"}},
		`sort fruit.txt > sorted.txt && cat sorted.txt`:      {output: "apple\napple\napple\nbanana\nbanana\ncherry\n"},
		`sort -o fruit.txt fruit.txt && head -n 1 fruit.txt`: {output: "apple\n"},
	}
	for code, want := range usecases {
		expected[strings.TrimSpace(code)] = want
	}
}
