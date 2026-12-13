---
schema_version: 1
id: ls
title: ls
summary: List files and directories.
aliases: [gls]
tags: [files, directories]
implementations: [gnu, apple, busybox]
updated: 2026-12-08
popularity: 1
related_guides: [big-picture]
references:
  - https://www.gnu.org/software/coreutils/manual/html_node/ls-invocation.html
  - https://man.freebsd.org/cgi/man.cgi?query=ls&sektion=1
  - https://busybox.net/downloads/BusyBox.html
  - https://manpages.ubuntu.com/manpages/resolute/man1/gnuls.1.html
---
## Common
### Overview
`ls` lists the names in a directory, or the files you name. Names are sorted, and when the output goes to a pipe or file each name is on its own line.

### Background
An `ls` command appeared in Version 1 Unix, according to the FreeBSD and macOS manuals. Today the name covers GNU ls, the ls that macOS ships, and the ls applet in BusyBox. They agree on `-a`, `-d`, `-l`, `-R`, and `-r`, and differ on colour, sorting options, and the header that `ls -R` prints for a single directory.

### Use case: How do I list hidden files?
`-a` includes names that start with a dot, together with `.` and `..`.

```sh
ls -a logs
```

### Use case: How do I list hidden files without . and ..?
`-A` shows dot files but leaves out the `.` and `..` entries.

```sh
ls -A logs
```

### Use case: How do I list only hidden files?
The pattern `.[!.]*` matches names that start with one dot and skips `.` and `..`; the shell expands it before `ls` runs.

```sh
ls -d .[!.]*
```

### Use case: How do I list only directories?
The trailing slash in the pattern matches only directories, and `-d` shows them rather than their contents.

```sh
ls -d */
```

### Use case: How do I list files of one type?
Let the shell expand a pattern. If nothing matches, `ls` reports an error for the literal pattern.

```sh
ls *.log
```

### Use case: How do I mark directories in a listing?
`-F` appends a slash to directories and a star to executable files.

```sh
ls -F
```

### Use case: How do I list a folder and everything below it?
`-R` descends into subfolders. Naming two folders keeps the output the same on every implementation.

```sh
ls -R logs projects
```

### Use case: How do I list the newest files first?
`-t` sorts by modification time, newest first.

```sh
ls -t
```

### Use case: How do I list the oldest files first?
Add `-r` to `-t` to reverse the time order.

```sh
ls -tr
```

### Use case: How do I list the biggest files first?
`-S` sorts by size, largest first. Name files with a pattern so folder sizes do not mix in.

```sh
ls -S *.txt
```

### Use case: How do I see a file's permissions?
`-l` is the long format and `cut` keeps its first ten characters, the file type and permission string.

```sh
ls -l notes.txt | cut -c1-10
```

### Use case: How do I see a folder's own permissions?
`-d` stops `ls` from listing the folder's contents, so `-l` describes the folder itself.

```sh
ls -ld logs | cut -c1-10
```

### Use case: How do I count the files in a folder?
Pipe the names to `wc -l`; each name is on its own line when the output goes to a pipe.

```sh
ls | wc -l
```

### Examples
List the current directory:

```sh
ls
```

List the contents of one directory:

```sh
ls logs
```

Reverse the sort order:

```sh
ls -r
```

### Option: -a
Include hidden entries, those whose names begin with a dot.

### Option: -d
List directories themselves rather than their contents.

### Option: -l
Use the long format: permissions, link count, owner, group, size, modification time and name. The columns are padded differently between implementations, so scripts should not parse them.

### Option: -R
List subdirectories recursively.

### Option: -r
Reverse the sort order.

### Common mistakes
Do not parse `ls` output in scripts. Names can contain spaces or newlines, and the long format varies by implementation; use a glob or `find` instead. `ls` with no operands lists the current directory, but an unmatched pattern such as `ls *.log` passes the literal text and fails if nothing matches.

### Portability
The Common examples use only `-a`, `-A`, `-d`, `-F`, `-l`, `-R`, `-r`, `-S` and `-t`, which GNU and BSD `ls` accept (BusyBox support depends on its build). With a single directory, BSD `ls -R` leaves out the header line that GNU prints. Colour and sorting options such as `--color` and `-t` differ between GNU and BSD. The plain Common examples were executed on GNU coreutils 9.11, macOS system tools, and BusyBox 1.37.0 (see the development guide for the exact check). The use cases were executed on macOS system tools and GNU coreutils 9.12; they have not been run on BusyBox. They also use `-A`, `-F`, `-S` and `-t`, which GNU and BSD `ls` share.

## GNU
### About GNU ls
GNU ls is part of GNU coreutils, and this page's checks ran coreutils 9.11. It adds options such as `--color` and `--group-directories-first`.

### GNU examples
List directories before files; this option is a GNU extension:

```sh
ls --group-directories-first
```

## Apple
### About macOS ls
This is the ls in `/bin` on macOS. Colour is enabled with `-G` instead of GNU's `--color`, and there is no `--group-directories-first`.

### Apple notes
macOS `ls` is the BSD implementation. Colour is enabled with `-G` rather than GNU's `--color`, and it has no `--group-directories-first`.

## BusyBox
### About BusyBox ls
BusyBox bundles ls as an applet, and anything beyond the common options depends on how it was built. This page's examples ran on BusyBox 1.37.0.

### BusyBox notes
BusyBox `ls` supports the options in the common examples; GNU long options and colour depend on the build.
