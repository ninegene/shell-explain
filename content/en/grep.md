---
schema_version: 1
id: grep
title: grep
summary: Find lines of text that match a pattern.
aliases: [ggrep, egrep, fgrep]
tags: [text, search, logs]
implementations: [gnu, apple, busybox]
updated: 2026-12-08
popularity: 1
references:
  - https://www.gnu.org/software/grep/manual/
  - https://man.freebsd.org/cgi/man.cgi?query=grep&sektion=1
  - https://busybox.net/downloads/BusyBox.html
  - https://manpages.ubuntu.com/manpages/resolute/man1/grep.1.html
---
## Common
### Overview
Use `grep` to select lines from a file or from another command's output. The pattern comes before the input filename. Start with a quoted literal word; regular expressions add more powerful matching rules.

For the full GNU reference, read the [GNU grep manual](https://www.gnu.org/software/grep/manual/).

### Background
The name comes from the `ed` editor command `g/re/p`: globally search for a regular expression and print the matching lines. `grep` first appeared in Version 6 Unix, according to the FreeBSD manual. Today the name covers several separate programs that share that interface but not their source code: GNU grep, the BSD-derived grep that macOS ships, and a small reimplementation inside BusyBox. They agree on the common options below and differ on extensions such as the Perl-style `-P` patterns, regular-expression engines, and recursive-search details. That is why the sections that follow are split by implementation.

### Use case: How do I search ignoring case and show line numbers?
`-i` ignores letter case and `-n` prefixes each match with its line number, which helps you find it in the file.

```sh
grep -n -i 'error' app.log
```

### Use case: How do I search for text that has special characters?
`-F` treats the pattern as fixed text, so the dot in a domain name is not a wildcard.

```sh
grep -F 'example.org' app.log
```

### Use case: How do I show the lines that do not match?
`-v` inverts the match and prints every line that does not contain the pattern.

```sh
grep -v 'ERROR' app.log
```

### Use case: How do I list the files that contain a match?
`-l` prints each file name once instead of the matching lines.

```sh
grep -l 'ERROR' app.log logs/server.log
```

### Use case: How do I list the files that do not contain a match?
`-L` is the opposite of `-l`: it prints the files in which the pattern never appears.

```sh
grep -L 'ERROR' app.log notes.txt
```

### Use case: How do I match whole words only?
`-w` requires the match to stand alone, so `error` does not match inside a longer word.

```sh
grep -w 'error' app.log
```

### Use case: How do I match either of two patterns?
`-E` turns on extended regular expressions, where `|` means "or". Quote the pattern so the shell leaves it alone.

```sh
grep -E 'ERROR|INFO' app.log
```

### Use case: How do I combine several patterns?
Repeat `-e` for each pattern. This avoids regular-expression syntax and also works for a pattern that starts with a dash.

```sh
grep -e 'INFO' -e 'example' app.log
```

### Use case: How do I read the patterns from a file?
`-f` takes one pattern per line from a file. The first line here creates a small pattern file.

```sh
printf 'INFO\nexample\n' > patterns.txt
grep -f patterns.txt app.log
```

### Use case: How do I show the lines around a match?
`-C 1` adds one line of context before and after each match.

```sh
grep -C 1 'ERROR' app.log
```

### Use case: How do I search every file in a folder?
`-r` searches a folder and everything below it. Name the folder explicitly so the output is the same everywhere.

```sh
grep -r 'ERROR' logs
```

### Use case: How do I match only at the start of a line?
`^` anchors the pattern to the beginning of the line.

```sh
grep '^ERROR' app.log
```

### Use case: How do I print only the part of the line that matches?
`-o` prints just the matching text, one match per line, instead of the whole line.

```sh
grep -o 'ERROR [a-z]*' app.log
```

### Use case: How do I stop after the first match?
`-m 1` stops reading after one matching line, which is quick on a large file.

```sh
grep -m 1 -i 'error' app.log
```

### Use case: How do I check if a file contains something in a script?
`-q` prints nothing and only sets the exit status: 0 for a match, 1 for none.

```sh
grep -q 'ERROR' app.log && echo found
```

### Use case: How do I search the output of another command?
Without a file name, `grep` reads standard input, so you can filter any command with a pipe.

```sh
ls | grep '\.log$'
```

### Examples
Find lines containing ERROR in a log:

```sh
grep 'ERROR' app.log
```

Count matching lines instead of printing them:

```sh
grep -c 'ERROR' app.log
```

### Option: -n
Print each matching line with its line number. This helps you locate a result in the original file.

### Option: -i
Ignore letter case when matching. For predictable examples, use an ASCII fixture and the C locale.

### Option: -F
Treat the pattern as fixed text rather than a regular expression.

### Option: -v
Select lines that do not match the pattern.

### Option: -c
Print only the number of matching lines for each file, instead of the lines. With several files, each count is prefixed by the filename.

### Option: -l
Print only the names of files that contain at least one match, once each.

### Option: -w
Require the match to be a whole word: it must not be preceded or followed by a letter, digit, or underscore.

### Option: -E
Use extended regular expressions, so `|`, `+`, `?`, and `()` work without backslashes. Quote the pattern.

### Option: -e
Give a pattern explicitly. Repeat it to match any of several patterns, or use it for a pattern that starts with a dash.

### Option: -C
Print the given number of lines of context before and after each match. The value is the next argument, as in `-C 1`.

### Option: -r
Search directories recursively. Name the directory explicitly so the command is portable: without one, GNU grep and macOS grep search the current directory but print paths differently (`a.txt` versus `./a.txt`), and other builds are untested here.

### Common mistakes
Quote the pattern so the shell does not expand special characters before `grep` sees them. A pattern beginning with a dash can look like an option; use `grep -e '-value' file.txt`.

An exit status of 1 means no lines matched; it does not necessarily mean the command failed to read the file.

### Portability
The examples in Common use options that GNU grep, macOS grep, and BusyBox grep all accept; they were executed on GNU grep 3.12, macOS grep (BSD) 2.6.0-FreeBSD, and BusyBox 1.37.0 (see the development guide for the exact check). The use cases were executed on GNU grep 3.12 and macOS grep (BSD) 2.6.0-FreeBSD, and use only options that BusyBox grep also documents; BusyBox was not available to run them. The `--include` use case in the GNU view ran on GNU grep only. Optional regex engines and recursive-search details differ. Implementation detection does not guarantee every installed version supports every feature; inspect the installed manual for version-specific behavior.

The names `egrep` and `fgrep` are older spellings of `grep -E` (extended regular expressions) and `grep -F` (fixed strings), and this page answers for them. GNU grep 3.12 prints a warning that they are obsolescent and then behaves as `grep -E` or `grep -F`; the macOS ones print no warning. Use the `grep` options in new scripts.

## GNU
### About GNU grep
GNU grep is the GNU Project's grep. Homebrew installs it on macOS as `ggrep`, and as `grep` in its `gnubin` directory, which acts as GNU grep when placed first on PATH (checked with Homebrew grep 3.12). It accepts the `-P` Perl-style patterns, which macOS grep rejects. Its `--version` output names GNU grep.

### Use case: How do I search only files with a certain name?
`--include` restricts which filenames `-r` searches. Quote the wildcard so the shell does not expand it before grep receives it.

```sh
grep -rn --include='*.log' 'ERROR' logs/
```

### Option: --line-number
GNU's long spelling for `-n`. Use `-n` for a shorter portable example.

## Apple
### About macOS grep
The `grep` in `/usr/bin` on macOS is Apple's build of the BSD-derived grep. It describes itself as BSD grep while accepting many GNU options, so its banner can look GNU-compatible even though it is not GNU grep. For example, macOS grep 2.6.0-FreeBSD rejects `-P` as an invalid option. A package-manager GNU grep earlier on PATH changes which one you run.

### Apple notes
The macOS system utility is usually `/usr/bin/grep`. GNU grep installed by a package manager may be named `ggrep` or may come first on PATH. Use the detected executable path to distinguish them; the operating system alone is not enough.

## BusyBox
### About BusyBox grep
BusyBox bundles a compact `grep` as one of its applets, so it is what you get on systems built around BusyBox, such as the Alpine Linux guest this project's Linux check uses. Which options exist depends on how BusyBox was configured when it was built, so check `grep --help` in the actual environment.

### BusyBox notes
BusyBox applets can vary with build configuration. Prefer the common short options and consult `grep --help` in the actual environment before using optional features.
