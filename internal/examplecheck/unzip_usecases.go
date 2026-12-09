package examplecheck

import "strings"

// The unzip use cases start in an empty folder. A test-only setup builds pack.zip
// (notes.txt, todo.txt and docs/a.md) and removes the originals, so the page shows
// the command alone. Each uses only options that Info-ZIP unzip documents. The -t
// summary line is compared with blanks collapsed, as its spacing differs.
func init() {
	const (
		pack  = "printf 'alpha\\n' > notes.txt && printf 'beta\\n' > todo.txt && mkdir docs && printf 'gamma\\n' > docs/a.md && zip -qr pack.zip notes.txt todo.txt docs && rm -r notes.txt todo.txt docs"
		local = pack + " && printf 'local\\n' > notes.txt"
	)
	usecases := map[string]expectation{
		"unzip -q pack.zip && ls":                          {setup: pack, output: "docs\nnotes.txt\npack.zip\ntodo.txt\n"},
		"unzip -q pack.zip -d out && ls out":               {setup: pack, output: "docs\nnotes.txt\ntodo.txt\n"},
		"unzip -l pack.zip":                                {setup: pack, contains: []string{"Length", "notes.txt", "docs/a.md"}},
		"unzip -t pack.zip | tail -n 1":                    {setup: pack, output: "No errors detected in compressed data of pack.zip.\n", spaces: true},
		"unzip -q pack.zip notes.txt && ls":                {setup: pack, output: "notes.txt\npack.zip\n"},
		"unzip -q pack.zip '*.txt' -d texts && ls texts":   {setup: pack, output: "notes.txt\ntodo.txt\n"},
		"unzip -q pack.zip -x 'docs/*' -d rest && ls rest": {setup: pack, output: "notes.txt\ntodo.txt\n"},
		"unzip -qj pack.zip 'docs/*' -d flat && ls flat":   {setup: pack, output: "a.md\n"},
		"unzip -p pack.zip notes.txt":                      {setup: pack, output: "alpha\n"},
		"unzip -qo pack.zip notes.txt && cat notes.txt":    {setup: local, output: "alpha\n"},
		"unzip -qn pack.zip notes.txt && cat notes.txt":    {setup: local, output: "local\n"},
	}
	for code, want := range usecases {
		expected[strings.TrimSpace(code)] = want
	}
}
