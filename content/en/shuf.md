---
schema_version: 1
id: shuf
title: shuf
summary: Shuffle lines into a random order, or pick random lines.
aliases: [gshuf]
tags: [text, random]
implementations: [gnu, busybox]
updated: 2026-12-12
popularity: 3
references:
  - https://www.gnu.org/software/coreutils/manual/html_node/shuf-invocation.html
  - https://busybox.net/downloads/BusyBox.html
  - https://manpages.ubuntu.com/manpages/resolute/man1/gnushuf.1.html
---
## Common
### Overview
`shuf` reads lines and prints them in a random order. With `-n` it prints only some of them, so it can pick a random line from a list. With `-e` it shuffles the words you give on the command line instead of reading input. Because the order is random, the examples sort the output or count lines.

### Background
`shuf` is part of GNU coreutils and is also an applet in BusyBox. macOS does not ship it. They agree on shuffling lines, on `-n` and on `-e`.

### Use case: How do I shuffle the lines of a file or a command?
`shuf` prints the lines in random order. Sorting the result here shows that none was lost.

```sh
seq 5 | shuf | sort -n | paste -sd, -
```

### Use case: How do I shuffle a list of words?
`-e` treats the arguments as the lines.

```sh
shuf -e a b c | sort | paste -sd, -
```

### Use case: How do I pick a few random lines from a file?
`-n` limits the output. Here `grep -c` counts the lines picked.

```sh
shuf -n 3 n6.txt | grep -c .
```

### Use case: How do I pick a random number in a range?
`-i` shuffles a range of integers; with `-n 1` you get one.

```sh
shuf -i 1-6 -n 1 | grep -c .
```

### Examples
Shuffle the range 1 to 3:

```sh
shuf -i 1-3 | sort -n | paste -sd, -
```

### Common mistakes
`shuf` is not a source of security-grade randomness; use a proper tool for keys. Without `-n`, every line is read into memory. Run twice, it gives different results, so a test that compares output needs `sort` or a count. `-n` larger than the number of lines just prints all of them.

### Portability
This page has no Apple view: macOS has no `shuf`. Common substitutes there are `sort -R` (which groups equal lines together) and `jot -r`. The Common example was executed on GNU coreutils 9.11 (see the development guide for the exact check); BusyBox was not run for it. The use cases were executed on GNU coreutils; BusyBox was not run for them.

## GNU
### About GNU shuf
GNU shuf is part of GNU coreutils, and this page's checks ran coreutils 9.11. It can draw with repeats and from a numeric range.

### GNU examples
Shuffle a numeric range, without a file, with `-i`:

```sh
shuf -i 1-5 | sort -n | paste -sd, -
```

Allow the same item to be picked more than once with `-r`:

```sh
shuf -r -n 5 -e x | paste -sd, -
```

### Option: -i, --input-range
Use the numbers in a range such as `1-5` as the lines.

### Option: -r, --repeat
Pick with replacement, so lines can repeat.

## BusyBox
### About BusyBox shuf
BusyBox bundles shuf as an applet, and anything beyond the common options depends on how it was built. BusyBox was not run for the examples on this page.

### BusyBox notes
BusyBox `shuf` supports the options used in the Common examples. Others, and GNU long options, depend on the build.
