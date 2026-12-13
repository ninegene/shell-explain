---
schema_version: 1
id: unzip
title: unzip
summary: List, test and unpack the contents of a .zip archive.
aliases: []
tags: [files, archive, compression]
implementations: [upstream]
updated: 2026-12-09
popularity: 2
references:
  - https://infozip.sourceforge.net/UnZip.html
  - https://manpages.ubuntu.com/manpages/resolute/man1/unzip.1.html
---
## Common
### Overview
`unzip` takes files out of a `.zip` archive. Without options it unpacks everything into the current folder, so use `-d` to choose a folder. `-l` lists the contents, `-p` prints a file to the screen and `-t` tests the archive.

### Background
`unzip` is the Info-ZIP program, and the macOS build is UnZip 6.00 with changes by Apple. The tool tested here is that build.

### Use case: How do I unpack a zip file?
With no options `unzip` extracts everything into the current folder. `-q` hides the list of files.

```sh
unzip -q pack.zip && ls
```

### Use case: How do I unpack a zip file into a folder?
`-d` names the folder, which `unzip` creates if needed. This keeps a stranger's files out of your current folder.

```sh
unzip -q pack.zip -d out && ls out
```

### Use case: How do I see what is inside a zip file?
`-l` lists the files with their sizes and dates, and nothing is unpacked.

```sh
unzip -l pack.zip
```

### Use case: How do I check that a zip file is not damaged?
`-t` reads every entry and checks it. The last line gives the result.

```sh
unzip -t pack.zip | tail -n 1
```

### Use case: How do I unpack just one file?
Name the file after the archive.

```sh
unzip -q pack.zip notes.txt && ls
```

### Use case: How do I unpack only the files that match a pattern?
Quote the pattern so that `unzip` matches it against the names in the archive instead of the shell.

```sh
unzip -q pack.zip '*.txt' -d texts && ls texts
```

### Use case: How do I unpack everything except some files?
`-x` skips the names that match.

```sh
unzip -q pack.zip -x 'docs/*' -d rest && ls rest
```

### Use case: How do I unpack files without their folders?
`-j` drops the folder part of each name, so every file lands in the same place.

```sh
unzip -qj pack.zip 'docs/*' -d flat && ls flat
```

### Use case: How do I print a file from a zip file without unpacking it?
`-p` writes the file to the screen, so you can read it or pipe it onward.

```sh
unzip -p pack.zip notes.txt
```

### Use case: How do I replace files that already exist?
`-o` overwrites without asking. Without it, `unzip` asks about each file that exists.

Warning: the files on disk are overwritten with the ones from the archive.

```sh
unzip -qo pack.zip notes.txt && cat notes.txt
```

### Use case: How do I unpack without overwriting existing files?
`-n` never overwrites, and skips files that exist.

```sh
unzip -qn pack.zip notes.txt && cat notes.txt
```

### Examples
List only the names with `-Z1`:

```sh
printf data > f.txt && zip -q a.zip f.txt && unzip -Z1 a.zip
```

### Option: -d
Unpack into this folder.

### Option: -l
List the contents.

### Option: -p
Print the files to standard output.

### Option: -t
Test the archive.

### Option: -o
Replace existing files without asking.

### Option: -q
Quiet.

### Common mistakes
Unpacking an archive from someone else can write files over yours, or outside the folder with `../` in a name on old versions, so list it with `-l` first and unpack with `-d` into a new folder. When a file exists, `unzip` asks whether to replace it; `-o` replaces without asking and `-n` never replaces. A `.zip` made on another system can have names in another character set. Passwords given with `-P` are visible in the process list.

### Portability
The options above are the same on macOS and Linux with Info-ZIP. The table of the list and the text of messages differ a little between versions, so the `-t` use case, which shows the last line, is compared with blanks collapsed. The Common examples and the use cases were executed on UnZip 6.00 (macOS build) (see the development guide for the exact check). Other Info-ZIP builds were not run.

## Upstream
### About upstream unzip
This is the upstream Info-ZIP `unzip` program. It is one program everywhere; some Linux distributions need the package installed.
