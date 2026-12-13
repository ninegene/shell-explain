---
schema_version: 1
id: head
title: head
summary: Print the first lines or bytes of files.
aliases: [ghead]
tags: [text, files, logs]
implementations: [gnu, apple, busybox]
updated: 2026-12-10
popularity: 1
references:
  - https://www.gnu.org/software/coreutils/manual/html_node/head-invocation.html
  - https://man.freebsd.org/cgi/man.cgi?query=head&sektion=1
  - https://busybox.net/downloads/BusyBox.html
  - https://manpages.ubuntu.com/manpages/resolute/man1/gnuhead.1.html
---
## Common
### Overview
`head` prints the beginning of each file you name, ten lines by default. Use it to peek at a large file or to keep the first results of a pipeline.

### Background
The `head` command appeared in PWB Unix, the Programmer's Workbench, according to the FreeBSD and macOS manuals. Today the name covers GNU head, the head that macOS ships, and the head applet in BusyBox. They agree on `-n` and `-c` with a positive count, and differ on negative counts and header options.

### Use case: How do I see the start of a file?
`head` prints the first ten lines, or the whole file when it is shorter.

```sh
head notes.txt
```

### Use case: How do I see the first few lines of a file?
`-n` sets how many lines to print.

```sh
head -n 2 notes.txt
```

### Use case: How do I see the first few bytes of a file?
`-c` counts bytes instead of lines.

```sh
head -c 5 notes.txt
```

### Use case: How do I see the header line of a CSV file?
The first line holds the column names.

```sh
head -n 1 data.csv
```

### Use case: How do I show lines 2 to 3 of a file?
Keep the first three lines, then the last two of those.

```sh
head -n 3 notes.txt | tail -n 2
```

### Use case: How do I keep only the first lines of a command's output?
`head` reads standard input when no file is named.

```sh
printf '1\n2\n3\n4\n' | head -n 2
```

### Use case: How do I find the smallest values in a list?
Sort numerically, then keep the first lines.

```sh
sort -n nums.txt | head -n 2
```

### Use case: How do I save the first lines of a file to a new file?
Redirect the output of `head`.

Warning: an existing `top.txt` is overwritten.

```sh
head -n 2 notes.txt > top.txt && cat top.txt
```

### Examples
Print the first line of several files; each is introduced by a header:

```sh short="Print the first line of several files, with headers"
head -n 1 app.log logs/server.log
```

### Option: -n
Print this many lines instead of ten. The count is the next argument, as in `-n 2`.

### Option: -c
Print this many bytes instead of lines. A multibyte character can be cut in half.

### Common mistakes
A count like `-n 2` is a number of lines, not a line number. When several files are given, `head` prints a `==> name <==` header for each; use `-q` where supported to hide it.

### Portability
Only `-n` and `-c` with a positive count are in the Common examples. The Common examples were executed on GNU coreutils 9.11, macOS system tools, and BusyBox 1.37.0 (see the development guide for the exact check). The use cases were executed on GNU coreutils and macOS system tools; BusyBox was not run for them. They use only options that GNU, macOS and BusyBox document.

## GNU
### About GNU head
GNU head is part of GNU coreutils, and this page's checks ran coreutils 9.11. It accepts a negative count such as `-n -2`, which means everything except the last two lines.

### GNU examples
Print everything except the last two lines. A negative count is a GNU extension:

```sh
head -n -2 notes.txt
```

## Apple
### About macOS head
This is the head in `/usr/bin` on macOS. It does not accept a negative count, so use `tail` or `sed` to drop trailing lines.

### Apple notes
macOS `head` is the BSD implementation. It does not accept a negative count such as `-n -2`; use `tail` or `sed` to drop trailing lines.

## BusyBox
### About BusyBox head
BusyBox bundles head as an applet that supports `-n` and `-c`. Other options depend on how it was built, and this page's examples ran on BusyBox 1.37.0.

### BusyBox notes
BusyBox `head` supports `-n` and `-c`; other options depend on the build. A negative count is not part of the common examples.
