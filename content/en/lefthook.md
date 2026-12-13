---
schema_version: 1
id: lefthook
title: lefthook
summary: Run checks automatically when you commit or push with git.
aliases: []
tags: [git, developer, hooks]
implementations: [upstream]
updated: 2026-12-12
popularity: 4
references:
  - https://lefthook.dev/
---
## Common
### Overview
`lefthook` manages git hooks: small programs that git runs at certain moments, such as before a commit. You describe the checks in `lefthook.yml` (a formatter, a linter, a test), and `lefthook install` puts the hooks into the repository, so that everyone who clones it runs the same checks. It can run commands in parallel and only on the files that changed.

### Background
`lefthook` is an open-source tool whose documentation is at lefthook.dev. It is a single program without runtime dependencies. The tool tested here is lefthook 2.2.2.

### Use case: How do I install the hooks of a project?
`lefthook install` writes the hook files into `.git/hooks`.

Warning: an existing hook of the same name is renamed to `pre-commit.old`.

```sh
git init -q -b main && printf 'pre-commit:\n  commands:\n    hello:\n      run: echo hello\n' > lefthook.yml && lefthook install > /dev/null 2>&1 && test -f .git/hooks/pre-commit && echo hook installed
```

### Use case: How do I run a hook by hand?
`run` runs the commands of a hook without a commit. With nothing staged the command is only listed as skipped, so the output still names it; the count is of lines that mention it.

```sh
git init -q -b main && printf 'pre-commit:\n  commands:\n    hello:\n      run: echo hello\n' > lefthook.yml && lefthook install > /dev/null 2>&1 && lefthook run pre-commit 2>&1 | grep -c hello
```

### Use case: How do I remove the hooks?
`uninstall` removes the files that `install` wrote.

Warning: the hook files are removed.

```sh
git init -q -b main && printf 'pre-commit:\n  commands:\n    hello:\n      run: echo hello\n' > lefthook.yml && lefthook install > /dev/null 2>&1 && lefthook uninstall > /dev/null 2>&1; test -f .git/hooks/pre-commit || echo removed
```

### Examples
Print the version (reviewed only):

```sh
lefthook version
```

### Subcommands
`lefthook install` writes the hooks into the repository. `lefthook run NAME` runs a hook by hand. `lefthook uninstall` removes the hooks.

### Common mistakes
Run `lefthook install` again after you change the list of hooks, or git keeps running the old ones. A failing command in a hook stops the commit; `git commit --no-verify` skips the hooks, which you should do only with good reason. Hooks are not copied by `git clone`: each person must run `lefthook install`, so many projects do this in a setup step. Commands run from the repository root and need their programs on the `PATH` of whoever commits.

### Portability
The configuration file is the same on every system, and details change with versions. The version example is reviewed only, because its output changes with each release; the other Common examples were executed on lefthook 2.2.2 (see the development guide for the exact check). The use cases were executed on the upstream tool.

## Upstream
### About upstream lefthook
This is the upstream `lefthook` tool. It is one program everywhere; what differs is the version.
