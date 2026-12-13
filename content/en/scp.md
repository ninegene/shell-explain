---
schema_version: 1
id: scp
title: scp
summary: Copy files to or from another computer over SSH.
aliases: []
tags: [ssh, network, files]
implementations: [upstream]
updated: 2026-12-09
popularity: 2
references:
  - https://man.openbsd.org/scp
  - https://manpages.ubuntu.com/manpages/resolute/man1/scp.1.html
---
## Common
### Overview
`scp` copies files between computers using SSH, so the transfer is encrypted and uses the same keys. A remote place is written `user@host:path`. You can copy from your computer to a host, from a host to your computer, or between two hosts. For repeated copies of big folders, `rsync` is faster, because it sends only what changed.

### Background
`scp` is part of OpenSSH, whose manual is on man.openbsd.org. In current versions `scp` uses the SFTP protocol by default, and the older protocol is still available. The tool tested here is the OpenSSH that macOS ships. Copies to or from a host are reviewed only, since the checks never contact another computer.

### Use case: How do I copy a file to another computer?
Write the destination as `user@host:path`. A path that ends in `/` is a folder.

Warning: `scp` overwrites a file of the same name on the host without asking.

```sh
scp notes.txt user@example.org:backup/
```

### Use case: How do I copy a file from another computer?
Put the remote place first and the local one second. A `.` means the current folder.

```sh
scp user@example.org:backup/notes.txt .
```

### Use case: How do I copy several files at once?
List the files, then the destination last.

```sh
scp notes.txt todo.txt user@example.org:backup/
```

### Use case: How do I copy a folder?
`-r` copies a folder and everything inside it.

```sh
scp -r project user@example.org:backup/
```

### Use case: How do I copy a folder from another computer?
The same `-r`, with the remote place first.

```sh
scp -r user@example.org:project .
```

### Use case: How do I copy under another name?
End the destination with the new file name instead of a folder.

Warning: an existing file with that name on the host is overwritten.

```sh
scp notes.txt user@example.org:backup/notes-2026.txt
```

### Use case: How do I copy files that match a pattern from a host?
Quote the remote part so that your own shell does not expand it.

```sh
scp 'user@example.org:logs/*.log' .
```

### Use case: How do I use another port?
`-P` is a capital letter, unlike `ssh -p`.

```sh
scp -P 2222 notes.txt user@example.org:backup/
```

### Use case: How do I copy with a specific private key?
`-i` names the key file, as in `ssh -i`.

```sh
scp -i ~/.ssh/id_ed25519 notes.txt user@example.org:backup/
```

### Use case: How do I copy through a jump host?
`-J` connects through the first host to reach the second. Older OpenSSH versions do not have it.

```sh
scp -J user@jump.example.org notes.txt user@example.org:backup/
```

### Use case: How do I copy using a host name from my ssh config?
`scp` reads `~/.ssh/config` like `ssh`, so a `Host` alias replaces the user, port and key options.

```sh
scp notes.txt myserver:backup/
```

### Use case: How do I keep the modification times when copying?
`-p` keeps times and modes (a lowercase letter, unlike the port).

```sh
scp -p notes.txt user@example.org:backup/
```

### Use case: How do I speed up copying a text file over a slow link?
`-C` compresses the data while it travels. It helps for text and does little for files that are already compressed.

```sh
scp -C server.log user@example.org:backup/
```

### Examples
Copy a file to another name on your own computer; this needs no host:

```sh
printf data > a.txt && scp a.txt b.txt && cat b.txt
```

### Option: -r
Copy folders recursively.

### Option: -P
The port to connect to (capital P).

### Option: -p
Keep times and modes.

### Option: -i
The private key file to use.

### Option: -q
Quiet.

### Common mistakes
The port option is `-P` for `scp` and `-p` for `ssh`, and `-p` in `scp` means "keep times and modes", which is a common mistake. A remote path with a `*` or spaces is expanded by the remote shell in the old protocol and not in SFTP mode, so quote it carefully. `scp` overwrites files without asking. It cannot resume a broken transfer: use `rsync` for that. A colon in a local file name makes `scp` think that the part before it is a host; write `./a:b` for such a name.

### Portability
The options above are the same in OpenSSH on every system. The default protocol changed between versions, which changes how paths and wildcards on the remote side work. The local example was executed on the OpenSSH of the macOS host; every use case connects to a host, so they are reviewed only and use generic names such as `user@example.org`. The Common examples were executed on OpenSSH (the macOS system build) (see the development guide for the exact check).

## Upstream
### About upstream scp
This is the upstream OpenSSH `scp`. It is one program everywhere; the version and the protocol it uses differ.
