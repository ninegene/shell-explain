package examplecheck

import "strings"

// The curl use cases that call a server are reviewed only. The two examples
// that read a local file through a file:// URL run in the tests, with a test-only
// setup that writes the file, so the page shows the curl call alone.
func init() {
	const file = "printf 'hello\\n' > f.txt"
	runs := map[string]expectation{
		`curl -s "file://$PWD/f.txt"`:                           {setup: file, output: "hello\n"},
		"curl -s -o out.txt \"file://$PWD/f.txt\"\ncat out.txt": {setup: file, output: "hello\n"},
	}
	for code, want := range runs {
		expected[strings.TrimSpace(code)] = want
	}
	for _, code := range []string{
		"curl https://example.org",
		"curl -sS https://example.org",
		"curl -o page.html https://example.org",
		"curl -O https://example.org/files/report.pdf",
		"curl -L https://example.org/old",
		"curl -fsS https://example.org/api/health",
		"curl -I https://example.org",
		`curl -s -o /dev/null -w '%{http_code}\n' https://example.org`,
		`curl -X POST -H 'Content-Type: application/json' -d '{"name":"demo"}' https://example.org/api/items`,
		"curl -F 'file=@report.pdf' https://example.org/upload",
		"curl -H @headers.txt https://example.org/api/me",
		"curl -C - -O https://example.org/files/big.iso",
		"curl --max-time 10 https://example.org",
		"curl --retry 3 https://example.org",
		"curl -v https://example.org",
	} {
		expected[code] = expectation{notRun: true}
	}
}
