---
schema_version: 1
id: tar
title: tar
summary: Create, list and extract archive files.
aliases: [gtar]
tags: [files, compression, archive]
implementations: [gnu, apple, busybox]
updated: 2026-12-12
popularity: 1
references:
  - https://www.gnu.org/software/tar/manual/tar.html
  - https://man.freebsd.org/cgi/man.cgi?query=bsdtar&sektion=1
  - https://busybox.net/downloads/BusyBox.html
  - https://manpages.ubuntu.com/manpages/resolute/man1/tar.1.html
---
## Common
### Overview
`tar` bundles files and directories into one archive file, lists an archive, or extracts it. One mode letter chooses the job: `-c` creates, `-t` lists and `-x` extracts. `-f` names the archive, and `-z` compresses with gzip.

### Background
A `tar` command appeared in Seventh Edition Unix, released in January 1979, according to the FreeBSD and macOS manuals. Many implementations since then extended the file format. John Gilmore's public-domain pdtar, from about November 1987, was influential and formed the basis of GNU tar. The macOS manual says the macOS tar is a complete re-implementation based on the libarchive library, first released with FreeBSD 5.4 in May 2005. Today the name covers GNU tar, the bsdtar that macOS ships, and the tar applet in BusyBox. They agree on `-c`, `-t`, `-x`, `-f`, `-z`, `-C`, `-O`, and `--exclude`, and differ on `-J`, `--transform`, and other long options.

### Use case: How do I create an archive from a directory?
`-c` creates, `-f` names the archive, and the directory goes last. `tar -tf` then lists what went in.

Warning: an archive with the same name is overwritten.

```sh
tar -cf logs.tar logs && tar -tf logs.tar
```

### Use case: How do I create a compressed archive?
Add `-z` to compress with gzip. The same flag lists a compressed archive.

Warning: an archive with the same name is overwritten.

```sh
tar -czf logs.tgz logs && tar -tzf logs.tgz
```

### Use case: How do I archive only some named files?
Name each file after the archive. Directories are included with everything below them.

```sh
tar -cf backup.tar app.log notes.txt && tar -tf backup.tar
```

### Use case: How do I leave some files out of an archive?
`--exclude` takes a pattern. Quote it so the shell does not expand it, and put it before the names it applies to.

```sh
tar --exclude='*.log' -cf logs.tar logs && tar -tf logs.tar
```

### Use case: How do I list what is inside an archive?
`-t` lists the members without extracting anything. Do this first with an archive you did not make.

```sh
tar -tf logs.tar
```

### Use case: How do I list files with sizes and dates?
`-v` adds permissions, sizes and dates to the listing. The exact columns differ between GNU tar and bsdtar.

```sh
tar -tvf logs.tar
```

### Use case: How do I extract an archive into the current directory?
`-x` extracts every member under its stored name.

Warning: files that already exist are overwritten. List the archive first and extract into an empty directory when unsure.

```sh
tar -xf logs.tar && ls logs
```

### Use case: How do I extract an archive into another directory?
`-C` changes directory before extracting. The target must already exist.

```sh
mkdir restore && tar -xf logs.tar -C restore && ls restore/logs
```

### Use case: How do I extract a compressed archive?
Add `-z` for a gzip archive such as `.tgz` or `.tar.gz`.

Warning: files that already exist are overwritten.

```sh
tar -xzf logs.tgz && ls logs
```

### Use case: How do I extract just one file from an archive?
Name the member after the archive name, spelled exactly as `tar -t` shows it.

```sh
tar -xf logs.tar logs/server.log && cat logs/server.log
```

### Use case: How do I print one file from an archive without extracting?
`-O` sends the member to standard output instead of writing a file.

```sh
tar -xOf logs.tar logs/server.log
```

### Use case: How do I archive a directory without its folder name?
`-C logs .` archives the contents of `logs`, so extracting does not create a `logs` folder. Members are stored with a `./` prefix.

```sh
tar -cf contents.tar -C logs . && tar -tf contents.tar
```

### Use case: How do I put the date in the archive name?
Command substitution runs `date` and inserts the result into the file name.

```sh
tar -czf "backup-$(date +%F).tgz" logs && ls backup-*.tgz
```

### Use case: How do I copy a directory tree with tar?
Write the archive to standard output with `-f -` and read it with `-x` on the other side of a pipe. The copy follows your umask unless you add `-p` to the extracting `tar`.

```sh
mkdir copy && tar -cf - logs | tar -xf - -C copy && ls copy/logs
```

### Use case: How do I check that a compressed archive is readable?
Listing reads the whole archive, so an error means the file is damaged or truncated. Standard output is discarded; only errors show.

```sh
tar -tzf logs.tgz > /dev/null && echo ok
```

### Examples
Create a compressed archive of two files and list it:

```sh short="Create a gzip archive of two files and list it"
tar -czf backup.tgz app.log notes.txt && tar -tzf backup.tgz
```

### Option: -c
Create a new archive from the files and directories named.

### Option: -t
List the members of an archive.

### Option: -x
Extract members. With names after the archive name, extract only those.

### Option: -f
The next argument is the archive file name. Without it, `tar` uses a device or standard input and output, depending on the build.

### Option: -z
Filter the archive through gzip.

### Common mistakes
Extracting an untrusted archive can write outside the target directory; list it first. A leading slash or `..` in member names is stripped or refused differently between implementations. Always put the archive name straight after `-f`, as in `-cf name.tar`, never `-fc name.tar`.

### Portability
The Common examples use `-c`, `-t`, `-x`, `-f`, `-z`, `-C`, `-O` and `--exclude`. macOS ships `bsdtar` from libarchive, which also reads many other formats. GNU tar adds `-J`, `--transform` and many other long options, and BusyBox builds enable only a subset. The Common examples and use cases were executed on GNU tar 1.35 and the macOS system tar (bsdtar); the use cases were not run on BusyBox. A listing's columns (`-tv`) and the `./` prefix of `-C dir .` members can differ between implementations.

## GNU
### About GNU tar
GNU tar is the GNU Project's tar. It adds `-J`, `--transform`, and many other long options.

### GNU examples
Rename members while archiving with `--transform`, a sed-style expression. This option is a GNU extension:

```sh
tar -cf logs.tar --transform 's,^logs,archive,' logs && tar -tf logs.tar
```

## Apple
### About macOS tar
On macOS, `/usr/bin/tar` is a link to `bsdtar`, which this page's check reported as bsdtar 3.5.3 with libarchive 3.7.4. It also reads many other archive formats.

### Apple notes
macOS `tar` is `bsdtar` from libarchive. It lists the same member names for the common examples but supports different long options and formats than GNU tar.

## BusyBox
### About BusyBox tar
BusyBox bundles tar as an applet, and anything beyond the common options depends on how it was built. BusyBox was not run for the examples on this page.

### BusyBox notes
BusyBox `tar` supports the options in the common examples; compression flags and long options depend on the build.
