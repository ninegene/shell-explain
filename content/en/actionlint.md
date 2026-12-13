---
schema_version: 1
id: actionlint
title: actionlint
summary: Check GitHub Actions workflow files for mistakes.
aliases: []
tags: [developer, github, lint]
implementations: [upstream]
updated: 2026-12-11
popularity: 4
references:
  - https://github.com/rhysd/actionlint#readme
---
## Common
### Overview
`actionlint` reads GitHub Actions workflow files (the YAML files in `.github/workflows`) and reports mistakes before you push them: wrong keys, missing required fields, bad expressions in `${{ }}`, wrong step inputs and more. It can also run `shellcheck` on the scripts in `run:` steps. It exits with status 0 when nothing is found.

### Background
`actionlint` is an open-source tool whose manual is in its repository. It does not talk to GitHub; it checks the file alone. The tool tested here is actionlint 1.7.12.

### Use case: How do I check a GitHub Actions workflow?
A correct workflow prints nothing and exits with 0.

```sh
actionlint wf.yml && echo clean
```

### Use case: How do I see what is wrong with a workflow?
The first line names the file, the line and the problem.

```sh
{ actionlint bad.yml | head -n 1; }
```

### Examples
Print the installed version (reviewed only: it changes):

```sh
actionlint -version
```

### Option: -version
Print the version.

### Option: -format
Choose the output format with a template.

### Common mistakes
Run `actionlint` from the repository, with no file names, to check every file in `.github/workflows`. It cannot know the secrets or variables of your repository, so it may not catch a wrong name there. If `shellcheck` is installed, `actionlint` runs it on `run:` steps, and the results appear as extra findings. A new action version can have inputs that an old `actionlint` does not know, so update both.

### Portability
The output format and the checks are the same on every system, and new checks arrive with new versions. The two examples that check a workflow were executed on actionlint 1.7.12; the version example is reviewed only. The Common examples were executed on actionlint 1.7.12 (see the development guide for the exact check). The use cases were executed on the upstream tool.

## Upstream
### About upstream actionlint
This is the upstream `actionlint` tool. It is one program everywhere; what differs is the version.
