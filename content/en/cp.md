---
schema_version: 1
id: cp
title: cp
summary: Copy files and directories.
aliases: [gcp]
tags: [files, directories]
implementations: [gnu, apple, busybox]
updated: 2026-12-08
popularity: 1
references:
  - https://www.gnu.org/software/coreutils/manual/html_node/cp-invocation.html
  - https://man.freebsd.org/cgi/man.cgi?query=cp&sektion=1
  - https://busybox.net/downloads/BusyBox.html
  - https://manpages.ubuntu.com/manpages/resolute/man1/cp.1.html
---
## Common
### Overview
`cp` copies files. With two names it copies the first to the second; with more, the last must be an existing directory that receives the copies. It overwrites an existing target file without asking.

### Background
A `cp` command appeared in Version 1 Unix, according to the FreeBSD and macOS manuals. Today the name covers GNU cp, the cp that macOS ships, and the cp applet in BusyBox. They agree on `-R` and `-p`, and differ on archive mode `-a`, no-clobber `-n`, and update `-u`.

### Use case: How do I make a backup copy of a file?
Copy the file to a new name next to it, so you can restore it if an edit goes wrong.

```sh
cp notes.txt notes.txt.bak && ls notes.txt*
```

### Use case: How do I copy a file into a folder under a new name?
Give a path as the second name to copy into a directory and rename the copy in one step.

```sh
cp notes.txt logs/notes-copy.txt && ls logs
```

### Use case: How do I copy a file from a subfolder to here?
A single dot names the current directory, so the copy keeps its original name.

```sh
cp logs/server.log . && cat server.log
```

### Use case: How do I copy every file that matches a pattern?
The shell expands the pattern, and `cp` receives the matching names followed by the destination directory.

```sh
mkdir backup && cp *.txt *.log backup && ls backup
```

### Use case: How do I copy files into a folder that may not exist?
`mkdir -p` creates the folder and any missing parents, and does not fail if it already exists.

```sh
mkdir -p backup/2026 && cp notes.txt backup/2026/ && ls backup/2026
```

### Use case: How do I copy a file named in a list?
`xargs -I{}` runs `cp` once for each line of the list, with the line in place of `{}`.

```sh
xargs -I{} cp {} logs < list.txt && ls logs
```

### Use case: How do I copy a file whose name has spaces?
Quote the name so the shell passes it as one argument.

```sh
cp "my notes.txt" my-notes.txt && cat my-notes.txt
```

### Use case: How do I add today's date to a copy's name?
Command substitution inserts the output of `date` into the name.

```sh
cp notes.txt "notes-$(date +%Y%m%d).txt" && ls notes-*.txt
```

### Use case: How do I copy a file only if the target is missing?
`cp` has no portable no-clobber option, so test for the target first with `[ -e ... ]`.

```sh
[ -e copy.txt ] || cp notes.txt copy.txt; cat copy.txt
```

### Use case: How do I copy a file and check that it is identical?
`cmp` is silent when two files match, so its exit status decides whether `echo` runs.

```sh
cp notes.txt copy.txt && cmp notes.txt copy.txt && echo identical
```

### Use case: How do I copy a directory and everything in it?
`-R` copies directories recursively. It is the spelling POSIX defines.

```sh
cp -R logs logs-copy && ls logs-copy
```

### Use case: How do I copy a directory and keep its times and modes?
Add `-p` to `-R` to keep modification times and permissions of every file inside.

```sh
cp -pR logs logs-backup && ls logs-backup
```

### Use case: How do I copy only the contents of a directory?
A source ending in `/.` copies what is inside the directory, not the directory itself.

```sh
mkdir archive && cp -R logs/. archive && ls archive
```

### Use case: How do I keep a file's modification time when copying?
`-p` keeps the modification time, access time and permission bits where possible.

```sh
cp -p notes.txt kept.txt && ls kept.txt
```

### Use case: How do I replace one file with a copy of another?
The target is overwritten without asking and its old contents are lost.

Warning: `cp` overwrites an existing target silently. Add `-i` to be asked first, or back the target up before copying.

```sh
cp notes.txt app.log && head -n 1 app.log
```

### Use case: How do I get asked before overwriting a file?
`-i` prompts on the terminal for each target that already exists. Answer `y` to overwrite.

```sh
cp -i notes.txt app.log
```

### Examples
Copy a file to a new name and show the copy:

```sh
cp notes.txt copy.txt && cat copy.txt
```

Copy a file into an existing directory, keeping its name:

```sh
cp app.log logs/ && ls logs
```

Copy several files into a directory; the last name is the destination:

```sh short="Copy several files into the last-named directory"
cp notes.txt app.log logs && ls logs
```

### Option: -R
Copy directories recursively. `-r` is accepted by all three implementations too, but `-R` is the one POSIX defines.

### Option: -p
Preserve the modification time, access time and permission bits where possible.

### Common mistakes
`cp dir other` fails without `-R`, and `cp -R logs logs-copy` creates `logs-copy/server.log` the first time but `logs-copy/logs/server.log` if `logs-copy` already exists. A trailing slash on a source directory means different things on GNU and BSD, so avoid it when copying directories. `cp` silently overwrites; `-i` asks first on a terminal.

### Portability
The Common examples and use cases use only `-R`, `-p`, `-i` and `--`. Archive mode `-a`, no-clobber `-n` and update `-u` differ in meaning or availability between GNU, BSD and BusyBox. The Common examples were executed on GNU coreutils 9.11, macOS system tools, and BusyBox 1.37.0 (see the development guide for the exact check). The use cases were executed on GNU coreutils 9.12 and macOS system tools, except the `-i` one, which asks a question and is reviewed only; BusyBox was not available for them. They use only options that all three document.

## GNU
### About GNU cp
GNU cp is part of GNU coreutils, and this page's checks ran coreutils 9.11. It adds `-t` to name the destination directory first.

### GNU examples
Name the destination directory first with `-t`, which suits `xargs` pipelines. This option is a GNU extension:

```sh
cp -t logs notes.txt app.log && ls logs
```

## Apple
### About macOS cp
This is the cp in `/bin` on macOS. It has no `-t`, so the destination goes last. It adds `-c` to clone files on APFS, which GNU and BusyBox do not have.

### Apple notes
macOS `cp` is the BSD implementation. It has no `-t`; put the destination last. It adds `-c` to clone files on APFS, which GNU and BusyBox do not have.

## BusyBox
### About BusyBox cp
BusyBox bundles cp as an applet, and anything beyond the common options depends on how it was built. This page's examples ran on BusyBox 1.37.0.

### BusyBox notes
BusyBox `cp` supports `-R`, `-p` and `-a`; other options and GNU long spellings depend on the build.
