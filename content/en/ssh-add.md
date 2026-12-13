---
schema_version: 1
id: ssh-add
title: ssh-add
summary: Add private keys to the SSH agent, or list the keys it holds.
aliases: [sshadd]
tags: [ssh, security, keys]
implementations: [upstream]
updated: 2026-12-11
popularity: 3
references:
  - https://man.openbsd.org/ssh-add
  - https://manpages.ubuntu.com/manpages/resolute/man1/ssh-add.1.html
---
## Common
### Overview
`ssh-add` gives your private keys to a running `ssh-agent`, so that you type the passphrase of a key once instead of each time you connect. With `-l` it lists the keys the agent holds, with `-L` it prints their public keys and with `-D` it removes them all. It needs a running agent: without one it reports that it cannot connect. This page also answers for `sshadd`, a common misspelling; the real command has a hyphen.

### Background
`ssh-add` is part of OpenSSH, whose manual is on man.openbsd.org. The tool tested here is the OpenSSH that macOS ships. The examples that start their own agent use a short socket path in `/tmp`, because the path of a long temporary folder is too long for a Unix socket.

### Use case: How do I know whether an agent is running?
`ssh-add -l` exits with 2 when it cannot reach an agent.

```sh
env -u SSH_AUTH_SOCK ssh-add -l > /dev/null 2>&1; echo "status $?"
```

### Use case: How do I add a key to the agent?
Name the private key; here the keys in the list are counted.

```sh
ssh-keygen -q -t ed25519 -N '' -f k && ssh-agent -a "/tmp/sa$$" sh -c 'ssh-add k 2> /dev/null && ssh-add -l | wc -l | tr -d " "'; rm -f "/tmp/sa$$"
```

### Use case: How do I print the public keys the agent holds?
`-L` prints them; here the key type.

```sh
ssh-keygen -q -t ed25519 -N '' -f k && ssh-agent -a "/tmp/sa$$" sh -c 'ssh-add k 2> /dev/null; ssh-add -L | cut -d" " -f1'; rm -f "/tmp/sa$$"
```

### Use case: How do I remove all keys from the agent?
`-D` removes them; the list is then empty.

Warning: every key is removed from the agent.

```sh
ssh-keygen -q -t ed25519 -N '' -f k && ssh-agent -a "/tmp/sa$$" sh -c 'ssh-add k 2> /dev/null; ssh-add -D 2> /dev/null; ssh-add -l > /dev/null 2>&1; echo "status $?"'; rm -f "/tmp/sa$$"
```

### Examples
Add a key with a lifetime of 60 seconds:

```sh
ssh-keygen -q -t ed25519 -N '' -f k && ssh-agent -a "/tmp/sa$$" sh -c 'ssh-add -t 60 k 2> /dev/null && ssh-add -l | wc -l | tr -d " "'; rm -f "/tmp/sa$$"
```

### Option: -l
List the fingerprints of the keys in the agent.

### Option: -L
Print the public keys held by the agent.

### Option: -D
Remove all keys from the agent.

### Option: -d
Remove one key.

### Common mistakes
An agent holds your key in memory and anyone who can use the agent's socket can use your key, so do not forward an agent (`ssh -A`) to a host you do not trust. `ssh-add` with no arguments adds the default keys, such as `~/.ssh/id_ed25519`, and asks for a passphrase on a terminal. A key with the wrong permissions is refused. On macOS, `--apple-use-keychain` stores the passphrase in the keychain, and that option does not exist in other versions.

### Portability
The options above are the same in OpenSSH on every system, and the status values are 0 (keys listed), 1 (no keys) and 2 (no agent). The examples were executed on the OpenSSH of the macOS host. The Common examples were executed on OpenSSH (the macOS system build) (see the development guide for the exact check). The use cases were executed on the upstream tool.

## Upstream
### About upstream ssh-add
This is the upstream OpenSSH `ssh-add`. It is one program everywhere; the version differs.
