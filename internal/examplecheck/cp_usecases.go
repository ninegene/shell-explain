package examplecheck

import "strings"

// The cp use cases run in the base fixture (app.log, notes.txt, logs/). Some
// read files that a test-only setup writes, so the page shows the command alone.
// Each uses only options that GNU cp, the macOS cp and BusyBox cp share.
func init() {
	usecases := map[string]expectation{
		"cp notes.txt notes.txt.bak && ls notes.txt*":                         {output: "notes.txt\nnotes.txt.bak\n"},
		"cp notes.txt logs/notes-copy.txt && ls logs":                         {output: "notes-copy.txt\nserver.log\n"},
		"cp logs/server.log . && cat server.log":                              {output: "ERROR broken\n"},
		"mkdir backup && cp *.txt *.log backup && ls backup":                  {output: "app.log\nnotes.txt\n"},
		"mkdir -p backup/2026 && cp notes.txt backup/2026/ && ls backup/2026": {output: "notes.txt\n"},
		"xargs -I{} cp {} logs < list.txt && ls logs":                         {setup: `printf 'notes.txt\napp.log\n' > list.txt`, output: "app.log\nnotes.txt\nserver.log\n"},
		"cp \"my notes.txt\" my-notes.txt && cat my-notes.txt":                {setup: `printf 'spaced\n' > "my notes.txt"`, output: "spaced\n"},
		"cp notes.txt \"notes-$(date +%Y%m%d).txt\" && ls notes-*.txt":        {contains: []string{"notes-20", ".txt"}},
		"[ -e copy.txt ] || cp notes.txt copy.txt; cat copy.txt":              {setup: `printf 'keep\n' > copy.txt`, output: "keep\n"},
		"cp notes.txt copy.txt && cmp notes.txt copy.txt && echo identical":   {output: "identical\n"},
		"cp -pR logs logs-backup && ls logs-backup":                           {output: "server.log\n"},
		"mkdir archive && cp -R logs/. archive && ls archive":                 {output: "server.log\n"},
		"cp notes.txt app.log && head -n 1 app.log":                           {output: "old old\n"},
		"cp -i notes.txt app.log":                                             {notRun: true},
	}
	for code, want := range usecases {
		expected[strings.TrimSpace(code)] = want
	}
}
