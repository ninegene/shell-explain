---
schema_version: 1
id: npm
title: npm
summary: Install JavaScript packages and run a project's scripts.
aliases: []
tags: [developer, javascript, packages]
implementations: [upstream]
updated: 2026-12-06
popularity: 1
references:
  - https://docs.npmjs.com/cli/commands
  - https://docs.npmjs.com/
  - https://manpages.ubuntu.com/manpages/resolute/man1/npm.1.html
---
## Common
### Overview
`npm` is the package manager that comes with Node.js. It downloads the libraries that a project depends on into a `node_modules` folder, records them in `package.json`, and runs the scripts that the project defines, such as `npm test`. The use cases and examples here use only your own folder, and the commands that download packages are reviewed only.

### Background
`npm` is an open-source command with documentation at docs.npmjs.com. It talks to a public registry for downloads. The tool tested here is the npm that comes with the long-term-support Node.js on the host.

### Use case: How do I start a new Node project?
Run it in an empty folder. `npm init -y` writes a `package.json` with default answers, which you can edit later.

```sh
npm init -y
```

### Use case: How do I add a package to my project?
`npm install` downloads the package into `node_modules`, adds it to `dependencies` in `package.json` and records the exact version in `package-lock.json`. Reviewed only, because it needs the network.

Warning: a package can run code when it is installed, so install only packages you trust.

```sh
npm install express
```

### Use case: How do I add a package that only development needs?
`--save-dev` lists the package under `devDependencies`, for tools such as linters and test runners that the running program does not need. Reviewed only, because it needs the network.

```sh
npm install --save-dev eslint
```

### Use case: How do I install everything a project needs?
In a project that already has a `package.json`, `npm install` downloads every package it lists. Reviewed only, because it needs the network.

```sh
npm install
```

### Use case: How do I install exactly what the lock file says?
`npm ci` deletes `node_modules` and installs the versions in `package-lock.json`, which is what a build server wants. It fails if the lock file and `package.json` disagree. Reviewed only, because it needs the network.

```sh
npm ci
```

### Use case: How do I remove a package?
`npm uninstall` deletes the package from `node_modules` and removes it from `package.json`. Reviewed only, because it needs the network.

```sh
npm uninstall express
```

### Use case: How do I see which packages are installed?
`--depth=0` lists only the packages your project asked for, not what they depend on. Reviewed only, because it needs an install first.

```sh
npm ls --depth=0
```

### Use case: How do I run a script from package.json?
`npm run` runs the command stored under `scripts` in `package.json`; here the script is named `build`.

```sh
npm run build
```

### Use case: How do I run the project's tests?
`npm test` runs the `test` script of `package.json`; it is a short form of `npm run test`.

```sh
npm test
```

### Use case: How do I list the scripts a project has?
`npm run` with no name prints every script in `package.json` and the command behind each.

```sh
npm run
```

### Use case: How do I add a script to package.json?
`npm pkg set` edits `package.json` for you, so the script name and its command are written correctly.

```sh
npm pkg set scripts.hi="echo hi"
```

### Use case: How do I see which packages are out of date?
`npm outdated` compares the installed versions with the newest ones in the registry and shows the current, wanted and latest version of each. Reviewed only, because it needs the network.

```sh
npm outdated
```

### Use case: How do I update my packages?
`npm update` installs the newest versions that the ranges in `package.json` allow; it does not jump to a new major version. Reviewed only, because it needs the network.

```sh
npm update
```

### Use case: How do I check my packages for known vulnerabilities?
`npm audit` sends the list of installed packages to the registry and reports the known security problems in them. Reviewed only, because it needs the network.

```sh
npm audit
```

### Use case: How do I run a tool without installing it?
`npx` downloads a package if needed, runs its command and leaves your project alone. Reviewed only, because it needs the network.

Warning: this runs code from the registry, so use it only for packages you trust.

```sh
npx cowsay hello
```

### Use case: How do I look up the newest version of a package?
`npm view` reads the registry; adding a field name such as `version` prints just that field. Reviewed only, because it needs the network.

```sh
npm view express version
```

### Examples
Print the installed version; reviewed only, because the output changes with each release:

```sh
npm --version
```

### Subcommands
`npm install` downloads the packages that the project needs. `npm run NAME` runs a script from `package.json`. `npm init` creates a `package.json`.

### Common mistakes
Run `npm` in the folder that holds `package.json`, or it uses a different project or none. `npm install` writes to `node_modules` and `package-lock.json`; commit the lock file and do not commit `node_modules`. A package can run code when it is installed, so install only what you trust. A global install (`-g`) changes your whole system; prefer `npx` or a project install. Do not use `sudo` with `npm`: it leaves files that you cannot change.

### Portability
The commands are the same on every system, and details change between npm versions. The use cases that use the network are reviewed only: they were not run by the tests, and their text follows the npm documentation. The use cases that start a project, run or list a script, or add a script were executed on the npm of the host, with a fixture project created by the tests; the version example is reviewed only. The Common examples were executed on npm (the version that comes with the Node.js on the host) (see the development guide for the exact check).

## Upstream
### About upstream npm
This is the upstream `npm` tool, installed with Node.js. Its version follows the Node.js release.
