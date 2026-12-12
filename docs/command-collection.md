# Stage 4 command collection checklist

Stage 4 expanded the original four-command collection to the full inventory below. The checklist now records what was done; each entry names its batch and date, and the evidence tables say what was executed and what was reviewed only.

## Inventory source and scope

Inventory recorded on 2026-10-30 from the local reference's `config/shell/explain.sh`, its 58 `cheatsheets/*.txt` files, and its 142 `gnu-tools.txt` rows. Sources: [explain.sh](https://github.com/winmetta/bootstrap-dev-env/blob/main/config/shell/explain.sh), [cheat sheets](https://github.com/winmetta/bootstrap-dev-env/tree/main/config/shell/cheatsheets), and [GNU catalog](https://github.com/winmetta/bootstrap-dev-env/blob/main/config/shell/gnu-tools.txt). These supply the candidate inventory, not permission to copy explanations. Author original text and consult upstream documentation while implementing each batch.

Include commands exposed by the dispatcher, tool listing, generated GNU helpers, and named lookup aliases. Internal implementation plumbing in `explain.sh` is not an extra content requirement. Dynamic fallback to any executable on a user's PATH is not a finite inventory. Review the inventory against the reference again before closing stage 4 and record any scope changes.

An unchecked command needs an original or expanded page, applicable implementation coverage, and validation. The existing `grep`, `sed`, `find`, and `cd` pages were expanded and reviewed first (checked below). Package/topic helpers and lookup aliases have separate dispositions below.

## Per-command completion criteria

- Explain the purpose, prerequisites, common tasks, common mistakes, and portability limits in the canonical Markdown page, with a `Background` section and an `About` section for each implementation view (required; see [content format](content-format.md)).
- Cover commonly used options and practical examples: start with 5–10 distinct everyday use cases where meaningful; small commands may need fewer, complex tools may need more. Do not pad trivial commands or claim an exhaustive manual. Explain option arguments and expected behavior.
- Keep each example in a separate fenced block, and use structured option sections and the existing compact output conventions in AGENTS.md.
- Identify applicable implementations separately from OS: GNU, Apple/macOS, BusyBox, and Bash builtins where relevant. Research FreeBSD/OpenBSD or other implementations when applicable; explicitly mark unsupported/not-applicable variants instead of inventing them. BusyBox applet availability/options vary by build. Modern tools such as jq or Git need their actual upstream implementation, not fabricated GNU/BusyBox variants.
- Record upstream manual links, tested OS/implementation/version, minimum-version assumptions, and whether each example was executed or only reviewed. Common examples must hold for all declared variants. Provide variant examples/options for actual differences.
- Exercise safe examples in temporary fixtures on applicable available environments. Clearly document untested or unavailable environments; required supported behavior needs execution evidence before checking the entry off. Never run destructive, privileged, authenticated cloud, or account-changing examples against real resources.
- Verify lookup, search, aliases, option selection, default examples, `--details`, JSON, and web content agree. Run content validation and relevant tests per batch; run the full Go/check/web suites before stage 4 closes.

## Implementation prerequisites

Done in the stage 4 batch 1 schema change, with Go, CLI, detection, and web tests:

- Implementations come from one registry (`catalog.Implementations`): gnu, apple, busybox, mawk, procps, bash, zsh, and upstream. The `procps` row exists because the process tools of most Linux systems (ps, pgrep, pkill, top, free) come from procps-ng, which is neither GNU coreutils nor BusyBox. The `mawk` row exists because the default awk on Debian-based Linux is mawk, not GNU awk; gawk is covered by `gnu` and macOS awk by `apple`. Git, curl, jq, and similar tools use `upstream` instead of a mislabeled GNU/BusyBox variant.
- Symbolic lookup names such as `[` are aliases of a safe canonical ID (`test`), so filenames, web routes, and JSON IDs keep the lowercase-letter rule.
- Shell-only entries and single-implementation `upstream` entries are selected without PATH probing.

Still open: detection probes only the commands in `detect.probed` (grep, sed, find, cat, head, tail, wc, sort, uniq, cut, tr, ls, mkdir, cp, mv, rm, chmod, xargs, gzip, tar, stat, date, awk; see [detection](detection.md)). New pages must work with portable/common content or explicit supported selection first. Add bounded, command-specific detection only with tests and an explicit policy; do not probe every new executable with `--version` or infer implementation from OS alone.

## Completed-page evidence

Reviewed and executed on 2026-11-08 (touch, ln, du, basename, dirname and tee on 2026-11-09; rmdir, mktemp, readlink, realpath, seq, paste, comm, join, nl and fold on 2026-11-10; env, printenv, id, whoami, uname, hostname, df, yes, sleep, expand and unexpand on 2026-11-10; the checksum and encoding tools of batch 3d on 2026-11-10; tac, shuf, od, split, csplit, fmt, factor, expr, nproc, timeout and truncate on 2026-11-10; dd, install, link, unlink, mkfifo, nohup, nice, sync, sum, tsort, pr and pathchk on 2026-11-10; groups, logname, tty, users, who, uptime, hostid, pinky, chown, chgrp, shred, dir, vdir, dircolors and mknod on 2026-11-10; echo, printf, pwd, true, false, test, kill and arch on 2026-11-10; numfmt, ptx, stdbuf, stty, chroot, chcon, runcon and coreutils on 2026-11-10; diff, cmp, diff3, sdiff, patch and zcat on 2026-11-10; the gzip family of batch 3k on 2026-11-10; the upstream tools of batch 3l on 2026-11-10) (macOS Homebrew coreutils 9.11 was exercised through its `g`-prefixed names). Every authored example has a recorded expected result in `internal/examplecheck` (a test enforces this), and the same fixture and expectations run in both runners below. Evidence covers the listed builds, not every version or BusyBox configuration.

| Page | Examples | Apple/macOS 26.6.2 | GNU (Homebrew) | BusyBox 1.37.0 / GNU (Alpine 3.24.3, QEMU) | Bash |
| --- | --- | --- | --- | --- | --- |
| `grep` | 11 common, 1 GNU; plus 17 use cases | system grep 2.6.0-FreeBSD, executed | grep 3.12, executed | BusyBox 1.37.0 and GNU 3.12, executed; use cases not run on BusyBox | n/a |
| `sed` | 10 common, backup edits per variant; plus 16 use cases | system sed, executed | sed 4.10, executed | BusyBox 1.37.0 and GNU 4.9, executed; use cases not run on BusyBox | n/a |
| `find` | 8 common, 1 GNU; plus 16 use cases | system find, executed | findutils 4.10.0, executed | BusyBox 1.37.0 and GNU 4.10.0, executed; use cases not run on BusyBox | n/a |
| `cat` | 7 use cases, 1 common example | system `/bin/cat`, executed | coreutils 9.11, executed | BusyBox 1.37.0 and coreutils 9.11, executed; use cases not run on BusyBox | n/a |
| `head` | 8 use cases, 1 common example, 1 GNU | system head, executed | coreutils 9.11, executed | BusyBox 1.37.0 and coreutils 9.11, executed; use cases not run on BusyBox | n/a |
| `tail` | 6 use cases run, 2 reviewed only (`tail -f` never ends), 1 common example | system tail, executed | coreutils 9.11, executed | BusyBox 1.37.0 and coreutils 9.11, executed; use cases not run on BusyBox | n/a |
| `wc` | 6 use cases, 2 common examples, 1 GNU | system wc, executed | coreutils 9.11, executed | BusyBox 1.37.0 and coreutils 9.11, executed; use cases not run on BusyBox | n/a |
| `sort` | 6 common; plus 11 use cases | system sort (2.3-Apple), executed | coreutils 9.11, executed | BusyBox 1.37.0 and coreutils 9.11, executed; use cases not run on BusyBox | n/a |
| `uniq` | 6 common; plus 10 use cases | system uniq, executed | coreutils 9.11, executed | BusyBox 1.37.0 and coreutils 9.11, executed; use cases not run on BusyBox | n/a |
| `cut` | 6 common, 1 GNU; plus 12 use cases | system cut, executed | coreutils 9.11, executed | BusyBox 1.37.0 and coreutils 9.11, executed; use cases not run on BusyBox | n/a |
| `tr` | 7 common; plus 16 use cases | system tr, executed | coreutils 9.11, executed | BusyBox 1.37.0 and coreutils 9.11, executed; use cases not run on BusyBox | n/a |
| `ls` | 8 common, 1 GNU; plus 13 use cases | system `/bin/ls`, executed | coreutils 9.11, executed | BusyBox 1.37.0 and coreutils 9.11, executed; use cases not run on BusyBox | n/a |
| `mkdir` | 5 common, 1 GNU; plus 13 use cases | system mkdir, executed | coreutils 9.11, executed | BusyBox 1.37.0 and coreutils 9.11, executed; use cases not run on BusyBox | n/a |
| `cp` | 5 common, 1 GNU; plus 16 use cases | system cp, executed | coreutils 9.11, executed | BusyBox 1.37.0 and coreutils 9.11, executed; use cases not run on BusyBox | n/a |
| `mv` | 5 common, 1 GNU; plus 15 use cases | system mv, executed | coreutils 9.11, executed | BusyBox 1.37.0 and coreutils 9.11, executed; use cases not run on BusyBox | n/a |
| `rm` | 4 common, 1 GNU; plus 13 use cases | system rm, executed | coreutils 9.11, executed | BusyBox 1.37.0 and coreutils 9.11, executed; use cases not run on BusyBox | n/a |
| `chmod` | 6 common, 1 GNU; plus 13 use cases | system `/bin/chmod`, executed | coreutils 9.11, executed | BusyBox 1.37.0 and coreutils 9.11, executed; use cases not run on BusyBox | n/a |
| `xargs` | 6 common, 1 GNU; plus 10 use cases | system xargs, executed | findutils 4.10.0, executed | BusyBox 1.37.0 and findutils 4.10.0, executed; use cases not run on BusyBox | n/a |
| `gzip` | 10 use cases, 2 common examples, 1 GNU | system gzip (Apple gzip 479), executed | gzip 1.14, executed (with Homebrew gzip first on PATH, because a version-manager wrapper script is never probed) | BusyBox 1.37.0 and Alpine GNU gzip, executed; use cases not run on BusyBox or Alpine | n/a |
| `tar` | 6 common, 1 GNU; plus 15 use cases | system bsdtar 3.5.3, executed | GNU tar, executed | BusyBox 1.37.0 and Alpine GNU tar, executed for the earlier common examples; the current common example and the use cases not run on BusyBox | n/a |
| `stat` | 1 common use case, 1 common example; 3 GNU, 3 Apple use cases; 2 BusyBox | system `/usr/bin/stat`, executed | coreutils 9.11, executed | BusyBox 1.37.0 and coreutils 9.11, executed; use cases not run on BusyBox | n/a |
| `date` | 7 use cases, 1 common example; 2 GNU, 2 Apple, 1 BusyBox | system `/bin/date`, executed | coreutils 9.11, executed | BusyBox 1.37.0 and coreutils 9.11, executed for the earlier common examples; the current common example and the use cases not run on BusyBox | n/a |
| `awk` | 8 common; 2 GNU, 1 BusyBox; plus 17 use cases | system `/usr/bin/awk` (awk version 20200816), executed | gawk 5.4.0, executed (with Homebrew gawk first on PATH, because a version-manager wrapper script is never probed) | BusyBox 1.37.0, gawk 5.3.2 and mawk 1.3.4, executed; use cases not run on BusyBox | n/a |
| `touch` | 7 use cases, 1 common example, 1 GNU | system `/usr/bin/touch`, executed | coreutils 9.11, executed | BusyBox 1.37.0 and coreutils 9.11, executed; use cases not run on BusyBox | n/a |
| `ln` | 8 use cases, 1 common example, 1 GNU | system `/bin/ln`, executed | coreutils 9.11, executed | BusyBox 1.37.0 and coreutils 9.11, executed; use cases not run on BusyBox | n/a |
| `du` | 8 use cases, 1 common example, 1 GNU (sizes checked by shape only) | system `/usr/bin/du`, executed | coreutils 9.11, executed | BusyBox 1.37.0 and coreutils 9.11, executed; use cases not run on BusyBox | n/a |
| `basename` | 5 use cases, 1 common example, 1 GNU | system `/usr/bin/basename`, executed | coreutils 9.11, executed | BusyBox 1.37.0 and coreutils 9.11, executed for the earlier common examples; the current common example and the use cases not run on BusyBox | n/a |
| `dirname` | 4 use cases, 1 common example, 1 GNU | system `/usr/bin/dirname`, executed | coreutils 9.11, executed | BusyBox 1.37.0 and coreutils 9.11, executed; use cases not run on BusyBox | n/a |
| `tee` | 5 use cases (1 reviewed only, it needs `sudo`), 1 common example, 1 GNU | system `/usr/bin/tee`, executed | coreutils 9.11, executed | BusyBox 1.37.0 and coreutils 9.11, executed; use cases not run on BusyBox | n/a |
| `rmdir` | 3 use cases, 1 common example, 1 GNU | system `/bin/rmdir`, executed | coreutils 9.11, executed | BusyBox 1.37.0 and coreutils 9.11, executed; use cases not run on BusyBox | n/a |
| `mktemp` | 4 use cases, 1 common example, 1 GNU | system `/usr/bin/mktemp`, executed | coreutils 9.11, executed | BusyBox 1.37.0 and coreutils 9.11, executed; use cases not run on BusyBox | n/a |
| `readlink` | 4 use cases, 1 common example, 1 GNU | system `/usr/bin/readlink`, executed | coreutils 9.11, executed | BusyBox 1.37.0 and coreutils 9.11, executed for the earlier common examples; the current common example and the use cases not run on BusyBox | n/a |
| `realpath` | 4 use cases, 1 common example, 2 GNU | system `/bin/realpath`, executed | coreutils 9.11, executed | BusyBox 1.37.0 and coreutils 9.11, executed; use cases not run on BusyBox | n/a |
| `seq` | 6 use cases, 1 common example, 1 GNU | system `/usr/bin/seq`, executed | coreutils 9.11, executed | BusyBox 1.37.0 and coreutils 9.11, executed for the earlier common examples; the current common example and the use cases not run on BusyBox | n/a |
| `paste` | 6 use cases, 1 common example | system `/usr/bin/paste`, executed | coreutils 9.11, executed | BusyBox 1.37.0 and coreutils 9.11, executed for the earlier common examples; the current common example and the use cases not run on BusyBox | n/a |
| `comm` | 4 use cases, 1 common example, 1 GNU | system `/usr/bin/comm`, executed | coreutils 9.11, executed | BusyBox 1.37.0 and coreutils 9.11, executed for the earlier common examples; the current common example and the use cases not run on BusyBox | n/a |
| `join` | 6 use cases, 1 common example, 1 GNU | system `/usr/bin/join`, executed | coreutils 9.11, executed | no BusyBox applet (checked with `busybox --list` in the guest) | n/a |
| `nl` | 4 use cases, 1 common example, 1 GNU | system `/usr/bin/nl`, executed | coreutils 9.11, executed | BusyBox 1.37.0 and coreutils 9.11, executed; use cases not run on BusyBox | n/a |
| `fold` | 4 use cases, 1 common example, 1 GNU | system `/usr/bin/fold`, executed | coreutils 9.11, executed | BusyBox 1.37.0 and coreutils 9.11, executed; use cases not run on BusyBox | n/a |
| `env` | 4 use cases, 1 common example, 1 GNU | system `/usr/bin/env`, executed | coreutils 9.11, executed | BusyBox 1.37.0 and coreutils 9.11, executed for the earlier common examples; the current common example and the use cases not run on BusyBox | n/a |
| `printenv` | 4 use cases, 1 common example | system `/usr/bin/printenv`, executed | coreutils 9.11, executed | BusyBox 1.37.0 and coreutils 9.11, executed for the earlier common examples; the current common example and the use cases not run on BusyBox | n/a |
| `id` | 5 use cases, 1 common example | system `/usr/bin/id`, executed | coreutils 9.11, executed | BusyBox 1.37.0 and coreutils 9.11, executed; use cases not run on BusyBox | n/a |
| `whoami` | 2 use cases, 1 common example | system `/usr/bin/whoami`, executed | coreutils 9.11, executed | BusyBox 1.37.0 and coreutils 9.11, executed; use cases not run on BusyBox | n/a |
| `uname` | 4 use cases, 1 common example | system `/usr/bin/uname`, executed | coreutils 9.11, executed | BusyBox 1.37.0 and coreutils 9.11, executed; use cases not run on BusyBox | n/a |
| `hostname` | 3 use cases, 1 common example | system `/bin/hostname`, executed | n/a | BusyBox 1.37.0, executed; use cases not run on BusyBox | n/a |
| `df` | 6 use cases, 1 common example (machine-dependent output checked by shape) | system `/bin/df`, executed | coreutils 9.11, executed | BusyBox 1.37.0 and coreutils 9.11, executed; use cases not run on BusyBox | n/a |
| `yes` | 4 use cases, 1 common example, 1 GNU | system `/usr/bin/yes`, executed | coreutils 9.11, executed | BusyBox 1.37.0 and coreutils 9.11, executed for the earlier common examples; the current common example and the use cases not run on BusyBox | n/a |
| `sleep` | 3 use cases, 1 common example, 1 GNU | system `/bin/sleep`, executed | coreutils 9.11, executed | BusyBox 1.37.0 and coreutils 9.11, executed; use cases not run on BusyBox | n/a |
| `expand` | 4 use cases, 1 common example, 1 GNU | system `/usr/bin/expand`, executed | coreutils 9.11, executed | BusyBox 1.37.0 and coreutils 9.11, executed for the earlier common examples; the current common example and the use cases not run on BusyBox | n/a |
| `unexpand` | 3 use cases, 1 common example, 1 GNU, 1 Apple | system `/usr/bin/unexpand`, executed | coreutils 9.11, executed | BusyBox 1.37.0 and coreutils 9.11, executed for the earlier common examples; the current common example and the use cases not run on BusyBox | n/a |
| `md5sum` | 7 use cases, 1 common example | system `/sbin/md5sum`, executed | coreutils 9.11, executed | BusyBox 1.37.0 and coreutils 9.11, executed for the earlier common examples; the current common example and the use cases not run on BusyBox | n/a |
| `sha1sum` | 7 use cases, 1 common example | system `/sbin/sha1sum`, executed | coreutils 9.11, executed | BusyBox 1.37.0 and coreutils 9.11, executed for the earlier common examples; the current common example and the use cases not run on BusyBox | n/a |
| `sha256sum` | 7 use cases, 1 common example | system `/sbin/sha256sum`, executed | coreutils 9.11, executed | BusyBox 1.37.0 and coreutils 9.11, executed for the earlier common examples; the current common example and the use cases not run on BusyBox | n/a |
| `sha512sum` | 7 use cases, 1 common example | system `/sbin/sha512sum`, executed | coreutils 9.11, executed | BusyBox 1.37.0 and coreutils 9.11, executed for the earlier common examples; the current common example and the use cases not run on BusyBox | n/a |
| `sha224sum` | 7 use cases, 1 common example | system `/sbin/sha224sum`, executed | coreutils 9.11, executed | no BusyBox applet (checked with `busybox --list`) | n/a |
| `sha384sum` | 7 use cases, 1 common example | system `/sbin/sha384sum`, executed | coreutils 9.11, executed | no BusyBox applet (checked with `busybox --list`) | n/a |
| `cksum` | 5 use cases, 1 common example, 1 GNU | system `/usr/bin/cksum`, executed | coreutils 9.11, executed | BusyBox 1.37.0 and coreutils 9.11, executed for the earlier common examples; the current common example and the use cases not run on BusyBox | n/a |
| `base64` | 4 use cases, 1 common example, 1 GNU, 1 Apple | system `/usr/bin/base64`, executed | coreutils 9.11, executed | BusyBox 1.37.0 and coreutils 9.11, executed for the earlier common examples; the current common example and the use cases not run on BusyBox | n/a |
| `b2sum` | 4 use cases, 1 common example | not shipped by macOS (checked on the host) | coreutils 9.11, executed | no BusyBox applet (checked with `busybox --list`) | n/a |
| `base32` | 3 use cases, 1 common example | not shipped by macOS (checked on the host) | coreutils 9.11, executed | no BusyBox applet (checked with `busybox --list`) | n/a |
| `basenc` | 4 use cases, 1 common example | not shipped by macOS (checked on the host) | coreutils 9.11, executed | no BusyBox applet (checked with `busybox --list`) | n/a |
| `tac` | 5 use cases, 1 common example | not shipped by macOS (checked on the host) | coreutils 9.11, executed | BusyBox 1.37.0 and coreutils 9.11, executed for the earlier common examples; the current common example and the use cases not run on BusyBox | n/a |
| `shuf` | 4 use cases, 1 common example, 2 GNU | not shipped by macOS (checked on the host) | coreutils 9.11, executed | BusyBox 1.37.0 and coreutils 9.11, executed for the earlier common examples; the current common example and the use cases not run on BusyBox | n/a |
| `od` | 6 use cases, 1 common example, 1 GNU | system `/usr/bin/od`, executed | coreutils 9.11, executed | BusyBox 1.37.0 and coreutils 9.11, executed for the earlier common examples; the current common example and the use cases not run on BusyBox | n/a |
| `split` | 4 use cases, 1 common example, 2 GNU, 1 Apple | system `/usr/bin/split`, executed | coreutils 9.11, executed | BusyBox 1.37.0 and coreutils 9.11, executed for the earlier common examples; the current common example and the use cases not run on BusyBox | n/a |
| `csplit` | 3 use cases, 1 common example, 1 GNU | system `/usr/bin/csplit`, executed | coreutils 9.11, executed | no BusyBox applet (checked with `busybox --list`) | n/a |
| `fmt` | 4 use cases, 1 common example | system `/usr/bin/fmt`, executed | coreutils 9.11, executed | no BusyBox applet (checked with `busybox --list`) | n/a |
| `factor` | 4 use cases, 1 common example, 1 GNU | not shipped by macOS (checked on the host) | coreutils 9.11, executed | BusyBox 1.37.0 and coreutils 9.11, executed for the earlier common examples; the current common example and the use cases not run on BusyBox | n/a |
| `expr` | 6 use cases, 1 common example, 1 GNU | system `/bin/expr`, executed | coreutils 9.11, executed | BusyBox 1.37.0 and coreutils 9.11, executed for the earlier common examples; the current common example and the use cases not run on BusyBox | n/a |
| `nproc` | 1 use cases, 1 common example, 1 GNU | not shipped by macOS (checked on the host) | coreutils 9.11, executed | BusyBox 1.37.0 and coreutils 9.11, executed; use cases not run on BusyBox | n/a |
| `timeout` | 4 use cases, 1 common example, 1 GNU | not shipped by macOS (checked on the host) | coreutils 9.11, executed | BusyBox 1.37.0 and coreutils 9.11, executed for the earlier common examples; the current common example and the use cases not run on BusyBox | n/a |
| `truncate` | 4 use cases, 1 common example, 1 GNU | system `/usr/bin/truncate`, executed | coreutils 9.11, executed | BusyBox 1.37.0 and coreutils 9.11, executed for the earlier common examples; the current common example and the use cases not run on BusyBox | n/a |
| `dd` | 6 use cases, 1 common example, 1 GNU, 1 Apple | system `/bin/dd`, executed | coreutils 9.11, executed | BusyBox 1.37.0 and coreutils 9.11, executed for the earlier common examples; the current common example and the use cases not run on BusyBox | n/a |
| `install` | 5 use cases, 1 common example, 1 GNU | system `/usr/bin/install`, executed | coreutils 9.11, executed | BusyBox 1.37.0 and coreutils 9.11, executed for the earlier common examples; the current common example and the use cases not run on BusyBox | n/a |
| `link` | 3 use cases, 1 common example | system `/bin/link`, executed | coreutils 9.11, executed | BusyBox 1.37.0 and coreutils 9.11, executed for the earlier common examples; the current common example and the use cases not run on BusyBox | n/a |
| `unlink` | 4 use cases, 1 common example | system `/bin/unlink`, executed | coreutils 9.11, executed | BusyBox 1.37.0 and coreutils 9.11, executed for the earlier common examples; the current common example and the use cases not run on BusyBox | n/a |
| `mkfifo` | 4 use cases, 1 common example | system `/usr/bin/mkfifo`, executed | coreutils 9.11, executed | BusyBox 1.37.0 and coreutils 9.11, executed for the earlier common examples; the current common example and the use cases not run on BusyBox | n/a |
| `nohup` | 2 use cases, 1 common example | system `/usr/bin/nohup`, executed | coreutils 9.11, executed | BusyBox 1.37.0 and coreutils 9.11, executed; use cases not run on BusyBox | n/a |
| `nice` | 2 use cases, 1 common example, 1 GNU | system `/usr/bin/nice`, executed | coreutils 9.11, executed | BusyBox 1.37.0 and coreutils 9.11, executed; use cases not run on BusyBox | n/a |
| `sync` | 2 use cases, 1 common example, 1 GNU | system `/bin/sync`, executed | coreutils 9.11, executed | BusyBox 1.37.0 and coreutils 9.11, executed; use cases not run on BusyBox | n/a |
| `sum` | 3 use cases, 1 common example | system `/usr/bin/sum`, executed | coreutils 9.11, executed | BusyBox 1.37.0 and coreutils 9.11, executed for the earlier common examples; the current common example and the use cases not run on BusyBox | n/a |
| `tsort` | 3 use cases, 1 common example | system `/usr/bin/tsort`, executed | coreutils 9.11, executed | no BusyBox applet (checked with `busybox --list`) | n/a |
| `pr` | 3 use cases, 1 common example | system `/usr/bin/pr`, executed | coreutils 9.11, executed | no BusyBox applet (checked with `busybox --list`) | n/a |
| `pathchk` | 3 use cases, 1 common example | system `/usr/bin/pathchk`, executed | coreutils 9.11, executed | no BusyBox applet (checked with `busybox --list`) | n/a |
| `groups` | 1 use cases, 1 common example | system `/usr/bin/groups`, executed | coreutils 9.11 on macOS only | BusyBox 1.37.0, executed; GNU ran on macOS with Homebrew coreutils only (not installed in the Alpine guest); use cases not run on BusyBox | n/a |
| `logname` | 1 use cases, 1 common example | system `/usr/bin/logname`, executed | coreutils 9.11, executed | no BusyBox applet (checked with `busybox --list`) | n/a |
| `tty` | 2 use cases, 1 common example, 1 GNU, 1 Apple | system `/usr/bin/tty`, executed | coreutils 9.11, executed | BusyBox 1.37.0 and coreutils 9.11, executed; use cases not run on BusyBox | n/a |
| `users` | 1 use cases, 1 common example | system `/usr/bin/users`, executed | coreutils 9.11, executed | no BusyBox applet (checked with `busybox --list`) | n/a |
| `who` | 1 use cases, 1 common example, 1 GNU, 1 Apple | system `/usr/bin/who`, executed | coreutils 9.11, executed | BusyBox 1.37.0 and coreutils 9.11, executed; use cases not run on BusyBox | n/a |
| `uptime` | 2 use cases, 1 common example | system `/usr/bin/uptime`, executed | coreutils 9.11 on macOS only | BusyBox 1.37.0, executed; GNU ran on macOS with Homebrew coreutils only (not installed in the Alpine guest); use cases not run on BusyBox | n/a |
| `hostid` | 1 common (shape only) | not shipped by macOS (checked on the host) | coreutils 9.11, executed | BusyBox 1.37.0 and coreutils 9.11, executed | n/a |
| `pinky` | 1 use cases, 1 common example | not shipped by macOS (checked on the host) | coreutils 9.11, executed | no BusyBox applet (checked with `busybox --list`) | n/a |
| `chown` | 6 use cases, 1 common example | system `/usr/sbin/chown`, executed | coreutils 9.11, executed | BusyBox 1.37.0 and coreutils 9.11, executed for the earlier common examples; the current common example and the use cases not run on BusyBox | n/a |
| `chgrp` | 4 use cases, 1 common example | system `/usr/bin/chgrp`, executed | coreutils 9.11, executed | BusyBox 1.37.0 and coreutils 9.11, executed for the earlier common examples; the current common example and the use cases not run on BusyBox | n/a |
| `shred` | 3 use cases, 1 common example | not shipped by macOS (checked on the host) | coreutils 9.11, executed | BusyBox 1.37.0 and coreutils 9.11, executed for the earlier common examples; the current common example and the use cases not run on BusyBox | n/a |
| `dir` | 1 use cases, 1 common example | not shipped by macOS (checked on the host) | coreutils 9.11, executed | no BusyBox applet (checked with `busybox --list`) | n/a |
| `vdir` | 1 use cases, 1 common example | not shipped by macOS (checked on the host) | coreutils 9.11, executed | no BusyBox applet (checked with `busybox --list`) | n/a |
| `dircolors` | 2 use cases, 1 common example | not shipped by macOS (checked on the host) | coreutils 9.11, executed | no BusyBox applet (checked with `busybox --list`) | n/a |
| `mknod` | 2 common | system `/sbin/mknod`, executed | coreutils 9.11, executed | BusyBox 1.37.0 and coreutils 9.11, executed | n/a |
| `echo` | 8 use cases, 1 common example, 2 Bash, 1 GNU, 1 Apple | system `/bin/echo`, executed | coreutils 9.11, executed | BusyBox 1.37.0 and coreutils 9.11, executed; use cases not run on BusyBox | Bash 5.2.37 builtin, executed on macOS (use cases on Bash 5.3.0) |
| `printf` | 9 use cases, 1 common example, 2 Bash | system `/usr/bin/printf`, executed | coreutils 9.11, executed | BusyBox 1.37.0 and coreutils 9.11, executed; use cases not run on BusyBox | Bash 5.2.37 builtin, executed on macOS (use cases on Bash 5.3.0) |
| `pwd` | 4 use cases, 1 common example | system `/bin/pwd`, executed | coreutils 9.11, executed | BusyBox 1.37.0 and coreutils 9.11, executed; use cases not run on BusyBox | Bash 5.2.37 builtin, executed on macOS |
| `true` | 5 use cases, 1 common example | system `/usr/bin/true`, executed | coreutils 9.11, executed | BusyBox 1.37.0 and coreutils 9.11, executed for the earlier common examples; the current common example and the use cases not run on BusyBox | Bash 5.2.37 builtin, executed on macOS |
| `false` | 4 use cases, 1 common example | system `/usr/bin/false`, executed | coreutils 9.11, executed | BusyBox 1.37.0 and coreutils 9.11, executed for the earlier common examples; the current common example and the use cases not run on BusyBox | Bash 5.2.37 builtin, executed on macOS |
| `test` | 9 use cases, 1 common example | system `/bin/test`, executed | coreutils 9.11, executed in the Linux guest only (GNU `test --version` prints no banner, so it is not auto-identified) | BusyBox 1.37.0 and coreutils 9.11, executed for the earlier common examples; the current common example and the use cases not run on BusyBox | Bash 5.2.37 builtin, executed on macOS |
| `kill` | 7 use cases, 1 common example | system `/bin/kill`, executed | no GNU view (the coreutils builds used do not include `kill`) | BusyBox 1.37.0, executed; use cases not run on BusyBox | Bash 5.2.37 builtin, executed on macOS |
| `arch` | 1 use cases, 1 common example | system `/usr/bin/arch`, executed | no GNU view (not installed by the coreutils builds used) | BusyBox 1.37.0, executed; use cases not run on BusyBox | n/a |
| `numfmt` | 7 use cases, 1 common example | not shipped by macOS (checked on the host) | coreutils 9.11, executed | no BusyBox applet (checked with `busybox --list`) | n/a |
| `ptx` | 1 use cases, 1 common example | not shipped by macOS (checked on the host) | coreutils 9.11, executed | no BusyBox applet (checked with `busybox --list`) | n/a |
| `stdbuf` | 2 use cases, 1 common example | system `/usr/bin/stdbuf`, executed | coreutils 9.11, executed | no BusyBox applet (checked with `busybox --list`) | n/a |
| `stty` | 3 use cases, 1 common example | system `/bin/stty`, not executed | not executed | BusyBox 1.37.0, not executed; use cases not run on BusyBox | n/a |
| `chroot` | 3 common, reviewed only (needs administrator rights) | system `/usr/sbin/chroot`, not executed | not executed | not executed | n/a |
| `chcon` | 3 GNU, reviewed only (needs SELinux) | not shipped by macOS (checked on the host) | not executed | no BusyBox applet (checked with `busybox --list`) | n/a |
| `runcon` | 3 GNU, reviewed only (needs SELinux) | not shipped by macOS (checked on the host) | not executed | no BusyBox applet (checked with `busybox --list`) | n/a |
| `coreutils` | 3 GNU (multi-call program) | not shipped by macOS (checked on the host) | coreutils 9.11, executed in the Linux guest only (Homebrew does not install it) | no BusyBox applet (checked with `busybox --list`) | n/a |
| `diff` | 6 use cases, 1 common example, 1 GNU, 1 Apple | system `/usr/bin/diff` (Apple diff, based on FreeBSD diff), executed | GNU 3.12 from a conda install managed by mise on the host, executed, and Alpine diffutils 3.12 in the guest | BusyBox 1.37.0, executed; use cases not run on BusyBox | n/a |
| `cmp` | 4 use cases, 1 common example, 1 GNU, 1 Apple | system `/usr/bin/cmp`, executed | GNU 3.12 from a conda install managed by mise on the host, executed, and Alpine diffutils 3.12 in the guest | BusyBox 1.37.0, executed; use cases not run on BusyBox | n/a |
| `diff3` | 2 use cases, 1 common example | system `/usr/bin/diff3`, executed | GNU 3.12 from a conda install managed by mise on the host, executed, and Alpine diffutils 3.12 in the guest (with the matching `diff` put on the path) | no BusyBox applet (checked with `busybox --list`) | n/a |
| `sdiff` | 3 use cases, 1 common example | system `/usr/bin/sdiff`, executed | GNU 3.12 from a conda install managed by mise on the host, executed, and Alpine diffutils 3.12 in the guest | no BusyBox applet (checked with `busybox --list`) | n/a |
| `patch` | 5 use cases, 1 common example | system `/usr/bin/patch` (2.0-12u11-Apple), executed | GNU patch 2.8, executed on the host (mise conda) and in the guest (Alpine patch) | no BusyBox applet (checked with `busybox --list`) | n/a |
| `zcat` | 5 use cases, 1 common example, 1 GNU, 1 Apple | system `/usr/bin/zcat` and `gzcat`, executed | gzip 1.14 on the host and Alpine gzip in the guest (a shell script, so not identified automatically) | BusyBox 1.37.0, executed for the earlier common examples; the current common example and the use cases not run on BusyBox | n/a |
| `zgrep` | 7 use cases, 1 common example | system `/usr/bin/zgrep`, executed | GNU gzip scripts, executed in the Linux guest only (the probe does not run scripts, so the host cannot select them) | no BusyBox applet (checked with `busybox --list`) | n/a |
| `zless` | 1 use cases, 1 common example | system `/usr/bin/zless`, executed | GNU gzip scripts, executed in the Linux guest only (the probe does not run scripts, so the host cannot select them) | no BusyBox applet (checked with `busybox --list`) | n/a |
| `zmore` | 1 use cases, 1 common example | system `/usr/bin/zmore`, executed | GNU gzip scripts, executed in the Linux guest only (the probe does not run scripts, so the host cannot select them) | no BusyBox applet (checked with `busybox --list`) | n/a |
| `zcmp` | 3 use cases, 1 common example | system `/usr/bin/zcmp`, executed | GNU gzip scripts, executed in the Linux guest only (the probe does not run scripts, so the host cannot select them) | no BusyBox applet (checked with `busybox --list`) | n/a |
| `zdiff` | 3 use cases, 1 common example | system `/usr/bin/zdiff`, executed | GNU gzip scripts, executed in the Linux guest only (the probe does not run scripts, so the host cannot select them) | no BusyBox applet (checked with `busybox --list`) | n/a |
| `zforce` | 3 use cases, 1 common example | system `/usr/bin/zforce`, executed | GNU gzip scripts, executed in the Linux guest only (the probe does not run scripts, so the host cannot select them) | no BusyBox applet (checked with `busybox --list`) | n/a |
| `gzexe` | 2 common | system `/usr/bin/gzexe`, executed | GNU gzip scripts, executed in the Linux guest only (the probe does not run scripts, so the host cannot select them) | no BusyBox applet (checked with `busybox --list`) | n/a |
| `znew` | 2 common, reviewed only (needs `compress`) | system `/usr/bin/znew`, not executed | not executed | no BusyBox applet (checked with `busybox --list`) | n/a |
| `uncompress` | 2 common, reviewed only (needs `compress`) | system `/usr/bin/uncompress`, not executed | not executed | no BusyBox applet (checked with `busybox --list`) | n/a |
| `ps` | 7 use cases, 1 common example, 1 Apple, 1 procps | system `/bin/ps`, executed | procps-ng 4.0.6 in the Linux guest (`procps` view) | BusyBox 1.37.0, executed; use cases not run on BusyBox | n/a |
| `pgrep` | 3 common, 1 Apple, 1 procps | system `/usr/bin/pgrep`, executed | procps-ng 4.0.6 in the guest | BusyBox 1.37.0, executed | n/a |
| `pkill` | 7 use cases (6 reviewed only), 2 common examples | system `/usr/bin/pkill`, executed | procps-ng 4.0.6 in the guest | BusyBox 1.37.0, executed; use cases not run on BusyBox | n/a |
| `free` | 2 use cases, 1 common example | not shipped by macOS | procps-ng 4.0.6 in the guest | BusyBox 1.37.0, executed; use cases not run on BusyBox | n/a |
| `top` | 1 Apple, 1 procps; the interactive example is reviewed only | system `/usr/bin/top`, executed in batch mode | procps-ng 4.0.6 in the guest | not run (reviewed only) | n/a |
| `killall` | 3 use cases, 1 common example | system `/usr/bin/killall`, not executed | not covered (psmisc is another program) | not executed | n/a |
| `wget` | 6 use cases, 1 common example, 2 GNU, 1 BusyBox | not shipped by macOS | GNU Wget 1.25.0 on the host (not installed in the Linux guest) | BusyBox 1.37.0, usage text reviewed only; use cases not run on BusyBox | n/a |
| `locate` | 1 common reviewed only; 4 GNU executed (private database); macOS reviewed only | system `/usr/bin/locate` (BSD), not executed: its database is off by default | GNU findutils 4.10.0 on the host (a conda install managed by mise); not installed in the Linux guest | no BusyBox applet | n/a |
| `updatedb` | 2 use cases, 1 common example | not shipped by macOS (`/usr/libexec/locate.updatedb` is another program) | GNU findutils 4.10.0 on the host; not installed in the Linux guest | no BusyBox applet | n/a |
| `findutils` | 2 reviewed only (package overview) | not applicable (macOS ships BSD tools) | GNU findutils 4.10.0 | not applicable | n/a |
| `diffutils` | 2 reviewed only (package overview) | not applicable (macOS ships BSD tools) | GNU diffutils 3.12 | not applicable | n/a |
| `cd` | 5 use cases, 1 common example, 2 Bash | n/a | n/a | n/a | Bash 5.2.37, executed on macOS; zsh/dash not covered |

Expected output is compared exactly, except directory-traversal order, which is compared as a set of lines, and column padding (`wc`, `uniq -c`, `cat -n`), which is compared with blanks collapsed. Examples that never end are marked reviewed only. Current-time examples (`date`) check only the shape of the output, and `stat` has no portable report format, so its per-implementation examples check the chosen fields. `cd` examples check success only, since the resulting directory is a temporary path. Checks: Go tests for the macOS/Homebrew rows and Bash (`just test`), `python3 -B scripts/linux-smoke.py` for the Linux rows, then `just check` and `just web-test`. Upstream manuals are listed in each page's references.

### Upstream tools

Single-project tools are documented with an `upstream` view, so there are no GNU, Apple or BusyBox columns. Their examples run on the tool installed on the host, in an empty temporary folder with a clean home folder, and are skipped when the tool is not installed. Examples that need the network or a signed-in account are reviewed by hand and never run by the tests. They are marked "reviewed only" below, and each was checked once against the live service on the date shown.

| Page | Examples | Version tested | Notes |
| --- | --- | --- | --- |
| `curl` | 2 executed (`file://` URLs), 7 reviewed only (GitHub API) | curl 8.7.1 (macOS system build) | network examples checked by hand on 2026-11-10 against `api.github.com` and `raw.githubusercontent.com` |
| `jq` | 9 use cases, 1 common example | jq 1.8.2 | the network example checked by hand on 2026-11-10 |
| `git` | 12 executed | git 2.56.0 | each example makes its own repository; names and addresses are given with `-c`, so no setup is needed |
| `rg` | 8 use cases, 1 common example | ripgrep 15.2.0 | the order of results is not stable, so one example sorts and one is compared as a set |
| `fd` | 5 use cases, 1 common example | fd 10.5.0 | |
| `bat` | 4 use cases, 1 common example | bat 0.26.1 | numbers are compared with blanks collapsed |
| `tree` | 5 use cases, 1 common example | tree v2.3.2 | the version tested counts the starting folder in the directory total |
| `sd` | 4 use cases, 1 common example | sd v1.1.0 | |
| `shellcheck` | 4 use cases, 1 common example | ShellCheck 0.11.0 | |
| `shfmt` | 5 use cases, 1 common example | shfmt v3.14.1 | `-l` exits with status 1 when it lists a file, in this version |
| `prettier` | 4 use cases, 1 common example | Prettier 3.9.10 | runs on the host's Node.js |
| `node` | 7 use cases, 1 common example | Node.js long-term-support release on the host | |
| `npm` | 2 executed, 4 reviewed only (the version, and three that download packages) | the npm that comes with that Node.js | |
| `npx` | 3 use cases, 1 common example | the npx that comes with that Node.js | |
| `python3` | 3 executed, 2 reviewed only (the version, and one that listens on a port) | Python 3 on the host | |
| `uv` | 6 use cases, 1 common example | uv on the host | |
| `uvx` | 3 use cases, 1 common example | uvx of that uv | |
| `go` | 4 executed, 1 reviewed only (the version) | Go 1.27.3 | no network: each example builds in a temporary module |
| `just` | 8 use cases, 1 common example | just on the host | |
| `bash` | 8 use cases, 1 common example | GNU Bash 5.2.37 | macOS ships Bash 3.2, which the page warns about but the examples do not run on |
| `zip` | 10 use cases, 1 example, all executed | Info-ZIP Zip 3.0 (macOS build) | |
| `unzip` | 11 use cases, 1 example, all executed | UnZip 6.00 (macOS build) | |
| `lsof` | 3 executed (2 use cases, 1 example), 5 reviewed only (use cases that depend on what is running) | lsof 4.91 (macOS build) | |
| `rsync` | 4 executed, 1 reviewed only (needs a remote host) | openrsync (the macOS `/usr/bin/rsync`) | macOS ships openrsync, not the rsync project's program |
| `ssh-keygen` | 5 use cases, 1 common example | OpenSSH of the macOS host | throw-away keys in a temporary folder |
| `actionlint` | 2 use cases, 1 common example | actionlint 1.7.12 | |
| `markdownlint-cli2` | 3 use cases, 1 common example | markdownlint-cli2 0.24.0 | runs on the host's Node.js |
| `gitleaks` | 2 use cases, 1 common example | gitleaks 8.30.1 | the made-up token is written in two pieces; gitleaks ignores well-known example keys |
| `lefthook` | 3 use cases, 1 common example | lefthook 2.2.2 | |
| `mise` | 5 use cases, 1 common example | mise 2026.10.19 | |
| `zoxide` | 4 use cases, 1 common example | zoxide 0.10.0 | |
| `starship` | 2 reviewed only (the version and the setup code) | starship 1.27.0 | |
| `ssh` | 3 executed (settings printed with `-G`, no connection), 5 reviewed only (the version, and four that connect) | OpenSSH of the macOS host | |
| `scp` | 1 executed (local copy), 13 use cases reviewed only (they connect) | OpenSSH of the macOS host | |
| `ssh-add` | 4 use cases, 1 common example | OpenSSH of the macOS host | each example runs a private agent for one command on a short `/tmp` socket path and removes the socket file |
| `ssh-agent` | 4 use cases, 1 common example | OpenSSH of the macOS host | |
| `ssh-copy-id` | 4 reviewed only (the usage text, and three that connect) | ssh-copy-id of the macOS host | |
| `fzf` | 5 use cases, 1 common example | fzf 0.74.5 | |
| `vim` | 5 use cases, 1 common example | vim on the host | |
| `zed` | 4 reviewed only (the version, and three that open a window) | Zed 1.26.2 | |
| `security` | 5 use cases, 1 common example | macOS system tool | none was run, because the examples touch keychains |
| `docker` | 1 executed (contexts), 6 reviewed only (the version, the help, and four that need a daemon) | Docker 29.9.2 (client, no daemon) | |
| `docker-compose` | 6 use cases, 1 common example | Docker Compose v5.6.1 | |
| `colima` | 4 use cases, 1 common example | colima v0.10.3 | `limactl` is put on the example path, because colima starts it |
| `limactl` | 5 use cases, 1 common example | limactl 2.2.1 | |
| `aws` | 10 use cases, 1 common example | aws-cli 2.38 | clean home folder, no credentials, never run against a real account |
| `gh` | 7 use cases, 1 common example | gh 2.103.2 | clean home folder, so no login exists |
| `pulumi` | 8 use cases, 1 common example | Pulumi v3.272.0 | `up`, `destroy` and `refresh` are never run by this project |
| `brew` | 9 use cases, 1 common example | Homebrew 7.0 | |
| `pip` | 7 use cases, 1 common example | pip 26.3 (Python 3.15) | |
| `az` | 8 use cases, 1 common example | azure-cli 2.93 | never run against a real account |
| `gcloud` | 8 use cases, 1 common example | Google Cloud SDK 594.0 | never run against a real account |
| `claude` | 4 use cases, 1 common example | Claude Code 2.1.310 | |
| `codex` | 3 use cases, 1 common example | codex-cli 0.164.0 | |
| `gawkbug` | 3 reviewed only (the version, and two that open an editor and send mail) | script of gawk 5.4.1 | |
| `rmt` | 3 reviewed only | not installed on the test hosts | documentation only: the tool is absent from macOS and from the host |

## Suggested order

1. Resolve schema/identity prerequisites; review existing grep, sed, find, and cd.
2. Everyday text/files: ls, cat, head, tail, sort, uniq, cut, tr, wc, cp, mv, mkdir, rm, chmod, stat, date, xargs, awk, tar, gzip.
3. Remaining GNU catalog and Unix networking/process tools.
4. Modern search/data tools, languages, developer tools, containers, and cloud CLIs.
5. Audit aliases, package/topic dispositions, applicable variants, and the complete collection; run final validation.

## GNU catalog commands

`coreutils` is both a package topic and an optional multicall executable; document the distinction. Build-specific commands and deprecated wrappers still need an explicit availability/deprecation explanation. A shared cheat sheet does not make distinct executables interchangeable.

### coreutils

- [x] `[` (an alias of the `test` page, 2026-11-10; its examples use `test`, and the `[ ]` form ran in the shell builtin)
- [x] `arch` (stage 4 batch 3h, 2026-11-10; see completed-page evidence)
- [x] `az` (2026-12-01, added from the maintainer's daily-use commands; reviewed-only examples, see the upstream tools table in the completed-page evidence)
- [x] `b2sum` (stage 4 batch 3d, 2026-11-10; see completed-page evidence)
- [x] `base32` (stage 4 batch 3d, 2026-11-10; see completed-page evidence)
- [x] `base64` (stage 4 batch 3d, 2026-11-10; see completed-page evidence)
- [x] `basename` (stage 4 batch 3a, 2026-11-09; see completed-page evidence)
- [x] `basenc` (stage 4 batch 3d, 2026-11-10; see completed-page evidence)
- [x] `brew` (2026-12-01, added from the maintainer's daily-use commands; reviewed-only examples, see the upstream tools table in the completed-page evidence)
- [x] `cat` (stage 4 batch 2a, 2026-11-08; see completed-page evidence)
- [x] `chcon` (stage 4 batch 3i, 2026-11-10; see completed-page evidence)
- [x] `chgrp` (stage 4 batch 3g, 2026-11-10; see completed-page evidence)
- [x] `chmod` (stage 4 batch 2c, 2026-11-08; see completed-page evidence)
- [x] `chown` (stage 4 batch 3g, 2026-11-10; see completed-page evidence)
- [x] `chroot` (stage 4 batch 3i, 2026-11-10; see completed-page evidence)
- [x] `cksum` (stage 4 batch 3d, 2026-11-10; see completed-page evidence)
- [x] `comm` (stage 4 batch 3b, 2026-11-10; see completed-page evidence)
- [x] `coreutils` (stage 4 batch 3i, 2026-11-10; see completed-page evidence)
- [x] `cp` (stage 4 batch 2b, 2026-11-08; see completed-page evidence)
- [x] `csplit` (stage 4 batch 3e, 2026-11-10; see completed-page evidence)
- [x] `cut` (stage 4 batch 2a, 2026-11-08; see completed-page evidence)
- [x] `date` (stage 4 batch 2d, 2026-11-08; see completed-page evidence)
- [x] `dd` (stage 4 batch 3f, 2026-11-10; see completed-page evidence)
- [x] `df` (stage 4 batch 3c, 2026-11-10; see completed-page evidence)
- [x] `dir` (stage 4 batch 3g, 2026-11-10; see completed-page evidence)
- [x] `dircolors` (stage 4 batch 3g, 2026-11-10; see completed-page evidence)
- [x] `dirname` (stage 4 batch 3a, 2026-11-09; see completed-page evidence)
- [x] `du` (stage 4 batch 3a, 2026-11-09; see completed-page evidence)
- [x] `echo` (stage 4 batch 3h, 2026-11-10; see completed-page evidence)
- [x] `env` (stage 4 batch 3c, 2026-11-10; see completed-page evidence)
- [x] `expand` (stage 4 batch 3c, 2026-11-10; see completed-page evidence)
- [x] `expr` (stage 4 batch 3e, 2026-11-10; see completed-page evidence)
- [x] `factor` (stage 4 batch 3e, 2026-11-10; see completed-page evidence)
- [x] `false` (stage 4 batch 3h, 2026-11-10; see completed-page evidence)
- [x] `fmt` (stage 4 batch 3e, 2026-11-10; see completed-page evidence)
- [x] `fold` (stage 4 batch 3b, 2026-11-10; see completed-page evidence)
- [x] `gcloud` (2026-12-01, added from the maintainer's daily-use commands; reviewed-only examples, see the upstream tools table in the completed-page evidence)
- [x] `groups` (stage 4 batch 3g, 2026-11-10; see completed-page evidence)
- [x] `head` (stage 4 batch 2a, 2026-11-08; see completed-page evidence)
- [x] `hostid` (stage 4 batch 3g, 2026-11-10; see completed-page evidence)
- [x] `hostname` (stage 4 batch 3c, 2026-11-10; see completed-page evidence)
- [x] `id` (stage 4 batch 3c, 2026-11-10; see completed-page evidence)
- [x] `install` (stage 4 batch 3f, 2026-11-10; see completed-page evidence)
- [x] `join` (stage 4 batch 3b, 2026-11-10; see completed-page evidence)
- [x] `kill` (stage 4 batch 3h, 2026-11-10; see completed-page evidence)
- [x] `link` (stage 4 batch 3f, 2026-11-10; see completed-page evidence)
- [x] `ln` (stage 4 batch 3a, 2026-11-09; see completed-page evidence)
- [x] `logname` (stage 4 batch 3g, 2026-11-10; see completed-page evidence)
- [x] `ls` (stage 4 batch 2b, 2026-11-08; see completed-page evidence)
- [x] `md5sum` (stage 4 batch 3d, 2026-11-10; see completed-page evidence)
- [x] `mkdir` (stage 4 batch 2b, 2026-11-08; see completed-page evidence)
- [x] `mkfifo` (stage 4 batch 3f, 2026-11-10; see completed-page evidence)
- [x] `mknod` (stage 4 batch 3g, 2026-11-10; see completed-page evidence)
- [x] `mktemp` (stage 4 batch 3b, 2026-11-10; see completed-page evidence)
- [x] `mv` (stage 4 batch 2b, 2026-11-08; see completed-page evidence)
- [x] `nice` (stage 4 batch 3f, 2026-11-10; see completed-page evidence)
- [x] `nl` (stage 4 batch 3b, 2026-11-10; see completed-page evidence)
- [x] `nohup` (stage 4 batch 3f, 2026-11-10; see completed-page evidence)
- [x] `nproc` (stage 4 batch 3e, 2026-11-10; see completed-page evidence)
- [x] `numfmt` (stage 4 batch 3i, 2026-11-10; see completed-page evidence)
- [x] `od` (stage 4 batch 3e, 2026-11-10; see completed-page evidence)
- [x] `paste` (stage 4 batch 3b, 2026-11-10; see completed-page evidence)
- [x] `pathchk` (stage 4 batch 3f, 2026-11-10; see completed-page evidence)
- [x] `pinky` (stage 4 batch 3g, 2026-11-10; see completed-page evidence)
- [x] `pip` (2026-12-01, added from the maintainer's daily-use commands; reviewed-only examples, see the upstream tools table in the completed-page evidence)
- [x] `pr` (stage 4 batch 3f, 2026-11-10; see completed-page evidence)
- [x] `printenv` (stage 4 batch 3c, 2026-11-10; see completed-page evidence)
- [x] `printf` (stage 4 batch 3h, 2026-11-10; see completed-page evidence)
- [x] `ptx` (stage 4 batch 3i, 2026-11-10; see completed-page evidence)
- [x] `pwd` (stage 4 batch 3h, 2026-11-10; see completed-page evidence)
- [x] `readlink` (stage 4 batch 3b, 2026-11-10; see completed-page evidence)
- [x] `realpath` (stage 4 batch 3b, 2026-11-10; see completed-page evidence)
- [x] `rm` (stage 4 batch 2b, 2026-11-08; see completed-page evidence)
- [x] `rmdir` (stage 4 batch 3b, 2026-11-10; see completed-page evidence)
- [x] `runcon` (stage 4 batch 3i, 2026-11-10; see completed-page evidence)
- [x] `seq` (stage 4 batch 3b, 2026-11-10; see completed-page evidence)
- [x] `sha1sum` (stage 4 batch 3d, 2026-11-10; see completed-page evidence)
- [x] `sha224sum` (stage 4 batch 3d, 2026-11-10; see completed-page evidence)
- [x] `sha256sum` (stage 4 batch 3d, 2026-11-10; see completed-page evidence)
- [x] `sha384sum` (stage 4 batch 3d, 2026-11-10; see completed-page evidence)
- [x] `sha512sum` (stage 4 batch 3d, 2026-11-10; see completed-page evidence)
- [x] `shred` (stage 4 batch 3g, 2026-11-10; see completed-page evidence)
- [x] `shuf` (stage 4 batch 3e, 2026-11-10; see completed-page evidence)
- [x] `sleep` (stage 4 batch 3c, 2026-11-10; see completed-page evidence)
- [x] `sort` (stage 4 batch 2a, 2026-11-08; see completed-page evidence)
- [x] `split` (stage 4 batch 3e, 2026-11-10; see completed-page evidence)
- [x] `stat` (stage 4 batch 2d, 2026-11-08; see completed-page evidence)
- [x] `stdbuf` (stage 4 batch 3i, 2026-11-10; see completed-page evidence)
- [x] `stty` (stage 4 batch 3i, 2026-11-10; see completed-page evidence)
- [x] `sum` (stage 4 batch 3f, 2026-11-10; see completed-page evidence)
- [x] `sync` (stage 4 batch 3f, 2026-11-10; see completed-page evidence)
- [x] `tac` (stage 4 batch 3e, 2026-11-10; see completed-page evidence)
- [x] `tail` (stage 4 batch 2a, 2026-11-08; see completed-page evidence)
- [x] `tee` (stage 4 batch 3a, 2026-11-09; see completed-page evidence)
- [x] `test` (stage 4 batch 3h, 2026-11-10; see completed-page evidence)
- [x] `timeout` (stage 4 batch 3e, 2026-11-10; see completed-page evidence)
- [x] `touch` (stage 4 batch 3a, 2026-11-09; see completed-page evidence)
- [x] `tr` (stage 4 batch 2a, 2026-11-08; see completed-page evidence)
- [x] `true` (stage 4 batch 3h, 2026-11-10; see completed-page evidence)
- [x] `truncate` (stage 4 batch 3e, 2026-11-10; see completed-page evidence)
- [x] `tsort` (stage 4 batch 3f, 2026-11-10; see completed-page evidence)
- [x] `tty` (stage 4 batch 3g, 2026-11-10; see completed-page evidence)
- [x] `uname` (stage 4 batch 3c, 2026-11-10; see completed-page evidence)
- [x] `unexpand` (stage 4 batch 3c, 2026-11-10; see completed-page evidence)
- [x] `uniq` (stage 4 batch 2a, 2026-11-08; see completed-page evidence)
- [x] `unlink` (stage 4 batch 3f, 2026-11-10; see completed-page evidence)
- [x] `uptime` (stage 4 batch 3g, 2026-11-10; see completed-page evidence)
- [x] `users` (stage 4 batch 3g, 2026-11-10; see completed-page evidence)
- [x] `vdir` (stage 4 batch 3g, 2026-11-10; see completed-page evidence)
- [x] `wc` (stage 4 batch 2a, 2026-11-08; see completed-page evidence)
- [x] `who` (stage 4 batch 3g, 2026-11-10; see completed-page evidence)
- [x] `whoami` (stage 4 batch 3c, 2026-11-10; see completed-page evidence)
- [x] `yes` (stage 4 batch 3c, 2026-11-10; see completed-page evidence)

### diffutils

- [x] `cmp` (stage 4 batch 3j, 2026-11-10; see completed-page evidence)
- [x] `diff` (stage 4 batch 3j, 2026-11-10; see completed-page evidence)
- [x] `diff3` (stage 4 batch 3j, 2026-11-10; see completed-page evidence)
- [x] `sdiff` (stage 4 batch 3j, 2026-11-10; see completed-page evidence)

### findutils

- [x] `find` — expanded and reviewed 2026-11-08 (see completed-page evidence)
- [x] `locate` (stage 4 batch 3r, 2026-11-10; see completed-page evidence)
- [x] `updatedb` (stage 4 batch 3r, 2026-11-10; see completed-page evidence)
- [x] `xargs` (stage 4 batch 2c, 2026-11-08; see completed-page evidence)

### gawk

- [x] `awk` (stage 4 batch 2e, 2026-11-08; see completed-page evidence)
- [x] `gawk` (an alias of the `awk` page, which has a GNU view for gawk; see completed-page evidence)
- [x] `gawkbug` (stage 4 batch 3r, 2026-11-10; see completed-page evidence)

### grep

- [x] `egrep` (stage 4 batch 3j, 2026-11-10; an alias of the `grep` page, which explains the obsolescent spelling)
- [x] `fgrep` (stage 4 batch 3j, 2026-11-10; an alias of the `grep` page, which explains the obsolescent spelling)
- [x] `grep` — expanded and reviewed 2026-11-08 (see completed-page evidence)

### gzip

- [x] `gunzip` (stage 4 batch 3j, 2026-11-10; an alias of the `gzip` page, with an example)
- [x] `gzexe` (stage 4 batch 3k, 2026-11-10; see completed-page evidence)
- [x] `gzip` (stage 4 batch 2c, 2026-11-08; see completed-page evidence)
- [x] `uncompress` (stage 4 batch 3k, 2026-11-10; see completed-page evidence)
- [x] `zcat` (stage 4 batch 3j, 2026-11-10; see completed-page evidence)
- [x] `zcmp` (stage 4 batch 3k, 2026-11-10; see completed-page evidence)
- [x] `zdiff` (stage 4 batch 3k, 2026-11-10; see completed-page evidence)
- [x] `zegrep` (stage 4 batch 3k, 2026-11-10; an alias of the `zgrep` page)
- [x] `zfgrep` (stage 4 batch 3k, 2026-11-10; an alias of the `zgrep` page)
- [x] `zforce` (stage 4 batch 3k, 2026-11-10; see completed-page evidence)
- [x] `zgrep` (stage 4 batch 3k, 2026-11-10; see completed-page evidence)
- [x] `zless` (stage 4 batch 3k, 2026-11-10; see completed-page evidence)
- [x] `zmore` (stage 4 batch 3k, 2026-11-10; see completed-page evidence)
- [x] `znew` (stage 4 batch 3k, 2026-11-10; see completed-page evidence)

### patch

- [x] `patch` (stage 4 batch 3j, 2026-11-10; see completed-page evidence)

### sed

- [x] `sed` — expanded and reviewed 2026-11-08 (see completed-page evidence)

### tar

- [x] `rmt` (stage 4 batch 3r, 2026-11-10; see completed-page evidence)
- [x] `tar` (stage 4 batch 2c, 2026-11-08; see completed-page evidence)

### wget

- [x] `wget` (stage 4 batch 3r, 2026-11-10; see completed-page evidence)

## Additional commands and tools

Keep distinct commands such as `pkill`, `killall`, `zip`, `unzip`, `ssh-agent`, and `limactl` separate even when the reference routes them to another command’s sheet. Choose canonical IDs/aliases only after checking semantics and implementation selection.

- [x] `actionlint` (stage 4 batch 3o, 2026-11-10; see the upstream tools table in the completed-page evidence)
- [x] `aws` (stage 4 batch 3q, 2026-11-10; see the upstream tools table in the completed-page evidence)
- [x] `bash` (stage 4 batch 3n, 2026-11-10; see the upstream tools table in the completed-page evidence)
- [x] `bat` (stage 4 batch 3l, 2026-11-10; see the upstream tools table in the completed-page evidence)
- [x] `claude` (stage 4 batch 3q, 2026-11-10; see the upstream tools table in the completed-page evidence)
- [x] `codex` (stage 4 batch 3q, 2026-11-10; see the upstream tools table in the completed-page evidence)
- [x] `colima` (stage 4 batch 3q, 2026-11-10; see the upstream tools table in the completed-page evidence)
- [x] `curl` (stage 4 batch 3l, 2026-11-10; see the upstream tools table in the completed-page evidence)
- [x] `docker` (stage 4 batch 3q, 2026-11-10; see the upstream tools table in the completed-page evidence)
- [x] `docker-compose` (stage 4 batch 3q, 2026-11-10; see the upstream tools table in the completed-page evidence)
- [x] `fd` (stage 4 batch 3l, 2026-11-10; see the upstream tools table in the completed-page evidence)
- [x] `free` (stage 4 batch 3m, 2026-11-10; see completed-page evidence)
- [x] `fzf` (stage 4 batch 3p, 2026-11-10; see the upstream tools table in the completed-page evidence)
- [x] `gh` (stage 4 batch 3q, 2026-11-10; see the upstream tools table in the completed-page evidence)
- [x] `git` (stage 4 batch 3l, 2026-11-10; see the upstream tools table in the completed-page evidence)
- [x] `gitleaks` (stage 4 batch 3o, 2026-11-10; see the upstream tools table in the completed-page evidence)
- [x] `go` (stage 4 batch 3n, 2026-11-10; see the upstream tools table in the completed-page evidence)
- [x] `gzcat` (stage 4 batch 3k, 2026-11-10; an alias of the `zcat` page)
- [x] `jq` (stage 4 batch 3l, 2026-11-10; see the upstream tools table in the completed-page evidence)
- [x] `just` (stage 4 batch 3n, 2026-11-10; see the upstream tools table in the completed-page evidence)
- [x] `killall` (stage 4 batch 3m, 2026-11-10; see completed-page evidence)
- [x] `lefthook` (stage 4 batch 3o, 2026-11-10; see the upstream tools table in the completed-page evidence)
- [x] `limactl` (stage 4 batch 3q, 2026-11-10; see the upstream tools table in the completed-page evidence)
- [x] `lsof` (stage 4 batch 3o, 2026-11-10; see the upstream tools table in the completed-page evidence)
- [x] `markdownlint-cli2` (stage 4 batch 3o, 2026-11-10; see the upstream tools table in the completed-page evidence)
- [x] `mise` (stage 4 batch 3o, 2026-11-10; see the upstream tools table in the completed-page evidence)
- [x] `node` (stage 4 batch 3n, 2026-11-10; see the upstream tools table in the completed-page evidence)
- [x] `npm` (stage 4 batch 3n, 2026-11-10; see the upstream tools table in the completed-page evidence)
- [x] `npx` (stage 4 batch 3n, 2026-11-10; see the upstream tools table in the completed-page evidence)
- [x] `pgrep` (stage 4 batch 3m, 2026-11-10; see completed-page evidence)
- [x] `pkill` (stage 4 batch 3m, 2026-11-10; see completed-page evidence)
- [x] `prettier` (stage 4 batch 3n, 2026-11-10; see the upstream tools table in the completed-page evidence)
- [x] `ps` (stage 4 batch 3m, 2026-11-10; see completed-page evidence)
- [x] `pulumi` (stage 4 batch 3q, 2026-11-10; see the upstream tools table in the completed-page evidence)
- [x] `python3` (stage 4 batch 3n, 2026-11-10; see the upstream tools table in the completed-page evidence)
- [x] `rg` (stage 4 batch 3l, 2026-11-10; see the upstream tools table in the completed-page evidence)
- [x] `rsync` (stage 4 batch 3o, 2026-11-10; see the upstream tools table in the completed-page evidence)
- [x] `scp` (stage 4 batch 3p, 2026-11-10; see the upstream tools table in the completed-page evidence)
- [x] `sd` (stage 4 batch 3l, 2026-11-10; see the upstream tools table in the completed-page evidence)
- [x] `security` (stage 4 batch 3p, 2026-11-10; see the upstream tools table in the completed-page evidence)
- [x] `shellcheck` (stage 4 batch 3n, 2026-11-10; see the upstream tools table in the completed-page evidence)
- [x] `shfmt` (stage 4 batch 3n, 2026-11-10; see the upstream tools table in the completed-page evidence)
- [x] `ssh` (stage 4 batch 3p, 2026-11-10; see the upstream tools table in the completed-page evidence)
- [x] `ssh-add` (stage 4 batch 3p, 2026-11-10; see the upstream tools table in the completed-page evidence)
- [x] `ssh-agent` (stage 4 batch 3p, 2026-11-10; see the upstream tools table in the completed-page evidence)
- [x] `ssh-copy-id` (stage 4 batch 3p, 2026-11-10; see the upstream tools table in the completed-page evidence)
- [x] `ssh-keygen` (stage 4 batch 3o, 2026-11-10; see the upstream tools table in the completed-page evidence)
- [x] `starship` (stage 4 batch 3o, 2026-11-10; see the upstream tools table in the completed-page evidence)
- [x] `top` (stage 4 batch 3m, 2026-11-10; see completed-page evidence)
- [x] `tree` (stage 4 batch 3l, 2026-11-10; see the upstream tools table in the completed-page evidence)
- [x] `unzip` (stage 4 batch 3o, 2026-11-10; see the upstream tools table in the completed-page evidence)
- [x] `uv` (stage 4 batch 3n, 2026-11-10; see the upstream tools table in the completed-page evidence)
- [x] `uvx` (stage 4 batch 3n, 2026-11-10; see the upstream tools table in the completed-page evidence)
- [x] `vim` (stage 4 batch 3p, 2026-11-10; see the upstream tools table in the completed-page evidence)
- [x] `zed` (stage 4 batch 3p, 2026-11-10; see the upstream tools table in the completed-page evidence)
- [x] `zip` (stage 4 batch 3o, 2026-11-10; see the upstream tools table in the completed-page evidence)
- [x] `zoxide` (stage 4 batch 3o, 2026-11-10; see the upstream tools table in the completed-page evidence)

## Existing additional entry

- [x] `cd` — Bash builtin coverage reviewed and expanded 2026-11-08 (see completed-page evidence)

## Lookup names to account for

These normalize reference lookup names toward proposed canonical commands; they are not literal dispatch mappings or assertions that executables are interchangeable. For example, the reference sends `lima` and `limactl` to the colima sheet, and `python3` to the python sheet. Decide whether each needs an alias, a separate page, or a documented topic; verify behavior before closing the row.

| Lookup name | Proposed canonical command | Disposition (verified 2026-11-10) |
| --- | --- | --- |
| `compose` | `docker-compose` | Alias of the `docker-compose` page; the page says it is also run as `docker compose`. |
| `dh` | `df` | Alias of the `df` page, which says that `dh` is a common shell alias for `df -h` and not an installed program. |
| `keychain` | `security` | No alias: `keychain` is also the name of a different program (an SSH key manager), so mapping it to the macOS `security` command would mislead. The `security` page is reached by its own name. |
| `lima` | `limactl` | Alias of the `limactl` page. `lima` is a real command (checked with `lima --help`: an alias for `limactl shell default`), and the page says so. The reference's mapping to the `colima` sheet is not followed, since colima is a different tool with its own page. |
| `markdownlint` | `markdownlint-cli2` | No alias: `markdownlint` is the name of an older, separate command-line package (and of the library), so it is not the same tool as `markdownlint-cli2`. |
| `python` | `python3` | Alias of the `python3` page, which warns that `python` is missing on many systems and can be Python 2 on old ones. |
| `ripgrep` | `rg` | Alias of the `rg` page (already present). |
| `sshadd` | `ssh-add` | Alias of the `ssh-add` page; the page says it is a common misspelling. |
| `sshcopyid` | `ssh-copy-id` | Alias of the `ssh-copy-id` page, with the same note. |
| `sshkeygen` | `ssh-keygen` | Alias of the `ssh-keygen` page, with the same note. |
| `z` | `zoxide` | Alias of the `zoxide` page, which explains that `z` is a shell function defined by `zoxide init` and not an executable. |

`python3` and `python` can resolve to different interpreters; record version/lookup limits. `z` is shell integration supplied by zoxide, not the standalone executable. `gzcat`, `gunzip`, and `zcat` need implementation-aware treatment even if they share gzip material.

## Package, shell, and bootstrap topics

Record a disposition for each; do not manufacture executable pages for bootstrap-specific helpers.

- [x] `findutils`, `diffutils`, and the `coreutils` package overview: three package pages (`findutils`, `diffutils`, `coreutils`) explain which programs each package supplies and how it differs from the macOS and BusyBox tools; each program has its own page. (2026-11-10)
- [x] `aliases`, `git-aliases`, `git-config`: the `git` page now has an "Aliases and configuration" section and two executed examples (`alias.NAME` and `git config`). Shell aliases are not covered by a page: they depend on an interactive shell, so they are a future topic, and machine-local listing of a user's aliases stays out of scope. (2026-11-10)
- [x] `command`, `path`: covered by the existing beginner guides `path-and-environment` and `which-tool-do-i-have` (command resolution, `PATH`, and `command -v`/`which` as the way to see which program runs). No separate command page is added, and live parent-shell inspection remains outside the standalone binary. (2026-11-10)
- [x] `completion`: explicit future topic. Completion setup depends on the user's shell and its configuration files, and is not covered by a command page in stage 4. (2026-11-10)
- [x] `tools`: replaced by `explain list`, which lists the documented commands with their implementations; it makes no claim about what is installed on the machine. (2026-11-10)
- [x] `iTerm`: a GUI application, not a command, so there is no page. Generic terminal guidance is the existing guide `terminal-shell-command`; the macOS `open` command is a possible future page. No bootstrap profile or configuration is migrated. (2026-11-10)

## Stage 4 exit review

- [x] Every inventory command is covered and every lookup/topic has an explicit verified disposition; no unchecked required commands remain. (Checked 2026-11-10: the checklist has no unchecked item.)
- [x] Common examples/options and applicable implementation variants are reviewed, with upstream references and truthful execution evidence. (The evidence tables above name what ran where, and mark the examples that are reviewed only: network, accounts, daemons, terminals, administrator rights, SELinux and compress-dependent ones.)
- [x] Schema/selection changes needed for the collection are documented and tested in both CLI and web. (The `procps` and `upstream` implementations, `/sbin` and `/usr/sbin` as Apple system paths, builtin-and-program pages with a Bash view, companion programs, reviewed-only examples and GNU banners that name no GNU are described in docs/content-format.md, docs/detection.md and docs/development.md, with Go and website tests.)
- [x] Full content/Go/static-site/parity checks pass; no known blocking accuracy or rendering regressions remain. (`just check`, `go test ./...`, `python3 -B scripts/linux-smoke.py` and `just web-test` were run on 2026-11-10 for this change.)
- [x] Update README, development status, and roadmap to mark stage 4 complete. Publication, licensing, installers, and deployment remain stage 5. (Done 2026-11-10. The `fetch-from-the-web` guide followed on 2026-11-10.)
