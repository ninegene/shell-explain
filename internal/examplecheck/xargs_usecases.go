package examplecheck

import "strings"

// The xargs use cases run in the fixture folder. A test-only setup writes any
// extra input file, so the page shows the command alone. Each one uses only
// options that GNU, macOS and BusyBox document.
func init() {
	usecases := map[string]expectation{
		`printf 'a\nb\nc\n' | xargs`:                                           {output: "a b c\n"},
		`xargs echo < notes.txt`:                                               {output: "old old second third fourth fifth\n"},
		`find . -name '*.log' -print0 | xargs -0 grep -l ERROR`:                {contains: []string{"./app.log", "./logs/server.log"}},
		`printf 'app.log\nnotes.txt\n' | xargs -I {} cp {} cache/ && ls cache`: {output: "app.log\nnotes.txt\n"},
		`find logs -name '*.log' -print0 | xargs -0 rm && ls logs`:             {output: ""},
	}
	for code, want := range usecases {
		expected[strings.TrimSpace(code)] = want
	}
}
