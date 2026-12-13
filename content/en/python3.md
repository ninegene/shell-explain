---
schema_version: 1
id: python3
title: python3
summary: Run Python programs and scripts.
aliases: [python]
tags: [developer, python, runtime]
implementations: [upstream]
updated: 2026-12-08
popularity: 1
references:
  - https://docs.python.org/3/using/cmdline.html
  - https://docs.python.org/3/
  - https://manpages.ubuntu.com/manpages/resolute/man1/python3.1.html
---
## Common
### Overview
`python3` runs Python. Give it a file to run a script, `-c` to run a line of code, or `-m` to run a module such as `json.tool` or `http.server`. Without arguments it starts an interactive prompt. On many systems the command `python` is missing or points to an old version, so `python3` is the name to use. This page also answers for the name `python`, but `python` is missing on many systems and points to Python 2 on some old ones, so it is not a safe synonym: check `python --version` before you use it in a script.

### Background
`python3` is the command of the Python interpreter. Its options are in the command-line page of the Python documentation. The tool tested here is the Python 3 on the host.

### Use case: How do I run a Python script?
Give `python3` the name of the file. It runs the file from the first line to the last and exits.

```sh
python3 hello.py
```

### Use case: How do I run one line of Python?
`-c` runs the code you quote. Use it for a quick calculation or to test a short idea.

```sh
python3 -c 'print(1+2)'
```

### Use case: How do I run code that I pipe in?
With no file and a pipe on the input, `python3` reads the program from standard input.

```sh
echo 'print(2**10)' | python3
```

### Use case: How do I pass arguments to a script?
Words after the file name go to the script, which reads them from `sys.argv`; `sys.argv[0]` is the file name.

```sh
python3 greet.py Ada
```

### Use case: How do I pretty-print JSON?
`json.tool` is a module that comes with Python. It reads JSON from the input and prints it with indentation; run it with `-m`.

```sh
echo '{"a":1,"b":[1,2]}' | python3 -m json.tool
```

### Use case: How do I start the interactive prompt?
Run `python3` with no arguments to get a prompt where each line runs as you press Enter. Press Ctrl+D to leave. Reviewed only, because it waits for you to type.

```sh
python3
```

### Use case: How do I run a script and then look around in it?
`-i` runs the script and then keeps the prompt open, so you can inspect its variables. Reviewed only, because it waits for you to type.

```sh
python3 -i hello.py
```

### Use case: How do I create a virtual environment?
A virtual environment is a private folder of packages for one project. `-m venv` makes one in `.venv`.

```sh
python3 -m venv .venv
```

### Use case: How do I switch to the virtual environment?
In Bash or Zsh, `source` runs the activate script in your current shell, so `python3` and `pip` now mean the ones in `.venv`; type `deactivate` to leave. Reviewed only, because it changes the shell.

```sh
source .venv/bin/activate
```

### Use case: How do I install a package for my project?
`-m pip` makes sure the package goes to the Python you run; do it after you switch to a virtual environment, not with `sudo`. Reviewed only, because it needs the network.

Warning: a package can run code when it is installed, so install only packages you trust.

```sh
python3 -m pip install requests
```

### Use case: How do I find out which Python is running?
`sys.executable` is the path of the interpreter; it shows whether you are in a virtual environment or on the system Python.

```sh
python3 -c 'import sys; print(sys.executable)'
```

### Use case: How do I run a project's unit tests?
`unittest` finds files named `test*.py` in the current folder and runs the tests in them, with no extra package.

```sh
python3 -m unittest
```

### Use case: How do I check a script for syntax errors without running it?
`py_compile` reads the file and compiles it, and prints an error with the line number if the syntax is wrong; it runs none of the code.

```sh
python3 -m py_compile hello.py
```

### Use case: How do I time a small piece of code?
`timeit` runs the code many times and prints the best time per run.

```sh
python3 -m timeit '"-".join(str(n) for n in range(100))'
```

### Use case: How do I read a module's documentation?
`pydoc` prints the documentation of a module, class or function from the installed Python, without a browser.

```sh
python3 -m pydoc json
```

### Use case: How do I share the current folder over HTTP?
`http.server` serves the files of the current folder at `http://localhost:8000`; press Ctrl+C to stop. Reviewed only, because it listens on a port.

Warning: it shares every file in the folder with anyone who can reach the port, so use it only where that is safe.

```sh
python3 -m http.server 8000
```

### Examples
Format JSON with the standard `json.tool` module, in compact form:

```sh
echo '{"a":1}' | python3 -m json.tool --compact
```

Print the installed version; reviewed only, because the output changes with each release:

```sh
python3 --version
```

Read the major version from inside Python:

```sh
python3 -c 'import sys; print(sys.version_info[0])'
```

### Option: -c
Run this code.

### Option: -m
Run this module as a script, such as `-m json.tool`.

### Option: --version
Print the version.

### Common mistakes
Many systems have several Pythons, and `python3` is the one first on `PATH`; check `which -a python3` and `python3 --version`. Install packages in a virtual environment (`python3 -m venv .venv`) and not with `sudo pip`. Code in `-c` needs shell quotes. The indentation of a script is part of its syntax, so mixing tabs and spaces is an error. `python3 -m http.server` shares the whole folder, so use it only where that is safe.

### Portability
Python 3 behaves the same on macOS and Linux for the options above; features come with newer versions. The use cases and examples that run code were executed on the Python 3 of the host, with a small script or test file that the tests write first; the version, prompt, `-i`, activate, install and server ones are reviewed only. The Common examples were executed on Python 3 (the version on the host) (see the development guide for the exact check).

## Upstream
### About upstream python3
This is the upstream Python interpreter, started with `python3`. It is one program everywhere; what differs is the version.
