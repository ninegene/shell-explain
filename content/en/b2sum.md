---
schema_version: 1
id: b2sum
title: b2sum
summary: Compute or verify BLAKE2 checksums of files.
aliases: [gb2sum]
tags: [files, checksum, security]
implementations: [gnu]
updated: 2026-12-11
popularity: 4
references:
  - https://www.gnu.org/software/coreutils/manual/html_node/b2sum-invocation.html
  - https://manpages.ubuntu.com/manpages/resolute/man1/b2sum.1.html
---
## Common
### Overview
`b2sum` prints a BLAKE2b digest of a file or standard input, in the same layout as `sha256sum`: the digest in hexadecimal, then the file name. BLAKE2 is fast and is considered secure. With `-c` it checks files against a list made earlier.

### Background
`b2sum` is part of GNU coreutils; the GNU manual documents it as the BLAKE2 checksum tool. macOS does not ship it, and the BusyBox 1.37.0 build used for this page has no such applet, so this page has only a GNU view.

### Use case: How do I get the BLAKE2b digest of some text?
Use `printf`, not `echo`. Here only the first eight characters are shown.

```sh
printf abc | b2sum | cut -c1-8
```

### Use case: How do I get the digest of a file?
The file name follows the digest; `cut` keeps only the digest.

```sh
b2sum f.txt | cut -d' ' -f1 | cut -c1-8
```

### Use case: How do I save a digest and check it later?
`-c` reads the saved list.

Warning: an existing `SUMS` file is overwritten.

```sh
b2sum f.txt > SUMS && b2sum -c SUMS
```

### Use case: How do I use a shorter digest?
`-l` sets the length in bits.

```sh
printf abc | b2sum -l 256 | cut -c1-8
```

### Examples
Digest of empty input:

```sh
printf '' | b2sum | cut -c1-8
```

### Option: -c
Read digests and file names from a file, and check that each file still matches.

### Option: -l
Set the digest length in bits; the default is 512.

### Common mistakes
The digest length changes the digest, so a list made with `-l 256` must be checked with `-l 256` as well. A digest is only as trustworthy as the place it came from. Because `b2sum` is not on macOS or in BusyBox, a script that must run everywhere should use `sha256sum`.

### Portability
This page covers GNU only. The same digests can be made on macOS with other tools, such as `openssl dgst -blake2b512`, which is not covered here. The Common examples were executed on GNU coreutils 9.11 (see the development guide for the exact check). The use cases were executed on GNU coreutils.

## GNU
### About GNU b2sum
GNU b2sum is part of GNU coreutils, and this page's checks ran coreutils 9.11.
