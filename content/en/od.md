---
schema_version: 1
id: od
title: od
summary: Dump the bytes of a file as octal, hexadecimal, decimal or characters.
aliases: [god]
tags: [files, binary, debugging]
implementations: [gnu, apple, busybox]
updated: 2026-12-12
popularity: 4
references:
  - https://www.gnu.org/software/coreutils/manual/html_node/od-invocation.html
  - https://man.freebsd.org/cgi/man.cgi?query=od&sektion=1
  - https://busybox.net/downloads/BusyBox.html
  - https://manpages.ubuntu.com/manpages/resolute/man1/gnuod.1.html
---
## Common
### Overview
`od` (octal dump) shows what is really in a file: every byte, in a form you choose. It is the tool to reach for when a file contains characters you cannot see, such as tabs, carriage returns or non-text data. Each output line starts with the position of its first byte, which you can hide with `-An`.

### Background
An `od` command appeared in Version 1 AT&T UNIX, according to the macOS manual, which also says it conforms to POSIX.1-2001. Today the name covers GNU od, the od that macOS ships, and the od applet in BusyBox. They agree on `-c`, `-t`, `-A` and `-An`; the exact column spacing differs, so the examples compare output with runs of spaces collapsed.

### Use case: How do I see the characters of some text one by one?
`-c` prints one character per column; `-An` hides the position column.

```sh
printf abc | od -An -c
```

### Use case: How do I see the bytes as hexadecimal?
`-t x1` prints one byte per number.

```sh
printf abc | od -An -tx1
```

### Use case: How do I see the bytes as decimal numbers?
`-t d1` prints each byte as a signed number.

```sh
printf abc | od -An -td1
```

### Use case: How do I see a newline in a file?
`-c` shows a newline as `\n`. Keep the position column and the first line.

```sh
printf 'A\n' | od -c | head -n 1
```

### Use case: How do I find a hidden tab in a line?
`-c` shows a tab as `\t`.

```sh
printf 'a\tb\n' | od -An -c
```

### Use case: How do I find a Windows line ending?
`-c` shows `\r` before `\n`.

```sh
printf 'a\r\n' | od -An -c
```

### Examples
Show a space as a character:

```sh
printf 'a b' | od -An -c
```

### Option: -c
Show each byte as a character, using escapes such as `\\n` and `\\t` for those that cannot be seen.

### Option: -t
Choose the type and size: `x1` is hexadecimal bytes, `d1` is decimal bytes, `c` is characters.

### Option: -An
Do not print the position column.

### Common mistakes
The spacing of `od` output is not the same on every system, so do not compare it character by character in a script; use `-An` and split on whitespace. Multi-byte formats such as `x2` depend on the byte order of the machine. `xxd` and `hexdump -C` show the same bytes next to their characters, and many people find them easier to read, but they are not on every system.

### Portability
Only `-c`, `-t x1`, `-t d1`, `-A` and `-An` are in the Common examples, with spaces collapsed in the comparison. The type `a` for named characters and the option `-v` for repeated lines also exist on all three, with small differences. The Common example was executed on GNU coreutils 9.11, macOS system tools (see the development guide for the exact check); BusyBox was not run for it. The use cases were executed on GNU coreutils and macOS system tools; BusyBox was not run for them.

## GNU
### About GNU od
GNU od is part of GNU coreutils, and this page's checks ran coreutils 9.11. It also has `-j` to skip bytes and `-N` to stop after some.

### GNU examples
Look at only the first two bytes with `-N`:

```sh
printf abc | od -An -tx1 -N 2
```

### Option: -N, --read-bytes
Read only this many bytes.

## Apple
### About macOS od
This is the od in the system folders of macOS. It follows the BSD implementation.

### Apple notes
macOS `od` has `-j` to skip bytes and `-N` to stop after some, like GNU.

## BusyBox
### About BusyBox od
BusyBox bundles od as an applet, and anything beyond the common options depends on how it was built. BusyBox was not run for the examples on this page.

### BusyBox notes
BusyBox `od` supports the options used in the Common examples. Others, and GNU long options, depend on the build.
