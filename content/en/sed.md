---
schema_version: 1
id: sed
title: sed
summary: Transform text one line at a time using editing rules.
aliases: [gsed]
tags: [text, replace, files]
implementations: [gnu, apple, busybox]
updated: 2026-12-08
popularity: 1
references:
  - https://www.gnu.org/software/sed/manual/
  - https://man.freebsd.org/cgi/man.cgi?query=sed&sektion=1
  - https://busybox.net/downloads/BusyBox.html
  - https://manpages.ubuntu.com/manpages/resolute/man1/sed.1.html
---
## Common
### Overview
Use `sed` to print transformed text without changing the original file. A substitution rule has the form `s/pattern/replacement/`. Preview the result before choosing an in-place edit.

### Background
The name is short for stream editor: `sed` edits text as it flows from a file or pipe instead of opening it in an editor. A `sed` command, written by L. E. McMahon, appeared in Version 7 Unix, according to the FreeBSD and macOS manuals. Today the name covers separate programs: GNU sed, the sed that macOS ships, and the compact sed inside BusyBox. They agree on the substitution and printing examples below and differ on in-place editing, extensions, and regular-expression details.

### Use case: How do I replace text in a file?
`s/old/new/g` replaces every `old` with `new`. `sed` prints the result and leaves the file as it is, so you can check it first.

```sh
sed 's/old/new/g' notes.txt
```

### Use case: How do I replace only the first match on each line?
Without the `g` flag, `s` changes the first match on each line and leaves the rest.

```sh
sed 's/old/new/' notes.txt
```

### Use case: How do I change a file in place?
`-i.bak` writes the result back to the file and keeps the original as `notes.txt.bak`. This spelling works in GNU, macOS and BusyBox sed.

Warning: this overwrites the file. Keep the backup suffix until you have checked the result, and try it on a copy first.

```sh
sed -i.bak 's/old/new/g' notes.txt
```

### Use case: How do I print only some lines of a file?
`-n` turns off automatic printing, and `2,4p` prints lines 2 to 4.

```sh
sed -n '2,4p' notes.txt
```

### Use case: How do I print the lines between two patterns?
A range prints from the first line that matches the first pattern to the next line that matches the second.

```sh
sed -n '/second/,/fourth/p' notes.txt
```

### Use case: How do I print only the lines that match a pattern?
`/third/p` prints a matching line, and `-n` hides the others.

```sh
sed -n '/third/p' notes.txt
```

### Use case: How do I delete the lines that match a pattern?
`d` leaves a matching line out of the output.

```sh
sed '/second/d' notes.txt
```

### Use case: How do I delete blank lines?
`^$` matches a line with nothing on it.

```sh
sed '/^$/d' blank.txt
```

### Use case: How do I remove trailing spaces?
` *$` matches the spaces at the end of a line, and the empty replacement removes them.

```sh
sed 's/ *$//' padded.txt
```

### Use case: How do I add text at the start of each line?
`^` matches the start of a line, so this puts `> ` in front of each line, as when quoting a reply.

```sh
sed 's/^/> /' notes.txt
```

### Use case: How do I comment out one line?
An address before the rule limits it to the lines that match, so only the line with `third` gets the `# `.

```sh
sed '/third/s/^/# /' notes.txt
```

### Use case: How do I keep the matched text in the replacement?
`&` stands for what the pattern matched, so this wraps `second` in brackets.

```sh
sed 's/second/[&]/' notes.txt
```

### Use case: How do I apply several replacements at once?
Each `-e` adds a rule, and the rules run in order on every line.

```sh
sed -e 's/old/new/' -e 's/second/2nd/' notes.txt
```

### Use case: How do I replace text that contains slashes?
The character after `s` is the delimiter, so use `#` and the slashes in the pattern need no escaping.

```sh
echo '/usr/local/bin' | sed 's#/usr/local#/opt#'
```

### Use case: How do I replace runs of digits?
`-E` turns on extended regular expressions, where `+` means one or more.

```sh
echo 'a1b22' | sed -E 's/[0-9]+/N/g'
```

### Use case: How do I swap two words?
With `-E`, parentheses capture text and `\1` and `\2` put it back in a new order.

```sh
echo 'Ada Lovelace' | sed -E 's/(.*) (.*)/\2, \1/'
```

### Examples
Skip the first line, for example a header:

```sh
sed '1d' notes.txt
```

Print only the last line:

```sh
sed -n '$p' notes.txt
```

### Option: -n
Suppress automatic printing. Pair it with a rule such as `p` to explicitly print selected lines.

### Option: -e
Add an editing rule. Repeat `-e` to apply multiple rules in order.

### Option: -E
Use extended regular expressions, so `+`, `?`, `|`, and `()` work without backslashes. GNU, macOS, and BusyBox sed all accept `-E`.

### Common mistakes
The substitution flag `g` changes every match on a line, not the number of files edited. Replacement text treats `&` specially: it expands to the matched text. Preview rules containing punctuation carefully.

### Portability
In-place editing is not uniform across implementations. The examples below create backup files rather than discarding the original. Version-sensitive extensions are outside the common examples. The Common examples were executed on GNU sed 4.10, macOS sed, and BusyBox 1.37.0 (see the development guide for the exact check). The use cases were executed on GNU sed 4.10 and macOS sed, and use only syntax that BusyBox sed also documents. The use cases that read `blank.txt` and `padded.txt` ran on small files made by a test-only setup, so the commands are shown without it.

## GNU
### About GNU sed
GNU sed is the GNU Project's sed. This page's checks ran GNU sed 4.10 on macOS (Homebrew) and 4.9 on Alpine Linux. It accepts `-i` with or without a backup suffix.

### GNU examples
Edit a disposable copy in place and retain the previous contents as notes.txt.bak:

```sh
sed -i.bak 's/old/new/g' notes.txt
```

### Option: -i, --in-place
Write changes back to the file. GNU accepts `-i` without a backup suffix, but use a backup while learning. An existing backup path can be overwritten; practice in a temporary directory.

## Apple
### About macOS sed
This is the sed in `/usr/bin` on macOS. Its manual carries the same Version 7 history note as the FreeBSD manual, but this page does not claim that it matches any particular FreeBSD version. The difference that matters most in practice is that `-i` always takes a backup-suffix argument, and an empty one means no backup.

### Apple examples
Retain a backup while editing a disposable file:

```sh
sed -i '.bak' 's/old/new/g' notes.txt
```

### Option: -i
Apple sed expects an argument for the backup suffix. The empty argument in `-i ''` means no backup; it is not the same syntax as GNU's usual suffix-free form. Use a backup until you have verified the edit.

## BusyBox
### About BusyBox sed
BusyBox bundles a compact sed as an applet. Which extensions it has depends on how BusyBox was built; this page's examples ran on BusyBox 1.37.0.

### BusyBox examples
Keep a backup while editing a disposable file:

```sh
sed -i.bak 's/old/new/g' notes.txt
```

### Option: -i
Edit in place with an optional attached backup suffix. BusyBox features depend on the build; check its local help before relying on an extension.
