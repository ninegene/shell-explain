---
schema_version: 1
id: yes
title: yes
summary: Repeat a line of text forever, until the reader stops.
aliases: [gyes]
tags: [text, pipes, scripts]
implementations: [gnu, apple, busybox]
updated: 2026-12-12
popularity: 3
references:
  - https://www.gnu.org/software/coreutils/manual/html_node/yes-invocation.html
  - https://man.freebsd.org/cgi/man.cgi?query=yes&sektion=1
  - https://busybox.net/downloads/BusyBox.html
  - https://manpages.ubuntu.com/manpages/resolute/man1/gnuyes.1.html
---
## Common
### Overview
`yes` prints `y` followed by a newline, again and again, until the program reading its output stops. It exists to answer "y" to prompts that ask for confirmation, and it is a handy source of endless test input. Give it text and it repeats that text instead.

### Background
The `yes` command appeared in Version 7 AT&T UNIX, according to the macOS manual. Today the name covers GNU yes, the yes that macOS ships, and the yes applet in BusyBox. They agree on repeating a line without end and on repeating a single word given as an argument.

### Use case: How do I print a line over and over?
`yes` repeats `y`; `head` stops it.

```sh
yes | head -n 3
```

### Use case: How do I repeat a word instead of y?
Give the word as an argument.

```sh
yes ok | head -n 2
```

### Use case: How do I make 1000 identical lines?
Count them to check.

```sh
yes data | head -n 1000 | grep -c data
```

### Use case: How do I answer a confirmation prompt automatically?
Pipe `yes` into a program that asks questions; here one that asks twice.

```sh
yes | (read a; read b; echo "$a$b")
```

### Examples
Repeat a different answer:

```sh
yes n | head -n 2
```

### Common mistakes
`yes` never ends by itself, so on its own it floods the screen until you press Ctrl+C; pipe it into something that stops, such as `head`. Answering every prompt with `y` is risky for a command that deletes or overwrites, so use it only when you have already checked what the command will do. Many programs have their own option for this, such as `-y` or `--yes`, and that is safer than a pipe.

### Portability
Printing `y` or the given words is the same on all three implementations. The Common examples avoid long runs, because the output is unlimited. The Common example was executed on GNU coreutils 9.11, macOS system tools (see the development guide for the exact check); BusyBox was not run for it. The use cases were executed on GNU coreutils and macOS system tools; BusyBox was not run for them.

## GNU
### About GNU yes
GNU yes is part of GNU coreutils, and this page's checks ran coreutils 9.11. It joins several arguments with spaces and repeats them as one line, and it stops quietly when the reader closes the pipe.

### GNU examples
Repeat several words as one line:

```sh
yes one two | head -n 2
```

## Apple
### About macOS yes
This is the yes in the system folders of macOS. It follows the BSD implementation.

### Apple notes
macOS `yes` repeats only the first argument: `yes one two` prints `one`. Use `printf` or `echo` in a loop, or `yes "one two"`, for a line with spaces.

## BusyBox
### About BusyBox yes
BusyBox bundles yes as an applet, and anything beyond the common options depends on how it was built. BusyBox was not run for the examples on this page.

### BusyBox notes
BusyBox `yes` repeats `y` or the text you give. Pass a single quoted argument for text with spaces.
