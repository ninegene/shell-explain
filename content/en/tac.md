---
schema_version: 1
id: tac
title: tac
summary: Print the lines of a file in reverse order.
aliases: [gtac]
tags: [text, files]
implementations: [gnu, busybox]
updated: 2026-12-12
popularity: 3
references:
  - https://www.gnu.org/software/coreutils/manual/html_node/tac-invocation.html
  - https://busybox.net/downloads/BusyBox.html
  - https://manpages.ubuntu.com/manpages/resolute/man1/gnutac.1.html
---
## Common
### Overview
`tac` is `cat` spelled backwards, and it prints a file from the last line to the first. It is handy for reading a log newest-first, or for processing lines in reverse. macOS does not ship `tac`; there, `tail -r` does the same.

### Background
`tac` is part of GNU coreutils and is also an applet in BusyBox. macOS does not ship it, and uses `tail -r` for the same job. The name is `cat` reversed, and the two agree on reversing lines.

### Use case: How do I print a file with the last line first?
`tac` is `cat` backwards.

```sh
tac notes.txt
```

### Use case: How do I see the last lines first, but only a few?
Pipe the reversed lines into `head`.

```sh
tac notes.txt | head -n 2
```

### Use case: How do I reverse the output of another command?
`tac` reads standard input when no file is named.

```sh
printf 'a\nb\nc\n' | tac
```

### Use case: How do I number the lines from the end of a file?
Reverse before `nl`, so the last line gets number 1.

```sh
tac notes.txt | nl | head -n 1
```

### Use case: How do I find the last matching line of a file?
Reverse the matches, then keep the first.

```sh
grep -i error app.log | tac | head -n 1
```

### Examples
Reverse the lines of a log:

```sh
tac app.log
```

### Common mistakes
`tac` reverses lines, not the characters inside them; use `rev` for that. It needs the whole input before it can print, so it does not work on endless input such as `tail -f`. A file whose last line has no newline ends up with its first and second lines run together unless you add one.

### Portability
This page has no Apple view: macOS has no `tac`, and `tail -r file` is its equivalent, which GNU `tail` does not have. The Common example was executed on GNU coreutils 9.11 (see the development guide for the exact check); BusyBox was not run for it. The use cases were executed on GNU coreutils; BusyBox was not run for them.

## GNU
### About GNU tac
GNU tac is part of GNU coreutils, and this page's checks ran coreutils 9.11. `-s` changes the separator that ends a record, and `-r` treats it as a regular expression.

### Option: -s, --separator
Use this string instead of a newline as the end of each record.

## BusyBox
### About BusyBox tac
BusyBox bundles tac as an applet, and anything beyond the common options depends on how it was built. BusyBox was not run for the examples on this page.

### BusyBox notes
BusyBox `tac` supports the options used in the Common examples. Others, and GNU long options, depend on the build.
