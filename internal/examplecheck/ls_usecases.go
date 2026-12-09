package examplecheck

import "strings"

// The ls use cases run on the base fixture (app.log, cache, logs, notes.txt and
// projects). Test-only setups create dot files, set distinct modification
// times with touch -t so the time sort has one possible order, and write files
// of different sizes. Each uses only options that GNU ls and the macOS ls share.
func init() {
	const times = "touch -t 202001010000 app.log && touch -t 202101010000 cache && touch -t 202201010000 logs && touch -t 202301010000 notes.txt && touch -t 202401010000 projects"
	usecases := map[string]expectation{
		"ls -a logs":                   {output: ".\n..\nserver.log\n"},
		"ls -A logs":                   {setup: "touch logs/.hidden", output: ".hidden\nserver.log\n"},
		"ls -d .[!.]*":                 {setup: "touch .env .hidden", output: ".env\n.hidden\n"},
		"ls -d */":                     {output: "cache/\nlogs/\nprojects/\n"},
		"ls *.log":                     {output: "app.log\n"},
		"ls -F":                        {output: "app.log\ncache/\nlogs/\nnotes.txt\nprojects/\n"},
		"ls -R logs projects":          {output: "logs:\nserver.log\n\nprojects:\n"},
		"ls -t":                        {setup: times, output: "projects\nnotes.txt\nlogs\ncache\napp.log\n"},
		"ls -tr":                       {setup: times, output: "app.log\ncache\nlogs\nnotes.txt\nprojects\n"},
		"ls -S *.txt":                  {setup: "printf 'aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa' > big.txt && printf a > small.txt", output: "big.txt\nnotes.txt\nsmall.txt\n"},
		"ls -l notes.txt | cut -c1-10": {output: "-rw-r--r--\n"},
		"ls -ld logs | cut -c1-10":     {output: "drwxr-xr-x\n"},
		"ls | wc -l":                   {spaces: true, output: "5\n"},
	}
	for code, want := range usecases {
		expected[strings.TrimSpace(code)] = want
	}
}
