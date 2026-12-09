package examplecheck

import "strings"

// The find use cases run in the fixture folder. The ones that need an old,
// empty or larger file, or something to delete, create it in the example block
// itself, so no setup is needed and the page shows everything the reader needs.
// They use only tests that GNU find and the macOS find share and that BusyBox
// find documents; -size is limited to the k suffix because other units round
// differently between implementations.
func init() {
	usecases := map[string]expectation{
		"touch -t 202001010000 notes.txt\nfind . -type f -mtime +30":                                                  {output: "./notes.txt\n"},
		"touch -t 202001010000 notes.txt\nfind . -type f -newer notes.txt":                                            {output: "./app.log\n./logs/server.log\n", unordered: true},
		"touch empty.txt\nfind . -type f -empty":                                                                      {output: "./empty.txt\n"},
		"dd if=/dev/zero of=big.bin bs=1024 count=3 2>/dev/null\nfind . -type f -size +1k":                            {output: "./big.bin\n"},
		"find . -type f -name '*.log' -exec wc -l {} \\;":                                                             {contains: []string{"4 ./app.log", "1 ./logs/server.log"}},
		"find . -path ./logs -prune -o -type f -print":                                                                {output: "./app.log\n./notes.txt\n", unordered: true},
		"find . -type f -name '*.log' | wc -l | tr -d ' '":                                                            {output: "2\n"},
		"find . -type f -name '*.log' -print0 | xargs -0 grep -c 'ERROR'":                                             {output: "./app.log:1\n./logs/server.log:1\n", unordered: true},
		"mkdir old\ntouch a.tmp old/b.tmp\nfind . -type f -name '*.tmp' -print\nfind . -type f -name '*.tmp' -delete": {output: "./a.tmp\n./old/b.tmp\n", unordered: true},
	}
	for code, want := range usecases {
		expected[strings.TrimSpace(code)] = want
	}
}
