---
schema_version: 1
id: expr
title: expr
summary: "Evaluate an expression: arithmetic, comparisons and text matching."
aliases: [gexpr]
tags: [shell, scripts, math]
implementations: [gnu, apple, busybox]
updated: 2026-12-12
popularity: 4
references:
  - https://www.gnu.org/software/coreutils/manual/html_node/expr-invocation.html
  - https://man.freebsd.org/cgi/man.cgi?query=expr&sektion=1
  - https://busybox.net/downloads/BusyBox.html
  - https://manpages.ubuntu.com/manpages/resolute/man1/gnuexpr.1.html
---
## Common
### Overview
`expr` evaluates the words you give it as an expression and prints the result. Each operator and number is a separate argument, so there must be spaces between them. It was the way to do arithmetic in old shell scripts, before `$(( ))` existed, and it is still seen in them. Its exit status is 1 when the result is 0 or empty.

### Background
An `expr` utility first appeared in the Programmer's Workbench (PWB/UNIX), according to the macOS manual, which also says it conforms to POSIX.1-2008. Today the name covers GNU expr, the expr that macOS ships, and the expr applet in BusyBox. They agree on arithmetic, comparisons and the `:` pattern match.

### Use case: How do I add two numbers?
Put spaces around the operator.

```sh
expr 2 + 3
```

### Use case: How do I divide with whole numbers?
The remainder is dropped.

```sh
expr 7 / 2
```

### Use case: How do I multiply?
Quote the star so the shell does not expand it.

```sh
expr 3 \* 4
```

### Use case: How do I compare two numbers?
The result is `1` for true and `0` for false.

```sh
expr 3 \< 5
```

### Use case: How do I match text with a regular expression?
The result is the number of matching characters.

```sh
expr abc : 'a.*'
```

### Use case: How do I act on the result in a script?
The exit status is 1 when the result is 0, so `||` runs.

```sh
expr 1 - 1 || echo zero
```

### Examples
Get the remainder of a division:

```sh
expr 10 % 3
```

### Common mistakes
Every token needs its own argument: `expr 2+3` prints `2+3`, not 5. Characters the shell treats specially, such as `*`, `<`, `>`, `(` and `|`, must be quoted. A result of 0 or an empty string gives exit status 1, which can stop a script that uses `set -e`. In a modern shell script, `$((2 + 3))` is simpler and needs no process.

### Portability
Only arithmetic, comparison and `:` matching are in the Common examples. GNU adds `length`, `substr`, `index` and `match` keywords, which BSD `expr` may not have. In a shell script, `$(( ))` is POSIX and works the same everywhere. The Common example was executed on GNU coreutils 9.11, macOS system tools (see the development guide for the exact check); BusyBox was not run for it. The use cases were executed on GNU coreutils and macOS system tools; BusyBox was not run for them.

## GNU
### About GNU expr
GNU expr is part of GNU coreutils, and this page's checks ran coreutils 9.11. It has the keywords `length`, `substr`, `index` and `match`.

### GNU examples
Count the characters in a word with `length`:

```sh
expr length hello
```

## Apple
### About macOS expr
This is the expr in the system folders of macOS. It follows the BSD implementation.

### Apple notes
macOS `expr` follows POSIX arithmetic and `:` matching. Prefer `$(( ))` or `${#var}` for length.

## BusyBox
### About BusyBox expr
BusyBox bundles expr as an applet, and anything beyond the common options depends on how it was built. BusyBox was not run for the examples on this page.

### BusyBox notes
BusyBox `expr` supports the options used in the Common examples. Others, and GNU long options, depend on the build.
