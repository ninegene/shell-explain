package examplecheck

import "strings"

// The sed use cases run on the fixture's notes.txt. Two of them read a small
// file that a test-only setup writes, so the page shows the command alone. Each
// uses only syntax that GNU sed, the macOS sed and BusyBox sed share.
func init() {
	usecases := map[string]expectation{
		"sed -n '/second/,/fourth/p' notes.txt":                {output: "second\nthird\nfourth\n"},
		"sed '/^$/d' blank.txt":                                {setup: `printf 'a\n\nb\n' > blank.txt`, output: "a\nb\n"},
		"sed 's/ *$//' padded.txt":                             {setup: `printf 'a  \nb \n' > padded.txt`, output: "a\nb\n"},
		"sed 's/^/> /' notes.txt":                              {output: "> old old\n> second\n> third\n> fourth\n> fifth\n"},
		"sed '/third/s/^/# /' notes.txt":                       {output: "old old\nsecond\n# third\nfourth\nfifth\n"},
		"sed 's/second/[&]/' notes.txt":                        {output: "old old\n[second]\nthird\nfourth\nfifth\n"},
		"echo 'Ada Lovelace' | sed -E 's/(.*) (.*)/\\2, \\1/'": {output: "Lovelace, Ada\n"},
	}
	for code, want := range usecases {
		expected[strings.TrimSpace(code)] = want
	}
}
