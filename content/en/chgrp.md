---
schema_version: 1
id: chgrp
title: chgrp
summary: Change the group of files.
aliases: [gchgrp]
tags: [files, permissions]
implementations: [gnu, apple, busybox]
updated: 2026-12-12
popularity: 3
references:
  - https://www.gnu.org/software/coreutils/manual/html_node/chgrp-invocation.html
  - https://man.freebsd.org/cgi/man.cgi?query=chgrp&sektion=1
  - https://busybox.net/downloads/BusyBox.html
  - https://manpages.ubuntu.com/manpages/resolute/man1/gnuchgrp.1.html
---
## Common
### Overview
`chgrp` changes the group that a file belongs to. A group lets several users share files: the group permission bits of the file apply to its members. Normal users can only change a file to a group they belong to; the examples use your own primary group so they are safe to run.

### Background
The macOS manual says `chgrp` is expected to be POSIX.2 compatible, and gives no date. Today the name covers GNU chgrp, the chgrp that macOS ships, and the chgrp applet in BusyBox. They agree on a group and on `-R`.

### Use case: How do I set the group of a file to my own group?
Use your primary group ID.

```sh
chgrp "$(id -g)" notes.txt && echo ok
```

### Use case: How do I change the group of a folder and everything inside?
`-R` recurses.

Warning: `-R` has no undo; check the folder first.

```sh
chgrp -R "$(id -g)" projects logs && echo ok
```

### Use case: How do I check the group of a file?
`ls -l` shows the group in the fourth column.

```sh
test "$(ls -l notes.txt | awk '{print $4}')" = "$(id -gn)" && echo yes
```

### Use case: How do I give a file to another group?
You can only use groups you belong to, or you need administrator rights. Reviewed only.

Warning: the group of the file changes.

```sh
sudo chgrp staff notes.txt
```

### Examples
Set the group by name:

```sh
chgrp "$(id -gn)" app.log && echo ok
```

### Option: -R
Change the group of folders and everything inside them.

### Common mistakes
A normal user can choose only groups they belong to; any other group is refused. `chgrp -R` can touch a very large number of files, so check the path first. Changing the group does not change the permission bits: the group may still lack the access you want, which `chmod g+rw` gives. Use `chown :group` to set the group with `chown`.

### Portability
Only a numeric group and `-R` are in the Common examples. Group names and numbers work, but names can differ between machines. The Common example was executed on GNU coreutils 9.11, macOS system tools (see the development guide for the exact check); BusyBox was not run for it. The use cases were executed on GNU coreutils and macOS system tools; BusyBox was not run for them.

## GNU
### About GNU chgrp
GNU chgrp is part of GNU coreutils, and this page's checks ran coreutils 9.11. `--reference=FILE` copies the group of another file.

## Apple
### About macOS chgrp
This is the chgrp in the system folders of macOS. It follows the BSD implementation.

## BusyBox
### About BusyBox chgrp
BusyBox bundles chgrp as an applet, and anything beyond the common options depends on how it was built. BusyBox was not run for the examples on this page.

### BusyBox notes
BusyBox `chgrp` supports the options used in the Common examples. Others, and GNU long options, depend on the build.
