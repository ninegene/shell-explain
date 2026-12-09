package examplecheck

import "strings"

// The tr use cases run in the fixture folder. A test-only setup writes any
// extra input file, so the page shows the command alone. Each one uses only
// options that GNU, macOS and BusyBox document.
func init() {
	usecases := map[string]expectation{
		`echo 'HELLO' | tr '[:upper:]' '[:lower:]'`:      {output: "hello\n"},
		`tr 'a-z' 'A-Z' < notes.txt`:                     {output: "OLD OLD\nSECOND\nTHIRD\nFOURTH\nFIFTH\n"},
		`printf 'a\n\n\nb\n' | tr -s '\n'`:               {output: "a\nb\n"},
		`echo 'a1b2' | tr -d '0-9'`:                      {output: "ab\n"},
		`echo 'a-b_c 1!' | tr -cd '[:alnum:]'`:           {output: "abc1"},
		`echo 'banana' | tr -cd 'a' | wc -c | tr -d ' '`: {output: "3\n"},
		`printf 'a\nb\nc\n' | tr -d '\n'`:                {output: "abc"},
		`echo 'my file name' | tr ' ' '_'`:               {output: "my_file_name\n"},
		`printf 'a\r\nb\r\n' | tr -d '\r'`:               {output: "a\nb\n"},
		`echo 'Hello' | tr 'A-Za-z' 'N-ZA-Mn-za-m'`:      {output: "Uryyb\n"},
	}
	for code, want := range usecases {
		expected[strings.TrimSpace(code)] = want
	}
}
