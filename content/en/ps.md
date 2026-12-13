---
schema_version: 1
id: ps
title: ps
summary: List the processes that are running.
aliases: []
tags: [process, system]
implementations: [apple, procps, busybox]
updated: 2026-12-08
popularity: 2
references:
  - https://gitlab.com/procps-ng/procps
  - https://man.freebsd.org/cgi/man.cgi?query=ps&sektion=1
  - https://busybox.net/downloads/BusyBox.html
  - https://manpages.ubuntu.com/manpages/resolute/man1/ps.1.html
---
## Common
### Overview
`ps` prints a snapshot of the running processes: their numbers (PIDs), who runs them, and what they are. A process is a running program. `ps` shows only the moment you ask, and it does not update; `top` is the live view. The options are the oldest source of confusion in the process tools, because BSD systems such as macOS and Linux tools (procps) accept different styles.

### Background
The `ps` command is part of every Unix-like system, and three implementations are covered here: the BSD ps that macOS ships, procps-ng ps (the usual one on Linux) and the ps applet in BusyBox. The procps version accepts both the BSD style (`ps aux`) and the Unix style (`ps -ef`), macOS accepts mostly the BSD style, and BusyBox accepts very few options. They agree on `-o` for choosing columns and on `-e` for all processes in the versions tested here.

### Use case: How do I list my processes?
`ps` with no options lists the processes started from this terminal. `PID` is the process number.

```sh
ps
```

### Use case: How do I list every process?
`-e` selects every process on the system, not only your own.

```sh
ps -e
```

### Use case: How do I see more detail about every process?
`aux` is the BSD style: user, CPU and memory use and the full command for each process.

```sh
ps aux
```

### Use case: How do I list every process in full format?
`-ef` is the System V style, with the parent process number and the start time.

```sh
ps -ef
```

### Use case: How do I print only the process number column?
`-o` chooses the columns; here only `PID`.

```sh
ps -o pid
```

### Use case: How do I choose several columns?
List the column names after `-o`, separated by commas.

```sh
ps -e -o pid,comm
```

### Use case: How do I check that a process is running by its number?
`-e -o pid=` prints every process number without a heading, so `grep` can look for one. This example starts its own process and stops it afterwards.

```sh
sleep 7$$ & p=$!; ps -e -o pid= | grep -c "^ *$p\$"; kill $p
```

### Examples
List all processes, one number per line, and check that your own shell is in the list (`$$` is its number):

```sh short="List all processes and check that your shell is in the list"
ps -e -o pid= | grep -c "^ *$$\$"
```

### Option: -e
Show every process, not only those of your terminal.

### Option: -o
Choose the columns to print, as in `-o pid,comm`; a name followed by `=` removes its heading.

### Common mistakes
Without `-e` or similar, `ps` shows only the processes of the current terminal, so in a script or a container it can print only itself. The style of options matters: `ps aux` is the BSD form and `ps -ef` the Unix form, and on macOS `ps -ef` works but shows different columns than on Linux. Looking for a program with `ps | grep name` also finds the `grep` itself; use `pgrep` for that. The command name column is cut to a limit that differs between systems, so use `-o args` or `pgrep -f` for full command lines.

### Portability
The Common examples and use cases use `-o`, `-e`, `aux` and `-ef`. The columns printed without `-o`, `-ef` and `aux` differ widely, and BusyBox prints a very short list. The Common examples were executed on macOS system tools, procps-ng and BusyBox 1.37.0 (see the development guide for the exact check). The use cases were executed on macOS system tools; the procps and BusyBox versions were not run for them. `ps aux` and `ps -ef` print different columns on different systems, so their checks look only for the `PID` heading.

## Apple
### About macOS ps
This is the ps in the system folders of macOS. It follows the BSD implementation.

### Apple examples
Print the command name of your own shell with `-p` to select a process by number:

```sh
ps -p $$ -o comm= | grep -c .
```

### Apple notes
macOS `ps` accepts `aux` and `-ef`, and has `-p PID` to select a process.

## BusyBox
### About BusyBox ps
BusyBox bundles ps as an applet, and anything beyond the common options depends on how it was built. This page's examples ran on BusyBox 1.37.0.

### BusyBox notes
BusyBox `ps` prints a short list and accepts `-o` for columns. In the 1.37.0 check it also accepted `-e`, which it ignores, but it has no `-p`.

## Procps
### About procps-ng ps
This is ps from procps-ng, the package that supplies the process tools of most Linux distributions, and this page's checks ran the version in Alpine 3.24. It accepts the BSD style (`ps aux`) and the Unix style (`ps -ef`), and has long options such as `--pid`.

### Procps examples
Print the command name of your own shell with `-p` to select a process by number:

```sh
ps -p $$ -o comm= | grep -c .
```
