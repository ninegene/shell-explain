---
schema_version: 1
id: dircolors
title: dircolors
summary: Set up the colors that ls uses for file types.
aliases: [gdircolors]
tags: [terminal, files, configuration]
implementations: [gnu]
updated: 2026-12-12
popularity: 4
references:
  - https://www.gnu.org/software/coreutils/manual/html_node/dircolors-invocation.html
  - https://manpages.ubuntu.com/manpages/resolute/man1/gnudircolors.1.html
---
## Common
### Overview
`dircolors` prints shell commands that set the `LS_COLORS` variable, which GNU `ls --color` uses to choose colors by file type or name. You usually run it from a shell startup file as `eval "$(dircolors -b)"`. With `-p` it prints the built-in table so you can copy and change it.

### Background
`dircolors` is part of GNU coreutils; the GNU manual documents the `LS_COLORS` variable it sets. macOS does not ship it and its `ls` uses the `LSCOLORS` variable in a different format, and the BusyBox 1.37.0 build used for this page has no such applet, so this page has only a GNU view.

### Use case: How do I print the commands for a C shell?
`-c` prints `setenv` lines.

```sh
dircolors -c | grep -c '^setenv LS_COLORS'
```

### Use case: How do I print the built-in color table?
Lines that start with `DIR` set the directory color.

```sh
dircolors -p | grep -c '^DIR'
```

### Examples
Basic use:

```sh
dircolors -b | grep -c '^LS_COLORS='
```

### Option: -b
Print commands for a Bourne-style shell such as bash or zsh.

### Option: -c
Print commands for a C shell.

### Option: -p
Print the built-in configuration table.

### Common mistakes
`dircolors` only prints text; the colors change when you run its output, for example with `eval`. macOS `ls` ignores `LS_COLORS`: use `ls -G` and `LSCOLORS` there, or GNU `gls --color`. A bad entry in your own table is ignored in silence, so test a change by running `ls --color`.

### Portability
This page covers GNU only. The two variables, `LS_COLORS` for GNU and `LSCOLORS` for BSD, have different formats and are not interchangeable. The Common examples were executed on GNU coreutils 9.11 (see the development guide for the exact check). The use cases were executed on GNU coreutils.

## GNU
### About GNU dircolors
GNU dircolors is part of GNU coreutils, and this page's checks ran coreutils 9.11.
