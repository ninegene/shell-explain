package examplecheck

import "strings"

// Use cases for diff, tee, date, echo and printf that need an entry of their own;
// the others reuse the entries of the examples they replaced. Dates and times
// vary, so they are checked by shape with matches. The sudo step is reviewed
// only. Each uses only options that GNU, macOS and BusyBox document.
func init() {
	const day = "[0-9]{4}-[0-9]{2}-[0-9]{2}"
	usecases := map[string]expectation{
		"mkdir d1 d2 && printf 'x\\n' > d1/f && printf 'y\\n' > d2/f && { diff -rq d1 d2; true; }": {output: "Files d1/f and d2/f differ\n"},
		"echo 'key=value' | sudo tee /etc/example.conf > /dev/null":                                {notRun: true},
		"date +%Y-%m-%d":                      {matches: `^` + day + `\n$`},
		"date +%H:%M:%S":                      {matches: `^[0-9]{2}:[0-9]{2}:[0-9]{2}\n$`},
		"date -u +%Y-%m-%dT%H:%M:%SZ":         {matches: `^` + day + `T[0-9]{2}:[0-9]{2}:[0-9]{2}Z\n$`},
		"date +%s":                            {matches: `^[0-9]+\n$`},
		"date +%A":                            {matches: `^(Monday|Tuesday|Wednesday|Thursday|Friday|Saturday|Sunday)\n$`},
		"date +%Y":                            {matches: `^[0-9]{4}\n$`},
		`echo "backup-$(date +%Y-%m-%d).tar"`: {matches: `^backup-` + day + `\.tar\n$`},
		`name=Sam; echo "Hello, $name"`:       {output: "Hello, Sam\n"},
		"echo '$HOME'":                        {output: "$HOME\n"},
		"echo one > log.txt && echo two >> log.txt && cat log.txt": {output: "one\ntwo\n"},
		"echo 'b a' | tr ' ' '\\n'":                                {output: "b\na\n"},
		"printf '%03d\\n' 7":                                       {output: "007\n"},
		"printf '%-8s %5d\\n' apple 3 banana 12":                   {output: "apple        3\nbanana      12\n"},
		"printf 'no newline'":                                      {output: "no newline"},
		"printf '100%%\\n'":                                        {output: "100%\n"},
	}
	for code, want := range usecases {
		expected[strings.TrimSpace(code)] = want
	}
}
