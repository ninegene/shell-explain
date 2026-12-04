---
schema_version: 1
id: brew
title: brew
summary: Install and update software with the Homebrew package manager.
aliases: []
tags: [packages, macos, linux]
implementations: [upstream]
updated: 2026-12-01
references:
  - https://docs.brew.sh/Manpage
  - https://docs.brew.sh/
---
## Common
### Overview
`brew` installs, updates and removes software for you. A package is called a formula when it is a command-line tool and a cask when it is a macOS application. Most commands have the form `brew COMMAND NAME`, such as `brew install jq`. Homebrew keeps each version in its own folder and links it onto your `PATH`, so nothing it installs needs administrator rights after the first setup.

### Background
Homebrew is a package manager for macOS and Linux, and its manual is the `brew` man page published at docs.brew.sh. It is one program everywhere. The version tested here is Homebrew 7.0. No example on this page is run by the tests, because every one of them changes the installed software on the computer or depends on what is installed there. They are reviewed only.

### Examples
Search the formulae and casks for a name; reviewed only, because the answer depends on the current package list:

```sh
brew search jq
```

Read what a formula is, which version it has and what it needs; reviewed only, because it reads the package list:

```sh
brew info jq
```

Install a formula; reviewed only, because it downloads software and changes the computer:

```sh
brew install jq
```

Install a macOS application with `--cask`; reviewed only, because it downloads software and changes the computer:

```sh
brew install --cask firefox
```

Refresh Homebrew's own list of packages, and then see what is out of date; reviewed only, because the answer depends on what is installed:

```sh
brew update && brew outdated
```

Upgrade one formula, or every formula when you give no name; reviewed only, because it changes the installed software:

```sh
brew upgrade jq
```

List the files that an installed formula put on the computer; reviewed only, because the answer depends on the computer:

```sh
brew list jq
```

Remove a formula; reviewed only, because it changes the installed software:

```sh
brew uninstall jq
```

Check the installation for common problems, which is the first thing to run when something is wrong; reviewed only, because the answer depends on the computer:

```sh
brew doctor
```

### Subcommands
`brew install` adds a package and `brew uninstall` removes it. `brew update` refreshes the list of packages and `brew upgrade` installs newer versions. `brew search`, `brew info` and `brew list` read the lists. `brew outdated` shows packages with a newer version. `brew doctor` and `brew config` help with troubleshooting. `brew help COMMAND` shows the help of one command.

### Common mistakes
`brew update` only refreshes the list of packages; it does not install anything, and `brew upgrade` does the installing. A new version can replace one that other tools rely on, so read the list before you run `brew upgrade` with no name. Casks and formulae can share a name, so say `--cask` or `--formula` when a name is ambiguous. Do not run `brew` with `sudo`, because Homebrew refuses it and the folders it uses should belong to your own user. A tool installed by Homebrew may not be the one your shell finds first when `PATH` lists another folder earlier: `command -v NAME` shows which one runs.

### Portability
`brew` works on macOS and on Linux, and the commands on this page are the same on both. Packages differ: casks are for macOS only, and the folder Homebrew uses depends on the system. The examples were not executed by the tests; they are reviewed only, against Homebrew 7.0.

## Upstream
### About upstream brew
This is Homebrew itself, a single upstream project, so there are no implementation variants. What differs between computers is the version and the set of installed packages.
