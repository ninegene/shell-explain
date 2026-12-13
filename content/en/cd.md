---
schema_version: 1
id: cd
title: cd
summary: Change the current directory of your interactive shell.
aliases: []
tags: [shell, navigation, directories]
implementations: [bash]
updated: 2026-12-12
popularity: 1
references:
  - https://www.gnu.org/software/bash/manual/html_node/Bourne-Shell-Builtins.html
---
## Common
### Overview
`cd` is a shell builtin because changing directory must affect the current shell. A separate executable cannot change its parent shell's directory. This reference documents Bash behavior; another shell can differ.

### Background
`cd` is a shell builtin, not a separate program: the Bash manual lists it among the Bourne shell builtins. It has to be built in because the working directory belongs to the shell process, and a separate program could only change its own. Each shell supplies its own `cd`, so behaviour such as `cd -` and `-P` is a property of the shell, not of the operating system.

### Use case: How do I move into a folder and show where I am?
`&&` stops if `cd` fails.

```sh
cd projects && pwd
```

### Use case: How do I move to the parent folder?
`..` is the parent.

```sh
cd ..
```

### Use case: How do I return to my home folder?
`cd` alone goes home.

```sh
cd
```

### Use case: How do I go to a folder under my home folder?
`~` stands for the home folder.

```sh
cd ~/projects
```

### Use case: How do I react when the folder does not exist?
`cd` fails with a non-zero status.

```sh
cd missing 2> /dev/null || echo failed
```

### Examples
Move into a folder:

```sh
cd projects
```

### Common mistakes
Quote directory names containing spaces: `cd 'project notes'`. Chain with `&&` rather than `;` so later commands do not run in the wrong directory after a failed `cd`. A `CDPATH` variable can make `cd name` resolve somewhere unexpected. Your current directory changes how relative paths are interpreted. Confirm your location with `pwd` before running a command that modifies files.

### Portability
A standalone explain binary cannot inspect your parent shell's aliases, functions, or exact builtin implementation. Zsh and dash builtins also exist and are not covered or tested here. Choose Bash explicitly when needed; a detected SHELL environment variable is not proof of the active shell. The use cases were executed in Bash on macOS.

## Bash
### About Bash cd
These examples describe the `cd` built into Bash and were executed on Bash 5.2.37. Other shells such as zsh and dash have their own `cd`, which this page has not checked.

### Bash examples
Return to the previous directory:

```sh short="Return to the previous directory"
cd -
```

Bash uses OLDPWD for this shortcut and prints the new directory.

Resolve symbolic links to the physical directory:

```sh short="Go to the physical directory, resolving symbolic links (-P)"
cd -P projects
```

### Option: -P
Resolve symbolic links physically rather than retaining their logical path. `pwd -P` can help compare the physical location.

### Option: -L
Follow logical directory paths, preserving symbolic-link components when processing the path. This is Bash's default behavior.
