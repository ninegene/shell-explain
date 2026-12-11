package examplecheck

import "strings"

// Use cases for cat, head, tail, wc and touch that need an entry of their own;
// the others reuse the entries of the examples they replaced. They run in the
// base fixture (app.log, notes.txt, logs/), plus fruit.txt, nums.txt and
// data.csv for the text tools. Each uses only options that GNU, macOS and
// BusyBox document.
func init() {
	usecases := map[string]expectation{
		"cat app.log notes.txt > combined.txt && grep -c '' combined.txt": {output: "9\n"},
		"cat app.log >> notes.txt && tail -n 1 notes.txt":                 {output: "example.org\n"},
		"cat > todo.txt <<'EOF'\nbuy milk\ncall Sam\nEOF\ncat todo.txt":   {output: "buy milk\ncall Sam\n"},
		"head -n 1 data.csv":                                          {output: "name,qty\n"},
		"head -n 3 notes.txt | tail -n 2":                             {output: "second\nthird\n"},
		"sort -n nums.txt | head -n 2":                                {output: "1\n2\n"},
		"head -n 2 notes.txt > top.txt && cat top.txt":                {output: "old old\nsecond\n"},
		"tail -n +2 data.csv":                                         {output: "apple,3\nbanana,12\ncherry,7\n"},
		"sort -n nums.txt | tail -n 1":                                {output: "33\n"},
		"tail -f app.log | grep ERROR":                                {notRun: true},
		"ls | wc -l | tr -d ' '":                                      {output: "8\n"},
		"find . -name '*.log' | wc -l | tr -d ' '":                    {output: "2\n"},
		"mkdir -p reports && touch reports/summary.txt && ls reports": {output: "summary.txt\n"},
		"ln -s notes.txt link.txt && rm link.txt && ls notes.txt":     {output: "notes.txt\n"},
		"touch \"report-$(date +%Y%m%d).txt\" && ls report-*.txt":     {contains: []string{"report-20", ".txt"}},
	}
	for code, want := range usecases {
		expected[strings.TrimSpace(code)] = want
	}
}
