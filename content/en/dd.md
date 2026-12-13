---
schema_version: 1
id: dd
title: dd
summary: Copy bytes from an input to an output, with control over block sizes and conversion.
aliases: [gdd]
tags: [files, binary, disks]
implementations: [gnu, apple, busybox]
updated: 2026-12-12
popularity: 3
references:
  - https://www.gnu.org/software/coreutils/manual/html_node/dd-invocation.html
  - https://man.freebsd.org/cgi/man.cgi?query=dd&sektion=1
  - https://busybox.net/downloads/BusyBox.html
  - https://manpages.ubuntu.com/manpages/resolute/man1/gnudd.1.html
---
## Common
### Overview
`dd` copies data from an input to an output in blocks you choose, and can skip bytes, stop after a number of blocks, and convert case or other things on the way. It is used to make exact copies of devices and to cut pieces out of a file. Its syntax is unusual: arguments are written as `name=value`, with no dashes. It prints a summary of what it copied on standard error.

### Background
A `dd` command appeared in Version 5 AT&T UNIX, according to the macOS manual, which also says it is expected to be a superset of POSIX.2. Today the name covers GNU dd, the dd that macOS ships, and the dd applet in BusyBox. They agree on `if=`, `of=`, `bs=`, `count=` and `skip=`.

### Use case: How do I copy the first bytes of some input?
`bs` is the block size and `count` the number of blocks. `2>/dev/null` hides the summary that `dd` prints.

```sh
printf abcdef | dd bs=3 count=1 2>/dev/null
```

### Use case: How do I skip some bytes and copy the next ones?
`skip` counts input blocks; here each block is one byte.

```sh
printf abcdef | dd bs=1 skip=2 count=3 2>/dev/null
```

### Use case: How do I copy one file to another with dd?
`if=` is the input file and `of=` the output file.

Warning: an existing `out.txt` is overwritten.

```sh
dd if=notes.txt of=out.txt 2>/dev/null && head -n 1 out.txt
```

### Use case: How do I copy with a larger block size?
Bigger blocks are faster for big files.

Warning: an existing `out.txt` is overwritten.

```sh
dd if=notes.txt of=out.txt bs=4096 2>/dev/null && head -n 1 out.txt
```

### Use case: How do I read only the first bytes of a file?
Without `of=` the data goes to standard output.

```sh
dd if=notes.txt bs=5 count=1 2>/dev/null
```

### Use case: How do I make a file of zeros of a given size?
`/dev/zero` gives endless zero bytes; `bs` times `count` is the size.

Warning: an existing `blank.bin` is overwritten.

```sh
dd if=/dev/zero of=blank.bin bs=1024 count=2 2>/dev/null && wc -c < blank.bin | tr -d ' '
```

### Examples
Copy one block of two bytes after skipping one:

```sh
printf abcdef | dd bs=2 skip=1 count=1 2>/dev/null
```

### Common mistakes
`dd` writes where you tell it, and `of=` can be a disk: mixing up `if=` and `of=` with a device can destroy data with no warning and no undo, so check both names twice and never run an `of=/dev/...` command you do not understand. The summary on standard error is not part of the copy, but it shows up on the screen unless you hide it. `dd` has no `-` options, so `dd --help` is the way to see what GNU supports.

### Portability
Only `if=`, `of=`, `bs=`, `count=` and `skip=` are in the Common examples. The conversions and the `status=` operand differ between implementations; the examples that use them are in the GNU and Apple sections. The Common example was executed on GNU coreutils 9.11, macOS system tools (see the development guide for the exact check); BusyBox was not run for it. The use cases were executed on GNU coreutils and macOS system tools; BusyBox was not run for them.

## GNU
### About GNU dd
GNU dd is part of GNU coreutils, and this page's checks ran coreutils 9.11. `status=none` hides the summary, and `status=progress` shows progress while it copies.

### GNU examples
Change the case of the copied text with `conv=ucase`, and hide the summary with `status=none`:

```sh
printf abc | dd conv=ucase status=none
```

### Operands: status and conv
`status=none` prints no summary, `status=noxfer` leaves out the rate line and `status=progress` shows a live count. `conv=ucase`, `conv=lcase` and `conv=sync` convert the data as it is copied.

## Apple
### About macOS dd
This is the dd in the system folders of macOS. It follows the BSD implementation.

### Apple examples
Change the case of the copied text with `conv=ucase`, and hide the summary with `status=none`:

```sh
printf abc | dd conv=ucase status=none
```

### Operands: conv
`conv=ucase`, `conv=lcase` and `conv=sync` convert the data as it is copied.

### Apple notes
macOS `dd` accepts `status=none` and `status=noxfer` on the release tested.

## BusyBox
### About BusyBox dd
BusyBox bundles dd as an applet, and anything beyond the common options depends on how it was built. BusyBox was not run for the examples on this page.

### BusyBox notes
BusyBox `dd` supports `if=`, `of=`, `bs=`, `count=` and `skip=`. The conversions and `status=` depend on the build.
