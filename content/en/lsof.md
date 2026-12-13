---
schema_version: 1
id: lsof
title: lsof
summary: List the open files of processes, including network connections.
aliases: []
tags: [process, system, network]
implementations: [upstream]
updated: 2026-12-08
popularity: 3
references:
  - https://man7.org/linux/man-pages/man8/lsof.8.html
  - https://manpages.ubuntu.com/manpages/resolute/man8/lsof.8.html
---
## Common
### Overview
`lsof` (list open files) shows which files each process has open. On Unix almost everything is a file: regular files, folders, pipes and network sockets, so `lsof` answers questions such as "which program is using this port?" and "who has this file open?". Without options it lists everything, which is long; most uses give it `-p` for a process, `-i` for network connections or a file name.

### Background
`lsof` is an open-source tool of the lsof project. The macOS build is lsof 4.91 with changes by Apple, and most Linux distributions offer the upstream version as a package. The tool tested here is the system lsof of macOS.

### Use case: How do I list the open files of a process?
`-p` selects a process by number; `$$` is the current shell. The first column is the command name.

```sh
lsof -p $$
```

### Use case: How do I get only the process number?
`-t` prints terse output, just the numbers, which is useful as input for `kill`.

```sh
lsof -t -p $$
```

### Use case: How do I find the process that listens on a port?
`-i :8080` lists the processes that use that port. You need the right to see other users' processes for a full answer. Reviewed only.

```sh
lsof -i :8080
```

### Use case: How do I see which processes have a file open?
Name the file after `lsof`. Reviewed only, because it depends on what is running.

```sh
lsof /var/log/system.log
```

### Use case: How do I list every listening network port?
`-i` selects network files, `-P` keeps port numbers and `-n` skips name lookups, so it is fast. Reviewed only.

```sh
lsof -i -P -n | grep LISTEN
```

### Use case: How do I list the open files below a folder?
`+D` searches a folder tree, which can take a while on a big one. Reviewed only.

```sh
lsof +D /var/log
```

### Use case: How do I list the files that one user has open?
`-u` selects a user. Reviewed only.

```sh
lsof -u alice
```

### Examples
Ask for the current folder of a process in a form that is easy to read, with `-F n` (the name field):

```sh
lsof -a -p $$ -d cwd -Fn | tail -n 1 | cut -c1-2
```

### Option: -p
Only this process number.

### Option: -i
Only network connections, as in `-i :80` or `-i TCP`.

### Option: -t
Print only process numbers.

### Option: -a
Combine the selection options with "and".

### Option: -F
Print in a field format for programs.

### Option: -n
Do not look up host names.

### Option: -P
Do not look up port names.

### Common mistakes
Without administrator rights you see only your own processes, so a port held by another user can look free. `lsof -i` can take a while because it looks up host names; add `-n -P` to skip the lookups. The output is for people: for scripts use `-F` (field output) or `-t`. A file that was deleted but is still open shows with a link count of 0 and still takes disk space. Each option you add narrows the list by "or" unless you add `-a`, which makes them "and".

### Portability
The options above work in the macOS and Linux versions of lsof, and the columns and the file types differ a little. The examples that read your own shell were executed on lsof 4.91 (the macOS build); the others depend on what is running and are reviewed only. The Common examples were executed on lsof 4.91 (macOS build) (see the development guide for the exact check). The use cases that read your own shell ran on lsof 4.91 (the macOS build). The ones that depend on what is running, or that search a folder tree, are reviewed only.

## Upstream
### About upstream lsof
This is the upstream `lsof` tool. The macOS build is Apple's version of lsof; on Linux it comes from the lsof package.
