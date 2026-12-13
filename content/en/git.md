---
schema_version: 1
id: git
title: git
summary: Track changes to files in a project, and share them.
aliases: []
tags: [git, version-control, developer]
implementations: [upstream]
updated: 2026-12-07
popularity: 1
references:
  - https://git-scm.com/docs
  - https://git-scm.com/book/en/v2
  - https://manpages.ubuntu.com/manpages/resolute/man1/git.1.html
---
## Common
### Overview
`git` records the history of a folder: every commit is a saved snapshot with a message, and you can go back, compare, branch off and merge. A folder with a history is a repository, kept in a hidden `.git` folder. Git works on your own computer without a network, and shares commits with other repositories (`clone`, `fetch`, `push`) when you ask. The examples create a repository in a temporary folder.

### Background
`git` is an open-source tool whose documentation is at git-scm.com. It has many subcommands; this page covers the everyday ones and their output. The tool tested here is git 2.56.0.

### Use case: How do I create a Git repo?
Make a folder and run `git init` inside it. Git creates a hidden `.git` folder that holds the history.

```sh
mkdir my-repo
cd my-repo
git init
```

### Use case: How do I clone a repo over HTTPS?
`git clone` copies a repository and its whole history into a new folder named after it. Replace the example address with the one your host shows; reviewed only, because it needs the network.

```sh
git clone https://example.org/team/project.git
```

### Use case: How do I see what changed in my folder?
`git status` lists new, changed and staged files, and tells you the next command to try.

```sh
git status
```

### Use case: How do I stage a file and commit it?
`git add` picks what goes into the next snapshot, and `git commit` saves it with a message. Nothing is in the history until you commit.

```sh
git add a.txt
git commit -m "Add a.txt"
```

### Use case: How do I see my commit history on one line each?
`--oneline` shows a short ID and the message of each commit, newest first.

```sh
git log --oneline
```

### Use case: How do I see which lines I changed?
`git diff` shows edits you have not staged yet. Add `--staged` to see what the next commit will contain.

```sh
git diff
```

### Use case: How do I undo my edits to a file?
`git restore` puts the file back to its last committed version.

Warning: this throws away your uncommitted edits, and they cannot be recovered.

```sh
git restore a.txt
```

### Use case: How do I unstage a file I added by mistake?
This removes the file from the next commit and keeps your edits in the folder.

```sh
git restore --staged b.txt
```

### Use case: How do I fix the message of my last commit?
`--amend` replaces the last commit with a new one, here with a better message.

Warning: amending rewrites history, so do not amend a commit that you have already pushed and others may have pulled.

```sh
git commit --amend -m "Better message"
```

### Use case: How do I undo my last commit but keep my changes?
`--soft` moves the branch back one commit and leaves the changes staged, ready to commit again.

Warning: this rewrites history, so use it only on commits you have not shared.

```sh
git reset --soft HEAD~1
```

### Use case: How do I throw away my last commit and its changes?
`--hard` moves the branch back one commit and resets the files to match.

Warning: this also discards any uncommitted edits. A lost commit can often be found again with `git reflog`.

```sh
git reset --hard HEAD~1
```

### Use case: How do I undo a commit I already pushed?
`git revert` adds a new commit that cancels an earlier one, so shared history stays intact. `--no-edit` keeps the generated message.

```sh
git revert --no-edit HEAD
```

### Use case: How do I create a branch and switch to it?
`git switch -c` creates the branch from where you are and moves onto it.

```sh
git switch -c feature
```

### Use case: How do I merge a branch into main?
Switch to the branch that should receive the changes, then merge the other one into it.

```sh
git switch main
git merge feature
```

### Use case: How do I rebase my branch onto main?
`git rebase` replays your branch's commits on top of the latest `main`, which gives a straight history.

Warning: rebasing rewrites the branch's commits, so do not rebase a branch that others are using.

```sh
git switch feature
git rebase main
```

### Use case: How do I set my work aside and come back to it later?
`git stash` saves your uncommitted changes to tracked files and cleans the folder. `git stash pop` brings them back.

```sh
git stash
git stash pop
```

### Use case: How do I recover a commit I lost?
`git reflog` lists where `HEAD` has been, including commits that no branch points to. Reset to the one you want.

```sh
git reflog
git reset --hard HEAD@{1}
```

### Use case: How do I tag a release?
A tag is a fixed name for one commit. List the tags to check.

```sh
git tag v1.0
git tag
```

### Use case: How do I connect my repo to a remote and push?
`git remote add` gives the remote address a name, and `git push -u` uploads the branch and remembers where it goes. Reviewed only, because it needs the network and an account.

```sh
git remote add origin https://example.org/team/project.git
git push -u origin main
```

### Use case: How do I stop tracking build output?
List the folder in `.gitignore`, and git no longer shows it as new.

```sh
echo "dist/" >> .gitignore
git status --short
```

### Use case: How do I set my name and email for commits?
Every commit records who made it. `--global` stores the setting in `~/.gitconfig`, so it applies to all your repositories; `git commit` stops until both are set.

```sh
git config --global user.name "Your Name"
git config --global user.email "you@example.org"
```

### Use case: How do I read one Git setting?
`git config` with a name prints the value Git would use here: the one from the most specific file that sets it, which is the repository first, then your user file, then the system file.

```sh
git config user.name
```

### Use case: How do I see all my Git settings and where they come from?
`--list` prints every setting, and `--show-origin` puts the file that sets each one in front of it, which helps to find an unexpected value.

```sh
git config --list --show-origin
```

### Use case: How do I change a setting for one repository only?
Without `--global`, `--local` writes to `.git/config` of the repository you are in, so this email applies to its commits and no other repository.

```sh
git config --local user.email "work@example.org"
```

### Use case: How do I make a short name for a long command?
An alias is a setting named `alias.NAME`. After this, `git st` runs `git status`.

```sh
git config --global alias.st status
git st
```

### Use case: How do I choose the first branch name of new repositories?
`init.defaultBranch` is the name `git init` gives the first branch. Set it once, and every new repository starts on that name, whatever default your Git version has.

```sh
git config --global init.defaultBranch main
```

### Use case: How do I make git pull rebase instead of merge?
With `pull.rebase` set to `true`, `git pull` puts your commits on top of the fetched ones, so the history stays in a straight line.

```sh
git config --global pull.rebase true
```

### Use case: How do I choose the editor for commit messages?
`core.editor` is the program Git opens when a command needs a message; use the command that starts your editor.

```sh
git config --global core.editor nano
```

### Use case: How do I remove a Git setting?
`--unset` deletes the setting from the file that `--global` or `--local` names.

```sh
git config --global --unset user.email
```

### Use case: How do I open my Git settings file in an editor?
`--edit` opens the file in your editor, so you can change several settings at once. Reviewed only, because it starts an editor.

```sh
git config --global --edit
```

### Examples
Create a repository with a first branch named `main`, then check that nothing is changed yet:

```sh
git init -b main
git status --short
```

See what changed since the last commit, as a summary:

```sh
git diff --stat
```

List several commit messages on one line, newest first:

```sh
git log --format=%s | paste -sd, -
```

Ask whether you are inside a repository, which is useful in scripts:

```sh
git rev-parse --is-inside-work-tree
```

Give a command a short name with a command alias; here `st` stands for `status`, set for this one call with `-c`:

```sh
git -c alias.st=status st --short
```

Store a setting in the repository with `git config`, and read it back:

```sh
git config --local user.name Demo
git config --get user.name
```

Show a short status with `-s`, and add `-b` to put the branch name on the first line:

```sh
git status -sb
```

### Option: -C
Run as if started in this folder, as in `git -C path status`.

### Option: -c
Set a configuration value for this one command, as in `-c user.name=Demo`.

### Aliases and configuration
Git keeps its settings in three layers: the repository (`.git/config`), your user (`~/.gitconfig`) and the system, and the nearest layer wins. `git config --list --show-origin` shows each setting and the file it comes from. A command alias is a setting named `alias.NAME`: `git config --global alias.st status` makes `git st` run `git status`. A value that starts with `!` runs a shell command instead of a git command. This is separate from shell aliases, which belong to your shell and are not part of git.

### Common mistakes
A commit needs a name and an email; if none is set, `git commit` stops and tells you to set them with `git config`. `git add` only stages: nothing is saved in history until `git commit`. Commands that rewrite history, such as `git reset --hard`, `git clean -fd` and `git push --force`, can destroy work and cannot always be undone; read what they will do first. Never commit passwords or keys: they stay in the history even after the file is removed. Old tutorials use `master` as the first branch name; the name is a setting, so say it with `git init -b main`.

### Portability
`git` has one upstream, and the subcommands in this page behave the same on every system, but newer subcommands such as `git switch` and `git restore` need a recent version (git 2.23 or later). The examples were executed on git 2.56.0, in a temporary folder with a clean home folder, so your own settings do not change them. The Common examples and use cases were executed on git 2.56.0 (see the development guide for the exact check); the clone, push and `git config --edit` use cases are reviewed only. The `git config --global` use cases wrote to the clean home folder of the test, never to your own settings. The use cases run with a name, an email and `main` as the first branch name set through environment variables, so the commands are shown without that setup.

## Upstream
### About upstream git
This is the upstream `git` command. It is one program everywhere; what differs between systems is its version and the settings in `~/.gitconfig`.
