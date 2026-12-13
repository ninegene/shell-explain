---
schema_version: 1
id: link
title: link
summary: Make a hard link with the plain two-argument form.
aliases: [glink]
tags: [files, links]
implementations: [gnu, apple, busybox]
updated: 2026-12-12
popularity: 5
references:
  - https://www.gnu.org/software/coreutils/manual/html_node/link-invocation.html
  - https://man.freebsd.org/cgi/man.cgi?query=link&sektion=1
  - https://busybox.net/downloads/BusyBox.html
  - https://manpages.ubuntu.com/manpages/resolute/man1/gnulink.1.html
---
## Common
### Overview
`link` makes a hard link: a second name for an existing file. It does exactly what `ln FILE LINKNAME` does, with no options. Most people use `ln`, which can also make symbolic links; `link` is the minimal call that mirrors the system function of the same name.

### Background
Today the name covers GNU link, the link that macOS ships, and the link applet in BusyBox. The macOS manual has no separate page for `link`, so no date is given. All three take exactly two arguments, the existing file and the new name.

### Use case: How do I make a second name for a file?
`link` makes a hard link: both names are the same file.

```sh
link notes.txt hard.txt && head -n 1 hard.txt
```

### Use case: How do I see that a change shows through both names?
Append through one name, then read the other.

```sh
link notes.txt hard.txt && echo extra >> hard.txt && tail -n 1 notes.txt
```

### Use case: How do I check that two names are the same file?
`test -ef` compares the file identity.

```sh
link notes.txt hard.txt && test notes.txt -ef hard.txt && echo same file
```

### Examples
Make a second name and list it:

```sh
link notes.txt h.txt && ls h.txt
```

### Common mistakes
`link` has no `-s`, so it cannot make a symbolic link; use `ln -s`. Both arguments must be on the same file system, and the target must not exist yet. It refuses directories on most systems. If you need options, use `ln`.

### Portability
Only the two-argument form exists, and it is the same on all three implementations. `ln` is the portable choice in scripts. The Common example was executed on GNU coreutils 9.11, macOS system tools (see the development guide for the exact check); BusyBox was not run for it. The use cases were executed on GNU coreutils and macOS system tools; BusyBox was not run for them.

## GNU
### About GNU link
GNU link is part of GNU coreutils, and this page's checks ran coreutils 9.11.

### GNU notes
GNU `link` takes exactly two arguments and no other options.

## Apple
### About macOS link
This is the link in the system folders of macOS. It follows the BSD implementation.

### Apple notes
macOS `link` takes exactly two arguments.

## BusyBox
### About BusyBox link
BusyBox bundles link as an applet, and anything beyond the common options depends on how it was built. BusyBox was not run for the examples on this page.

### BusyBox notes
BusyBox `link` takes exactly two arguments.
