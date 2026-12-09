package examplecheck

import "strings"

// The pkill use cases run in the fixture folder. A test-only setup writes any
// extra input file, so the page shows the command alone. Each one uses only
// options that GNU, macOS and BusyBox document.
func init() {
	usecases := map[string]expectation{
		`pkill myserver`:            {notRun: true},
		`pgrep -l myserver`:         {notRun: true},
		`pkill -x myserver`:         {notRun: true},
		`pkill -f "python3 app.py"`: {notRun: true},
		`pkill -HUP myserver`:       {notRun: true},
		`pkill -u alice`:            {notRun: true},
	}
	for code, want := range usecases {
		expected[strings.TrimSpace(code)] = want
	}
}
