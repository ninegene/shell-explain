---
schema_version: 1
id: wc
title: wc
summary: Count lines, words, and bytes.
aliases: [gwc]
tags: [text, files, count]
implementations: [gnu, apple, busybox]
updated: 2026-12-10
popularity: 2
references:
  - https://www.gnu.org/software/coreutils/manual/html_node/wc-invocation.html
  - https://man.freebsd.org/cgi/man.cgi?query=wc&sektion=1
  - https://busybox.net/downloads/BusyBox.html
  - https://manpages.ubuntu.com/manpages/resolute/man1/gnuwc.1.html
---
## Common
### Overview
`wc` counts the lines, words, and bytes in each file, or in standard input. A line is counted at each newline, so a last line without a trailing newline is not counted.

### Background
`wc` counts lines, words, and bytes. A `wc` command appeared in Version 1 Unix, according to the FreeBSD and macOS manuals. Today the name covers GNU wc, the wc that macOS ships, and the wc applet in BusyBox. They agree on `-l`, `-w`, and `-c`, and differ on output padding and extra options such as `-L`.

### Use case: How do I count the lines, words and bytes of a file?
With no option `wc` prints all three, then the file name.

```sh
wc notes.txt
```

### Use case: How do I count the lines of a file?
`-l` prints only the number of lines.

```sh
wc -l notes.txt
```

### Use case: How do I count the lines of a command's output?
Without a file name `wc` reads standard input and prints no name.

```sh
cat notes.txt | wc -l
```

### Use case: How do I count the lines of several files?
`wc` prints one row per file and a total.

```sh
wc -l app.log logs/server.log
```

### Use case: How do I count the files in a folder?
Count the lines that `ls` prints. `tr` removes the padding some `wc` builds add.

```sh
ls | wc -l | tr -d ' '
```

### Use case: How do I count how many .log files there are?
`find` prints one name per file, so counting lines counts files.

```sh
find . -name '*.log' | wc -l | tr -d ' '
```

### Examples
Count words only:

```sh
wc -w notes.txt
```

Count bytes only:

```sh
wc -c notes.txt
```

### Option: -l
Count newline characters, which is the number of lines.

### Option: -w
Count words, meaning runs of characters separated by whitespace.

### Option: -c
Count bytes. For characters in a multibyte encoding use `-m` where it is supported.

### Common mistakes
The column padding of the output differs between implementations, so do not compare it as text; split on whitespace instead. Counting a file by name prints the name, while counting standard input does not, which matters when you capture the number in a script.

### Portability
`-l`, `-w`, and `-c` are in the Common examples. The Common examples were executed on GNU coreutils 9.11, macOS system tools, and BusyBox 1.37.0 (see the development guide for the exact check). Output padding and the default `-m` behavior differ. The use cases were executed on GNU coreutils and macOS system tools; BusyBox was not run for them. They use only options that GNU, macOS and BusyBox document.

## GNU
### About GNU wc
GNU wc is part of GNU coreutils, and this page's checks ran coreutils 9.11. It adds options such as `-L`, which prints the longest line length.

### GNU examples
Print the length of the longest line. `-L` is a GNU option:

```sh
wc -L notes.txt
```

## Apple
### About macOS wc
This is the wc in `/usr/bin` on macOS. It pads each count to a fixed width, so `wc -l` output has leading spaces.

### Apple notes
macOS `wc` is the BSD implementation. It pads each count to a fixed width, so `wc -l` output has leading spaces.

## BusyBox
### About BusyBox wc
BusyBox bundles wc as an applet, and anything beyond the common options depends on how it was built. This page's examples ran on BusyBox 1.37.0.

### BusyBox notes
BusyBox `wc` supports `-l`, `-w`, and `-c`; other options depend on the build.
