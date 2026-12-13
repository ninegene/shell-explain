---
schema_version: 1
id: rm
title: rm
summary: Remove files and directories.
aliases: [grm]
tags: [files, directories]
implementations: [gnu, apple, busybox]
updated: 2026-12-08
popularity: 1
references:
  - https://www.gnu.org/software/coreutils/manual/html_node/rm-invocation.html
  - https://man.freebsd.org/cgi/man.cgi?query=rm&sektion=1
  - https://busybox.net/downloads/BusyBox.html
  - https://manpages.ubuntu.com/manpages/resolute/man1/rm.1.html
---
## Common
### Overview
`rm` deletes the files you name. It does not move them to a trash, so a deleted file is gone. Directories need `-r`.

### Background
An `rm` command appeared in Version 1 Unix, according to the FreeBSD and macOS manuals. Today the name covers GNU rm, the rm that macOS ships, and the rm applet in BusyBox. They agree on `-r` and `-f`, and differ on interactive `-i`, verbose `-v`, and the empty-directory option `-d`.

### Use case: How do I delete a file?
`rm` removes the file and prints nothing. There is no trash, so the file is gone.

Warning: the file cannot be recovered; check the name first.

```sh
rm app.log && ls
```

### Use case: How do I delete several files at once?
List every name after `rm`.

Warning: deleted files do not go to a trash and cannot be recovered.

```sh
rm app.log notes.txt && ls
```

### Use case: How do I delete files that match a pattern?
The shell expands `*.log` to every matching name before `rm` runs.

Warning: a pattern can match more than you expect; run `ls` with the same pattern first.

```sh
rm *.log && ls
```

### Use case: How do I preview which files a pattern matches?
List the pattern with `ls` before you delete, then run `rm` with the same pattern.

Warning: the delete step cannot be undone.

```sh
ls *.log
rm *.log
ls
```

### Use case: How do I delete a directory and its contents?
`-r` makes `rm` descend into the directory and remove everything inside it, then the directory.

Warning: everything under the directory is deleted without asking.

```sh
rm -r logs && ls
```

### Use case: How do I delete a directory that may not exist?
`-f` hides the error for a missing path and keeps the exit status zero, which suits scripts.

Warning: `-r` deletes recursively and `-f` never asks; never pass an unchecked variable.

```sh
rm -rf build && echo clean
```

### Use case: How do I empty a directory but keep it?
Expand the contents with a pattern so the directory itself stays.

Warning: hidden files that start with a dot are not matched by `*`.

```sh
rm logs/* && ls -d logs
```

### Use case: How do I delete a file with spaces in its name?
Quote the name so the shell passes it as one argument.

Warning: deleted files do not go to a trash and cannot be recovered.

```sh
rm "my notes.txt" && ls
```

### Use case: How do I delete a file whose name starts with a dash?
`--` ends option parsing, so `-file.txt` is read as a name and not as options.

Warning: deleted files do not go to a trash and cannot be recovered.

```sh
rm -- -file.txt && ls
```

### Use case: How do I delete a symlink without touching its target?
`rm` on a link removes the link only; the file it points to stays.

Warning: the link itself is deleted for good.

```sh
rm link.txt && ls notes.txt
```

### Use case: How do I delete files older than 30 days?
`find` picks files by age and `-exec rm {} +` removes them in batches.

Warning: check the selection first by running the same `find` without `-exec`.

```sh
find . -name '*.log' -mtime +30 -exec rm {} +
ls *.log
```

### Use case: How do I delete the files listed in a text file?
`xargs` turns each line of the list into an argument for `rm`.

Warning: this breaks on names with spaces or quotes, and every listed file is deleted.

```sh
xargs rm < list.txt && ls
```

### Use case: How do I confirm each deletion?
`-i` asks before every file and removes it only after you answer `y`. It reads from the terminal.

```sh
rm -i notes.txt
```

### Examples
Ignore a file that does not exist, with no error and a zero exit status:

```sh short="Ignore a file that does not exist (-f)"
rm -f missing.txt && echo done
```

### Option: -r
Remove directories and their contents recursively. `-R` is accepted too.

### Option: -f
Never prompt, and do not complain about files that do not exist.

### Common mistakes
There is no undo. Check a pattern with `ls` before you pass it to `rm`, quote or escape names that contain spaces, and be careful with variables that may be empty: `rm -rf $DIR/` with an empty `DIR` aims at `/`. Use `--` before names that start with a dash, as in `rm -- -file`.

### Portability
The Common examples and use cases use `-r`, `-f`, `-i` and `--`. Verbose `-v` and the empty-directory option `-d` behave differently or are missing between implementations, so they are left out. The Common examples and use cases were executed on GNU coreutils 9.12 and the macOS system tools, except the `-i` one, which asks a question and is reviewed only; BusyBox was not available for this run, so its behavior is unchecked beyond the options it documents.

## GNU
### About GNU rm
GNU rm is part of GNU coreutils, and this page's checks ran coreutils 9.12. It accepts `-I`, which asks once before removing many files or recursing.

### GNU examples
Ask once before removing more than three files or recursing; `-I` is a safer habit than `-f`. GNU and macOS accept it, but BusyBox may not. The question is read from the terminal, so only the quiet case is shown:

```sh
rm -I app.log && ls
```

## Apple
### About macOS rm
This is the rm in `/bin` on macOS. It also accepts `-I`, and adds `-P` to overwrite files before deleting and `-W` to undelete on file systems that support it, which GNU does not have.

### Apple notes
macOS `rm` is the BSD implementation. It also accepts `-I`, and adds `-P` to overwrite files before deleting and `-W` to undelete on file systems that support it, which GNU does not have.

## BusyBox
### About BusyBox rm
BusyBox bundles rm as an applet, and anything beyond the common options depends on how it was built. BusyBox behavior is documented but was not executed in the latest check.

### BusyBox notes
BusyBox `rm` supports `-r`, `-f` and `-i`; GNU long options depend on the build.
