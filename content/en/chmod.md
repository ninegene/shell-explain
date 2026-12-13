---
schema_version: 1
id: chmod
title: chmod
summary: Change file and directory permissions.
aliases: [gchmod]
tags: [files, permissions]
implementations: [gnu, apple, busybox]
updated: 2026-12-08
popularity: 1
references:
  - https://www.gnu.org/software/coreutils/manual/html_node/chmod-invocation.html
  - https://man.freebsd.org/cgi/man.cgi?query=chmod&sektion=1
  - https://busybox.net/downloads/BusyBox.html
  - https://manpages.ubuntu.com/manpages/resolute/man1/gnuchmod.1.html
---
## Common
### Overview
`chmod` changes who can read, write or run a file. A mode is either an octal number such as `644` or a symbolic change such as `u+x`. Only the owner of a file, or root, can change its mode.

### Background
A `chmod` command appeared in Version 1 Unix, according to the FreeBSD and macOS manuals. Today the name covers GNU chmod, the chmod that macOS ships, and the chmod applet in BusyBox. They agree on octal modes, the classes `u`, `g`, `o`, and `a`, the operators `+`, `-`, and `=`, and `-R`, and differ on GNU-only options such as `--reference`.

### Use case: How do I make a script executable and run it?
Add the execute bit for the owner, then run the file by path. Without it the shell answers "Permission denied".

```sh
chmod u+x script.sh && ./script.sh
```

### Use case: How do I make a file read-only?
Remove the write bit for everyone. The owner can still change the mode back.

```sh
chmod a-w notes.txt && ls -l notes.txt | cut -c1-10
```

### Use case: How do I let my group edit a file?
Add write permission for the group only; the owner and others keep what they had.

```sh
chmod g+w notes.txt && ls -l notes.txt | cut -c1-10
```

### Use case: How do I stop other users from reading a file?
Remove read access from the group and from others with `go-r`.

```sh
chmod go-r app.log && ls -l app.log | cut -c1-10
```

### Use case: How do I make a file readable by everyone?
Add read access for all three classes, for example after a file was created private.

```sh
chmod a+r notes.txt && ls -l notes.txt | cut -c1-10
```

### Use case: How do I remove all access for other users?
An empty list after `=` clears the class, so `o=` leaves others with no permissions.

```sh
chmod o= app.log && ls -l app.log | cut -c1-10
```

### Use case: How do I set exact permissions for each class at once?
Use `=` with a comma-separated list to state the final permissions instead of adding or removing bits.

```sh
chmod u=rw,go=r notes.txt && ls -l notes.txt | cut -c1-10
```

### Use case: How do I make a folder private to me?
A folder needs the execute bit to be entered, so `700` gives the owner read, write and enter, and nobody else anything.

```sh
chmod 700 cache && ls -ld cache | cut -c1-10
```

### Use case: How do I make a folder that my group can write to?
`775` gives the owner and group full access and others read and enter only.

```sh
chmod 775 projects && ls -ld projects | cut -c1-10
```

### Use case: How do I make a folder and everything in it private?
`-R` applies the mode to the folder and every file and folder below it, which also makes the files executable.

Warning: `-R` touches every file below the folder, and a wrong mode such as 777 or 000 can lock you out or expose files. Check the path first.

```sh
chmod -R 700 logs && ls -ld logs logs/server.log | cut -c1-10
```

### Use case: How do I make folders enterable without making files executable?
The capital `X` adds the execute bit only to folders (and files that already have it), so one command suits a whole tree.

```sh
chmod -R u+rwX,go+rX site && ls -ld site site/css site/index.html | cut -c1-10
```

### Use case: How do I give folders and files different modes?
Let `find` pick folders and files separately, since one octal mode rarely fits both. The `+` form runs `chmod` on batches of names.

Warning: `find ... -exec chmod` changes every match under `site`; run `find site -type d` first to see what it will touch.

```sh
find site -type d -exec chmod 755 {} +
find site -type f -exec chmod 644 {} +
ls -ld site site/css site/index.html | cut -c1-10
```

### Use case: How do I remove the execute permission from a file?
Clear the execute bit for all classes, so the file can no longer be run as a program.

```sh
chmod a-x tool.sh && ls -l tool.sh | cut -c1-10
```

### Examples
Give the owner read and write access and nobody else; the digits are owner, group and others, where read is 4, write is 2 and execute is 1. `ls -l` and `cut` show the resulting permission string:

```sh
chmod 600 notes.txt && ls -l notes.txt | cut -c1-10
```

Add execute permission for the owner only:

```sh
chmod u+x notes.txt && ls -l notes.txt | cut -c1-10
```

Make a file executable for everyone:

```sh
chmod a+x notes.txt && ls -l notes.txt | cut -c1-10
```

### Option: -R
Apply the change to a directory and everything inside it. Modes that make sense for directories, such as the execute bit, are rarely right for plain files.

### Common mistakes
`chmod -R 777` makes everything writable by everyone and is almost never the fix. Use `chmod -R u+rwX,go+rX` to give directories the execute bit without making every file executable; GNU and BSD `chmod` accept the capital `X`. A symbolic `+x` without a class depends on the `umask`, so name the class (`u+x`, `a+x`) when the result matters.

### Portability
The Common examples use octal modes, the classes `u`, `g`, `o` and `a`, the operators `+`, `-` and `=`, and `-R`. GNU `--reference`, `--changes` and `--preserve-root` are not available in the other implementations. The plain Common examples were executed on GNU coreutils 9.11, macOS system tools, and BusyBox 1.37.0 (see the development guide for the exact check). The use cases were executed on macOS system tools and GNU coreutils 9.12; they have not been run on BusyBox, whose support for the capital `X` is unconfirmed.

## GNU
### About GNU chmod
GNU chmod is part of GNU coreutils, and this page's checks ran coreutils 9.11. It adds long options such as `--reference`, `--changes`, and `--preserve-root`.

### GNU examples
Copy the mode of another file with `--reference`. This option is a GNU extension:

```sh
chmod --reference=app.log notes.txt && ls -l notes.txt | cut -c1-10
```

## Apple
### About macOS chmod
This is the chmod in `/bin` on macOS. It has no `--reference`, so read a mode with `stat` or `ls -l` and set it explicitly. It supports ACL entries with `+a` and `-a`, which GNU and BusyBox do not.

### Apple notes
macOS `chmod` is the BSD implementation. It has no `--reference`; read the mode with `stat` or `ls -l` and set it explicitly. It also supports ACL entries with `+a` and `-a`, which GNU and BusyBox do not.

## BusyBox
### About BusyBox chmod
BusyBox bundles chmod as an applet, and anything beyond the common options depends on how it was built. This page's examples ran on BusyBox 1.37.0.

### BusyBox notes
BusyBox `chmod` supports octal and symbolic modes and `-R`; GNU long options depend on the build.
