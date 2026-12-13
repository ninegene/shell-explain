---
schema_version: 1
id: cut
title: cut
summary: Select columns or character ranges from each line.
aliases: [gcut]
tags: [text, files, columns]
implementations: [gnu, apple, busybox]
updated: 2026-12-08
popularity: 3
references:
  - https://www.gnu.org/software/coreutils/manual/html_node/cut-invocation.html
  - https://man.freebsd.org/cgi/man.cgi?query=cut&sektion=1
  - https://busybox.net/downloads/BusyBox.html
  - https://manpages.ubuntu.com/manpages/resolute/man1/gnucut.1.html
---
## Common
### Overview
`cut` prints chosen parts of every input line: fields split by a delimiter, or character positions. It is the simple way to pull a column out of delimited text.

### Background
The manuals disagree about where `cut` came from: the macOS manual says it appeared in System III Unix, while the FreeBSD manual says it first appeared in 4.3BSD-Reno, so treat its origin as uncertain. Today the name covers GNU cut, the cut that macOS ships, and the cut applet in BusyBox. They agree on `-d`, `-f`, and `-c` with ranges, and differ on long options such as `--complement`.

### Use case: How do I print one column of a CSV file?
`-d,` sets the separator and `-f1` picks field 1.

```sh
cut -d, -f1 data.csv
```

### Use case: How do I print several fields?
List the field numbers with commas.

```sh
cut -d, -f1,2 data.csv
```

### Use case: How do I print from one field to the end of the line?
`-f2-` means field 2 and every field after it.

```sh
cut -d, -f2- data.csv
```

### Use case: How do I skip the header line of a CSV file?
`tail -n +2` starts at line 2, so the header never reaches `cut`.

```sh
tail -n +2 data.csv | cut -d, -f1
```

### Use case: How do I list the values of a column in order?
Pipe the column into `sort`.

```sh
cut -d, -f1 data.csv | sort
```

### Use case: How do I print the first characters of each line?
`-c1-3` keeps characters 1 to 3.

```sh
cut -c1-3 notes.txt
```

### Use case: How do I print a range of characters?
`-c2-4` keeps characters 2 to 4 of each line.

```sh
cut -c2-4 notes.txt
```

### Use case: How do I split text on spaces?
Quote the space delimiter so the shell passes it as one argument.

```sh
echo 'a b c' | cut -d' ' -f2
```

### Use case: How do I print the first word of each line?
With a space as the separator, field 1 is the first word. A line with no space is printed whole.

```sh
cut -d' ' -f1 notes.txt
```

### Use case: How do I pick a field from a colon-separated file?
`-d:` splits on colons, as in `/etc/passwd`, where field 1 is the user name.

```sh
cut -d: -f1 users.txt
```

### Use case: How do I pick a tab-separated field?
A tab is the default separator, so `-f2` needs no `-d`.

```sh
printf 'a\tb\tc\n' | cut -f2
```

### Use case: How do I print the date part of a timestamp?
`-c1-10` keeps the first ten characters.

```sh
echo '2026-12-08 10:30' | cut -c1-10
```

### Examples
Print the second field:

```sh
cut -d, -f2 data.csv
```

### Option: -d
Set the field delimiter to this single character. The default is a tab.

### Option: -f
Select fields by number: `1`, `1,3`, `2-`, or `-2`. Lines without the delimiter are printed whole unless you suppress them.

### Option: -c
Select character positions, for example `1-3`. In some locales a character is more than one byte.

### Common mistakes
`cut` has no notion of quoted fields, so a comma inside quotes in CSV still splits the line. It cannot reorder fields: `-f2,1` prints them in file order. Runs of spaces are separate delimiters, so use `awk` for whitespace-aligned columns.

### Portability
`-d`, `-f`, and `-c` with the ranges above are in the Common examples. The Common examples were executed on GNU coreutils 9.11, macOS system tools, and BusyBox 1.37.0 (see the development guide for the exact check). The use cases were executed on GNU coreutils 9.12 and macOS system tools; BusyBox was not run for them. They use only options that all three document.

## GNU
### About GNU cut
GNU cut is part of GNU coreutils, and this page's checks ran coreutils 9.11. It adds options such as `--complement`.

### GNU examples
Print every field except the first. `--complement` is a GNU extension:

```sh
cut --complement -d, -f1 data.csv
```

## Apple
### About macOS cut
This is the cut in `/usr/bin` on macOS. It has no long options such as `--complement` or `--delimiter`, so use the short spellings.

### Apple notes
macOS `cut` is the BSD implementation. It has no long options such as `--complement` or `--delimiter`; use the short spellings.

## BusyBox
### About BusyBox cut
BusyBox bundles cut as an applet, and anything beyond the common options depends on how it was built. This page's examples ran on BusyBox 1.37.0.

### BusyBox notes
BusyBox `cut` supports `-d`, `-f`, and `-c`; other options depend on the build.
