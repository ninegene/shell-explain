---
schema_version: 1
id: expand
title: expand
summary: Convert tabs to spaces.
aliases: [gexpand]
tags: [text, formatting]
implementations: [gnu, apple, busybox]
updated: 2026-12-12
popularity: 4
references:
  - https://www.gnu.org/software/coreutils/manual/html_node/expand-invocation.html
  - https://man.freebsd.org/cgi/man.cgi?query=expand&sektion=1
  - https://busybox.net/downloads/BusyBox.html
  - https://manpages.ubuntu.com/manpages/resolute/man1/gnuexpand.1.html
---
## Common
### Overview
`expand` replaces each tab character with enough spaces to reach the next tab stop, which is every 8 columns by default. Use it when text with tabs must look the same everywhere, for example in a plain-text report or when pasting into a program that treats tabs strangely. The reverse is `unexpand`.

### Background
The `expand` utility first appeared in 1BSD, according to the macOS manual, which also says `expand` and `unexpand` conform to POSIX.1-2001. Today the name covers GNU expand, the expand that macOS ships, and the expand applet in BusyBox. They agree on `-t` for the tab width.

### Use case: How do I turn tabs into spaces?
`expand` uses tab stops every 8 columns.

```sh
printf 'a\tb\n' | expand
```

### Use case: How do I use a different tab width?
`-t` sets the tab stops.

```sh
printf 'a\tb\n' | expand -t 4
```

### Use case: How do I convert the tabs in a file?
Redirect the output to a new file.

Warning: an existing `spaces.txt` is overwritten.

```sh
expand tabs.txt > spaces.txt && cat spaces.txt
```

### Use case: How do I check whether a file contains tabs?
`grep -q` succeeds when a line has a tab, which `printf` writes for `grep`.

```sh
grep -q "$(printf '\t')" tabs.txt && echo has tabs
```

### Examples
Use a tab stop every 2 columns:

```sh
printf 'a\tb\n' | expand -t 2
```

### Option: -t
Set the distance between tab stops, in columns, as in `-t 4`.

### Common mistakes
A tab moves to the next tab stop, not a fixed number of spaces, so `a<TAB>b` and `abcdefg<TAB>b` produce different amounts of space. `expand` reads a file and writes to standard output; it does not change the file in place. In a Makefile a tab is required, so never run `expand` on one.

### Portability
Only `-t` with one number is in the Common examples. GNU also accepts a list of stops and `-i` to change only leading tabs, which is not in every implementation. The Common example was executed on GNU coreutils 9.11, macOS system tools (see the development guide for the exact check); BusyBox was not run for it. The use cases were executed on GNU coreutils and macOS system tools; BusyBox was not run for them.

## GNU
### About GNU expand
GNU expand is part of GNU coreutils, and this page's checks ran coreutils 9.11.

### GNU examples
Change only the tabs at the start of each line with `-i`, leaving later tabs alone:

```sh
printf '\ta\tb\n' | expand -i -t 4 | od -c | grep -c '\\t'
```

### Option: -i, --initial
Convert only the tabs at the start of a line.

## Apple
### About macOS expand
This is the expand in the system folders of macOS. It follows the BSD implementation.

### Apple notes
macOS `expand` has `-t`. It does not have GNU's `-i`.

## BusyBox
### About BusyBox expand
BusyBox bundles expand as an applet, and anything beyond the common options depends on how it was built. BusyBox was not run for the examples on this page.

### BusyBox notes
BusyBox `expand` supports `-t`. `-i` and the list form of `-t` depend on the build.
