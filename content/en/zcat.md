---
schema_version: 1
id: zcat
title: zcat
summary: Print the contents of compressed files to the screen.
aliases: [gzcat]
tags: [files, compression]
implementations: [gnu, apple, busybox]
updated: 2026-12-12
popularity: 3
references:
  - https://www.gnu.org/software/gzip/manual/gzip.html
  - https://man.freebsd.org/cgi/man.cgi?query=gzip&sektion=1
  - https://busybox.net/downloads/BusyBox.html
---
## Common
### Overview
`zcat` decompresses a compressed file and writes the result to standard output, leaving the file alone. It is `gzip -dc` under a shorter name, so you can read a `.gz` file, for example a log, without unpacking it on disk. The name goes back to the older `compress` tool, whose `.Z` files `zcat` first read, and that history is why implementations differ.

### Background
Today the name covers GNU zcat (part of gzip), the zcat that macOS ships (part of its gzip, with the name `gzcat` as an alias) and the zcat applet in BusyBox. They agree on reading a compressed file from standard input and writing it to standard output.

### Use case: How do I read a compressed file?
Redirect the file into `zcat`; this form works on every system.

```sh
zcat < f.gz
```

### Use case: How do I count the lines of a compressed file?
Pipe the text into `wc -l`.

```sh
zcat < f.gz | wc -l | tr -d ' '
```

### Use case: How do I see the first line of a compressed file?
`head` stops the reading early.

```sh
zcat < f.gz | head -n 1
```

### Use case: How do I search a compressed file?
Pipe the text into `grep`; `zgrep` does the same in one step.

```sh
zcat < f.gz | grep b
```

### Use case: How do I read a compressed file on every system?
`gunzip -c` names the file and works everywhere.

```sh
gunzip -c f.gz
```

### Examples
Read compressed data from a pipe:

```sh
printf data | gzip | zcat
```

### Common mistakes
On macOS, `zcat f.gz` fails with "can\'t stat: f.gz (f.gz.Z)", because that `zcat` looks for a `.Z` file by default; use `zcat < f.gz`, `gzcat f.gz` or `gunzip -c f.gz` instead. `zcat` reads gzip data, and on GNU also the old `.Z` format; it is not for `.zip`, `.bz2` or `.xz` files, which have their own tools. A file that is not compressed gives an error, not its own text.

### Portability
The use cases and the Common example use the standard-input form or `gunzip -c`. The file-name form `zcat f.gz` works on GNU and BusyBox but not on macOS. The Common example was executed on GNU gzip 1.14, macOS system tools (see the development guide for the exact check); BusyBox was not run for it. The use cases were executed on GNU gzip and macOS system tools; BusyBox was not run for them.

## GNU
### About GNU zcat
GNU zcat is part of GNU gzip, and this page's checks ran the gzip in the Linux guest and on the host.

### GNU examples
Name the file directly; GNU reads it:

```sh
printf data | gzip > f.gz && zcat f.gz
```

## Apple
### About macOS zcat
This is the zcat in `/usr/bin` on macOS, which is Apple's gzip under another name. `gzcat` is the same program for reading `.gz` files by name.

### Apple examples
Use `gzcat` to name the file on macOS:

```sh
printf data | gzip > f.gz && gzcat f.gz
```

### Apple notes
On macOS, name the file with `gzcat f.gz` or use standard input, as in `zcat < f.gz`.

## BusyBox
### About BusyBox zcat
BusyBox bundles zcat as an applet, and anything beyond the common options depends on how it was built. BusyBox was not run for the examples on this page.

### BusyBox notes
BusyBox `zcat` reads a gzip file, by name or from standard input.
