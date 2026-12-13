---
schema_version: 1
id: uv
title: uv
summary: Manage Python projects, packages and virtual environments quickly.
aliases: []
tags: [developer, python, packages]
implementations: [upstream]
updated: 2026-12-12
popularity: 2
references:
  - https://docs.astral.sh/uv/
---
## Common
### Overview
`uv` is a single tool for most Python project work: it creates projects, makes virtual environments, installs packages, runs scripts and manages Python versions. It is much faster than `pip` and `venv` and replaces them in many workflows. `uvx` is its short form for running a tool once.

### Background
`uv` is an open-source tool whose documentation is at docs.astral.sh/uv. It is written in Rust and installed as one program. The tool tested here is the uv on the host.

### Use case: How do I start a new Python project?
`uv init` makes the folder; `-q` keeps it quiet.

```sh
uv init -q demo && ls demo
```

### Use case: How do I see the project name?
It is in `pyproject.toml`.

```sh
uv init -q demo && grep -m1 '^name' demo/pyproject.toml
```

### Use case: How do I create a virtual environment?
`uv venv` makes `.venv`.

Warning: an existing `.venv` is replaced.

```sh
uv venv -q && test -d .venv && echo venv
```

### Use case: How do I add a dependency to a project?
`uv add` downloads it and updates `pyproject.toml`. Reviewed only.

Warning: the project files are changed.

```sh
uv init -q demo && cd demo && uv add requests
```

### Use case: How do I run a script in the project environment?
`uv run` makes sure the environment exists first. Reviewed only: it may download.

```sh
uv run python -c 'print(1)'
```

### Use case: How do I install a package into the environment?
`uv pip install` downloads it. Reviewed only.

```sh
uv pip install requests
```

### Examples
Print the version (reviewed only):

```sh
uv --version
```

### Subcommands
`uv init` creates a project. `uv venv` creates a virtual environment. `uv add` adds a dependency to the project. `uv run` runs a command in the project environment.

### Common mistakes
`uv` stores files in a cache and may download a Python version if the project asks for one, so the first run can be slow and needs the network. A project has a `pyproject.toml` and a lock file; commit both. `uv pip` is a drop-in for `pip`, and it is not the same as `uv add`, which edits the project. Mixing system `pip` and `uv` in one environment can confuse both.

### Portability
The commands are the same on every system; the tool is new and changes between versions, so check `uv --version`. The examples that use the network are reviewed only: they were not run by the tests, and the ones that call a public service were checked by hand on 2026-11-10. The use cases that start a project, read its name and create a virtual environment were executed on the uv of the host; the others are reviewed only. The Common examples were executed on uv (the version on the host) (see the development guide for the exact check).

## Upstream
### About upstream uv
This is the upstream `uv` tool. It is one program everywhere; what differs is the version.
