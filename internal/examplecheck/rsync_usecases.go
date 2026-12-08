package examplecheck

import "strings"

// The rsync use cases that stay on this computer run in the fixture folder.
// A test-only setup creates the small source and destination folders. openrsync
// (the macOS rsync) and the rsync project's program print different lines about
// the transfer, so these checks look only for text that both print. The ones
// that need a remote host are reviewed only.
func init() {
	const (
		base    = "mkdir src dst && printf x > src/report.txt"
		extra   = base + " && touch dst/extra"
		exclude = base + " && mkdir src/node_modules && printf y > src/node_modules/m"
	)
	total := []string{"total size is"}
	usecases := map[string]expectation{
		"rsync -rv src/ dst/":                                     {setup: base, contains: []string{"report.txt"}},
		"rsync -av src/ dst/":                                     {setup: base, contains: []string{"report.txt", "total size is"}},
		"rsync -av src dst/":                                      {setup: base, contains: []string{"src/report.txt"}},
		"rsync -avn src/ dst/":                                    {setup: base, contains: []string{"report.txt", "total size is"}},
		"rsync -av --delete src/ dst/":                            {setup: extra, contains: []string{"deleting extra"}},
		"rsync -av --exclude node_modules src/ dst/":              {setup: exclude, contains: []string{"report.txt"}},
		"rsync -avu src/ dst/":                                    {setup: base, contains: total},
		"rsync -avc src/ dst/":                                    {setup: base, contains: total},
		"rsync -a --progress src/ dst/":                           {setup: base, contains: []string{"100%"}},
		"rsync -v report.txt dst/":                                {setup: "mkdir dst && printf x > report.txt", contains: total},
		`rsync -a src/ "backup-$(date +%F)/"`:                     {setup: base},
		"rsync -a user@example.org:backup/ restore/":              {notRun: true},
		"rsync -a -e 'ssh -p 2222' src/ user@example.org:backup/": {notRun: true},
	}
	for code, want := range usecases {
		expected[strings.TrimSpace(code)] = want
	}
}
