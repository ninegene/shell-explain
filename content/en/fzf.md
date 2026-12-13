---
schema_version: 1
id: fzf
title: fzf
summary: Pick a line from a list by typing a few letters.
aliases: []
tags: [search, interactive, productivity]
implementations: [upstream]
updated: 2026-12-11
popularity: 3
references:
  - https://github.com/junegunn/fzf#readme
  - https://manpages.ubuntu.com/manpages/resolute/man1/fzf.1.html
---
## Common
### Overview
`fzf` is a fuzzy finder. You give it a list of lines, such as file names or command history, and it shows an interactive list where you type a few letters, in any order, and the list shrinks to the lines that match. You press Enter to choose. It prints the chosen line, which you can use in a command. With `-f` it filters without the interface, so it also works in scripts.

### Background
`fzf` is an open-source tool whose manual is in its repository. Many shell setups bind it to Ctrl+R (history) and Ctrl+T (files). The tool tested here is fzf 0.74.5. The interactive example needs a terminal and is reviewed only.

### Use case: How do I filter a list without the interface?
`-f` prints the lines that match; `an` matches `a` then `n`.

```sh
printf 'apple\nbanana\ncherry\n' | fzf -f an
```

### Use case: How do I match at the start of a line?
A leading `^` anchors the match.

```sh
printf 'apple\nbanana\ncherry\n' | fzf -f '^ch'
```

### Use case: How do I match text exactly?
A leading quote turns off fuzzy matching.

```sh
printf 'apple\nbanana\ncherry\n' | fzf -f "'err"
```

### Use case: How do I pick a file interactively and open it?
`fzf` reads names on standard input and prints your choice. Reviewed only: it needs a terminal.

```sh
vim "$(find . -type f | fzf)"
```

### Use case: How do I take the best match in a script?
`-f` prints the matches best first; `head` keeps the first.

```sh
printf 'apple\nbanana\ncherry\n' | fzf -f e | head -n 1
```

### Examples
Print the version (reviewed only: it changes):

```sh
fzf --version
```

### Option: -f
Filter: print the matches for this query and exit, without the interface.

### Option: --exact
Exact matching instead of fuzzy.

### Option: -m
Allow choosing several lines.

### Common mistakes
Without `-f`, `fzf` needs a terminal, and the chosen line goes to standard output, so use it with `$(...)`. An empty choice (pressing Esc) returns nothing and status 130, so check before using the result. `fzf` matches letters in order but not next to each other, so a short query can match many lines: add a leading quote for an exact match or `^` for the start. The default list of files comes from `find`, and `FZF_DEFAULT_COMMAND` changes it, for example to `fd`.

### Portability
The matching rules and the options above are the same on every system, and new options arrive with new versions. The examples that filter were executed on fzf 0.74.5 (see the development guide for the exact check); the version and interactive examples are reviewed only. The use cases were executed on the upstream tool.

## Upstream
### About upstream fzf
This is the upstream `fzf` tool. It is one program everywhere; what differs is the version.
