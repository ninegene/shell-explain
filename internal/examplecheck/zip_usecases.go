package examplecheck

import "strings"

// The zip use cases start in an empty folder, so a test-only setup writes the
// files, the folder and any archive they need and the page shows the command
// alone. Each lists the result with unzip -Z1 (names only), which is the same in
// every Info-ZIP build.
func init() {
	const (
		files = "printf 'alpha\\n' > notes.txt && printf 'beta\\n' > todo.txt"
		tree  = files + " && mkdir docs && printf 'gamma\\n' > docs/a.md"
	)
	usecases := map[string]expectation{
		"zip -q notes.zip notes.txt && unzip -Z1 notes.zip":                               {setup: files, output: "notes.txt\n"},
		"zip -q files.zip notes.txt todo.txt && unzip -Z1 files.zip":                      {setup: files, output: "notes.txt\ntodo.txt\n"},
		"zip -qr docs.zip docs && unzip -Z1 docs.zip":                                     {setup: tree, output: "docs/\ndocs/a.md\n"},
		"(cd docs && zip -qr ../contents.zip .) && unzip -Z1 contents.zip":                {setup: tree, output: "a.md\n"},
		"zip -qr docs.zip docs -x '*.tmp' && unzip -Z1 docs.zip":                          {setup: tree + " && printf 'x\\n' > docs/scratch.tmp", output: "docs/\ndocs/a.md\n"},
		"printf 'notes.txt\\ntodo.txt\\n' | zip -q -@ listed.zip && unzip -Z1 listed.zip": {setup: files, output: "notes.txt\ntodo.txt\n"},
		"zip -q notes.zip todo.txt && unzip -Z1 notes.zip":                                {setup: files + " && zip -q notes.zip notes.txt", output: "notes.txt\ntodo.txt\n"},
		"zip -qru docs.zip docs && unzip -Z1 docs.zip":                                    {setup: tree + " && zip -qr docs.zip docs && printf 'delta\\n' > docs/b.md", output: "docs/\ndocs/a.md\ndocs/b.md\n"},
		"zip -dq files.zip todo.txt && unzip -Z1 files.zip":                               {setup: files + " && zip -q files.zip notes.txt todo.txt", output: "notes.txt\n"},
		"rm -f notes.zip && zip -q notes.zip todo.txt && unzip -Z1 notes.zip":             {setup: files + " && zip -q notes.zip notes.txt", output: "todo.txt\n"},
	}
	for code, want := range usecases {
		expected[strings.TrimSpace(code)] = want
	}
}
