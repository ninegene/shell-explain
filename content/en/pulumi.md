---
schema_version: 1
id: pulumi
title: pulumi
summary: Define and deploy cloud infrastructure with ordinary programming languages.
aliases: []
tags: [cloud, infrastructure, devops]
implementations: [upstream]
updated: 2026-12-12
popularity: 3
references:
  - https://www.pulumi.com/docs/iac/cli/commands/
---
## Common
### Overview
`pulumi` creates, updates and deletes cloud resources described in a program written in a language you already use (TypeScript, Python, Go and others). The program describes the wanted state, `pulumi preview` shows what would change, and `pulumi up` makes the change. It records what it has made in a state, so it can change or delete it later. A change to a stack can create, replace or destroy real resources.

### Background
`pulumi` is the command of Pulumi, whose commands are described in its CLI reference. The tool tested here is Pulumi v3.272.0. No example on this page is executed: the version and help examples are reviewed only because their text changes with each release, and the others would call a service. Commands that change infrastructure (`pulumi up`, `pulumi destroy`, `pulumi refresh`) are reviewed only, and are never run against real resources by this project.

### Use case: How do I start a project from a template?
Reviewed only: it asks questions and may call the service.

```sh
pulumi new aws-typescript
```

### Use case: How do I see what a deployment would change?
Reviewed only: it needs a project, a login and credentials.

```sh
pulumi preview
```

### Use case: How do I see the differences in each resource?
`--diff` adds them. Reviewed only.

```sh
pulumi preview --diff
```

### Use case: How do I apply the changes?
Reviewed only.

Warning: this can create, replace or destroy real resources.

```sh
pulumi up
```

### Use case: How do I remove everything a stack created?
Reviewed only.

Warning: this destroys real resources and cannot be undone.

```sh
pulumi destroy
```

### Use case: How do I list the stacks of a project?
Reviewed only: it needs a project and a login.

```sh
pulumi stack ls
```

### Use case: How do I read the help text?
Reviewed only: the text changes with each release.

```sh
pulumi --help
```

### Use case: How do I read the help for one command?
Reviewed only: the text changes with each release.

```sh
pulumi new --help
```

### Examples
Print the installed version (reviewed only):

```sh
pulumi version
```

### Subcommands
`pulumi new` creates a project from a template. `pulumi preview` shows the planned changes. `pulumi up` applies them. `pulumi destroy` removes the resources of a stack. `pulumi stack` selects and lists stacks.

### Common mistakes
Always run `pulumi preview` and read it before `pulumi up`: the lines marked as replace or delete can destroy data, such as a database. `pulumi destroy` and `pulumi refresh` change real resources too. The state decides what Pulumi thinks exists; if it is lost or out of date, Pulumi can try to create things that already exist. Secrets in the configuration are encrypted only if you set them with `--secret`. Use a separate stack for each environment, and check which stack is selected (`pulumi stack`) before a change.

### Portability
The commands are the same on every system; the languages and providers come as packages with their own versions. The Common examples are reviewed only. The use cases call remote services or change the computer, so they are reviewed only.

## Upstream
### About upstream pulumi
This is the upstream Pulumi CLI. It is one program everywhere; what differs is the version.
