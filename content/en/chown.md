---
schema_version: 1
id: chown
title: chown
summary: Change the owner and group of files.
aliases: [gchown]
tags: [files, permissions]
implementations: [gnu, apple, busybox]
updated: 2026-12-12
popularity: 2
references:
  - https://www.gnu.org/software/coreutils/manual/html_node/chown-invocation.html
  - https://man.freebsd.org/cgi/man.cgi?query=chown&sektion=1
  - https://busybox.net/downloads/BusyBox.html
  - https://manpages.ubuntu.com/manpages/resolute/man1/gnuchown.1.html
---
## Common
### Overview
`chown` changes who owns a file, and with a colon, its group too. Ownership decides which permission bits apply to you. Normal users cannot give files away, so changing the owner to someone else usually needs administrator rights; the examples change a file to its current owner so that they are safe to run.

### Background
Today the name covers GNU chown, the chown that macOS ships (in `/usr/sbin`), and the chown applet in BusyBox. The macOS manual gives no date for it. They agree on `OWNER`, `OWNER:GROUP` and `-R`.

### Use case: How do I set the owner of a file to myself?
Setting the owner to yourself is always allowed.

```sh
chown "$(id -u)" notes.txt && echo ok
```

### Use case: How do I set the owner and the group together?
Separate them with a colon.

```sh
chown "$(id -u):$(id -g)" notes.txt && echo ok
```

### Use case: How do I check the owner of a file?
`ls -l` shows the owner in the third column.

```sh
test "$(ls -l notes.txt | awk '{print $3}')" = "$(id -un)" && echo yes
```

### Use case: How do I change the owner of a folder and everything inside?
`-R` recurses.

Warning: `-R` has no undo; check the folder first.

```sh
chown -R "$(id -u)" projects logs && echo ok
```

### Use case: How do I give a file to another user?
Changing to another user needs administrator rights. Reviewed only.

Warning: the file stops belonging to you.

```sh
sudo chown alice notes.txt
```

### Use case: How do I give a project folder to another user and group?
`-R` with `user:group`. Reviewed only.

Warning: every file inside changes owner.

```sh
sudo chown -R alice:staff project
```

### Examples
Set the owner and group to your own:

```sh
chown "$(id -un):$(id -gn)" app.log && echo ok
```

### Option: -R
Change the owner of folders and everything inside them.

### Common mistakes
`chown -R` on the wrong folder can change the owner of thousands of files, and it has no undo; check the path first. Be careful with `-R` and symbolic links, because a link can lead outside the folder you meant. Giving a file to another user is a one-way move for a normal user, since only an administrator can take it back. Use `chmod` for permissions; `chown` does not change them.

### Portability
Only owner, `OWNER:GROUP` and `-R` are in the Common examples, using your own IDs. The old `OWNER.GROUP` spelling with a dot is not portable. The examples use numeric IDs from `id`, which work everywhere. The Common example was executed on GNU coreutils 9.11, macOS system tools (see the development guide for the exact check); BusyBox was not run for it. The use cases were executed on GNU coreutils and macOS system tools; BusyBox was not run for them.

## GNU
### About GNU chown
GNU chown is part of GNU coreutils, and this page's checks ran coreutils 9.11. `--reference=FILE` copies the owner and group of another file.

### Option: --reference
Use the owner and group of this file instead of naming them.

## Apple
### About macOS chown
This is the chown in the system folders of macOS. It follows the BSD implementation.

### Apple notes
macOS `chown` is in `/usr/sbin`. It has `-R`, `-h` and `-L`, but not GNU's `--reference`.

## BusyBox
### About BusyBox chown
BusyBox bundles chown as an applet, and anything beyond the common options depends on how it was built. BusyBox was not run for the examples on this page.

### BusyBox notes
BusyBox `chown` supports the options used in the Common examples. Others, and GNU long options, depend on the build.
