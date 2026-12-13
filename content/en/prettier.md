---
schema_version: 1
id: prettier
title: prettier
summary: Format JavaScript, JSON, CSS, Markdown and other files in a fixed style.
aliases: []
tags: [developer, format, web]
implementations: [upstream]
updated: 2026-12-11
popularity: 3
references:
  - https://prettier.io/docs/en/cli.html
  - https://prettier.io/docs/en/options.html
---
## Common
### Overview
`prettier` rewrites code in a fixed style, so a team stops arguing about layout. It understands JavaScript, TypeScript, JSON, CSS, HTML, Markdown, YAML and more. With a file name it prints the formatted result; with `--check` it only says whether files are already formatted, and with `--write` it changes them.

### Background
`prettier` is an open-source tool written in JavaScript, so it needs Node.js to run. Its options are in the CLI documentation, and many are set once in a `.prettierrc` file. The tool tested here is Prettier 3.9.10.

### Use case: How do I format a file and print the result?
`prettier` fixes spacing and adds the semicolon.

```sh
prettier a.js
```

### Use case: How do I check whether a file is formatted?
`--check` exits with 1 when the file needs formatting.

```sh
{ prettier --check a.js 2> /dev/null || echo needs-formatting; }
```

### Use case: How do I format text from standard input?
`--parser` names the language.

```sh
printf '{"a":1,"b":[1,2]}\n' | prettier --parser json
```

### Use case: How do I rewrite a file in place?
`--write` replaces it with the formatted version.

Warning: the file is rewritten.

```sh
prettier --write a.js > /dev/null && cat a.js
```

### Examples
Format a JSON file:

```sh
prettier data.json
```

### Option: --check
Report whether files are formatted, and set the exit status.

### Option: --write
Rewrite the files in place.

### Option: --parser
Choose the language when it cannot be told from a file name.

### Common mistakes
Without `--write`, `prettier` prints the formatted file and leaves the original alone, which is easy to miss. It has few options on purpose, so most disagreements are settled by its defaults. A `.prettierrc` and an `.editorconfig` in a parent folder change the result, which can make your output differ from an example. Files that are listed in `.prettierignore` are skipped. It does not fix mistakes in the code: it only changes layout, and a syntax error stops it.

### Portability
The result can change between major versions, so teams pin a version. It runs wherever Node.js runs. The examples were executed on Prettier 3.9.10. The Common examples were executed on Prettier 3.9.10 (running on Node.js) (see the development guide for the exact check). The use cases were executed on the upstream tool.

## Upstream
### About upstream prettier
This is the upstream `prettier` tool. It is installed with npm, so its version is the one in your project or the global one.
