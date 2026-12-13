---
schema_version: 1
id: rg
title: rg
summary: Search the files under a folder for a pattern, fast, ignoring what .gitignore ignores.
aliases: [ripgrep]
tags: [search, text, developer]
implementations: [upstream]
updated: 2026-12-11
popularity: 3
references:
  - https://github.com/BurntSushi/ripgrep/blob/master/GUIDE.md
  - https://manpages.ubuntu.com/manpages/resolute/man1/rg.1.html
---
## Common
### Overview
`rg` (ripgrep) searches the text in all the files under the current folder, or the places you name, and prints the lines that match. It is built for searching source code: it is fast, it skips files that `.gitignore` lists, hidden files and binary files, and it uses regular expressions by default. It prints the file name and line number when it searches many files.

### Background
`rg` is an open-source tool whose guide is in its repository. It is a separate program from `grep`, with different defaults, and is installed on request, not by default on most systems. The tool tested here is ripgrep 15.2.0.

### Use case: How do I search a file for a word?
`rg` prints the matching lines.

```sh
rg two f.txt
```

### Use case: How do I show line numbers for the matches?
`-n` adds them.

```sh
rg -n two f.txt
```

### Use case: How do I count the lines that match?
`-c` prints the number.

```sh
rg -c o f.txt
```

### Use case: How do I search without caring about case?
`-i` ignores case.

```sh
rg -i TWO f.txt
```

### Use case: How do I search several places at once?
Each match starts with its file name.

```sh
rg two logs f.txt | sort
```

### Use case: How do I list the files that contain a match?
`-l` prints file names only.

```sh
rg -l two .
```

### Use case: How do I match whole words only?
`-w`; the status is 1 when nothing matches.

```sh
{ rg -w tw f.txt || echo none; }
```

### Use case: How do I search only some kinds of file?
`-g` takes a glob; `--files` lists what would be searched.

```sh
rg -g '*.rs' --files
```

### Examples
Search for a pattern that ends a line:

```sh
rg 'e$' f.txt
```

### Option: -n
Show line numbers.

### Option: -i
Ignore case.

### Option: -w
Match whole words only.

### Option: -l
Print only the names of files with a match.

### Option: -c
Print the number of matching lines in each file.

### Option: -g
Include or exclude files by a glob, as in `-g '*.rs'`.

### Option: -F
Treat the pattern as a fixed string, not a regular expression.

### Option: --files
List the files that would be searched.

### Common mistakes
`rg` skips files that are ignored by `.gitignore`, hidden files and binary files, so a file you expect may not be searched; add `--no-ignore`, `--hidden` or `-uuu` to include them. The pattern is a regular expression, so `.`, `(` and `[` have meanings; use `-F` for plain text. When its output is not a terminal, `rg` leaves out the file name for a single file and the heading layout, which can surprise a script. The order of results from several files can vary between runs, because it searches in parallel; add `--sort path` for a stable order.

### Portability
`rg` is a different program from `grep`, so options such as `-r` (which means replace in `rg`) do not mean what they do in `grep`. The examples were executed on ripgrep 15.2.0. The Common examples were executed on ripgrep 15.2.0 (see the development guide for the exact check). The use cases were executed on the upstream tool.

## Upstream
### About upstream rg
This is the upstream ripgrep tool, installed as `rg`. It is one program on every system; the version is what differs.
