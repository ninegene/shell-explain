---
schema_version: 1
id: bash
title: bash
summary: Start a Bash shell, run a script, or run one line of Bash.
aliases: []
tags: [shell, scripts, bash]
implementations: [upstream]
updated: 2026-12-12
popularity: 2
references:
  - https://www.gnu.org/software/bash/manual/bash.html
  - https://manpages.ubuntu.com/manpages/resolute/man1/bash.1.html
---
## Common
### Overview
This page is about the `bash` program: the command that starts the shell, runs a script or runs one line with `-c`. The commands Bash has built in, such as `cd` and `echo`, have their own pages. Bash is the usual shell on Linux and was the login shell on older macOS. A script that begins with `#!/bin/bash` is run by this program.

### Background
`bash` is the GNU shell, and its manual describes the options of the program and the language. The tool tested here is the Bash of the host, 5.2. macOS ships Bash 3.2, which is much older and lacks many features, so a script that must run on both should avoid newer Bash features.

### Use case: How do I run one line of Bash?
`-c` takes the commands as a string.

```sh
bash -c 'echo $((1+2))'
```

### Use case: How do I give a default for an unset variable?
`${name:-value}` is used when `name` is empty or unset.

```sh
bash -c 'echo ${y:-no}'
```

### Use case: How do I pass arguments to a one-line script?
The first one after the code becomes `$0`, the next `$1`.

```sh
bash -c 'echo "$1 $2"' name a b
```

### Use case: How do I run commands that come from a pipe?
`bash` reads standard input.

```sh
echo 'echo piped' | bash
```

### Use case: How do I run a script file?
Name the file.

```sh
bash s.sh
```

### Use case: How do I check a script for syntax errors without running it?
`-n` reads but does not run.

```sh
bash -n s.sh && echo syntax ok
```

### Use case: How do I see each command as it runs?
`-x` prints a trace on standard error.

```sh
bash -x -c 'echo hi' 2>&1
```

### Use case: How do I stop at the first error?
`-e` ends the shell when a command fails.

```sh
bash -e -c 'false; echo after'; echo "status $?"
```

### Examples
Do arithmetic:

```sh
bash -c 'x=5; echo $((x*2))'
```

### Option: -c
Run this string as a command line.

### Option: -n
Read the script and check its syntax, without running it.

### Option: -x
Print each command before it runs, which helps with debugging.

### Option: -e
Stop at the first command that fails.

### Common mistakes
A script run with `sh` is not run by Bash, even if you wrote Bash features in it: use `bash script.sh` or a `#!/bin/bash` line. On macOS the `bash` in `/bin` is version 3.2, and many Bash 4 and 5 features (such as associative arrays) fail there. Code in `-c` needs shell quotes. `bash -n` checks only syntax; use `shellcheck` for more. A Bash script is not portable to every shell, so say in the first line which shell it needs.

### Portability
Only options that work in Bash 3.2 and 5.x are in the examples. The Common behavior of the shell language is described in the manual, and features differ by version. The examples were executed on Bash 5.2.37. The Common examples were executed on Bash 5.2.37 (see the development guide for the exact check). The use cases were executed on the upstream tool.

## Upstream
### About upstream bash
This is the upstream GNU Bash program. The version differs between systems, most of all between macOS (3.2) and Linux (5.x).
