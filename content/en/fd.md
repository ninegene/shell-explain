---
schema_version: 1
id: fd
title: fd
summary: Find files and folders by name, in a simpler and faster way than find.
aliases: []
tags: [files, search, developer]
implementations: [upstream]
updated: 2026-12-11
popularity: 3
references:
  - https://github.com/sharkdp/fd#readme
  - https://manpages.ubuntu.com/manpages/resolute/man1/fdfind.1.html
---
## Common
### Overview
`fd` finds files and folders whose names match a pattern. Without options it searches the whole tree below the current folder for names that contain the pattern, ignoring case when the pattern is all lower case, and it skips hidden files and what `.gitignore` lists. It is a friendlier alternative to `find`, for the common job of finding a file by name.

### Background
`fd` is an open-source tool whose manual is in its repository. It is a separate program from `find`, with a different syntax, and is installed on request. The tool tested here is fd 10.5.0.

### Use case: How do I find files whose name contains some text?
`fd` takes a pattern for the name.

```sh
fd txt
```

### Use case: How do I find files with a given extension?
`-e` takes the extension without a dot.

```sh
fd -e md
```

### Use case: How do I find only folders?
`-t d` limits the type.

```sh
fd -t d | sort
```

### Use case: How do I list everything inside one folder?
Name the folder after the pattern; `.` matches everything.

```sh
fd . logs
```

### Use case: How do I search a folder for a name pattern?
The folder comes second.

```sh
fd m src
```

### Examples
Find files with a given name pattern as a regular expression:

```sh
fd '^f' .
```

### Option: -e
Only names with this extension.

### Option: -t
Only this type: `f` for files, `d` for directories, `l` for links.

### Option: -H
Include hidden files.

### Option: -I
Do not respect `.gitignore`.

### Common mistakes
`fd` skips hidden files and the files that `.gitignore` lists, so a file you expect may not appear; add `-H` and `-I` to include them. Its pattern is a regular expression matched against the name, not a glob, so a star does not mean what it does in a shell; use `fd -e txt`, or `fd -g` with a glob. Folders are printed with a trailing slash. The order of results is not guaranteed to be the same between runs, because it searches in parallel.

### Portability
`fd` is a different program from `find`, and its options do not map one to one. The examples were executed on fd 10.5.0. On Debian and Ubuntu the program is installed under the name `fdfind`. The Common examples were executed on fd 10.5.0 (see the development guide for the exact check). The use cases were executed on the upstream tool.

## Upstream
### About upstream fd
This is the upstream `fd` tool. It is one program on every system, though some Linux packages name it `fdfind`.
