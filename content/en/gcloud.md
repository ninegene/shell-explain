---
schema_version: 1
id: gcloud
title: gcloud
summary: Work with Google Cloud from the command line.
aliases: []
tags: [cloud, gcp, devops]
implementations: [upstream]
updated: 2026-12-12
popularity: 3
references:
  - https://cloud.google.com/sdk/gcloud/reference
  - https://cloud.google.com/sdk/docs/cheatsheet
---
## Common
### Overview
`gcloud` is the command-line interface of Google Cloud. A command names a group and an action, such as `gcloud projects list` or `gcloud config list`. It sends requests as the account you logged in with, to the project that is currently selected in your configuration. Many commands change real resources and cost money, so know the account and the project first.

### Background
`gcloud` is the Google Cloud CLI, documented in the gcloud reference and its cheat sheet. It is one program everywhere. The version tested here is Google Cloud SDK 594.0. No example on this page is run by the tests: the ones that call Google Cloud need an account, and the others print information that depends on the computer. They are reviewed only.

### Use case: How do I sign in to Google Cloud?
Reviewed only: it opens a browser and needs an account.

```sh
gcloud auth login
```

### Use case: How do I see the account and project in use?
Reviewed only: the answer depends on the computer.

```sh
gcloud config list
```

### Use case: How do I choose the project later commands use?
Reviewed only.

Warning: this changes your gcloud settings.

```sh
gcloud config set project example-project
```

### Use case: How do I print only the active project?
Reviewed only: the answer depends on the computer.

```sh
gcloud config get-value project
```

### Use case: How do I list the projects I can see?
Reviewed only: it needs a login.

```sh
gcloud projects list --format="table(projectId,name)"
```

### Use case: How do I see which accounts are signed in?
Reviewed only: the answer depends on the computer.

```sh
gcloud auth list
```

### Use case: How do I run one command against another project?
`--project` overrides the setting for that command. Reviewed only.

```sh
gcloud compute instances list --project example-project
```

### Use case: How do I read the help of a command?
Reviewed only: the text changes with each release.

```sh
gcloud help projects list
```

### Examples
Print the installed version (reviewed only):

```sh
gcloud version
```

### Subcommands
`gcloud auth` manages logins. `gcloud config` shows and changes the settings, including the account and the project. `gcloud projects` works with projects. `gcloud compute`, `gcloud storage` and `gcloud run` work with machines, buckets and services. `gcloud components` and `gcloud version` manage and report the installation. Named configurations (`gcloud config configurations`) keep several account and project pairs apart.

### Common mistakes
The active project decides where a command acts, and it is easy to forget: `gcloud config list` shows it, and `--project` overrides it for one command. A login on your own computer should use `gcloud auth login`; do not copy key files of service accounts into repositories or scripts. Deleting a project or a resource is hard to undo, so read the name twice. Most commands print a table or a list by default, and `--format` reshapes it as JSON, YAML, a table or a single value.

### Portability
The commands are the same on every system. Quoting follows the shell you use, so a `--format` value with parentheses needs quotes in a POSIX shell. The examples were not executed by the tests; they are reviewed only, against Google Cloud SDK 594.0. The use cases call remote services or change the computer, so they are reviewed only.

## Upstream
### About upstream gcloud
This is the upstream Google Cloud CLI, one program everywhere. What differs between computers is the version and the components that are installed.
