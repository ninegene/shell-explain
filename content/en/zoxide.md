---
schema_version: 1
id: zoxide
title: zoxide
summary: Jump to folders you use often with a few letters.
aliases: [z]
tags: [shell, navigation, productivity]
implementations: [upstream]
updated: 2026-12-12
popularity: 3
references:
  - https://github.com/ajeetdsouza/zoxide#readme
  - https://manpages.ubuntu.com/manpages/resolute/man1/zoxide.1.html
---
## Common
### Overview
`zoxide` remembers the folders you visit and lets you jump to one with a short part of its name. After you set it up in your shell with `zoxide init`, the command `z proj` takes you to the folder that matches `proj` best, judged by how often and how recently you went there. It is a smarter `cd`. This page also answers for `z`, the command that `zoxide init` defines in your shell: `z` is a shell function and not a program on the `PATH`, so it exists only after the setup line has run.

### Background
`zoxide` is an open-source tool whose manual is in its repository. It keeps a small database in your data folder. The tool tested here is zoxide 0.10.0.

### Use case: How do I tell zoxide about a folder and find it again?
`add` records it and `query` finds the best match; the start of the path is cut off here.

Warning: `add` changes the zoxide database.

```sh
mkdir p && zoxide add "$PWD/p" && zoxide query p | sed "s#$PWD/##"
```

### Use case: How do I forget a folder?
`remove` deletes it from the database.

Warning: the folder is forgotten by zoxide (not deleted).

```sh
mkdir p && zoxide add "$PWD/p" && zoxide remove "$PWD/p" && { zoxide query p 2> /dev/null || echo gone; }
```

### Use case: How do I list the folders zoxide knows?
`query -l` prints them all.

```sh
mkdir p && zoxide add "$PWD/p" && zoxide query -l | sed "s#$PWD/##"
```

### Use case: How do I jump to the best match?
`z` is set up by `zoxide init`. Reviewed only: it changes the current shell.

```sh
eval "$(zoxide init bash)" && z p
```

### Examples
Print the version (reviewed only):

```sh
zoxide --version
```

### Subcommands
`zoxide init SHELL` prints the code that defines `z` and `zi`. `zoxide add PATH` records a folder. `zoxide query WORDS` prints the best match. `zoxide remove PATH` forgets a folder.

### Common mistakes
The `z` command does not exist until you put `eval "$(zoxide init bash)"` (or the line for your shell) in your shell's startup file. It learns from your visits, so a folder you have never visited is not found: use `cd` once. A word can match several folders; `zi` lets you choose with `fzf`. The database is a file, and removing a deleted folder from it is done with `zoxide remove` or with `zoxide query` that skips missing ones.

### Portability
The commands are the same on every system. The examples use a throw-away data folder, because the tests run with a clean home folder. The version example and the setup code are reviewed only; the `zoxide add` and `zoxide query` example was executed on zoxide 0.10.0 (see the development guide for the exact check). The use cases were executed on the upstream tool.

## Upstream
### About upstream zoxide
This is the upstream `zoxide` tool. It is one program everywhere; what differs is the version.
