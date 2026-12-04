---
schema_version: 1
id: pip
title: pip
summary: Install and manage Python packages.
aliases: [pip3]
tags: [python, packages]
implementations: [upstream]
updated: 2026-12-01
references:
  - https://pip.pypa.io/en/stable/cli/
  - https://pip.pypa.io/en/stable/
---
## Common
### Overview
`pip` installs Python packages from the Python Package Index (PyPI) and from other places. A package comes with the libraries and sometimes the commands that you use from your code. The main commands are `pip install`, `pip uninstall`, `pip list` and `pip show`. Every `pip` belongs to one Python: the packages it installs are visible only to that Python, so it matters which `pip` runs.

### Background
`pip` is the package installer of the Python Packaging Authority and is documented at pip.pypa.io. It is one program everywhere. The version tested here is pip 26.3 with Python 3.15. No example on this page is run by the tests, because installing changes the Python environment and the others depend on what is installed. They are reviewed only.

### Examples
Print the version, and which Python it belongs to; reviewed only, because the output changes with each release:

```sh
pip --version
```

Install a package from PyPI; reviewed only, because it downloads software and changes the environment:

```sh
pip install requests
```

Install in a virtual environment, so that nothing touches the system Python; reviewed only, because it changes the computer:

```sh
python3 -m venv .venv && .venv/bin/pip install requests
```

Install the packages listed in a requirements file; reviewed only, because it downloads software:

```sh
pip install -r requirements.txt
```

List the installed packages; reviewed only, because the answer depends on the computer:

```sh
pip list
```

Show the version and the dependencies of one package; reviewed only, because the answer depends on the computer:

```sh
pip show requests
```

Write the installed packages in the format of a requirements file; reviewed only, because the answer depends on the computer:

```sh
pip freeze > requirements.txt
```

Upgrade a package to the newest version; reviewed only, because it downloads software and changes the environment:

```sh
pip install --upgrade requests
```

Remove a package; reviewed only, because it changes the environment:

```sh
pip uninstall requests
```

### Subcommands
`pip install` adds a package and `pip uninstall` removes it. `pip list`, `pip show` and `pip freeze` report what is installed. `pip check` verifies that the installed packages are compatible with each other. `pip download` fetches packages without installing them. `pip help COMMAND` shows the help of one command.

### Common mistakes
Installing into the system Python can break the tools of your operating system, and many systems now refuse it with an "externally managed environment" message: use a virtual environment (`python3 -m venv`) instead of forcing it. The `pip` on your `PATH` may belong to a different Python than the `python3` you run, so `python3 -m pip` is the way to be sure they match. Do not run `pip` with `sudo`. A package name on PyPI is not checked for who wrote it, so look at a name carefully before you install it, and pin versions in a requirements file for repeatable installs.

### Portability
`pip` works the same on every system for these commands. Windows uses `py -m pip` or `pip` with a different path to the environment's folder, and the layout of a virtual environment differs there (`Scripts` instead of `bin`). The examples were not executed by the tests; they are reviewed only, against pip 26.3.

## Upstream
### About upstream pip
This is the upstream pip from the Python Packaging Authority, one program everywhere. What differs between computers is the version and the Python it belongs to.
