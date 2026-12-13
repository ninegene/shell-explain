---
schema_version: 1
id: timeout
title: timeout
summary: Run a command and stop it if it takes too long.
aliases: [gtimeout]
tags: [scripts, process]
implementations: [gnu, busybox]
updated: 2026-12-12
popularity: 3
references:
  - https://www.gnu.org/software/coreutils/manual/html_node/timeout-invocation.html
  - https://busybox.net/downloads/BusyBox.html
  - https://manpages.ubuntu.com/manpages/resolute/man1/gnutimeout.1.html
---
## Common
### Overview
`timeout` runs a command and stops it after a time limit, so a stuck command cannot hang a script forever. It sends the command a signal, `TERM` by default, when the time is up. On GNU the exit status is 124 when the limit was hit, and otherwise the command's own status.

### Background
`timeout` is part of GNU coreutils and is also an applet in BusyBox. macOS does not ship it. They agree on the form `timeout SECONDS COMMAND`.

### Use case: How do I stop a command that runs too long?
`timeout` ends the command after the given seconds and fails.

```sh
timeout 1 sleep 5 || echo stopped
```

### Use case: How do I limit a command to a number of seconds?
A command that finishes in time passes its output through.

```sh
timeout 5 echo hi
```

### Use case: How do I keep the exit status of the command?
If the command finishes in time its status is passed on.

```sh
timeout 5 sh -c 'exit 3'; echo $?
```

### Use case: How do I force a command to stop?
`-s KILL` sends the stronger signal; the shell's own message is hidden here.

```sh
{ timeout -s KILL 1 sleep 5; } 2> /dev/null || echo killed
```

### Examples
Give up on a slow step:

```sh
timeout 1 sh -c 'sleep 3; echo late' || echo timed out
```

### Option: -s
Send this signal instead of `TERM` when the time is up.

### Common mistakes
A command can ignore `TERM`, in which case it keeps running; use `-s KILL` or GNU's `-k` to follow up. `timeout` stops the command it started, but the command's children may survive. The exit status for a timeout is 124 on GNU, and may be different on other implementations, so test for "not 0" unless you know which you have. The time can have a suffix such as `m` for minutes in GNU.

### Portability
This page has no Apple view: macOS has no `timeout`; a script there can install `gtimeout` from GNU coreutils. Only whole seconds and `-s` are in the Common examples. The Common example was executed on GNU coreutils 9.11 (see the development guide for the exact check); BusyBox was not run for it. The use cases were executed on GNU coreutils; BusyBox was not run for them.

## GNU
### About GNU timeout
GNU timeout is part of GNU coreutils, and this page's checks ran coreutils 9.11. It exits with status 124 on a timeout, and `-k` sends a `KILL` after a further delay.

### GNU examples
Check the status 124 that means a timeout:

```sh
timeout 1 sleep 5; echo $?
```

### Option: -k, --kill-after
Send `KILL` this long after the first signal if the command is still running.

## BusyBox
### About BusyBox timeout
BusyBox bundles timeout as an applet, and anything beyond the common options depends on how it was built. BusyBox was not run for the examples on this page.

### BusyBox notes
BusyBox `timeout` supports the options used in the Common examples. Others, and GNU long options, depend on the build.
