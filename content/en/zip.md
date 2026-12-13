---
schema_version: 1
id: zip
title: zip
summary: Pack files and folders into a .zip archive.
aliases: []
tags: [files, archive, compression]
implementations: [upstream]
updated: 2026-12-09
popularity: 2
references:
  - https://infozip.sourceforge.net/Zip.html
  - https://manpages.ubuntu.com/manpages/resolute/man1/zip.1.html
---
## Common
### Overview
`zip` collects files into one `.zip` archive and compresses them. The format is understood on every operating system, so it is the usual way to send a folder to someone on Windows. `zip` adds to an existing archive, and `unzip` takes things out.

### Background
`zip` is the Info-ZIP program, and the macOS build is Info-ZIP Zip 3.0 with changes by Apple. The tool tested here is that build.

### Use case: How do I make a zip archive of a file?
Name the archive first, then the files to put in it. `-q` keeps `zip` quiet; `unzip -Z1` lists the names inside.

```sh
zip -q notes.zip notes.txt && unzip -Z1 notes.zip
```

### Use case: How do I zip several files?
List them all after the archive name.

```sh
zip -q files.zip notes.txt todo.txt && unzip -Z1 files.zip
```

### Use case: How do I zip a folder?
`-r` adds the folder and everything inside it. Without `-r` only an empty folder entry is stored.

```sh
zip -qr docs.zip docs && unzip -Z1 docs.zip
```

### Use case: How do I zip the contents of a folder without the folder name?
Change into the folder, then zip `.`. The parentheses keep the `cd` from changing your shell's folder.

```sh
(cd docs && zip -qr ../contents.zip .) && unzip -Z1 contents.zip
```

### Use case: How do I leave some files out of the archive?
`-x` takes patterns to skip. Quote them so that `zip` matches them itself, including files in sub-folders.

```sh
zip -qr docs.zip docs -x '*.tmp' && unzip -Z1 docs.zip
```

### Use case: How do I zip the files named in a list?
`-@` reads one file name per line from standard input, so it works at the end of a pipe such as `find`.

```sh
printf 'notes.txt\ntodo.txt\n' | zip -q -@ listed.zip && unzip -Z1 listed.zip
```

### Use case: How do I add a file to an existing archive?
`zip` adds to an archive that is already there instead of replacing it.

```sh
zip -q notes.zip todo.txt && unzip -Z1 notes.zip
```

### Use case: How do I update an archive after files changed?
`-u` adds new files and replaces entries that are newer on disk, and leaves the rest alone.

```sh
zip -qru docs.zip docs && unzip -Z1 docs.zip
```

### Use case: How do I remove a file from an archive?
`-d` deletes the named entries from the archive. The file on disk is not touched.

Warning: the entry is removed from the archive for good.

```sh
zip -dq files.zip todo.txt && unzip -Z1 files.zip
```

### Use case: How do I make a fresh archive instead of adding to one?
Delete the old archive first, because `zip` keeps what is already in it.

Warning: the existing `notes.zip` is deleted.

```sh
rm -f notes.zip && zip -q notes.zip todo.txt && unzip -Z1 notes.zip
```

### Examples
Store files without their folder names, with `-j` (junk the paths):

```sh
mkdir d && printf x > d/g && zip -q -j c.zip d/g && unzip -Z1 c.zip
```

### Option: -r
Include the contents of folders.

### Option: -j
Do not store the folder part of names.

### Option: -q
Quiet: no list of files added.

### Option: -d
Delete entries from an archive.

### Common mistakes
Without `-r`, `zip` stores a folder as an empty entry and none of its files. `zip` adds to an existing archive and does not replace it, so old entries stay; delete the archive first for a fresh one, or use `-d` to remove entries. The archive does not keep Unix owners, and permissions only as far as the version supports. Names with `*` or spaces need quotes. A password given with `-P` is visible to other users in the process list, and the old zip encryption is weak: do not use it for secrets.

### Portability
The options above are the same in the Info-ZIP versions on macOS and Linux. Other programs that make `.zip` files, such as `bsdtar` and Python's `zipfile`, have different options. The Common examples and the use cases were executed on Info-ZIP Zip 3.0 (macOS build) (see the development guide for the exact check). Other Info-ZIP builds were not run.

## Upstream
### About upstream zip
This is the upstream Info-ZIP `zip` program. It is one program everywhere; some Linux distributions need the package installed.
