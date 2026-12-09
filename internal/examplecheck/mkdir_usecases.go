package examplecheck

import "strings"

// The mkdir use cases run on the fixture. Date-dependent names use contains.
// Each uses only options that GNU, macOS and BusyBox mkdir share.
func init() {
	usecases := map[string]expectation{
		"mkdir -p a/b/c && find a | sort":                                               {output: "a\na/b\na/b/c\n"},
		"mkdir -p project/src project/docs project/tests && ls project":                 {output: "docs\nsrc\ntests\n"},
		"mkdir -m 775 shared && ls -ld shared | cut -c1-10":                             {output: "drwxrwxr-x\n"},
		`mkdir "my docs" && ls -d "my docs"`:                                            {output: "my docs\n"},
		`mkdir "backup-$(date +%Y-%m-%d)" && ls -d backup-*`:                            {contains: []string{"backup-20"}},
		"mkdir work && cd work && pwd":                                                  {contains: []string{"/work"}},
		`[ -d logs ] && echo "already exists"`:                                          {output: "already exists\n"},
		"mkdir -p out/data && echo hi > out/data/result.txt && cat out/data/result.txt": {output: "hi\n"},
		`for m in 01 02 03; do mkdir -p "2026/$m"; done && ls 2026`:                     {output: "01\n02\n03\n"},
	}
	for code, want := range usecases {
		expected[strings.TrimSpace(code)] = want
	}
}
