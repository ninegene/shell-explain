---
schema_version: 1
id: xargs
title: xargs
summary: Build and run commands from standard input.
aliases: [gxargs]
tags: [text, files, pipelines]
implementations: [gnu, apple, busybox]
updated: 2026-12-08
popularity: 2
references:
  - https://www.gnu.org/software/findutils/manual/html_node/xargs-options.html
  - https://man.freebsd.org/cgi/man.cgi?query=xargs&sektion=1
  - https://busybox.net/downloads/BusyBox.html
  - https://manpages.ubuntu.com/manpages/resolute/man1/xargs.1.html
---
## Common
### Overview
`xargs` reads words from standard input and runs a command with them as arguments. It starts as many runs as it needs to stay under the system's argument-length limit. By default words are split on blanks and newlines, so names with spaces need `-0`.

### Background
The `xargs` utility appeared in PWB Unix, the Programmer's Workbench, according to the FreeBSD and macOS manuals. It builds command lines from its input. Today the name covers GNU xargs from the findutils package, the xargs that macOS ships, and the xargs applet in BusyBox. They agree on `-n`, `-I`, `-0`, and `-r`, and differ on parallel runs with `-P` and the `-d` delimiter.

### Use case: How do I run a command on every line of input?
`xargs` turns the input lines into arguments for the command, here `echo`.

```sh
printf 'a\nb\n' | xargs echo
```

### Use case: How do I join input lines into one line?
With no command, `xargs` runs `echo`, so the items come out on one line.

```sh
printf 'a\nb\nc\n' | xargs
```

### Use case: How do I read the items from a file?
Redirect the file into `xargs`; words separated by spaces or newlines become the arguments.

```sh
xargs echo < notes.txt
```

### Use case: How do I limit the arguments per call?
`-n 2` runs the command once for every two items.

```sh
printf 'a\nb\nc\n' | xargs -n 2 echo
```

### Use case: How do I run the command once for each item?
`-I {}` marks where each item goes and runs the command once per item.

```sh
printf 'one\ntwo\n' | xargs -I {} echo item-{}
```

### Use case: How do I handle file names with spaces?
`-0` reads items separated by a null byte, which is what `find -print0` writes, so a space stays inside one name.

```sh
printf 'a b\0c\0' | xargs -0 -n 1 echo
```

### Use case: How do I search the files that find lists?
`-print0` and `-0` pass every name safely, and `grep -l` prints the files that match.

```sh
find . -name '*.log' -print0 | xargs -0 grep -l ERROR
```

### Use case: How do I copy a list of files into a folder?
`-I {}` puts each name in the `cp` call.

Warning: `cp` replaces a file of the same name in `cache/` without asking.

```sh
printf 'app.log\nnotes.txt\n' | xargs -I {} cp {} cache/ && ls cache
```

### Use case: How do I delete the files that find lists?
`find` writes null-separated names and `xargs -0 rm` removes them, so spaces in names are safe.

Warning: this deletes every listed file for good, so run the `find` alone first to see the list.

```sh
find logs -name '*.log' -print0 | xargs -0 rm && ls logs
```

### Use case: How do I do nothing when the input is empty?
`-r` skips the command when there are no input lines, instead of running it once with no arguments.

```sh
printf '' | xargs -r echo ran; echo finished
```

### Examples
Run `wc` on the files named on standard input:

```sh
printf 'app.log\nnotes.txt\n' | xargs wc -l
```

### Option: -n
Use at most this many arguments per command run.

### Option: -I
Replace the given string, such as `{}`, with each input item and run the command once per item. Input is split on newlines only.

### Option: -0
Split input on null bytes instead of blanks and newlines. Use it with `find -print0`.

### Option: -r
Skip the command when the input is empty. GNU runs the command once with no arguments without `-r`; BSD does not run it.

### Common mistakes
Without `-0`, a name with a space becomes two arguments. Without `-r`, GNU `xargs` runs the command once with no arguments for empty input, so `find ... | xargs rm` can run a bare `rm`. `xargs` runs the program directly, not through a shell, so pipes and redirections in the command do not work unless you run `sh -c`.

### Portability
The Common examples use `-n`, `-I`, `-0` and `-r`. Parallel runs with `-P` and the line-based `-d` delimiter are not portable. The Common examples were executed on GNU findutils 4.10.0, macOS system tools, and BusyBox 1.37.0 (see the development guide for the exact check). The use cases were executed on GNU findutils 4.10.0 and macOS system tools; BusyBox was not run for them. They use only options that all three document.

## GNU
### About GNU xargs
GNU xargs comes from the GNU findutils package, which also provides `find`. This page's checks ran findutils 4.10.0. It adds extensions such as `-d` to choose the input delimiter.

### GNU examples
Split input on commas with `-d`. This option is a GNU extension:

```sh
printf 'a,b,c' | xargs -d , -n 1 echo
```

## Apple
### About macOS xargs
This is the xargs in `/usr/bin` on macOS. It does not run the command for empty input and accepts `-r` silently. It has no `-d`, so convert the delimiter with `tr` first.

### Apple notes
macOS `xargs` is the BSD implementation. It does not run the command for empty input and it accepts `-r` silently. It has no `-d`; convert the delimiter with `tr` first.

## BusyBox
### About BusyBox xargs
BusyBox bundles xargs as an applet, and anything beyond the common options depends on how it was built. This page's examples ran on BusyBox 1.37.0.

### BusyBox notes
BusyBox `xargs` supported the options in the common examples in the tested build (1.37.0); other options depend on the build.
