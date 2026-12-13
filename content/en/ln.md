---
schema_version: 1
id: ln
title: ln
summary: Make hard links and symbolic links to files.
aliases: [gln]
tags: [files, links]
implementations: [gnu, apple, busybox]
updated: 2026-12-10
popularity: 2
references:
  - https://www.gnu.org/software/coreutils/manual/html_node/ln-invocation.html
  - https://man.freebsd.org/cgi/man.cgi?query=ln&sektion=1
  - https://busybox.net/downloads/BusyBox.html
  - https://manpages.ubuntu.com/manpages/resolute/man1/gnuln.1.html
---
## Common
### Overview
`ln` gives a file a second name. Without options it makes a hard link, another name for the same file. With `-s` it makes a symbolic link, a small file that holds a path to somewhere else. The first argument is the existing target and the second is the new name.

### Background
An `ln` command appeared in Version 1 AT&T UNIX, according to the macOS manual. Today the name covers GNU ln, the ln that macOS ships, and the ln applet in BusyBox. They agree on `-s` and `-f`; the options for relative links and for replacing links differ.

### Use case: How do I make a symbolic link to a file?
`-s` makes a link that points to the name you give.

```sh
ln -s notes.txt link.txt && head -n 1 link.txt
```

### Use case: How do I tell whether a name is a symbolic link?
`test -L` is true for a symbolic link, even a broken one.

```sh
ln -s notes.txt link.txt && test -L link.txt && echo symlink
```

### Use case: How do I see where a link points?
`readlink` prints the target of the link.

```sh
ln -s notes.txt link && readlink link
```

### Use case: How do I make a hard link?
Without `-s` both names are the same file, so a change made through one shows in the other.

```sh
ln notes.txt copy.txt && echo extra >> copy.txt && tail -n 1 notes.txt
```

### Use case: How do I link to a file in the parent folder?
A relative target is read from the folder that holds the link, not from where you ran `ln`. The folder `projects/` must already exist.

```sh
ln -s ../notes.txt projects/notes.txt && head -n 1 projects/notes.txt
```

### Use case: How do I link to a folder?
The link works like the folder it points at.

```sh
ln -s logs latest && ls latest
```

### Use case: How do I replace an existing link?
`-f` removes the old link first.

Warning: the old link is removed.

```sh
ln -s notes.txt current && ln -sf app.log current && head -n 1 current
```

### Use case: How do I remove a link without removing the file?
`rm` on a link removes the link only.

```sh
ln -s notes.txt link.txt && rm link.txt && ls notes.txt
```

### Examples
Find out that a link points at nothing, because `test -e` follows the link:

```sh
ln -s missing.txt broken && { test -e broken || echo broken link; }
```

### Option: -s
Make a symbolic link instead of a hard link.

### Option: -f
Replace the new name if it already exists, instead of failing.

### Common mistakes
A relative symbolic link is stored as written. `ln -s notes.txt projects/notes.txt` points at `projects/notes.txt` itself, not at `notes.txt` in the parent folder, so the link is broken; write `../notes.txt` or an absolute path. Hard links cannot cross file systems, and most systems do not let you hard-link a directory. Deleting the target of a symbolic link leaves a broken link behind; deleting one name of a hard link leaves the file reachable through the others.

### Portability
Only `-s` and `-f` are in the Common examples. Options such as `-r` (relative links), `-T`, `-n` and `-v` differ in spelling or meaning between implementations. The Common examples were executed on GNU coreutils 9.11, macOS system tools, and BusyBox 1.37.0 (see the development guide for the exact check). The use cases were executed on GNU coreutils and macOS system tools; BusyBox was not run for them. They use only options that GNU, macOS and BusyBox document.

## GNU
### About GNU ln
GNU ln is part of GNU coreutils, and this page's checks ran coreutils 9.11. It can make a link relative to the link's own folder with `-r`.

### GNU examples
Make a symbolic link whose target is rewritten relative to the link's folder, so it keeps working if the whole tree moves:

```sh
ln -sr notes.txt projects/notes.txt && head -n 1 projects/notes.txt
```

### Option: -r, --relative
With `-s`, store the target as a path relative to the folder that contains the link.

## Apple
### About macOS ln
This is the ln in `/bin` on macOS. It follows the BSD implementation, which has no `-r` option for relative links.

### Apple notes
macOS `ln` has no `-r`; write the relative target yourself, as in `ln -s ../notes.txt projects/notes.txt`. The `-F` option, which can replace an empty directory, is a BSD extension.

## BusyBox
### About BusyBox ln
BusyBox bundles ln as an applet, and anything beyond the common options depends on how it was built. This page's examples ran on BusyBox 1.37.0.

### BusyBox notes
BusyBox `ln` supports `-s` and `-f`. GNU long options and `-r` depend on the build.
