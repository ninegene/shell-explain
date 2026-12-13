---
schema_version: 1
id: mkdir
title: mkdir
summary: Create directories.
aliases: [gmkdir]
tags: [files, directories]
implementations: [gnu, apple, busybox]
updated: 2026-12-08
popularity: 1
references:
  - https://www.gnu.org/software/coreutils/manual/html_node/mkdir-invocation.html
  - https://man.freebsd.org/cgi/man.cgi?query=mkdir&sektion=1
  - https://busybox.net/downloads/BusyBox.html
  - https://manpages.ubuntu.com/manpages/resolute/man1/gnumkdir.1.html
---
## Common
### Overview
`mkdir` creates the directories you name. It fails if a directory already exists or if a parent directory is missing, unless you use `-p`.

### Background
A `mkdir` command appeared in Version 1 Unix, according to the FreeBSD and macOS manuals. Today the name covers GNU mkdir, the mkdir that macOS ships, and the mkdir applet in BusyBox. They agree on `-p` and `-m` with an octal mode, and differ on the wording and availability of `-v`.

### Use case: How do I create a directory?
`mkdir` creates it and prints nothing; `ls -d` confirms it exists.

```sh
mkdir reports && ls -d reports
```

### Use case: How do I create nested directories in one step?
`-p` creates every missing parent.

```sh
mkdir -p reports/2026/q1 && ls reports/2026
```

### Use case: How do I create several directories at once?
List all the names after `mkdir`.

```sh
mkdir one two && ls -d one two
```

### Use case: How do I create a project folder layout?
Name each path under a parent; `-p` creates the parent once.

```sh
mkdir -p project/src project/docs project/tests && ls project
```

### Use case: How do I make sure a directory exists?
`-p` succeeds quietly when the directory is already there, so the command is safe to repeat.

```sh
mkdir -p cache && echo ok
```

### Use case: How do I create a directory only I can use?
`-m 700` sets the permission bits at creation; `cut` shows the first ten characters of the listing.

```sh
mkdir -m 700 private && ls -ld private | cut -c1-10
```

### Use case: How do I create a directory the group can write to?
`-m 775` gives the owner and group full access and others read access.

```sh
mkdir -m 775 shared && ls -ld shared | cut -c1-10
```

### Use case: How do I create a directory with a space in its name?
Quote the name, or `mkdir` creates one directory per word.

```sh
mkdir "my docs" && ls -d "my docs"
```

### Use case: How do I create a directory named after today's date?
Command substitution puts the date into the name.

```sh
mkdir "backup-$(date +%Y-%m-%d)" && ls -d backup-*
```

### Use case: How do I create a directory and move into it?
`&&` runs `cd` only when `mkdir` succeeded.

```sh
mkdir work && cd work && pwd
```

### Use case: How do I tell whether a directory already exists?
`[ -d logs ]` is true when `logs` is an existing directory, and it creates nothing.

```sh
[ -d logs ] && echo "already exists"
```

### Use case: How do I create the folder before writing a file into it?
Create the parents first, then redirect into the new path.

```sh
mkdir -p out/data && echo hi > out/data/result.txt && cat out/data/result.txt
```

### Use case: How do I create one directory per month?
A `for` loop calls `mkdir -p` for each name.

```sh
for m in 01 02 03; do mkdir -p "2026/$m"; done && ls 2026
```

### Examples
Create a directory tree and list what was made:

```sh
mkdir -p a/b/c && find a | sort
```

### Option: -p
Create missing parent directories and do not fail when the target already exists.

### Option: -m
Set the permission bits of the new directory, as in `-m 700`. Parents created by `-p` use the default permissions.

### Common mistakes
Without `-p`, `mkdir a/b/c` fails when `a/b` does not exist, and `mkdir logs` fails when `logs` exists. Quote names that contain spaces, or `mkdir my docs` creates two directories.

### Portability
Only `-p` and `-m` with an octal mode are in the Common examples. The verbose option `-v` prints different text on GNU and BSD, and not every BusyBox build has it. The Common examples and use cases were executed on GNU coreutils 9.12 and the macOS system tools; BusyBox was not available for this run, so its behavior is unchecked beyond the options it documents.

## GNU
### About GNU mkdir
GNU mkdir is part of GNU coreutils, and this page's checks ran coreutils 9.12. With `-v` it prints a sentence for every directory created.

### GNU examples
Print a line for every directory created; the wording is specific to GNU:

```sh
mkdir -pv reports/2026/q2
```

## Apple
### About macOS mkdir
This is the mkdir in `/bin` on macOS. With `-v` it prints just the path of each directory created.

### Apple notes
macOS `mkdir` is the BSD implementation. `-v` prints just the path of each directory created rather than GNU's sentence.

## BusyBox
### About BusyBox mkdir
BusyBox bundles mkdir as an applet, and anything beyond the common options depends on how it was built. BusyBox behavior is documented but was not executed in the latest check.

### BusyBox notes
BusyBox `mkdir` supports `-p` and `-m`; `-v` and GNU long options depend on the build.
