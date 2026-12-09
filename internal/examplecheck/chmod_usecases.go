package examplecheck

import "strings"

// The chmod use cases run in the fixture folder (notes.txt and app.log are
// 0644, the folders 0755 under the usual umask). A test-only setup creates the
// script and the small site tree, so the page shows the command alone. Each
// prints the permission string with ls and cut, which reads the same on GNU,
// macOS and BusyBox, and uses only modes all three accept.
func init() {
	const site = "mkdir -p site/css && touch site/index.html && chmod -R go-rwx site"
	usecases := map[string]expectation{
		"chmod u+x script.sh && ./script.sh":                                                                                                {setup: `printf '#!/bin/sh\necho hi\n' > script.sh`, output: "hi\n"},
		"chmod a-w notes.txt && ls -l notes.txt | cut -c1-10":                                                                               {output: "-r--r--r--\n"},
		"chmod g+w notes.txt && ls -l notes.txt | cut -c1-10":                                                                               {output: "-rw-rw-r--\n"},
		"chmod go-r app.log && ls -l app.log | cut -c1-10":                                                                                  {output: "-rw-------\n"},
		"chmod a+r notes.txt && ls -l notes.txt | cut -c1-10":                                                                               {setup: "chmod 600 notes.txt", output: "-rw-r--r--\n"},
		"chmod o= app.log && ls -l app.log | cut -c1-10":                                                                                    {output: "-rw-r-----\n"},
		"chmod u=rw,go=r notes.txt && ls -l notes.txt | cut -c1-10":                                                                         {output: "-rw-r--r--\n"},
		"chmod 700 cache && ls -ld cache | cut -c1-10":                                                                                      {output: "drwx------\n"},
		"chmod 775 projects && ls -ld projects | cut -c1-10":                                                                                {output: "drwxrwxr-x\n"},
		"chmod -R 700 logs && ls -ld logs logs/server.log | cut -c1-10":                                                                     {output: "drwx------\n-rwx------\n"},
		"chmod -R u+rwX,go+rX site && ls -ld site site/css site/index.html | cut -c1-10":                                                    {setup: site, output: "drwxr-xr-x\ndrwxr-xr-x\n-rw-r--r--\n"},
		"find site -type d -exec chmod 755 {} +\nfind site -type f -exec chmod 644 {} +\nls -ld site site/css site/index.html | cut -c1-10": {setup: "mkdir -p site/css && touch site/index.html && chmod -R 700 site", output: "drwxr-xr-x\ndrwxr-xr-x\n-rw-r--r--\n"},
		"chmod a-x tool.sh && ls -l tool.sh | cut -c1-10":                                                                                   {setup: "touch tool.sh && chmod 755 tool.sh", output: "-rw-r--r--\n"},
	}
	for code, want := range usecases {
		expected[strings.TrimSpace(code)] = want
	}
}
