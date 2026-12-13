---
schema_version: 1
id: tail
title: tail
summary: Print the last lines or bytes of files, or follow a growing file.
aliases: [gtail]
tags: [text, files, logs]
implementations: [gnu, apple, busybox]
updated: 2026-12-10
popularity: 1
references:
  - https://www.gnu.org/software/coreutils/manual/html_node/tail-invocation.html
  - https://man.freebsd.org/cgi/man.cgi?query=tail&sektion=1
  - https://busybox.net/downloads/BusyBox.html
  - https://manpages.ubuntu.com/manpages/resolute/man1/gnutail.1.html
---
## Common
### Overview
`tail` prints the end of each file you name, ten lines by default. It is the usual tool for reading the newest log lines, and with `-f` it keeps watching a file as it grows.

### Background
A `tail` command appeared in PWB Unix, the Programmer's Workbench, according to the FreeBSD and macOS manuals. Today the name covers GNU tail, the tail that macOS ships, and the tail applet in BusyBox. They agree on `-n`, `-c`, and `-f`, and differ on long options and on `-F`.

### Use case: How do I see the end of a file?
`tail` prints the last ten lines, or the whole file when it is shorter.

```sh
tail notes.txt
```

### Use case: How do I see the last few lines of a file?
`-n` sets how many lines to print.

```sh
tail -n 2 notes.txt
```

### Use case: How do I print a file from a given line onward?
`-n +3` starts at line 3.

```sh
tail -n +3 notes.txt
```

### Use case: How do I skip the header line of a CSV file?
`-n +2` starts at line 2, after the header.

```sh
tail -n +2 data.csv
```

### Use case: How do I see the last few bytes of a file?
`-c` counts bytes instead of lines.

```sh
tail -c 6 notes.txt
```

### Use case: How do I find the largest value in a list?
Sort numerically, then keep the last line.

```sh
sort -n nums.txt | tail -n 1
```

### Use case: How do I watch a log as new lines arrive?
`-f` keeps the file open and prints what is added. Press Ctrl+C to stop.

```sh
tail -f app.log
```

### Use case: How do I watch a log and show only the errors?
Pipe `tail -f` into `grep`. Add `--line-buffered` to `grep` where it is supported if output arrives late.

```sh
tail -f app.log | grep ERROR
```

### Examples
Print the last line of several files; each is introduced by a header:

```sh short="Print the last line of several files, with headers"
tail -n 1 app.log logs/server.log
```

### Option: -n
Print this many lines. `-n +3` instead starts at line 3 and prints the rest.

### Option: -c
Print this many bytes from the end.

### Option: -f
Keep the file open and print new data as it is appended. It never exits on its own; stop it with Ctrl+C. It follows the open file, so a log that is rotated to a new file may need `-F` where available.

### Common mistakes
`-n 3` means the last three lines, but `-n +3` means start at line 3, a different thing. `tail -f` blocks, so do not use it where a script must continue. Do not use `tail` on a file that is also being rewritten from the start if you need a consistent snapshot.

### Portability
`-n`, `-c`, and `-f` are in the Common examples. The Common examples were executed on GNU coreutils 9.11, macOS system tools, and BusyBox 1.37.0 (see the development guide for the exact check). The `-f` example is reviewed but not executed here because it never ends. The use cases were executed on GNU coreutils and macOS system tools; BusyBox was not run for them. They use only options that GNU, macOS and BusyBox document. The two `-f` use cases are reviewed only because they never end.

## GNU
### About GNU tail
GNU tail is part of GNU coreutils, and this page's checks ran coreutils 9.11. It adds long options such as `--follow` and `--lines`.

### GNU notes
GNU `tail` adds long options such as `--follow` and `--lines`. Confirm other builds support an option before relying on it.

## Apple
### About macOS tail
This is the tail in `/usr/bin` on macOS. It supports `-F`, but some GNU long options such as `--follow` are not available.

### Apple notes
macOS `tail` is the BSD implementation. `-F` is supported; some GNU long options such as `--follow` are not.

## BusyBox
### About BusyBox tail
BusyBox bundles tail as an applet that supports `-n`, `-c`, and `-f`. Other features such as `-F` depend on how it was built, and this page's examples ran on BusyBox 1.37.0.

### BusyBox notes
BusyBox `tail` supports `-n`, `-c`, and `-f`; `-F` and other features depend on the build configuration.
