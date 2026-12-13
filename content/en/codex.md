---
schema_version: 1
id: codex
title: codex
summary: Work with an AI coding assistant from the terminal.
aliases: []
tags: [ai, developer, assistant]
implementations: [upstream]
updated: 2026-12-12
popularity: 3
references:
  - https://github.com/openai/codex#readme
---
## Common
### Overview
`codex` starts the Codex command-line assistant, an AI tool that reads and changes the code in a project folder at your request, and runs commands with your approval. Run `codex` in a project for an interactive session, or give it a task as an argument. The text of your task and the files it reads are sent to a service, so the examples that start a task are reviewed only.

### Background
`codex` is the command of the Codex CLI, with its documentation in its repository. The tool tested here is codex-cli 0.164.0. The version and help examples are reviewed only too, because their text changes with each release.

### Use case: How do I give it a task without an interactive session?
`exec` runs the task. Reviewed only: it sends text to a service.

Warning: it can change files in the current folder.

```sh
codex exec "Add a unit test for the parser"
```

### Use case: How do I start an interactive session in the current project?
Reviewed only.

```sh
codex
```

### Use case: How do I read the help text?
Reviewed only: it changes with each release.

```sh
codex --help
```

### Examples
Print the installed version (reviewed only):

```sh
codex --version
```

### Subcommands
`codex exec` runs one task without the interactive screen. `codex` alone starts an interactive session. `codex --help` lists the other commands and options.

### Common mistakes
Everything `codex` reads can leave your machine, so keep secrets out of the folder it works in. It can change files and run commands: read what it proposes before you approve, work in a version-controlled folder, and use its sandbox and approval settings to limit what it may do. Do not run it with approvals switched off in a folder that has anything you cannot lose. The answers can be wrong; test the changes. A session uses your account and may cost money or use a quota.

### Portability
The tool changes quickly; check `codex --help` for your version. The Common examples are reviewed only. The use cases call remote services or change the computer, so they are reviewed only.

## Upstream
### About upstream codex
This is the upstream `codex` command. It is one program everywhere; the version changes often.
