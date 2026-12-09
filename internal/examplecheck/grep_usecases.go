package examplecheck

import "strings"

// The grep use cases run on the fixture's app.log, logs/server.log and
// notes.txt. Each uses only options that GNU grep and the macOS grep share and
// that BusyBox grep documents. The pattern-file case writes its own file as part
// of the example, so it needs no setup.
func init() {
	usecases := map[string]expectation{
		"grep -L 'ERROR' app.log notes.txt":                                       {output: "notes.txt\n"},
		"printf 'INFO\\nexample\\n' > patterns.txt\ngrep -f patterns.txt app.log": {output: "INFO ready\nexample.org\n"},
		"grep '^ERROR' app.log":                                                   {output: "ERROR broken\n"},
		"grep -o 'ERROR [a-z]*' app.log":                                          {output: "ERROR broken\n"},
		"grep -m 1 -i 'error' app.log":                                            {output: "ERROR broken\n"},
		"grep -q 'ERROR' app.log && echo found":                                   {output: "found\n"},
		"ls | grep '\\.log$'":                                                     {output: "app.log\n"},
	}
	for code, want := range usecases {
		expected[strings.TrimSpace(code)] = want
	}
}
