package examplecheck

import "strings"

// Use cases for the gzip tools zcat, zgrep, zcmp, zdiff and zforce, and the ssh key tools
// ssh-keygen, ssh-agent and ssh-add. The ssh tools run in an empty folder and use a
// private agent socket; steps that leave an agent running are reviewed only.
func init() {
	usecases := map[string]expectation{
		"zcat < f.gz":                                   {setup: "printf 'a\\nb\\n' | gzip > f.gz", output: "a\nb\n"},
		"zcat < f.gz | wc -l | tr -d ' '":               {setup: "printf 'a\\nb\\n' | gzip > f.gz", output: "2\n"},
		"zcat < f.gz | head -n 1":                       {setup: "printf 'a\\nb\\n' | gzip > f.gz", output: "a\n"},
		"zcat < f.gz | grep b":                          {setup: "printf 'a\\nb\\n' | gzip > f.gz", output: "b\n"},
		"gunzip -c f.gz":                                {setup: "printf 'a\\nb\\n' | gzip > f.gz", output: "a\nb\n"},
		"printf data | gzip | zcat":                     {output: "data"},
		"zgrep b f.gz":                                  {setup: "printf 'a\\nb\\n' | gzip > f.gz", output: "b\n"},
		"zgrep -c a f.gz":                               {setup: "printf 'a\\nb\\n' | gzip > f.gz", output: "1\n"},
		"zgrep -n b f.gz":                               {setup: "printf 'a\\nb\\n' | gzip > f.gz", output: "2:b\n"},
		"zgrep -i B f.gz":                               {setup: "printf 'a\\nb\\n' | gzip > f.gz", output: "b\n"},
		"zgrep a f.gz g.gz":                             {setup: "printf 'a\\nb\\n' | gzip > f.gz && printf 'a\\nc\\n' | gzip > g.gz", output: "f.gz:a\ng.gz:a\n"},
		"zgrep -l c f.gz g.gz":                          {setup: "printf 'a\\nb\\n' | gzip > f.gz && printf 'a\\nc\\n' | gzip > g.gz", output: "g.gz\n"},
		"zfgrep 'a.b' f.gz":                             {setup: "printf 'a.b\\naxb\\n' | gzip > f.gz", output: "a.b\n"},
		"zgrep -vc a f.gz":                              {setup: "printf 'a\\nb\\n' | gzip > f.gz", output: "1\n"},
		"zcmp f.gz h.gz && echo same":                   {setup: "printf 'a\\nb\\n' | gzip > f.gz && printf 'a\\nb\\n' | gzip > h.gz", output: "same\n"},
		"{ zcmp -s f.gz g.gz || echo differ; }":         {setup: "printf 'a\\nb\\n' | gzip > f.gz && printf 'a\\nc\\n' | gzip > g.gz", output: "differ\n"},
		"zcmp f.gz plain.txt && echo same":              {setup: "printf 'a\\nb\\n' | gzip > f.gz && printf 'a\\nb\\n' > plain.txt", output: "same\n"},
		"zcmp -s f.gz h.gz && echo same":                {setup: "printf 'a\\nb\\n' | gzip > f.gz && printf 'a\\nb\\n' | gzip > h.gz", output: "same\n"},
		"zdiff f.gz g.gz; test $? -eq 1 && echo differ": {setup: "printf 'a\\nb\\n' | gzip > f.gz && printf 'a\\nc\\n' | gzip > g.gz", output: "2c2\n< b\n---\n> c\ndiffer\n"},
		"{ zdiff -q f.gz g.gz > /dev/null && echo same || echo differ; }":                                         {setup: "printf 'a\\nb\\n' | gzip > f.gz && printf 'a\\nc\\n' | gzip > g.gz", output: "differ\n"},
		"zdiff f.gz plain.txt; test $? -eq 1 && echo differ":                                                      {setup: "printf 'a\\nb\\n' | gzip > f.gz && printf 'a\\nc\\n' | gzip > g.gz && printf 'a\\nc\\n' > plain.txt", output: "2c2\n< b\n---\n> c\ndiffer\n"},
		"zdiff -q f.gz h.gz && echo same":                                                                         {setup: "printf 'a\\nb\\n' | gzip > f.gz && printf 'a\\nb\\n' | gzip > h.gz", output: "same\n"},
		"zforce file > /dev/null && ls file.gz":                                                                   {setup: "printf data | gzip > file", output: "file.gz\n"},
		"zforce one two > /dev/null && ls one.gz two.gz":                                                          {setup: "printf a | gzip > one && printf b | gzip > two", output: "one.gz\ntwo.gz\n"},
		"zforce file > /dev/null && ls file":                                                                      {setup: "printf plain > file", output: "file\n"},
		"zforce f.gz > /dev/null && ls f.gz":                                                                      {setup: "printf a | gzip > f.gz", output: "f.gz\n"},
		"ssh-keygen -q -t ed25519 -N '' -f key && ls key key.pub":                                                 {output: "key\nkey.pub\n"},
		"ssh-keygen -q -t ed25519 -N '' -C me@example.org -f key && cut -d' ' -f3 key.pub":                        {output: "me@example.org\n"},
		"ssh-keygen -q -t rsa -b 3072 -N '' -f key && ssh-keygen -lf key.pub | cut -d' ' -f1":                     {output: "3072\n"},
		"ssh-keygen -q -t ed25519 -N '' -f key && ssh-keygen -lf key.pub | cut -d' ' -f1":                         {output: "256\n"},
		"ssh-keygen -q -t ed25519 -N '' -f key && ssh-keygen -y -f key | cut -d' ' -f1":                           {output: "ssh-ed25519\n"},
		"ssh-keygen -q -t ed25519 -N '' -f key && ssh-keygen -lf key.pub | awk '{print $NF}'":                     {output: "(ED25519)\n"},
		"ssh-agent -a \"/tmp/sa$$\" sh -c 'echo \"${SSH_AUTH_SOCK:+set}\"'; rm -f \"/tmp/sa$$\"":                  {output: "set\n"},
		"ssh-agent -a \"/tmp/sa$$\" sh -c 'ssh-add -l > /dev/null 2>&1; echo \"status $?\"'; rm -f \"/tmp/sa$$\"": {output: "status 1\n"},
		"eval \"$(ssh-agent -s)\"":                                                                                {notRun: true},
		"eval \"$(ssh-agent -k)\"":                                                                                {notRun: true},
		"ssh-agent -a \"/tmp/sa$$\" sh -c 'ssh-add -l 2> /dev/null | head -n 1'; rm -f \"/tmp/sa$$\"":             {output: "The agent has no identities.\n"},
		"env -u SSH_AUTH_SOCK ssh-add -l > /dev/null 2>&1; echo \"status $?\"":                                    {output: "status 2\n"},
		"ssh-keygen -q -t ed25519 -N '' -f k && ssh-agent -a \"/tmp/sa$$\" sh -c 'ssh-add k 2> /dev/null && ssh-add -l | wc -l | tr -d \" \"'; rm -f \"/tmp/sa$$\"":                                       {output: "1\n"},
		"ssh-keygen -q -t ed25519 -N '' -f k && ssh-agent -a \"/tmp/sa$$\" sh -c 'ssh-add k 2> /dev/null; ssh-add -L | cut -d\" \" -f1'; rm -f \"/tmp/sa$$\"":                                             {output: "ssh-ed25519\n"},
		"ssh-keygen -q -t ed25519 -N '' -f k && ssh-agent -a \"/tmp/sa$$\" sh -c 'ssh-add k 2> /dev/null; ssh-add -D 2> /dev/null; ssh-add -l > /dev/null 2>&1; echo \"status $?\"'; rm -f \"/tmp/sa$$\"": {output: "status 1\n"},
		"ssh-keygen -q -t ed25519 -N '' -f k && ssh-agent -a \"/tmp/sa$$\" sh -c 'ssh-add -t 60 k 2> /dev/null && ssh-add -l | wc -l | tr -d \" \"'; rm -f \"/tmp/sa$$\"":                                 {output: "1\n"},
	}
	for code, want := range usecases {
		expected[strings.TrimSpace(code)] = want
	}
}
