package examplecheck

import "strings"

// The rm use cases run on the fixture (app.log, notes.txt, logs/, cache/,
// projects/). The ones that need an extra input create it in a test-only setup,
// so the page shows the command alone. Each uses options that GNU, macOS and
// BusyBox rm and find share.
func init() {
	base := "app.log\ncache\nlogs\nnotes.txt\nprojects\n"
	usecases := map[string]expectation{
		"rm *.log && ls":                                          {output: "cache\nlogs\nnotes.txt\nprojects\n"},
		"ls *.log\nrm *.log\nls":                                  {output: "app.log\ncache\nlogs\nnotes.txt\nprojects\n"},
		"rm -rf build && echo clean":                              {output: "clean\n"},
		"rm logs/* && ls -d logs":                                 {output: "logs\n"},
		`rm "my notes.txt" && ls`:                                 {setup: `printf x > "my notes.txt"`, output: base},
		"rm -- -file.txt && ls":                                   {setup: `printf x > ./-file.txt`, output: base},
		"rm link.txt && ls notes.txt":                             {setup: `ln -s notes.txt link.txt`, output: "notes.txt\n"},
		"xargs rm < list.txt && ls":                               {setup: `printf 'app.log\nnotes.txt\n' > list.txt`, output: "cache\nlist.txt\nlogs\nprojects\n"},
		"rm -i notes.txt":                                         {notRun: true},
		"find . -name '*.log' -mtime +30 -exec rm {} +\nls *.log": {setup: `touch -t 202001010000 old.log`, output: "app.log\n"},
	}
	for code, want := range usecases {
		expected[strings.TrimSpace(code)] = want
	}
}
