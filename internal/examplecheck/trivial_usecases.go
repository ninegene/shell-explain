package examplecheck

import "strings"

// Use cases for small commands whose output depends on the machine: arch, nproc,
// who, users, groups, tty, sync, stdbuf, logname, pinky, free, dir, vdir, dircolors,
// ptx, zless, zmore, updatedb, killall and stty. The checks look at the shape of
// the output, not at the values. Terminal and signal commands are reviewed only.
func init() {
	usecases := map[string]expectation{
		"test -n \"$(arch)\" && echo named":                                          {output: "named\n"},
		"arch | grep -c '^[a-z0-9_]*$'":                                              {output: "1\n"},
		"jobs=$(nproc); test \"$jobs\" -ge 1 && echo ok":                             {output: "ok\n"},
		"nproc | grep -c '^[0-9][0-9]*$'":                                            {output: "1\n"},
		"who -H > /dev/null && echo ok":                                              {output: "ok\n"},
		"who > /dev/null && echo ok":                                                 {output: "ok\n"},
		"users | cat > /dev/null && echo ok":                                         {output: "ok\n"},
		"users > /dev/null && echo ok":                                               {output: "ok\n"},
		"groups | wc -l | tr -d ' '":                                                 {output: "1\n"},
		"groups | grep -c .":                                                         {output: "1\n"},
		"tty < /dev/null || echo not a terminal":                                     {output: "not a tty\nnot a terminal\n"},
		"if tty > /dev/null < /dev/null; then echo interactive; else echo batch; fi": {output: "batch\n"},
		"tty < /dev/null; echo $?":                                                   {output: "not a tty\n1\n"},
		"printf data > f.txt && sync && cat f.txt":                                   {output: "data"},
		"sync; echo flushed":                                                         {output: "flushed\n"},
		"sync && echo done":                                                          {output: "done\n"},
		"printf 'a\\nb\\n' | stdbuf -oL cat":                                         {output: "a\nb\n"},
		"echo hi | stdbuf -i0 cat":                                                   {output: "hi\n"},
		"stdbuf -o0 echo hi":                                                         {output: "hi\n"},
		"{ test \"$(logname 2> /dev/null)\" = \"$(id -un)\" && echo same || echo different; } | grep -c .": {output: "1\n"},
		"{ logname || echo none; } 2> /dev/null | grep -c .":                                               {output: "1\n"},
		"pinky -s > /dev/null && echo ok":                                                                  {output: "ok\n"},
		"pinky > /dev/null && echo ok":                                                                     {output: "ok\n"},
		"free | head -n 1 | grep -c total":                                                                 {output: "1\n"},
		"free -m | grep -c '^Mem'":                                                                         {output: "1\n"},
		"free | grep -c '^Mem'":                                                                            {output: "1\n"},
		"mkdir d && touch 'd/a b' && dir d":                                                                {output: "a\\ b\n"},
		"mkdir d && touch d/a d/b && dir d":                                                                {output: "a  b\n"},
		"mkdir d && touch d/a d/b && vdir d | tail -n +2 | awk '{print $NF}'":                              {output: "a\nb\n"},
		"mkdir d && touch d/a d/b && vdir d | grep -c .":                                                   {output: "3\n"},
		"dircolors -c | grep -c '^setenv LS_COLORS'":                                                       {output: "1\n"},
		"dircolors -p | grep -c '^DIR'":                                                                    {output: "1\n"},
		"dircolors -b | grep -c '^LS_COLORS='":                                                             {output: "1\n"},
		"printf 'the quick fox\\n' | ptx -w 40 | grep -c .":                                                {output: "3\n"},
		"printf 'the quick fox\\n' | ptx -w 40":                                                            {output: "the quick fox\nthe quick fox\nthe quick fox\n", spaces: true},
		"printf 'a\\nb\\n' | gzip > f.gz && zless f.gz | cat":                                              {output: "a\nb\n"},
		"zless access.log.gz":                                                                              {notRun: true},
		"printf 'a\\nb\\n' | gzip > f.gz && zmore f.gz | cat":                                              {output: "a\nb\n"},
		"zmore access.log.gz":                                                                              {notRun: true},
		"mkdir -p tree && printf a > tree/a.txt && updatedb --localpaths=\"$PWD/tree\" --output=db && locate -d db a.txt | sed \"s#$PWD/##\"":                                                 {output: "tree/a.txt\n"},
		"mkdir -p tree/skip && printf a > tree/a.txt && printf s > tree/skip/s.txt && updatedb --localpaths=\"$PWD/tree\" --prunepaths=\"$PWD/tree/skip\" --output=db && locate -d db -c txt": {output: "1\n"},
		"mkdir -p tree && printf a > tree/a.txt && updatedb --localpaths=\"$PWD/tree\" --output=db && test -s db && echo built":                                                               {output: "built\n"},
		"killall -s TERM sleep":                 {notRun: true},
		"killall -9 sleep":                      {notRun: true},
		"killall -0 sleep && echo running":      {notRun: true},
		"killall sleep":                         {notRun: true},
		"stty size":                             {notRun: true},
		"stty -echo; read -r secret; stty echo": {notRun: true},
		"stty sane":                             {notRun: true},
		"stty -a":                               {notRun: true},
	}
	for code, want := range usecases {
		expected[strings.TrimSpace(code)] = want
	}
}
