package examplecheck

import "strings"

// Use cases for dd, install, link, unlink, mkfifo, truncate, shred, chown, chgrp and
// tree. Ownership changes to another user need administrator rights, so they are
// reviewed only; the runnable ones only set the owner to the current user.
func init() {
	usecases := map[string]expectation{
		"printf abcdef | dd bs=3 count=1 2>/dev/null":                                               {output: "abc"},
		"printf abcdef | dd bs=1 skip=2 count=3 2>/dev/null":                                        {output: "cde"},
		"dd if=notes.txt of=out.txt 2>/dev/null && head -n 1 out.txt":                               {output: "old old\n"},
		"dd if=notes.txt of=out.txt bs=4096 2>/dev/null && head -n 1 out.txt":                       {output: "old old\n"},
		"dd if=notes.txt bs=5 count=1 2>/dev/null":                                                  {output: "old o"},
		"dd if=/dev/zero of=blank.bin bs=1024 count=2 2>/dev/null && wc -c < blank.bin | tr -d ' '": {output: "2048\n"},
		"printf abcdef | dd bs=2 skip=1 count=1 2>/dev/null":                                        {output: "cd"},
		"install -m 644 notes.txt copy.txt && ls -l copy.txt | cut -c1-10":                          {output: "-rw-r--r--\n"},
		"install -m 755 notes.txt run.sh && ls -l run.sh | cut -c1-10":                              {output: "-rwxr-xr-x\n"},
		"install -m 644 notes.txt logs && ls logs":                                                  {output: "notes.txt\nserver.log\n"},
		"install -d x/y && ls -d x/y":                                                               {output: "x/y\n"},
		"install -d -m 700 pv && ls -ld pv | cut -c1-10":                                            {output: "drwx------\n"},
		"install -d -m 755 a/b && ls -d a/b":                                                        {output: "a/b\n"},
		"link notes.txt hard.txt && head -n 1 hard.txt":                                             {output: "old old\n"},
		"link notes.txt hard.txt && echo extra >> hard.txt && tail -n 1 notes.txt":                  {output: "extra\n"},
		"link notes.txt hard.txt && test notes.txt -ef hard.txt && echo same file":                  {output: "same file\n"},
		"link notes.txt h.txt && ls h.txt":                                                          {output: "h.txt\n"},
		"unlink app.log && { ls app.log 2> /dev/null || echo gone; }":                               {output: "gone\n"},
		"ln notes.txt hard.txt && unlink hard.txt && head -n 1 notes.txt":                           {output: "old old\n"},
		"ln -s notes.txt link && unlink link && head -n 1 notes.txt":                                {output: "old old\n"},
		"unlink missing.txt 2> /dev/null || echo failed":                                            {output: "failed\n"},
		"unlink notes.txt && ls":                                                                    {output: "app.log\ncache\nlogs\nprojects\n"},
		"mkfifo p && test -p p && echo fifo":                                                        {output: "fifo\n"},
		"mkfifo p && ls -l p | cut -c1":                                                             {output: "p\n"},
		"mkfifo p && (echo hi > p &) && cat p":                                                      {output: "hi\n"},
		"mkfifo -m 600 p && ls -l p | cut -c1-10":                                                   {output: "prw-------\n"},
		"mkfifo q && ls q": {output: "q\n"},
		"truncate -s 10 f.txt && ls -l f.txt | awk '{print $5}'":                     {output: "10\n"},
		"truncate -s 0 notes.txt && ls -l notes.txt | awk '{print $5}'":              {output: "0\n"},
		"truncate -s 3 notes.txt && cat notes.txt":                                   {output: "old"},
		"truncate -s 5 new.bin && od -An -tx1 new.bin":                               {output: "00 00 00 00 00\n", spaces: true},
		"truncate -s 2 two.bin && ls -l two.bin | awk '{print $5}'":                  {output: "2\n"},
		"shred s.txt && { cmp -s s.txt orig.txt || echo overwritten; }":              {setup: "printf secret > s.txt && cp s.txt orig.txt", output: "overwritten\n"},
		"shred -u s.txt && { ls s.txt 2> /dev/null || echo removed; }":               {setup: "printf secret > s.txt", output: "removed\n"},
		"shred -n 1 s.txt && { cmp -s s.txt orig.txt || echo overwritten; }":         {setup: "printf secret > s.txt && cp s.txt orig.txt", output: "overwritten\n"},
		"shred -n 2 s.txt && { cmp -s s.txt orig.txt || echo overwritten; }":         {setup: "printf secret > s.txt && cp s.txt orig.txt", output: "overwritten\n"},
		"chown \"$(id -u)\" notes.txt && echo ok":                                    {output: "ok\n"},
		"chown \"$(id -u):$(id -g)\" notes.txt && echo ok":                           {output: "ok\n"},
		"test \"$(ls -l notes.txt | awk '{print $3}')\" = \"$(id -un)\" && echo yes": {output: "yes\n"},
		"chown -R \"$(id -u)\" projects logs && echo ok":                             {output: "ok\n"},
		"sudo chown alice notes.txt":                                                 {notRun: true},
		"sudo chown -R alice:staff project":                                          {notRun: true},
		"chown \"$(id -un):$(id -gn)\" app.log && echo ok":                           {output: "ok\n"},
		"chgrp \"$(id -g)\" notes.txt && echo ok":                                    {output: "ok\n"},
		"chgrp -R \"$(id -g)\" projects logs && echo ok":                             {output: "ok\n"},
		"test \"$(ls -l notes.txt | awk '{print $4}')\" = \"$(id -gn)\" && echo yes": {output: "yes\n"},
		"sudo chgrp staff notes.txt":                                                 {notRun: true},
		"chgrp \"$(id -gn)\" app.log && echo ok":                                     {output: "ok\n"},
		"tree --charset=ascii src":                                                   {setup: "mkdir -p src/sub && printf 'x\\n' > src/m.rs && printf 'y\\n' > src/sub/n.md", output: "src\n|-- m.rs\n`-- sub\n    `-- n.md\n\n2 directories, 2 files\n"},
		"tree -d --charset=ascii .":                                                  {setup: "mkdir -p src/sub && printf 'x\\n' > src/m.rs && printf 'y\\n' > src/sub/n.md && mkdir logs", output: ".\n|-- logs\n`-- src\n    `-- sub\n\n4 directories\n"},
		"tree -L 1 --charset=ascii .":                                                {setup: "mkdir -p src/sub && printf 'x\\n' > src/m.rs && printf 'y\\n' > src/sub/n.md && mkdir logs && printf 'x\\n' > f.txt", output: ".\n|-- f.txt\n|-- logs\n`-- src\n\n3 directories, 1 file\n"},
		"tree -I 'logs' -L 1 --charset=ascii .":                                      {setup: "mkdir -p src logs && printf 'x\\n' > f.txt", output: ".\n|-- f.txt\n`-- src\n\n2 directories, 1 file\n"},
		"tree -a --charset=ascii .":                                                  {setup: "printf 'x\\n' > .hidden && printf 'y\\n' > shown.txt", output: ".\n|-- .hidden\n`-- shown.txt\n\n1 directory, 2 files\n"},
		"tree --charset=ascii src | tail -n 1":                                       {setup: "mkdir -p src/sub && printf 'x\\n' > src/m.rs && printf 'y\\n' > src/sub/n.md", output: "2 directories, 2 files\n"},
	}
	for code, want := range usecases {
		expected[strings.TrimSpace(code)] = want
	}
}
