---
schema_version: 1
id: sha256sum
title: sha256sum
summary: Compute or verify SHA-256 checksums of files.
aliases: [gsha256sum]
tags: [files, checksum, security]
implementations: [gnu, apple, busybox]
updated: 2026-12-12
popularity: 3
references:
  - https://www.gnu.org/software/coreutils/manual/html_node/sha2-utilities.html
  - https://man.freebsd.org/cgi/man.cgi?query=sha256sum&sektion=1
  - https://busybox.net/downloads/BusyBox.html
  - https://manpages.ubuntu.com/manpages/resolute/man1/sha256sum.1.html
---
## Common
### Overview
`sha256sum` reads a file, or standard input, and prints a 256-bit digest of its contents as hexadecimal, followed by the file name. Two files with the same digest are, for practical purposes, identical; a single changed byte changes the digest completely. With `-c` it reads a list of digests made earlier and checks each file against it. It is the usual choice for checking downloads and for fingerprints, and is part of the SHA-2 family.

### Background
The macOS manual for its checksum tools says the `-sum` forms, including `sha256sum`, have command-line options and an output format that match those of the similarly named GNU utilities, which is why the three implementations here are interchangeable for the common uses. Today the name covers GNU sha256sum, the one macOS ships, and the applet in BusyBox.

### Use case: How do I get the digest of some text?
Use `printf`, not `echo`, because `echo` adds a newline that changes the digest.

```sh
printf abc | sha256sum
```

### Use case: How do I get only the first characters of a digest?
Cut the line with `cut`.

```sh
printf abc | sha256sum | cut -c1-8
```

### Use case: How do I get the digest of a file?
The file name follows the digest.

```sh
sha256sum f.txt
```

### Use case: How do I get the digest without the file name?
Keep the first field.

```sh
sha256sum f.txt | cut -d' ' -f1
```

### Use case: How do I save digests and check them later?
`-c` reads the saved list and reports `OK` for each file that still matches.

Warning: an existing `SUMS` file is overwritten.

```sh
sha256sum f.txt > SUMS && sha256sum -c SUMS
```

### Use case: How do I detect that a file has changed?
`-c` prints `FAILED` and exits with a non-zero status, so the `echo` runs.

Warning: an existing `SUMS` file is overwritten, and the demonstration appends to `f.txt`.

```sh
sha256sum f.txt > SUMS && printf x >> f.txt && sha256sum -c SUMS 2> /dev/null || echo changed
```

### Use case: How do I tell whether two files have the same content?
Compare their digests, reading each file on standard input.

```sh
test "$(sha256sum < a.txt)" = "$(sha256sum < b.txt)" && echo same
```

### Examples
Digest of empty input:

```sh
printf '' | sha256sum | cut -c1-8
```

### Option: -c
Read digests and file names from a file, and check that each file still matches.

### Common mistakes
Hashing `echo text` and `printf text` gives different digests, because `echo` adds a newline; make sure you hash what you mean to. A digest proves a file is unchanged only if the digest itself came from a source you trust, for example over a different channel than the file. The text mode and binary mode markers (`-t` and `-b`) make no difference on Linux and macOS. Checking with `-c` needs the file names in the list to be reachable from where you run it.

### Portability
Only the plain form and `-c` are in the Common examples; the output line `digest  file` (two spaces) is the same on all the implementations here. GNU adds `--tag`, `--quiet` and `--ignore-missing`, which are also in the macOS tools, and `--zero`. The Common example was executed on GNU coreutils 9.11, macOS system tools (see the development guide for the exact check); BusyBox was not run for it. The use cases were executed on GNU coreutils and macOS system tools; BusyBox was not run for them.

## GNU
### About GNU sha256sum
GNU sha256sum is part of GNU coreutils, and this page's checks ran coreutils 9.11.

### Option: --tag
Print BSD-style lines such as `SHA256 (file) = digest` instead of the default.

### Option: --quiet
With `-c`, do not print `OK` for files that match.

## Apple
### About macOS sha256sum
This is the sha256sum that macOS ships, in `/sbin`. Its options and output format are written to match GNU's.

### Apple notes
On macOS the same digests are also available through `shasum -a` and the BSD-style `md5` and `sha256` commands, which print lines like `SHA256 (file) = digest`; they are not covered on this page.

## BusyBox
### About BusyBox sha256sum
BusyBox bundles sha256sum as an applet, and anything beyond the common options depends on how it was built. BusyBox was not run for the examples on this page.

### BusyBox notes
BusyBox `sha256sum` supports printing digests and `-c`. GNU long options depend on the build.
