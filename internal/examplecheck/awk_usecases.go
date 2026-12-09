package examplecheck

import "strings"

// The awk use cases run on the text fixture (notes.txt, app.log, fruit.txt, data.csv).
// They use only features that macOS awk, gawk, mawk and BusyBox awk share. The array
// loop has no promised order, so that check compares a sorted set of lines.
func init() {
	usecases := map[string]expectation{
		"awk '{print $NF}' app.log":            {output: "ready\nbroken\nsmall\nexample.org\n"},
		"awk -F, 'NR > 1 {print $1}' data.csv": {output: "apple\nbanana\ncherry\n"},
		"awk -F, 'NR > 1 {sum += $2} END {printf \"%.2f\\n\", sum / (NR - 1)}' data.csv": {output: "7.33\n"},
		"awk -F, 'NR > 1 && $2 > max {max = $2} END {print max}' data.csv":               {output: "12\n"},
		"awk '/ERROR/ {n++} END {print n + 0}' app.log":                                  {output: "1\n"},
		"awk '{print NR, $0}' notes.txt":                                                 {output: "1 old old\n2 second\n3 third\n4 fourth\n5 fifth\n"},
		"awk 'length($0) > 5' notes.txt":                                                 {output: "old old\nsecond\nfourth\n"},
		"awk 'NR >= 2 && NR <= 3' notes.txt":                                             {output: "second\nthird\n"},
		"awk '!seen[$0]++' fruit.txt":                                                    {output: "banana\napple\ncherry\n"},
		"awk -F, -v OFS=, '{print $2, $1}' data.csv":                                     {output: "qty,name\n3,apple\n12,banana\n7,cherry\n"},
		"awk 'END {print NR}' notes.txt":                                                 {output: "5\n"},
	}
	for code, want := range usecases {
		expected[strings.TrimSpace(code)] = want
	}
}
