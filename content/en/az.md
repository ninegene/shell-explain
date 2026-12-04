---
schema_version: 1
id: az
title: az
summary: Work with Microsoft Azure from the command line.
aliases: []
tags: [cloud, azure, devops]
implementations: [upstream]
updated: 2026-12-01
references:
  - https://learn.microsoft.com/en-us/cli/azure/
---
## Common
### Overview
`az` is the Azure command-line interface. A command names a group, and often a subgroup, and then an action: `az group list`, `az account show`. Each one sends a request to Azure as the account you logged in with, in the subscription that is currently selected. The results are JSON by default, and the `--query` and `--output` options reshape them. Because a command can create, change or delete real resources and cost money, treat it with care.

### Background
`az` is the Azure CLI, documented in the Microsoft Learn reference. It is one program everywhere. The version tested here is azure-cli 2.93. No example on this page is run by the tests: the ones that call Azure need an account, and the others print information that depends on the computer. They are reviewed only.

### Examples
Log in with a browser; reviewed only, because it opens a browser and needs an account:

```sh
az login
```

Show the account and subscription that commands will use; reviewed only, because it needs a login:

```sh
az account show
```

List the subscriptions you can use, as a table; reviewed only, because it needs a login:

```sh
az account list --output table
```

Choose the subscription that later commands use; reviewed only, because it changes your settings:

```sh
az account set --subscription "Example subscription"
```

List the resource groups of the current subscription, as a table; reviewed only, because it calls Azure:

```sh
az group list --output table
```

Create a resource group in a region; reviewed only, because it creates a real resource in your subscription:

```sh
az group create --name example-rg --location westeurope
```

Print only one value with a JMESPath query, here the names of the resource groups; reviewed only, because it calls Azure:

```sh
az group list --query "[].name" --output tsv
```

Read the help of a group of commands; reviewed only, because it changes with each release:

```sh
az group --help
```

### Subcommands
`az login` and `az logout` manage the session. `az account` shows and selects the subscription. `az group` works with resource groups, which hold related resources. `az vm`, `az storage` and `az network` work with machines, storage and networks. `az configure` changes the default settings, such as the output format. `az upgrade` updates the CLI.

### Common mistakes
Check the subscription before you run a command that changes something: `az account show` tells you which one it is, and a command with no `--subscription` uses the selected one. Deleting a resource group deletes everything inside it, with no undo, so read the name twice before `az group delete`. Results are JSON unless you pass `--output`, and a long list is easier to read with `--output table`. Keep secrets out of command lines, because they end up in shell history and process lists: prefer a login or a managed identity to a stored password.

### Portability
The commands are the same on every system. Quoting follows the shell you use, so the `--query` text in the examples needs quotes in a POSIX shell. The examples were not executed by the tests; they are reviewed only, against azure-cli 2.93.

## Upstream
### About upstream az
This is the upstream Azure CLI, one program everywhere. What differs between computers is the version and the extensions that are installed.
