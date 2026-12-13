---
schema_version: 1
id: rsync
title: rsync
summary: Copy files and folders, sending only what changed.
aliases: []
tags: [files, backup, network]
implementations: [upstream]
updated: 2026-12-08
popularity: 2
references:
  - https://rsync.samba.org/documentation.html
  - https://github.com/kristapsdz/openrsync#readme
  - https://manpages.ubuntu.com/manpages/resolute/man1/rsync.1.html
---
## Common
### Overview
`rsync` copies a folder to another place, local or on another computer over SSH, and transfers only the parts that are different, so repeated copies are fast. It can keep permissions and times (`-a`), show what it would do (`-n`) and delete files that no longer exist in the source (`--delete`). It is the usual tool for backups and for uploading a site.

### Background
`rsync` is the command of the rsync project. Note that macOS ships `openrsync`, a smaller separate program that speaks the same protocol and installs as `/usr/bin/rsync`; the tool tested here is that one, and the options above work in both. Install the rsync project's program from a package manager for all its options.

### Use case: How do I copy a folder to another folder?
`-a` copies folders recursively and keeps permissions and times, and `-v` prints the files it sends. The `/` at the end of `src/` copies what is inside `src`.

```sh
rsync -av src/ dst/
```

### Use case: How do I copy the folder itself, not just its contents?
Without the `/` after `src`, rsync creates `dst/src` and puts the files inside it.

```sh
rsync -av src dst/
```

### Use case: How do I preview a copy without doing it?
`-n` is a dry run: rsync works out what it would do and changes nothing.

```sh
rsync -avn src/ dst/
```

### Use case: How do I make the destination match the source?
`--delete` removes files from the destination that are no longer in the source, so a backup mirrors the original.

Warning: a wrong destination loses data, so run it with `-n` first and read what it would delete.

```sh
rsync -av --delete src/ dst/
```

### Use case: How do I skip some files or folders?
`--exclude` leaves out what matches the pattern; use it more than once to skip several things.

```sh
rsync -av --exclude node_modules src/ dst/
```

### Use case: How do I copy only the files that are newer?
`-u` skips a file when the one in the destination is newer than the one in the source.

```sh
rsync -avu src/ dst/
```

### Use case: How do I compare files by content instead of size and time?
`-c` compares a checksum of each file, which finds a change that kept the size and the time but takes longer on big folders.

```sh
rsync -avc src/ dst/
```

### Use case: How do I see the progress of a big copy?
`--progress` prints the percentage and speed of each file while it copies.

```sh
rsync -a --progress src/ dst/
```

### Use case: How do I copy one file into a folder?
Name the file as the source and the folder, with a `/` at the end, as the destination.

```sh
rsync -v report.txt dst/
```

### Use case: How do I keep a dated backup?
The shell fills in `$(date +%F)`, so each day's backup goes to its own folder, such as `backup-2026-12-08`.

```sh
rsync -a src/ "backup-$(date +%F)/"
```

### Use case: How do I copy to another computer?
Put `user@host:` before the destination and rsync connects over SSH. Replace the example address with your own. Reviewed only, because it needs a remote host.

```sh
rsync -a src/ user@example.org:backup/
```

### Use case: How do I copy from another computer?
Put `user@host:` before the source to fetch a folder over SSH into a local folder. Reviewed only, because it needs a remote host.

```sh
rsync -a user@example.org:backup/ restore/
```

### Use case: How do I use a different SSH port or key?
`-e` sets the command rsync uses to connect, so it can carry SSH options such as `-p` for the port or `-i` for a key. Reviewed only, because it needs a remote host.

```sh
rsync -a -e 'ssh -p 2222' src/ user@example.org:backup/
```

### Examples
Copy a folder recursively without keeping permissions and times, with `-r`:

```sh
rsync -rv src/ dst/
```

### Option: -a
Archive mode: recursive, and keep permissions, times and links.

### Option: -r
Recurse into folders.

### Option: -n
Dry run: show what would happen.

### Option: --delete
Delete files from the destination that are not in the source.

### Option: -v
Print the files transferred.

### Common mistakes
A trailing slash on the source matters: `src/` copies the contents of `src`, and `src` copies the folder itself into the destination. `--delete` removes files in the destination, so try it with `-n` first; a wrong destination can lose data. `-a` does not copy hard links, extended attributes or access lists unless you add `-H`, `-X` and `-A`. Remote copies need SSH access. `rsync` compares by size and time by default, so a file changed without changing either is missed; use `-c` for a checksum compare.

### Portability
The common options are in both rsync and openrsync, which is what macOS ships. Features such as `--info`, `--progress` and compression options differ, and openrsync supports a smaller set. The local use cases and examples were executed on openrsync (the macOS `/usr/bin/rsync`) with a small folder that the tests write first, and their checks look for text that both programs print, because the lines about the transfer differ; the use cases that need a remote host are reviewed only. The Common examples were executed on openrsync (the macOS /usr/bin/rsync) (see the development guide for the exact check).

## Upstream
### About upstream rsync
This is the `rsync` command found on the path. On macOS that is `openrsync`, which supports the main options; elsewhere it is usually the rsync project's program.
