---
schema_version: 1
id: mv
title: mv
summary: Move or rename files and directories.
aliases: [gmv]
tags: [files, directories]
implementations: [gnu, apple, busybox]
updated: 2026-12-08
popularity: 1
references:
  - https://www.gnu.org/software/coreutils/manual/html_node/mv-invocation.html
  - https://man.freebsd.org/cgi/man.cgi?query=mv&sektion=1
  - https://busybox.net/downloads/BusyBox.html
  - https://manpages.ubuntu.com/manpages/resolute/man1/mv.1.html
---
## Common
### Overview
`mv` renames a file or directory, or moves it into another directory. Within one file system it is a rename, so it is fast and keeps the contents. It overwrites an existing target file without asking.

### Background
A `mv` command appeared in Version 1 Unix, according to the FreeBSD and macOS manuals. Today the name covers GNU mv, the mv that macOS ships, and the mv applet in BusyBox. They agree on `-f`, and differ on no-clobber `-n`, update `-u`, and the target-directory option `-t`.

### Use case: How do I rename a directory?
Give the directory a new name; everything inside moves with it.

```sh
mv logs old-logs && ls old-logs
```

### Use case: How do I add a suffix to a file name?
Rename the file to the same name plus the suffix.

```sh
mv notes.txt notes.txt.old && ls notes.txt.old
```

### Use case: How do I move a file and rename it at the same time?
Give a path as the second name to move the file into a directory under a new name.

```sh
mv app.log logs/old.log && ls logs
```

### Use case: How do I move a file from a subfolder to here?
A single dot names the current directory, so the file keeps its name.

```sh
mv logs/server.log . && cat server.log
```

### Use case: How do I move every file that matches a pattern?
The shell expands the pattern, and `mv` receives the matching names followed by the destination directory.

```sh
mkdir archive && mv *.log archive && ls archive
```

### Use case: How do I move a file into a folder that may not exist?
`mkdir -p` creates the folder and any missing parents, and does not fail if it already exists.

```sh
mkdir -p archive/2026 && mv notes.txt archive/2026 && ls archive/2026
```

### Use case: How do I move a directory into another directory?
When the second name is an existing directory, `mv` puts the first one inside it.

```sh
mkdir archive && mv logs archive && ls archive/logs
```

### Use case: How do I move the files named in a list?
`xargs -I{}` runs `mv` once for each line of the list, with the line in place of `{}`.

```sh
xargs -I{} mv {} logs < list.txt && ls logs
```

### Use case: How do I rename a file whose name has spaces?
Quote the name so the shell passes it as one argument.

```sh
mv "my notes.txt" my-notes.txt && cat my-notes.txt
```

### Use case: How do I rename a file whose name starts with a dash?
`--` ends the options, so a name beginning with `-` is not read as an option.

```sh
mv -- -odd.txt odd.txt && ls odd.txt
```

### Use case: How do I change the extension of many files?
The shell loop strips `.txt` from each name with `${f%.txt}` and adds `.md`.

Warning: if `a.md` already exists, renaming `a.txt` replaces it without asking.

```sh
for f in *.txt; do mv "$f" "${f%.txt}.md"; done && ls *.md
```

### Use case: How do I swap the names of two files?
Move one file aside to a temporary name, then move the second into the first name, then the temporary into the second.

```sh
mv a.txt tmp.txt && mv b.txt a.txt && mv tmp.txt b.txt && cat a.txt b.txt
```

### Use case: How do I move a file only if the target is missing?
`mv` has no portable no-clobber option, so test for the target first with `[ -e ... ]`.

```sh
[ -e renamed.txt ] || mv notes.txt renamed.txt; ls notes.txt renamed.txt
```

### Use case: How do I replace a file without being asked?
`-f` overwrites the target without prompting.

Warning: the old contents of the target are lost and cannot be restored.

```sh
mv -f notes.txt app.log && head -n 1 app.log
```

### Use case: How do I get asked before overwriting a file?
`-i` prompts on the terminal for each target that already exists. Answer `y` to overwrite.

```sh
mv -i notes.txt app.log
```

### Examples
Rename a file and show that the contents moved with it:

```sh
mv notes.txt renamed.txt && head -n 1 renamed.txt
```

Move a file into an existing directory:

```sh
mv app.log logs/ && ls logs
```

Move several files into a directory; the last name is the destination:

```sh short="Move several files into the last-named directory"
mv app.log notes.txt logs && ls logs
```

### Option: -f
Overwrite the target without prompting, even if `-i` appeared earlier.

### Common mistakes
`mv a b` overwrites `b` silently, and when `b` is an existing directory it moves `a` inside it instead of renaming. Moving across file systems copies and then deletes, so an interrupted move can leave both. Use `-i` to be asked before overwriting.

### Portability
The Common examples and use cases use only `-f`, `-i` and `--`. No-clobber `-n`, update `-u` and the target-directory option `-t` differ or are missing between implementations. The Common examples were executed on GNU coreutils 9.11, macOS system tools, and BusyBox 1.37.0 (see the development guide for the exact check). The use cases were executed on GNU coreutils 9.12 and macOS system tools, except the `-i` one, which asks a question and is reviewed only; BusyBox was not available for them. They use only options that all three document. Several of them read files made by a test-only setup, so the commands are shown without it.

## GNU
### About GNU mv
GNU mv is part of GNU coreutils, and this page's checks ran coreutils 9.11. It adds `-t` to name the destination directory first.

### GNU examples
Name the destination directory first with `-t`. This option is a GNU extension:

```sh
mv -t logs notes.txt app.log && ls logs
```

## Apple
### About macOS mv
This is the mv in `/bin` on macOS. It has no `-t`, so the destination goes last.

### Apple notes
macOS `mv` is the BSD implementation. It has no `-t`; put the destination last.

## BusyBox
### About BusyBox mv
BusyBox bundles mv as an applet, and anything beyond the common options depends on how it was built. This page's examples ran on BusyBox 1.37.0.

### BusyBox notes
BusyBox `mv` supports `-f` and `-i`; GNU long options depend on the build.
