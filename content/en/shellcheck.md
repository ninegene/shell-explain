---
schema_version: 1
id: shellcheck
title: shellcheck
summary: Find bugs and risky constructs in shell scripts.
aliases: []
tags: [shell, scripts, lint]
implementations: [upstream]
updated: 2026-12-11
popularity: 3
references:
  - https://www.shellcheck.net/wiki/
  - https://github.com/koalaman/shellcheck#readme
  - https://manpages.ubuntu.com/manpages/resolute/man1/shellcheck.1.html
---
## Common
### Overview
`shellcheck` reads a shell script and reports mistakes without running it: unquoted variables, broken tests, commands that behave differently in `sh` and `bash`, and many more. Each finding has a code such as `SC2086`, and the website shellcheck.net has a page for every code that explains the problem and the fix. It exits with status 0 when it finds nothing.

### Background
`shellcheck` is an open-source tool, and its wiki documents every check. It reads the `#!` line of a script to decide which shell it is written for. The tool tested here is ShellCheck 0.11.0.

### Use case: How do I check a script for mistakes?
`-f gcc` prints one line per finding; `cut` keeps the message.

```sh
shellcheck -f gcc t.sh | cut -d: -f4-
```

### Use case: How do I know a script is clean?
A clean script prints nothing and exits with 0.

```sh
shellcheck ok.sh && echo clean
```

### Use case: How do I fail a build when something is found?
The exit status is 1 when `shellcheck` finds something.

```sh
{ shellcheck -f gcc t.sh > /dev/null || echo findings; }
```

### Use case: How do I report only errors?
`-S error` ignores notes and warnings.

```sh
shellcheck -S error t.sh && echo ok-at-error-level
```

### Examples
Check a script given on standard input:

```sh
printf '#!/bin/sh\necho "$1"\n' | shellcheck - && echo clean
```

### Option: -f
Choose the output format, such as `gcc`, `json` or `tty`.

### Option: -S
Report only findings at this severity or higher: `error`, `warning`, `info` or `style`.

### Option: -s
Say which shell the script is written for, such as `bash` or `sh`.

### Common mistakes
A script without a `#!` line makes `shellcheck` guess the shell, so add one or use `-s bash`. A finding is not always a bug, but each one is worth reading: the wiki page for the code says when it is safe to ignore it, with `# shellcheck disable=SC2086` above the line. `shellcheck` does not run the script and cannot see values that only exist at run time. It checks shell, and not programs that the script calls.

### Portability
The output format and the codes are the same on every system, but new codes appear in new versions, so a script that is clean in one version can have findings in the next. The examples were executed on ShellCheck 0.11.0. The Common examples were executed on ShellCheck 0.11.0 (see the development guide for the exact check). The use cases were executed on the upstream tool.

## Upstream
### About upstream shellcheck
This is the upstream `shellcheck` tool. It is one program everywhere; what differs is the version.
