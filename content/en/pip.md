---
schema_version: 1
id: pip
title: pip
summary: Install and manage Python packages.
aliases: [pip3]
tags: [python, packages]
implementations: [upstream]
updated: 2026-12-12
popularity: 2
references:
  - https://pip.pypa.io/en/stable/cli/
  - https://pip.pypa.io/en/stable/
---
## Common
### Overview
`pip` installs Python packages from the Python Package Index (PyPI) and from other places. A package comes with the libraries and sometimes the commands that you use from your code. The main commands are `pip install`, `pip uninstall`, `pip list` and `pip show`. Every `pip` belongs to one Python: the packages it installs are visible only to that Python, so it matters which `pip` runs.

### Background
`pip` is the package installer of the Python Packaging Authority and is documented at pip.pypa.io. It is one program everywhere. The version tested here is pip 26.3 with Python 3.15. Only one use case on this page is run by the tests, because installing changes the Python environment and the others depend on what is installed. They are reviewed only.

### Use case: How do I install a package?
This downloads from PyPI and changes the environment. Reviewed only.

Warning: the environment is changed.

```sh
pip install requests
```

### Use case: How do I install into a virtual environment?
Create the environment first so that the system Python stays untouched. Reviewed only.

Warning: the environment is changed.

```sh
python3 -m venv .venv && .venv/bin/pip install requests
```

### Use case: How do I install the packages in a requirements file?
`-r` names the file. Reviewed only.

```sh
pip install -r requirements.txt
```

### Use case: How do I upgrade a package?
`--upgrade` replaces it with the newest version. Reviewed only.

Warning: the installed version is replaced.

```sh
pip install --upgrade requests
```

### Use case: How do I remove a package?
`pip uninstall` removes it. Reviewed only.

Warning: the package is removed.

```sh
pip uninstall -y requests
```

### Use case: How do I list the installed packages?
`pip list` prints them. Reviewed only: the list depends on the computer.

```sh
pip list
```

### Use case: How do I know which Python a pip belongs to?
`--version` names the Python it installs for; the start of the line is `pip`.

```sh
python3 -m venv .venv && .venv/bin/pip --version | cut -d' ' -f1
```

### Examples
Print the version (reviewed only):

```sh
pip --version
```

### Subcommands
`pip install` adds a package and `pip uninstall` removes it. `pip list`, `pip show` and `pip freeze` report what is installed. `pip check` verifies that the installed packages are compatible with each other. `pip download` fetches packages without installing them. `pip help COMMAND` shows the help of one command.

### Common mistakes
Installing into the system Python can break the tools of your operating system, and many systems now refuse it with an "externally managed environment" message: use a virtual environment (`python3 -m venv`) instead of forcing it. The `pip` on your `PATH` may belong to a different Python than the `python3` you run, so `python3 -m pip` is the way to be sure they match. Do not run `pip` with `sudo`. A package name on PyPI is not checked for who wrote it, so look at a name carefully before you install it, and pin versions in a requirements file for repeatable installs.

### Portability
`pip` works the same on every system for these commands. Windows uses `py -m pip` or `pip` with a different path to the environment's folder, and the layout of a virtual environment differs there (`Scripts` instead of `bin`). Only the use case that prints the first word of `pip --version` in a new virtual environment was executed; the others are reviewed only, against pip 26.3.

## Upstream
### About upstream pip
This is the upstream pip from the Python Packaging Authority, one program everywhere. What differs between computers is the version and the Python it belongs to.
