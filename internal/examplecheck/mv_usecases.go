package examplecheck

import "strings"

// The mv use cases run in the base fixture (app.log, notes.txt, logs/). Some
// read files that a test-only setup writes, so the page shows the command alone.
// Each uses only options that GNU mv, the macOS mv and BusyBox mv share.
func init() {
	usecases := map[string]expectation{
		"mv notes.txt notes.txt.old && ls notes.txt.old":                            {output: "notes.txt.old\n"},
		"mv app.log logs/old.log && ls logs":                                        {output: "old.log\nserver.log\n"},
		"mv logs/server.log . && cat server.log":                                    {output: "ERROR broken\n"},
		"mkdir archive && mv *.log archive && ls archive":                           {output: "app.log\n"},
		"mkdir -p archive/2026 && mv notes.txt archive/2026 && ls archive/2026":     {output: "notes.txt\n"},
		"mkdir archive && mv logs archive && ls archive/logs":                       {output: "server.log\n"},
		"xargs -I{} mv {} logs < list.txt && ls logs":                               {setup: `printf 'notes.txt\napp.log\n' > list.txt`, output: "app.log\nnotes.txt\nserver.log\n"},
		"mv \"my notes.txt\" my-notes.txt && cat my-notes.txt":                      {setup: `printf 'spaced\n' > "my notes.txt"`, output: "spaced\n"},
		"mv -- -odd.txt odd.txt && ls odd.txt":                                      {setup: `printf 'x\n' > ./-odd.txt`, output: "odd.txt\n"},
		"for f in *.txt; do mv \"$f\" \"${f%.txt}.md\"; done && ls *.md":            {setup: `printf 'x\n' > a.txt`, output: "a.md\nnotes.md\n"},
		"mv a.txt tmp.txt && mv b.txt a.txt && mv tmp.txt b.txt && cat a.txt b.txt": {setup: `printf 'A\n' > a.txt; printf 'B\n' > b.txt`, output: "B\nA\n"},
		"[ -e renamed.txt ] || mv notes.txt renamed.txt; ls notes.txt renamed.txt":  {setup: `printf 'keep\n' > renamed.txt`, output: "notes.txt\nrenamed.txt\n"},
		"mv -i notes.txt app.log":                                                   {notRun: true},
	}
	for code, want := range usecases {
		expected[strings.TrimSpace(code)] = want
	}
}
