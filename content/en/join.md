---
schema_version: 1
id: join
title: join
summary: Combine lines of two sorted files that share a key.
aliases: [gjoin]
tags: [text, files, columns]
implementations: [gnu, apple]
updated: 2026-12-11
popularity: 4
references:
  - https://www.gnu.org/software/coreutils/manual/html_node/join-invocation.html
  - https://man.freebsd.org/cgi/man.cgi?query=join&sektion=1
  - https://manpages.ubuntu.com/manpages/resolute/man1/gnujoin.1.html
---
## Common
### Overview
`join` combines two files line by line where they share a key, like a lookup between two small tables. By default the key is the first word of each line, and both files must be sorted by that key. The output has the key, the rest of the first file's line, and the rest of the second file's line.

### Background
The macOS manual says `join` conforms to IEEE Std 1003.1-2001 (POSIX.1) and gives no date for its first appearance. Today the name covers GNU join and the join that macOS ships. The BusyBox 1.37.0 build used for this page's checks has no `join` applet. The two agree on the key options `-1`, `-2` and `-t`, and on `-a` for unmatched lines.

### Use case: How do I combine two files on a shared first word?
`join` matches the first field of each file and prints the matching lines. Both files must be sorted on it.

```sh
join names.txt roles.txt
```

### Use case: How do I keep lines of the first file that have no match?
`-a 1` also prints the unmatched lines of file 1.

```sh
join -a 1 names.txt roles.txt
```

### Use case: How do I show lines of the first file that have no match?
`-v 1` prints only the unmatched lines of file 1.

```sh
join -v 1 names.txt roles.txt
```

### Use case: How do I choose which fields are printed?
`-o` lists the fields as `file.field`.

```sh
join -o 1.2,2.2 names.txt roles.txt
```

### Use case: How do I join comma-separated files?
`-t` sets the field separator.

```sh
join -t, names.csv roles.csv
```

### Use case: How do I match on a different column of the second file?
`-2 2` makes the second field of file 2 the key.

```sh
join -2 2 names2.txt roles2.txt
```

### Examples
Show lines of the second file that have no match:

```sh
join -v 2 names.txt more.txt
```

### Option: -a
Also print the unmatched lines of file 1 or file 2, as in `-a 1`.

### Option: -v
Print only the unmatched lines of file 1 or file 2, as in `-v 1`.

### Option: -t
Use this character as the field separator instead of blanks.

### Option: -1
Use this field number of file 1 as the key, as in `-1 2`.

### Option: -2
Use this field number of file 2 as the key, as in `-2 2`.

### Common mistakes
Unsorted input gives missing or wrong matches without an error; sort both files on the key first, with the same settings. When you change the key with `-1` or `-2`, sort on that field. Field separators are runs of blanks unless you give `-t`, so a name with a space splits into two fields.

### Portability
Only the options listed above are in the Common examples, and BusyBox has no `join`, so this page has no BusyBox view. GNU adds `--header` and `--check-order`, which macOS does not have. The Common examples were executed on GNU coreutils 9.11 and macOS system tools (see the development guide for the exact check). The use cases were executed on GNU coreutils and macOS system tools.

## GNU
### About GNU join
GNU join is part of GNU coreutils, and this page's checks ran coreutils 9.11. It can treat the first line of each file as a header.

### GNU examples
Keep the header lines at the top of the output with `--header`:

```sh
printf 'id name\n1 alice\n' > names.txt && printf 'id role\n1 admin\n' > roles.txt && join --header names.txt roles.txt
```

### Option: --header
Treat the first line of each input file as field names, and print them first.

## Apple
### About macOS join
This is the join in `/usr/bin` on macOS. It follows the BSD implementation.

### Apple notes
macOS `join` has the key options shown above. It has no `--header` or `--check-order`.
