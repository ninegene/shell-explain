---
schema_version: 1
id: sd
title: sd
summary: Find and replace text with regular expressions, in a simpler way than sed.
aliases: []
tags: [text, replace, developer]
implementations: [upstream]
updated: 2026-12-11
popularity: 4
references:
  - https://github.com/chmln/sd#readme
  - https://manpages.ubuntu.com/manpages/resolute/man1/sd.1.html
---
## Common
### Overview
`sd` replaces text. You give it a pattern to find and the text to put in its place, and it reads standard input or changes files in place. The pattern is a regular expression, and groups are written back as `$1`, `$2`. It is meant as an easier replacement for the common uses of `sed`, with no need for slashes or escaping.

### Background
`sd` is an open-source tool whose manual is in its repository. It is a separate program from `sed` and is installed on request. The tool tested here is sd v1.1.0.

### Use case: How do I replace a word in text?
`sd` reads standard input when no file is named.

```sh
echo 'hello world' | sd world there
```

### Use case: How do I swap two words?
Groups are written `$1` and `$2`.

```sh
echo 'hello world' | sd '(\w+) (\w+)' '$2 $1'
```

### Use case: How do I treat the pattern as plain text?
`-F` makes the dot a dot.

```sh
printf 'a.b\n' | sd -F '.' '-'
```

### Use case: How do I change a file in place?
Name the file; there is no backup.

Warning: the file is changed without a backup.

```sh
sd a b s.txt && cat s.txt
```

### Examples
Delete a word:

```sh
echo 'hello world' | sd ' world' ''
```

### Option: -F
Treat the pattern as a fixed string, not a regular expression.

### Option: -p
Preview: print the changes without writing them to the file.

### Common mistakes
With a file argument, `sd` changes the file in place and keeps no backup, so try with `-p` first or use version control. The pattern is a regular expression: a dot matches any character unless you use `-F`. A dollar sign in the replacement starts a group name, so write `$$` for a literal one. `sd` does not use the `s/old/new/` form, so a command copied from a `sed` answer needs rewriting.

### Portability
`sd` is a different program from `sed`: its regular expressions follow the Rust `regex` syntax, which differs from the basic regular expressions of POSIX `sed` in details such as escaping. The examples were executed on sd v1.1.0. The Common examples were executed on sd v1.1.0 (see the development guide for the exact check). The use cases were executed on the upstream tool.

## Upstream
### About upstream sd
This is the upstream `sd` tool. It is one program on every system.
