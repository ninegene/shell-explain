---
schema_version: 1
id: split
title: split
summary: Cut a file into pieces.
aliases: [gsplit]
tags: [files, text]
implementations: [gnu, apple, busybox]
updated: 2026-12-12
popularity: 3
references:
  - https://www.gnu.org/software/coreutils/manual/html_node/split-invocation.html
  - https://man.freebsd.org/cgi/man.cgi?query=split&sektion=1
  - https://busybox.net/downloads/BusyBox.html
  - https://manpages.ubuntu.com/manpages/resolute/man1/gnusplit.1.html
---
## Common
### Overview
`split` cuts a file into smaller files, by number of lines (`-l`) or by size (`-b`). The pieces are named with a prefix you choose and a suffix that counts up: `part_aa`, `part_ab`, and so on. To put them back together, `cat part_*` joins them in order.

### Background
A `split` command appeared in Version 3 AT&T UNIX, according to the macOS manual, which also says it conforms to POSIX.1-2001. Today the name covers GNU split, the split that macOS ships, and the split applet in BusyBox. They agree on `-l`, `-b`, the prefix argument and the `aa` suffixes.

### Use case: How do I split a file into pieces of a few lines?
`-l` sets the lines per piece; `part_` is the prefix of the new files.

Warning: existing files named `part_aa`, `part_ab` and so on are overwritten.

```sh
split -l 2 n6.txt part_ && ls part_*
```

### Use case: How do I read one piece of a split file?
The pieces are named in order: `part_aa`, `part_ab`, and so on.

```sh
cat part_aa
```

### Use case: How do I join the pieces back together?
The names sort in order, so a glob gives the right order.

```sh
cat part_* | paste -sd, -
```

### Use case: How do I split a file by size?
`-b` sets the bytes per piece, and `-` reads standard input.

Warning: existing files named `chunk_aa`, `chunk_ab` and so on are overwritten.

```sh
printf abcdefgh | split -b 4 - chunk_ && cat chunk_aa
```

### Examples
Split into pieces of three lines and read the second one:

```sh
split -l 3 n6.txt half_ && cat half_ab
```

### Option: -l
Put this many lines in each piece.

### Option: -b
Put this many bytes in each piece.

### Common mistakes
If you leave out the prefix, the pieces are named `xaa`, `xab` and so on, in the current folder, which is easy to miss. `split` never changes the original file. The suffix has two letters by default, so a file that needs more than 676 pieces needs a longer suffix (`-a` in GNU) or it stops with an error.

### Portability
Only `-l`, `-b` and a prefix are in the Common examples. `-d` for numeric suffixes works on GNU and macOS but was rejected by BusyBox 1.37.0. GNU adds `--filter` and `--additional-suffix`, which macOS does not have. The Common example was executed on GNU coreutils 9.11, macOS system tools (see the development guide for the exact check); BusyBox was not run for it. The use cases were executed on GNU coreutils and macOS system tools; BusyBox was not run for them.

## GNU
### About GNU split
GNU split is part of GNU coreutils, and this page's checks ran coreutils 9.11. `-n` splits into a given number of pieces, and `--additional-suffix` adds an extension; macOS has `-n` too.

### GNU examples
Use numbers instead of letters in the names with `-d`:

```sh
seq 6 > n6.txt && split -d -l 2 n6.txt p_ && ls p_*
```

Split into exactly three pieces with `-n`:

```sh
seq 6 > n6.txt && split -n 3 n6.txt part_ && ls part_* | grep -c .
```

### Option: -d
Use numeric suffixes `00`, `01` instead of `aa`, `ab`.

### Option: -n, --number
Split into this many pieces of about equal size.

## Apple
### About macOS split
This is the split in the system folders of macOS. It follows the BSD implementation.

### Apple examples
Use numbers instead of letters in the names with `-d`:

```sh
seq 6 > n6.txt && split -d -l 2 n6.txt p_ && ls p_*
```

### Option: -d
Use numeric suffixes `00`, `01` instead of `aa`, `ab`.

### Apple notes
macOS `split` has `-l`, `-b`, `-d`, `-a` and `-n`, with the same meaning as in GNU.

## BusyBox
### About BusyBox split
BusyBox bundles split as an applet, and anything beyond the common options depends on how it was built. BusyBox was not run for the examples on this page.

### BusyBox notes
BusyBox `split` supports `-l`, `-b` and a prefix. In the 1.37.0 check it rejected `-d`, so numeric suffixes are not available; other options depend on the build.
