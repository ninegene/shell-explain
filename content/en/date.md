---
schema_version: 1
id: date
title: date
summary: Print the date and time in a chosen format.
aliases: [gdate]
tags: [time, system]
implementations: [gnu, apple, busybox]
updated: 2026-12-12
popularity: 2
references:
  - https://www.gnu.org/software/coreutils/manual/html_node/date-invocation.html
  - https://man.freebsd.org/cgi/man.cgi?query=date&sektion=1
  - https://busybox.net/downloads/BusyBox.html
  - https://manpages.ubuntu.com/manpages/resolute/man1/gnudate.1.html
---
## Common
### Overview
`date` prints the current date and time. A format that starts with `+` chooses the layout, for example `+%Y-%m-%d` for `2026-11-08`. `-u` uses UTC instead of the local time zone. Giving `date` a bare number such as `110812002026` tries to set the system clock, so only ever pass it a `+` format unless you mean to change the time.

The current time changes on every run, so the outputs shown here vary; the checks match their shape only.

### Background
A `date` command appeared in Version 1 Unix, according to the FreeBSD and macOS manuals. Today the name covers GNU date, the date that macOS ships, and the date applet in BusyBox. They agree on printing the current time with a `+` format, `-u`, and the conversions the examples use, and differ on how to read or convert a specific time: GNU uses `-d`, while macOS uses `-r` and `-j -f`.

### Use case: How do I print today's date?
`+%Y-%m-%d` prints year, month and day, such as `2026-12-10`.

```sh
date +%Y-%m-%d
```

### Use case: How do I print the current time?
`+%H:%M:%S` prints hours, minutes and seconds on a 24-hour clock.

```sh
date +%H:%M:%S
```

### Use case: How do I print a timestamp in UTC?
`-u` uses UTC. The `T` and `Z` make it an ISO 8601 timestamp.

```sh
date -u +%Y-%m-%dT%H:%M:%SZ
```

### Use case: How do I print seconds since 1970-01-01 UTC?
`+%s` is handy for timestamps and comparisons.

```sh
date +%s
```

### Use case: How do I print the day of the week?
`+%A` prints the full name of the day.

```sh
date +%A
```

### Use case: How do I put today's date in a file name?
Use command substitution inside double quotes.

```sh
echo "backup-$(date +%Y-%m-%d).tar"
```

### Use case: How do I print the name of the time zone?
`+%Z` prints the zone name; with `-u` it is always `UTC`.

```sh
date -u +%Z
```

### Examples
Print only the year:

```sh
date +%Y
```

### Option: -u
Use Coordinated Universal Time instead of the local time zone.

### Common mistakes
A format without the leading `+` is read as a new time to set, not as a layout. `%Z` prints an abbreviation such as `PST`, which is ambiguous; use `%z` for a numeric offset when a script needs one. Showing or converting a time given on the command line differs between implementations, so the Common examples only print the current time.

### Portability
The Common examples use `-u` and the `%Y %m %d %H %M %S %s %A %Z` conversions, which all three implementations accept. Reading or converting a specific time (`-d` on GNU, `-r` and `-j -f` on macOS) is different on each, and the examples are in the sections below. The Common example was executed on GNU coreutils 9.11, macOS system tools (see the development guide for the exact check); BusyBox was not run for it. The use cases were executed on GNU coreutils and macOS system tools; BusyBox was not run for them. They use only options that GNU, macOS and BusyBox document.

## GNU
### About GNU date
GNU date is part of GNU coreutils, and this page's checks ran coreutils 9.11. It converts a specific time with `-d`, including the `@seconds` form.

### GNU examples
Convert a count of seconds since 1970 into a date with `-d @`. This is a GNU extension:

```sh
date -u -d @86400 +%Y-%m-%d
```

Parse a date and time written in words or digits and print it as seconds since 1970:

```sh short="Parse a date and print it as seconds since 1970"
date -u -d '2026-11-08 12:00' +%s
```

## Apple
### About macOS date
This is the date in `/bin` on macOS. It converts a specific time with `-r` for seconds since 1970, or `-j -f` with an input format.

### Apple examples
Convert seconds since 1970 into a date with `-r`. On GNU, `-r` takes a file name instead:

```sh
date -u -r 86400 +%Y-%m-%d
```

Parse a time with `-j -f`; `-j` stops `date` from trying to set the clock, and `-f` gives the input format:

```sh
date -u -j -f '%Y-%m-%d %H:%M:%S' '2026-11-08 12:00:00' +%s
```

## BusyBox
### About BusyBox date
BusyBox bundles date as an applet, and anything beyond the common options depends on how it was built. BusyBox was not run for the examples on this page.

### BusyBox examples
BusyBox accepts `-d @seconds` like GNU:

```sh
date -u -d @86400 +%Y-%m-%d
```
