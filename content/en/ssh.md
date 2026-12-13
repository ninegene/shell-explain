---
schema_version: 1
id: ssh
title: ssh
summary: Log in to another computer, or run a command on it, over an encrypted connection.
aliases: []
tags: [ssh, network, remote]
implementations: [upstream]
updated: 2026-12-07
popularity: 1
references:
  - https://man.openbsd.org/ssh
  - https://man.openbsd.org/ssh_config
  - https://manpages.ubuntu.com/manpages/resolute/man1/ssh.1.html
---
## Common
### Overview
`ssh` (secure shell) connects to another computer and gives you a shell there, or runs one command and returns its output. Everything that crosses the network is encrypted. It is the standard way to administer servers, and many other tools (`scp`, `rsync`, `git` over SSH) use it underneath. You log in with a password or, better, with a key pair made by `ssh-keygen`.

### Background
`ssh` is part of OpenSSH, whose manual is on man.openbsd.org. The settings it reads from `~/.ssh/config` are described in the `ssh_config` manual. The tool tested here is the OpenSSH that macOS ships. Commands that connect to a host are reviewed only, because the checks never contact another computer.

### Use case: How do I log in to another computer?
`ssh user@host` opens a shell on the host as that user. The first time, `ssh` shows the host's fingerprint and asks you to trust it; check it through another channel if the host matters. Reviewed only, because it connects to a host.

```sh
ssh user@host
```

### Use case: How do I connect on a different port?
`-p` sets the port when the server does not listen on 22. `scp` uses a capital `-P` for the same thing. Reviewed only, because it connects to a host.

```sh
ssh -p 2222 user@host
```

### Use case: How do I log in with a specific key?
`-i` names the private key file to use instead of the default ones. Reviewed only, because it connects to a host.

```sh
ssh -i ~/.ssh/id_ed25519 user@host
```

### Use case: How do I run one command on a remote host?
Put the command after the host. `ssh` runs it there, prints its output and returns to your shell. Reviewed only, because it connects to a host.

```sh
ssh user@host uptime
```

### Use case: How do I run a longer command on a remote host?
Quote the whole command, so your own shell does not split it or act on `&&` and `$` before the remote shell sees it. Reviewed only, because it connects to a host.

```sh
ssh user@host 'cd app && git pull'
```

### Use case: How do I open a service on a host from my machine?
`-L` forwards a local port: `http://localhost:8080` then reaches port 80 on the host. Reviewed only, because it connects to a host.

Warning: a forwarded port opens a path between networks, so forward only what you need and keep it bound to `localhost`.

```sh
ssh -L 8080:localhost:80 user@host
```

### Use case: How do I let a host reach a service on my machine?
`-R` forwards a port back: port 9000 on the host reaches port 3000 on your machine. Reviewed only, because it connects to a host.

Warning: anyone who can reach port 9000 on the host can reach your service, so share only what you need.

```sh
ssh -R 9000:localhost:3000 user@host
```

### Use case: How do I send my browser traffic through a host?
`-D` makes a SOCKS proxy on `localhost:1080` that sends traffic through the host; point the browser's proxy setting at it. Reviewed only, because it connects to a host.

```sh
ssh -D 1080 user@host
```

### Use case: How do I reach a database that only the server can see?
`-N` opens the tunnel without a shell and `-f` moves `ssh` to the background; the database port is then on `localhost:5432`. Reviewed only, because it connects to a host.

Warning: `-f` leaves the tunnel running after the command returns, so end it with `kill` when you are done.

```sh
ssh -N -f -L 5432:db:5432 user@host
```

### Use case: How do I connect through a jump host?
`-J` logs in to the jump host first and goes on from there, so you reach a host that only the jump host can see. Reviewed only, because it connects to a host.

```sh
ssh -J jump@bastion user@host
```

### Use case: How do I find out why a connection fails?
`-v` prints each step of the connection; `-vv` and `-vvv` say more. Reviewed only, because it connects to a host.

```sh
ssh -v user@host
```

### Use case: How do I test that my GitHub key works?
`-T` asks for no terminal. GitHub answers that you have authenticated, or that it denied the key. Reviewed only, because it connects to a host.

```sh
ssh -T git@github.com
```

### Use case: How do I keep an idle session from dropping?
`-o` sets any config option for this call; `ServerAliveInterval=30` sends a signal every 30 seconds so a quiet connection stays open. Reviewed only, because it connects to a host.

```sh
ssh -o ServerAliveInterval=30 user@host
```

### Examples
Print the settings `ssh` would use for a host, without connecting, with `-G`; here the host name:

```sh
ssh -G example.org 2> /dev/null | grep '^hostname '
```

Set the user and the port on the command line, and see them in the settings:

```sh
ssh -G -p 2222 -l alice example.org 2> /dev/null | grep -E '^(user|port) '
```

Set one option for this call with `-o`, here asking never to prompt:

```sh
ssh -G -o BatchMode=yes example.org 2> /dev/null | grep -i '^batchmode '
```

Show the installed version:

```sh
ssh -V
```

### Option: -p
The port to connect to, if not 22.

### Option: -l
The user name to log in as.

### Option: -i
The private key file to use.

### Option: -o
Set a configuration option for this call.

### Option: -L
Forward a local port to a remote address.

### Option: -J
Connect through this jump host.

### Option: -G
Print the settings that would be used, and exit.

### Option: -V
Print the version.

### Common mistakes
The first time you connect, `ssh` shows the fingerprint of the host and asks you to trust it: check it through another channel if the host matters, and never answer "yes" to a changed fingerprint without finding out why. Keep the private key private and use a passphrase; `ssh-agent` remembers it for you. `ssh host command` passes the command to the remote shell, so quotes and `$` are interpreted twice: first by your shell, then by theirs. A forwarded port opens a door into a network: bind it to `localhost` unless you mean otherwise. Do not put passwords on the command line.

### Portability
The options above are the same in OpenSSH on every system, and the configuration file is read from `~/.ssh/config`. Newer versions drop old algorithms, so a very old server may need options to connect. The examples that print settings with `-G` were executed on OpenSSH (the macOS system build) (see the development guide for the exact check); the version example, the use cases and the ones that connect are reviewed only.

## Upstream
### About upstream ssh
This is the upstream OpenSSH `ssh`. It is one program everywhere; the version and the default algorithms differ.
