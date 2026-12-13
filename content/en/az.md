---
schema_version: 1
id: az
title: az
summary: Work with Microsoft Azure from the command line.
aliases: []
tags: [cloud, azure, devops]
implementations: [upstream]
updated: 2026-12-12
popularity: 3
references:
  - https://learn.microsoft.com/en-us/cli/azure/
---
## Common
### Overview
`az` is the Azure command-line interface. A command names a group, and often a subgroup, and then an action: `az group list`, `az account show`. Each one sends a request to Azure as the account you logged in with, in the subscription that is currently selected. The results are JSON by default, and the `--query` and `--output` options reshape them. Because a command can create, change or delete real resources and cost money, treat it with care.

### Background
`az` is the Azure CLI, documented in the Microsoft Learn reference. It is one program everywhere. The version tested here is azure-cli 2.93. No example on this page is run by the tests: the ones that call Azure need an account, and the others print information that depends on the computer. They are reviewed only.

### Use case: How do I sign in to Azure?
Reviewed only: it opens a browser and needs an account.

```sh
az login
```

### Use case: How do I see the account and subscription in use?
Reviewed only: it needs a login.

```sh
az account show
```

### Use case: How do I list my subscriptions?
Reviewed only: it needs a login.

```sh
az account list --output table
```

### Use case: How do I choose the subscription later commands use?
Reviewed only.

Warning: this changes your Azure CLI settings.

```sh
az account set --subscription "Example subscription"
```

### Use case: How do I list the resource groups?
Reviewed only: it calls Azure.

```sh
az group list --output table
```

### Use case: How do I create a resource group?
Reviewed only.

Warning: this creates a real resource in your subscription.

```sh
az group create --name example-rg --location westeurope
```

### Use case: How do I print only the names of the resource groups?
`--query` takes a JMESPath expression and `tsv` prints plain text. Reviewed only.

```sh
az group list --query "[].name" --output tsv
```

### Use case: How do I read the help of a group of commands?
Reviewed only: the text changes with each release.

```sh
az group --help
```

### Examples
Print the installed version (reviewed only):

```sh
az version
```

### Subcommands
`az login` and `az logout` manage the session. `az account` shows and selects the subscription. `az group` works with resource groups, which hold related resources. `az vm`, `az storage` and `az network` work with machines, storage and networks. `az configure` changes the default settings, such as the output format. `az upgrade` updates the CLI.

### Common mistakes
Check the subscription before you run a command that changes something: `az account show` tells you which one it is, and a command with no `--subscription` uses the selected one. Deleting a resource group deletes everything inside it, with no undo, so read the name twice before `az group delete`. Results are JSON unless you pass `--output`, and a long list is easier to read with `--output table`. Keep secrets out of command lines, because they end up in shell history and process lists: prefer a login or a managed identity to a stored password.

### Portability
The commands are the same on every system. Quoting follows the shell you use, so the `--query` text in the examples needs quotes in a POSIX shell. The examples were not executed by the tests; they are reviewed only, against azure-cli 2.93. The use cases call remote services or change the computer, so they are reviewed only.

## Upstream
### About upstream az
This is the upstream Azure CLI, one program everywhere. What differs between computers is the version and the extensions that are installed.
