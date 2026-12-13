---
schema_version: 1
id: sort
title: sort
summary: Sort lines of text.
aliases: [gsort]
tags: [text, files, sorting]
implementations: [gnu, apple, busybox]
updated: 2026-12-08
popularity: 2
references:
  - https://www.gnu.org/software/coreutils/manual/html_node/sort-invocation.html
  - https://man.freebsd.org/cgi/man.cgi?query=sort&sektion=1
  - https://busybox.net/downloads/BusyBox.html
  - https://manpages.ubuntu.com/manpages/resolute/man1/gnusort.1.html
---
## Common
### Overview
`sort` reads lines from files or standard input and prints them in order. By default it compares text using the current locale, so punctuation, case, and numbers sort as text.

### Background
A `sort` command first appeared in Version 1 Unix, according to the FreeBSD and macOS manuals. Today the name covers GNU sort, the sort that macOS ships, and the sort applet in BusyBox. They agree on `-r`, `-n`, `-u`, `-t`, and `-k`, and differ on options such as `-h` and `-V`.

### Use case: How do I sort the lines of a file?
`sort` prints the lines in alphabetical order and leaves the file as it is.

```sh
sort fruit.txt
```

### Use case: How do I sort in reverse order?
`-r` reverses the order.

```sh
sort -r fruit.txt
```

### Use case: How do I sort numbers by value?
`-n` compares numbers by value; without it `10` sorts before `9`, because text sorts character by character.

```sh
sort -n nums.txt
```

### Use case: How do I sort and drop duplicate lines?
`-u` keeps one copy of each line.

```sh
sort -u fruit.txt
```

### Use case: How do I sort a CSV file by one column?
`-t,` sets the separator and `-k2,2n` sorts on field 2 as a number. The header sorts first because it has no number.

```sh
sort -t, -k2,2n data.csv
```

### Use case: How do I find the smallest number?
Sort numerically and keep the first line.

```sh
sort -n nums.txt | head -n 1
```

### Use case: How do I list the three largest numbers?
Sort in reverse numeric order and keep three lines.

```sh
sort -rn nums.txt | head -n 3
```

### Use case: How do I sort ignoring upper and lower case?
`-f` treats capital and small letters as the same, so `b` comes before `C`.

```sh
sort -f mixed.txt
```

### Use case: How do I check that a file is already sorted?
`-c` prints nothing when the file is in order and reports the first line out of order otherwise; the exit status says which.

```sh
sort -c fruit.txt || echo not sorted
```

### Use case: How do I save the sorted lines to a new file?
Redirect the output; the original file is not touched.

Warning: an existing `sorted.txt` is overwritten.

```sh
sort fruit.txt > sorted.txt && cat sorted.txt
```

### Use case: How do I sort a file in place?
`-o` names the output file, and it can be the input file, which a plain `>` redirect cannot do safely.

Warning: this replaces the file with its sorted version.

```sh
sort -o fruit.txt fruit.txt && head -n 1 fruit.txt
```

### Examples
Find the largest number:

```sh
sort -rn nums.txt | head -n 1
```

### Option: -r
Reverse the order.

### Option: -n
Compare as numbers, not text. Without it, `10` sorts before `9`.

### Option: -u
Output only the first of lines that compare equal, which also removes duplicates.

### Option: -t
Set the field separator for `-k` to this single character, as in `-t,`.

### Option: -k
Sort by a field or character range. `-k2,2n` means start and stop at field 2, numerically; without the `,2` the key runs to the end of the line.

### Common mistakes
Without `-n`, numbers sort as text, so `10` comes before `9`. Order depends on the locale: the examples here use the C locale (`LC_ALL=C`) for predictable results, and other locales can sort case and punctuation differently. `sort file > file` empties the file before sorting; write to another file.

### Portability
`-r`, `-n`, `-u`, `-t`, and `-k` are in the Common examples. The Common examples were executed on GNU coreutils 9.11, macOS system tools, and BusyBox 1.37.0 (see the development guide for the exact check). The use cases were executed on GNU coreutils 9.12 and macOS system tools; BusyBox was not run for them. They use only options that all three document. Version sort `-V`, human-numeric `-h`, and stability options differ between builds.

## GNU
### About GNU sort
GNU sort is part of GNU coreutils, and this page's checks ran coreutils 9.11. It adds options such as `-h` for human-readable sizes and `-V` for version order.

### GNU notes
GNU sort adds options such as `-h` (human-readable sizes like 2K or 1G) and `-V` (version order). Confirm that a macOS or BusyBox build provides an option before depending on it.

## Apple
### About macOS sort
This is the sort in `/usr/bin` on macOS. Its `--version` output reads `2.3-Apple`, which is why implementation detection checks for Apple before GNU.

### Apple notes
macOS `sort` identifies itself as `2.3-Apple` and is derived from GNU sort, so most common options match; confirm rarely used long options before relying on them.

## BusyBox
### About BusyBox sort
BusyBox bundles sort as an applet, and anything beyond the common options depends on how it was built. This page's examples ran on BusyBox 1.37.0.

### BusyBox notes
BusyBox `sort` supports the common options above. Options such as `-h`, `-V`, and `--parallel` depend on the build configuration.
