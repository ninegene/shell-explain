---
schema_version: 1
id: tr
title: tr
summary: Translate, squeeze, or delete characters from standard input.
aliases: [gtr]
tags: [text, pipes, characters]
implementations: [gnu, apple, busybox]
updated: 2026-12-08
popularity: 2
references:
  - https://www.gnu.org/software/coreutils/manual/html_node/tr-invocation.html
  - https://man.freebsd.org/cgi/man.cgi?query=tr&sektion=1
  - https://busybox.net/downloads/BusyBox.html
  - https://manpages.ubuntu.com/manpages/resolute/man1/gnutr.1.html
---
## Common
### Overview
`tr` reads standard input and writes it back after replacing, deleting, or squeezing characters. It works on single characters, not words or patterns, and it never takes a file name.

### Background
`tr` translates, deletes, or squeezes characters read from standard input, and it takes no file name: you always feed it with a pipe or a redirection. Neither the FreeBSD nor the macOS manual gives a history note for it, so this page states none. Today the name covers GNU tr, the tr that macOS ships, and the tr applet in BusyBox. They agree on ranges, character classes, and `-c`, `-d`, `-s` as shown in the examples, and differ on multibyte text and rarer features.

### Use case: How do I change lowercase letters to uppercase?
`tr` replaces each character of the first set with the one in the same place of the second set.

```sh
echo 'hello' | tr 'a-z' 'A-Z'
```

### Use case: How do I change case with character classes?
`[:lower:]` and `[:upper:]` name the sets of lowercase and uppercase letters, so you do not have to spell out the ranges.

```sh
echo 'hello' | tr '[:lower:]' '[:upper:]'
```

### Use case: How do I change uppercase letters to lowercase?
Swap the two sets.

```sh
echo 'HELLO' | tr '[:upper:]' '[:lower:]'
```

### Use case: How do I change the case of a whole file?
`tr` reads standard input, so redirect the file in.

```sh
tr 'a-z' 'A-Z' < notes.txt
```

### Use case: How do I squeeze blank lines?
`-s` on the newline character turns runs of line breaks into single ones.

```sh
printf 'a\n\n\nb\n' | tr -s '\n'
```

### Use case: How do I delete a character?
`-d` removes every occurrence of the characters you name.

```sh
echo 'hello world' | tr -d 'o'
```

### Use case: How do I delete all digits?
A range such as `0-9` names every digit.

```sh
echo 'a1b2' | tr -d '0-9'
```

### Use case: How do I keep only the digits?
`-c` means everything except the set, so `-cd '0-9'` deletes all but digits (the newline too).

```sh
echo 'abc123' | tr -cd '0-9'
```

### Use case: How do I keep only letters and numbers?
`[:alnum:]` is every letter and digit; the rest, including the newline, is deleted.

```sh
echo 'a-b_c 1!' | tr -cd '[:alnum:]'
```

### Use case: How do I count how often a character occurs?
Keep only that character and count what is left.

```sh
echo 'banana' | tr -cd 'a' | wc -c | tr -d ' '
```

### Use case: How do I turn colons into newlines?
`'\n'` is a newline, so each field lands on its own line.

```sh
echo 'a:b:c' | tr ':' '\n'
```

### Use case: How do I join lines into one?
Delete the newline characters.

```sh
printf 'a\nb\nc\n' | tr -d '\n'
```

### Use case: How do I replace spaces with underscores?
Name the space as the first set and `_` as the second.

```sh
echo 'my file name' | tr ' ' '_'
```

### Use case: How do I remove Windows line endings?
A file from Windows ends lines with a carriage return, `'\r'`, which `-d` can delete.

```sh
printf 'a\r\nb\r\n' | tr -d '\r'
```

### Use case: How do I turn the commas of a file into tabs?
Redirect the file in; `'\t'` is a tab.

```sh
tr ',' '\t' < data.csv
```

### Use case: How do I scramble text with ROT13?
Each letter moves 13 places; running it twice restores the text.

```sh
echo 'Hello' | tr 'A-Za-z' 'N-ZA-Mn-za-m'
```

### Examples
Squeeze repeated spaces into one:

```sh
echo 'a   b    c' | tr -s ' '
```

### Option: -d
Delete the characters in the set instead of translating them.

### Option: -s
Squeeze runs of a repeated character from the last set into a single one.

### Option: -c
Use the complement of the first set, meaning every character not listed.

### Common mistakes
`tr` reads standard input only, so use `tr ... < file` or a pipe, not `tr ... file`. Sets are characters, not words: `tr 'cat' 'dog'` maps each letter separately. Keep both sets the same length when translating, because behavior for unequal sets differs between implementations. Quote sets so the shell does not expand brackets or ranges.

### Portability
`-d`, `-s`, and `-c` with ranges and the classes above are in the Common examples. The Common examples were executed on GNU coreutils 9.11, macOS system tools, and BusyBox 1.37.0 (see the development guide for the exact check). The use cases were executed on GNU coreutils 9.12 and macOS system tools; BusyBox was not run for them. They use only options that all three document. Multibyte-character behavior depends on the locale and implementation.

## GNU
### About GNU tr
GNU tr is part of GNU coreutils, and this page's checks ran coreutils 9.11. It accepts the ranges, classes, and escapes shown here.

### GNU notes
GNU `tr` accepts the ranges, classes, and escapes shown here. Confirm anything beyond them, such as equivalence classes, on other implementations.

## Apple
### About macOS tr
This is the tr in `/usr/bin` on macOS. Its manual has a compatibility note: range expressions follow the locale's collation order, unlike earlier FreeBSD implementations.

### Apple notes
macOS `tr` is the BSD implementation. Escapes such as `'\n'` and classes such as `[:lower:]` work as shown here; behavior with multibyte text is locale dependent and not covered.

## BusyBox
### About BusyBox tr
BusyBox bundles tr as an applet, and anything beyond the common options depends on how it was built. This page's examples ran on BusyBox 1.37.0.

### BusyBox notes
BusyBox `tr` supports ranges, classes, and `-c`, `-d`, `-s` as shown; other features depend on the build configuration.
