---
schema_version: 1
id: gzip
title: gzip
summary: Compress and decompress files with gzip.
aliases: [ggzip, gunzip]
tags: [files, compression]
implementations: [gnu, apple, busybox]
updated: 2026-12-09
popularity: 3
references:
  - https://www.gnu.org/software/gzip/manual/gzip.html
  - https://man.freebsd.org/cgi/man.cgi?query=gzip&sektion=1
  - https://busybox.net/downloads/BusyBox.html
  - https://manpages.ubuntu.com/manpages/resolute/man1/gzip.1.html
---
## Common
### Overview
`gzip` compresses each file you name and replaces it with a file ending in `.gz`. `-d` goes the other way. It compresses one file at a time; use `tar` to bundle several files first.

### Background
The macOS manual says `gzip` was originally written by Jean-loup Gailly, and that Matthew R. Green wrote a simple front end for NetBSD, later made mostly feature-compatible with the original GNU gzip. It also describes the macOS implementation as a port of the NetBSD gzip that first appeared in FreeBSD 7.0. Today the name covers GNU gzip, the Apple gzip that macOS ships, and the gzip applet in BusyBox. They agree on `-k`, `-d`, and `-c`, and differ on options such as `-r`, `-l`, and `--rsyncable`.

### Use case: How do I compress a file?
`gzip` replaces the file with a smaller one that ends in `.gz`.

Warning: the original file is deleted unless you add `-k` (see the next use case).

```sh
gzip app.log && ls
```

### Use case: How do I compress a file and keep the original?
`-k` keeps the input file next to the new `.gz` file.

```sh
gzip -k app.log && ls app.log*
```

### Use case: How do I compress a file as small as possible?
`-9` spends more time to make a smaller file; `-1` is the fastest. The file can be unpacked the same way either way.

```sh
gzip -9 -k app.log && ls app.log*
```

### Use case: How do I compress several files separately?
Each file gets its own `.gz` file. `gzip` does not bundle them: use `tar` for that.

Warning: each original is deleted, as with a single file.

```sh
gzip app.log notes.txt && ls *.gz
```

### Use case: How do I compress the output of another command?
With no file name, `gzip` reads standard input and writes standard output, so it fits at the end of a pipe.

```sh
grep ERROR app.log | gzip > errors.gz && gzip -dc errors.gz
```

### Use case: How do I decompress a .gz file?
`-d` restores the file and removes the `.gz` file. `gunzip` is the same command.

Warning: the `.gz` file is deleted unless you add `-k` (see the next use case).

```sh
gzip -d app.log.gz && ls app.log*
```

### Use case: How do I decompress a file and keep the .gz?
Add `-k` to the decompression so that both files stay.

```sh
gzip -dk app.log.gz && ls app.log*
```

### Use case: How do I read a compressed file without unpacking it?
`-dc` writes the uncompressed text to the screen and leaves the `.gz` file alone. `gunzip -c` does the same.

```sh
gzip -dc app.log.gz
```

### Use case: How do I check that a .gz file is not damaged?
`-t` reads the whole file and says nothing when it is fine. The exit status tells the result.

```sh
gzip -t app.log.gz && echo ok
```

### Use case: How do I replace an existing .gz file?
`gzip` refuses to overwrite a `.gz` file that is already there. `-f` forces it.

Warning: the old `app.log.gz` is overwritten and the original `app.log` is deleted.

```sh
gzip -f app.log && ls app.log*
```

### Examples
Compress into a chosen file, leaving the input alone, by writing to standard output:

```sh short="Compress to a chosen file, keeping the input"
gzip -c app.log > copy.log.gz && ls *.gz
```

Decompress to standard output with `gunzip -c`, the spelling that `gunzip` answers for on this page; the compressed file is left in place:

```sh short="Decompress to standard output (gunzip -c)"
printf data | gzip > f.gz && gunzip -c f.gz
```

### Option: -k
Keep the input file instead of deleting it after compressing or decompressing.

### Option: -d
Decompress. `gunzip` is the same as `gzip -d`.

### Option: -c
Write to standard output and leave the input file unchanged.

### Common mistakes
`gzip file` deletes `file` unless you pass `-k` or `-c`, so a failed copy is easy to miss. It refuses to overwrite an existing `.gz` file without `-f`. Compression levels and the stored file name differ between versions, so compare contents, not archive bytes.

### Portability
The Common examples use `-k`, `-d` and `-c`. The `-r` option for recursive compression, `-l` listing and `--rsyncable` differ or are missing between implementations. The Common examples were executed on GNU gzip, macOS system tools, and BusyBox 1.37.0 (see the development guide for the exact check). The use cases were executed on GNU gzip 1.14 and Apple gzip 479; BusyBox was not run for them. They use only options that the GNU and the macOS manuals document; `-l` (list sizes) is left out because BusyBox builds may not have it.

## GNU
### About GNU gzip
GNU gzip is the GNU Project's gzip, and this page's checks ran GNU gzip 1.14 on macOS (Homebrew) and the Alpine GNU gzip. It accepts `-S` to choose the suffix.

### GNU examples
Compress with a different suffix. GNU accepts `-S`, and BusyBox builds may not:

```sh
gzip -k -S .z app.log && ls app.log*
```

## Apple
### About macOS gzip
This is the gzip in `/usr/bin` on macOS, and it reports itself as Apple gzip 479. Its version output differs from GNU's, so do not rely on parsing `--version`.

### Apple notes
macOS ships Apple's own `gzip` (`Apple gzip 479`), which accepts the options in the common examples. Version output differs from GNU, so do not rely on parsing `--version`.

## BusyBox
### About BusyBox gzip
BusyBox bundles gzip as an applet, and anything beyond the common options depends on how it was built. This page's examples ran on BusyBox 1.37.0.

### BusyBox notes
BusyBox `gzip` supports `-k`, `-d` and `-c` in recent builds; `-r` and other GNU options are not part of the common examples.
