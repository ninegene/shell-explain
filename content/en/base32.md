---
schema_version: 1
id: base32
title: base32
summary: Encode data as base32 text, or decode it back.
aliases: [gbase32]
tags: [text, encoding]
implementations: [gnu]
updated: 2026-12-11
popularity: 4
references:
  - https://www.gnu.org/software/coreutils/manual/html_node/base32-invocation.html
  - https://manpages.ubuntu.com/manpages/resolute/man1/gnubase32.1.html
---
## Common
### Overview
`base32` encodes data using only capital letters `A` to `Z` and the digits `2` to `7`, plus `=` for padding. It is longer than base64 but safe in places that ignore case or cannot use symbols. With `-d` it decodes. Like base64, it is an encoding, not encryption.

### Background
Base32 is the encoding described in RFC 4648. `base32` is part of GNU coreutils; macOS does not ship it, and the BusyBox 1.37.0 build used for this page has no such applet, so this page has only a GNU view.

### Use case: How do I encode text as base32?
`base32` uses only capital letters and digits.

```sh
printf hello | base32
```

### Use case: How do I decode base32 text?
`-d` decodes.

```sh
printf NBSWY3DP | base32 -d
```

### Use case: How do I check that base32 output is not wrapped?
`-w 0` turns off line wrapping. Here `grep -c` counts the lines.

```sh
printf '%0100d' 0 | base32 -w 0 | grep -c .
```

### Examples
Encode a longer text:

```sh
printf 'hello world' | base32
```

### Option: -d
Decode instead of encode.

### Option: -w, --wrap
Wrap encoded lines after this many characters; `-w 0` never wraps.

### Common mistakes
Base32 output is about 60 percent bigger than the input, more than base64. Padding with `=` is part of the standard, so keep it when you pass the text on. Do not confuse it with other base32 alphabets, such as the Crockford variant, which `base32` does not produce.

### Portability
This page covers GNU only. `base64` is the encoding to use when a tool must work everywhere. The Common examples were executed on GNU coreutils 9.11 (see the development guide for the exact check). The use cases were executed on GNU coreutils.

## GNU
### About GNU base32
GNU base32 is part of GNU coreutils, and this page's checks ran coreutils 9.11.
