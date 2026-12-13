---
schema_version: 1
id: ssh-agent
title: ssh-agent
summary: Hold your SSH keys in memory so you type a passphrase only once.
aliases: []
tags: [ssh, security, keys]
implementations: [upstream]
updated: 2026-12-11
popularity: 3
references:
  - https://man.openbsd.org/ssh-agent
  - https://manpages.ubuntu.com/manpages/resolute/man1/ssh-agent.1.html
---
## Common
### Overview
`ssh-agent` is a small background program that keeps your decrypted private keys in memory and hands them to `ssh` when it needs to sign something. You start it once for a session, and then add keys with `ssh-add`. It tells other programs where to find it through the variable `SSH_AUTH_SOCK`. Most desktop systems start one for you at login.

### Background
`ssh-agent` is part of OpenSSH, whose manual is on man.openbsd.org. The tool tested here is the OpenSSH that macOS ships. The examples run the agent for the length of one command, so no agent stays behind.

### Use case: How do I run a command with its own agent?
The agent stops with the command.

```sh
ssh-agent -a "/tmp/sa$$" sh -c 'echo "${SSH_AUTH_SOCK:+set}"'; rm -f "/tmp/sa$$"
```

### Use case: How do I check that a new agent holds no keys?
`ssh-add -l` exits with 1 for an empty list.

```sh
ssh-agent -a "/tmp/sa$$" sh -c 'ssh-add -l > /dev/null 2>&1; echo "status $?"'; rm -f "/tmp/sa$$"
```

### Use case: How do I start an agent for the whole session?
The output sets the variables. Reviewed only: it leaves a program running.

```sh
eval "$(ssh-agent -s)"
```

### Use case: How do I stop the agent of this session?
`-k` kills the agent the variables point to. Reviewed only.

```sh
eval "$(ssh-agent -k)"
```

### Examples
Print the message of a new agent that holds no keys:

```sh
ssh-agent -a "/tmp/sa$$" sh -c 'ssh-add -l 2> /dev/null | head -n 1'; rm -f "/tmp/sa$$"
```

### Option: -a
The path of the socket to use.

### Option: -s
Print commands for a Bourne-style shell.

### Option: -k
Stop the running agent.

### Common mistakes
Starting `ssh-agent` bare prints the commands that set the variables and does not set them: use `eval "$(ssh-agent -s)"`, or run a command under it. An agent that is started in a script and not stopped stays in memory, so use `ssh-agent -k` or the "run a command" form. Anyone who can reach the socket can use the keys, so the socket file is private to you and an agent should not be forwarded to untrusted hosts. The paths of sockets can be too long on systems with long temporary folder names; `-a` lets you choose a short one.

### Portability
The options above are the same in OpenSSH on every system. The first two use cases and the example were executed on the OpenSSH of the macOS host; the last two use cases are reviewed only. The Common examples were executed on OpenSSH (the macOS system build) (see the development guide for the exact check). The use cases were executed on the upstream tool.

## Upstream
### About upstream ssh-agent
This is the upstream OpenSSH `ssh-agent`. It is one program everywhere; the version differs.
