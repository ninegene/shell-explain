---
schema_version: 1
id: find
title: find
summary: Locate files and directories using explicit matching rules.
aliases: [gfind]
tags: [files, search, directories]
implementations: [gnu, apple, busybox]
updated: 2026-12-08
popularity: 1
references:
  - https://www.gnu.org/software/findutils/manual/
  - https://man.freebsd.org/cgi/man.cgi?query=find&sektion=1
  - https://busybox.net/downloads/BusyBox.html
  - https://manpages.ubuntu.com/manpages/resolute/man1/find.1.html
---
## Common
### Overview
Give `find` a starting directory followed by tests. A dot means the current directory. Combining tests lets you select a file by both its type and its name.

### Background
A simple `find` command appeared in Version 1 Unix and was removed in Version 3. It was rewritten for Version 5 and later enhanced for the Programmer's Workbench, according to the FreeBSD and macOS manuals. Today the name covers separate programs: GNU find from the findutils package, the find that macOS ships, and the find applet in BusyBox. They agree on starting paths, `-name` and `-type`, and differ on traversal limits, time units, and extra tests.

### Use case: How do I find directories by name?
`-type d` limits the search to directories.

```sh
find . -type d -name 'cache'
```

### Use case: How do I match a name regardless of letter case?
`-iname` is `-name` without case sensitivity, so `*.LOG` also finds `app.log`.

```sh
find . -type f -iname '*.LOG'
```

### Use case: How do I exclude files that match a name?
`!` negates the next test. Quote it or write `\!` in shells where it is special.

```sh
find . -type f ! -name '*.log'
```

### Use case: How do I match either of two names?
`-o` means "or". The parentheses group the alternatives and must be escaped from the shell.

```sh
find . -type f \( -name '*.log' -o -name '*.txt' \)
```

### Use case: How do I find files changed in the last 7 days?
`-mtime -7` matches files modified less than 7 days ago. `-mtime +7` matches older ones.

```sh
find . -type f -mtime -7
```

### Use case: How do I find files not changed for more than 30 days?
`-mtime +30` matches files last modified more than 30 days ago. The example first sets an old date on `notes.txt` so one file matches.

```sh
touch -t 202001010000 notes.txt
find . -type f -mtime +30
```

### Use case: How do I find files newer than another file?
`-newer` matches files modified more recently than the named file.

```sh
touch -t 202001010000 notes.txt
find . -type f -newer notes.txt
```

### Use case: How do I find empty files?
`-empty` matches files with no content (and empty directories, unless you add `-type f`).

```sh
touch empty.txt
find . -type f -empty
```

### Use case: How do I find files larger than a size?
`-size +1k` matches files larger than 1 kilobyte. `c` means bytes and `k` kilobytes. The example first makes a 3 KB file.

```sh
dd if=/dev/zero of=big.bin bs=1024 count=3 2>/dev/null
find . -type f -size +1k
```

### Use case: How do I search inside the files that find matches?
`-exec ... {} +` passes many files to one command. Try a read-only command like `grep -l` first.

```sh
find . -type f -name '*.log' -exec grep -l 'ERROR' {} +
```

### Use case: How do I run a command once for each match?
`-exec ... {} \;` runs the command separately for every file, with `{}` replaced by its path.

```sh
find . -type f -name '*.log' -exec wc -l {} \;
```

### Use case: How do I skip a directory while searching?
`-path ./logs -prune` stops find from descending into `logs`. `-o` then continues with the other tests.

```sh
find . -path ./logs -prune -o -type f -print
```

### Use case: How do I count the matching files?
Pipe the file names to `wc -l`. `tr` removes the padding some `wc` versions add.

```sh
find . -type f -name '*.log' | wc -l | tr -d ' '
```

### Use case: How do I pass file names with spaces to another command?
`-print0` ends each name with a null byte and `xargs -0` splits on it, so spaces and newlines in names are safe.

```sh
find . -type f -name '*.log' -print0 | xargs -0 grep -c 'ERROR'
```

### Use case: How do I delete files that match a name?
List the matches first with `-print`, then run the same command with `-delete`. Both are in one block here so you can see what will go.

Warning: `-delete` removes files permanently, with no trash and no prompt. Check the `-print` output first, and put `-delete` last: find acts on tests in order.

```sh
mkdir old
touch a.tmp old/b.tmp
find . -type f -name '*.tmp' -print
find . -type f -name '*.tmp' -delete
```

### Examples
Find regular files whose names end in .log:

```sh
find . -type f -name '*.log'
```

List every directory below the starting point:

```sh
find . -type d
```

### Option: -name
Match the filename against a pattern. Quote a wildcard pattern so find, rather than your shell, expands it.

### Option: -type
Restrict results by type. Use `f` for regular files and `d` for directories.

### Option: -iname
Like `-name`, but ignores letter case.

### Option: -o
Match when either side is true. `-o` binds more loosely than the implied "and" between tests, so group alternatives with escaped parentheses.

### Option: -mtime
Match by modification time in whole days. `-mtime -7` means less than 7 days ago, `-mtime +7` means more than 7 days ago.

### Option: -exec
Run a command for each match. Ending the command with `{} +` passes many files at once; ending with `\;` runs it once per file. Try a read-only command first, because `-exec` can run anything, including deletes.

### Common mistakes
Always include a starting directory for portable commands. `find . -name '*.log'` differs from leaving the wildcard unquoted. Filenames can contain spaces or newlines, so do not split find output on whitespace to pass it to another tool.

### Portability
The Common examples were executed on GNU findutils 4.10.0, macOS find, and BusyBox 1.37.0 (see the development guide for the exact check). The use cases were executed on GNU findutils 4.10.0 and macOS find, and use only tests that BusyBox find also documents; BusyBox was not available to run them. The use cases that need old, empty or larger files, and the one that deletes, create their own files first inside the example block, so each ran only on files in a temporary test folder. Features such as traversal limits, time units, and regex matching differ between implementations and versions.

## GNU
### About GNU find
GNU find comes from the GNU findutils package, which also provides `xargs`. This page's checks ran findutils 4.10.0. It adds extensions such as `-maxdepth`, shown below.

### Use case: How do I limit how deep find searches?
`-maxdepth 2` looks at most two levels below the starting directory. Put it before the other tests.

```sh
find . -maxdepth 2 -type f -name '*.log'
```

### Option: -maxdepth
Limit traversal depth; the starting directory is depth 0. Put this traversal option before matching tests. This is an extension, not a universal POSIX option.

## Apple
### About macOS find
This is the find in `/usr/bin` on macOS. The shared examples avoid GNU-only options, and the installed manual (`man find`) is the authority for anything beyond them.

### Apple notes
Use an explicit starting path with macOS find. The common examples avoid GNU-only assumptions. Check `man find` on the installed macOS release before adopting an extended expression.

## BusyBox
### About BusyBox find
BusyBox bundles find as an applet, and the tests and actions it supports depend on how BusyBox was built. This page's examples ran on BusyBox 1.37.0.

### BusyBox notes
The available tests/actions depend on BusyBox's build configuration. The common name/type examples provide a small baseline; extended predicates need confirmation from the installed help.
