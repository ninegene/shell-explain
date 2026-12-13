# Development and verification

Stages 1–4 now have a local implementation. The repository has been public since 2026-11-17; the command collection of stage 4 is complete per [the checklist](command-collection.md), and the five goal-first guides are written. Current CLI/web usability is accepted; broader usability studies are deferred. No public binaries, installer, Homebrew tap, or mise release has been published, and the website is deployed to AWS at shell-explain.ninegene.com (see [infra/README.md](../infra/README.md)).

## Prerequisites

- [just](https://github.com/casey/just), the development command runner (on macOS: `brew install just`).

- Go 1.26 or newer (the terminal UI dependencies require it) (module dependencies pinned in go.mod/go.sum).
- Node.js 22.23.4 or newer and npm; the tested environment uses Node 26.
- A local Bash for the authored-example checks. GNU/macOS/BusyBox examples run only when that individual command is identified as the requested implementation; unavailable or ambiguous tools are skipped explicitly. External-tool examples use /bin/sh; the cd examples require Bash.

Install web dependencies from the lockfile:

```sh
npm ci --prefix web
```

Go resolves the two pinned pure-Go dependencies when its commands first run. Normal use of the compiled CLI is offline. Dependency downloads are build-time activities, not runtime requests.

## Build and use the CLI

Run `just` or `just help` for the command guide. The default recipe prints usage and prerequisites without running builds or downloading dependencies. Explicit recipes describe their work, preserve tool diagnostics, and report output locations or successful completion. A failed step stops its recipe before any success message is printed.

```sh
just build
./bin/explain grep
./bin/explain grep --details
./bin/explain /usr/bin/grep
./bin/explain grep --implementation gnu --option=-n
./bin/explain sed --implementation apple --format json
./bin/explain cd --implementation bash
./bin/explain search search logs
./bin/explain search extract archive --limit 5
./bin/explain list
./bin/explain list --order=popularity   # fixed order: tier, then name
./bin/explain learn
./bin/explain learn big-picture --no-pager
./bin/explain glossary kernel
```

Text output shows compact examples by default. A short command with a short description takes one line (`command  # description`, comments aligned); other examples keep a `# ` description above a flush-left command with a blank line around it. Both text modes use this layout for example sections (the default mode shows each example's short label when it has one, `--details` the full description), preserving indentation authored inside multiline commands, and the default mode ends with links to the website page and the upstream references. The website preserves the separate code blocks authored in Markdown, each with its own copy button; option explanations remain grouped in a separate `Options` block. CLI examples contain no Markdown fences. Compact descriptions have a 100-column cap; CLI option descriptions honor a smaller `--width`, while `--width=0` keeps the 100-column cap. Authored commands and indivisible inline literals are not split. Use `--details` for all selected sections, detection evidence and references, or `--option` to look up an option directly. JSON always includes all selected sections, independent of `--details`; list/search do not accept this command-lookup flag. `explain search WORDS` also lists up to `--limit` (default 10) examples whose command name, description, short label and code together contain every word, ranking description matches before code-only matches; JSON adds an `examples` array. It reads only the authored Markdown and executes nothing. `explain browse` (also bare `explain` on a terminal) runs the Bubble Tea browser in `internal/tui`: one list of every authored example (code plus short label), narrowed as you type by `Catalog.FuzzyExamples`, which matches the words in order but not necessarily adjacent against the command name, description and code. The list starts in browsing mode, where every letter is a command: up/down or j/k choose, `g`/`G` jump to the ends, `y` or ctrl+y copies the example, tab opens the full reference of its command (shared with `explain COMMAND --details` through `cli.RenderLookup`) with the line of the chosen example selected, `/` or `?` opens the search prompt and esc clears the search, then quits. In the prompt the list narrows as you type, enter keeps the search, esc goes back to the earlier one and tab opens the reference. In the reference, up/down or j/k move the selected line, `/` and `?` search forward and backward like less (case-insensitive unless the text has a capital letter) with `n`/`N` for the next and previous match, `y` copies the example on the selected line and does nothing on any other line, enter on a line with a web link opens it in the browser (`open` on macOS, `xdg-open` elsewhere; only `http`/`https`, one argument, no shell) and moves down on any other line, and backspace, esc or tab goes back. With color on, the selected line is a reverse-video bar across the whole width (for a use case, a bar over its commands only, with the marker on the first command and the question left in the comment color), and the letters the search matched are shown in reverse video in the list (bold and underlined on the selected line, which is reversed already); every occurrence of the last reference search is highlighted the same way. On a page that has use cases, the list draws every example as `# comment` lines above its commands, with a long comment broken over lines; other pages keep one line per example. Without color only the `▶` marker shows the selection. In the list esc clears the search, then quits. Bare `explain` is handled by `internal/startup`: usage with a question whether to keep showing it, repeated until the answer is `n`, which is saved in `explain/config` under the user config directory. Tests drive the model with key messages and fake clipboard and terminal; none needs a real terminal. Output is plain text when redirected. `--color=always|never|auto`, NO_COLOR, `--width`, and COLUMNS control presentation; color marks command names, flags, quoted strings, operators and comments. Width affects prose only; fenced code and inline code spans are never split or whitespace-collapsed. A long inline command can exceed the requested width. All text output (help, command lookup, list, search, guides and the glossary) goes through the pager when standard output is a terminal, unless `--no-pager` is given or `EXPLAIN_NO_PAGER` is set to anything but empty or `0`; `--version` and JSON are never paged, and errors go to standard error, unpaged: the pager is `$PAGER` or `less` (with `LESS=FRX` unless `LESS` is set, so short output prints directly), and a missing pager falls back to direct output. Guides wrap at `--width`, else at `COLUMNS`, else at 80 columns, so diagrams and tables stay intact; `--width=0` turns wrapping off. `--no-probe` disables native version probes.

The source Markdown is embedded directly by the content package. Go's build invalidation picks up changes automatically. `--version` includes the deterministic SHA-256 content revision; release version defaults to dev and can later be supplied through a linker flag.

## Validate/export shared content

```sh
just content
go run ./cmd/content-export --source content > /tmp/shell-explain-catalog.json
```

The exporter validates working-tree Markdown or the embedded collection and generates the same model used by the CLI. Astro loads this generated JSON through a content collection. The generated file is ignored by Git, and is regenerated by web dev/build/check commands. It is not an authoring source.

## Run the site locally

```sh
just web-dev
```

Open the localhost URL printed by Astro. Both `just web-dev` and `npm --prefix web run dev` watch Markdown in content/ for edits, additions, renames, and deletions. Changes are debounced and exported serially through the Go parser; Astro reloads the generated catalog automatically. Invalid content logs a validation error and leaves the last valid catalog available. Correct the Markdown and save again to recover without restarting. Catalog replacement is atomic so Astro cannot read a partially written JSON file.

To inspect production static output:

```sh
just web-build
npm --prefix web run preview -- --ignore-lock
```

The --ignore-lock flag keeps an agent-driven preview in the foreground so it can be stopped with Ctrl-C. Astro 7 may otherwise background preview/dev servers when it detects an agent. `npm test` (`just web-test`) runs the browser suite through `web/scripts/test-e2e.mjs`, which picks a free port, passes it to Playwright as `WEB_TEST_PORT`, serves a foreground preview there and cleans it up afterwards. It does not use the dev port 4410, so `just web-dev` can keep running. Running `npx playwright test` directly falls back to port 4412.

## Verification commands

```sh
just test
just check
python3 -B scripts/test_linux_smoke.py
cd web
npx playwright install chromium
cd ..
just web-test
```

On supported Linux distributions, use `npx playwright install --with-deps chromium` from `web/` if browser system libraries are not installed. This installs operating-system packages and requires administrator privileges; see [Playwright browser setup](https://playwright.dev/docs/browsers#install-system-dependencies).

Lists (`explain list`, `search`, `browse`) start in a random, popularity-weighted order unless `--order=popularity` or `EXPLAIN_ORDER=popularity` is given; `--format json` and the Go tests are always in the fixed order, and a test that wants the shuffle sets `cli.Config{RandomOrder: true, Seed: N}`. In browser tests use `?order=popularity` for the fixed order or `?seed=N` for a repeatable shuffle; see [command-popularity.md](command-popularity.md).

Go tests cover schema errors, unsupported/unsafe Markdown, deterministic revision, aliases/search (including example search), structured option selection, code preservation, CLI JSON parity/errors, text wrapping, and detection boundaries. Integration checks exercise macOS system tools, prefixed/unprefixed Homebrew GNU tools and Ubuntu's `gnu`-prefixed GNU coreutils when available. A script wrapper test confirms it is not executed during identification. Native descendant fixtures verify process-group cleanup after timeout and parent exit, plus bounded output waiting when a child escapes into a new session.

Authored code examples run only inside isolated temporary fixture directories as an explicit test operation. This is not a CLI execution feature. The tests verify concrete output for log matching/range printing and verify that sed in-place examples preserve backup content.

Browser tests also cover the guides: every guide and the glossary are compared with `explain learn GUIDE --format json` and `explain glossary --format json` (section IDs, headings, exact code, and HTML), diagrams are labelled pictures without copy buttons, tables and diagrams scroll inside their block on a phone without making the page scroll sideways, the home page, `/learn/`, guide and glossary pages pass the accessibility scan at desktop and phone widths, and a guide reads without JavaScript. The page script (`web/src/scripts/copy-buttons.ts`) adds copy buttons, labels diagrams, and makes scrolling blocks keyboard-focusable; the parity tests ignore those additions.

On container or VM shared mounts that miss file-change events, run `CHOKIDAR_USEPOLLING=true just web-test` to use polling for the development watcher; polling uses more resources.

The /cli/ page shows captured output of the real CLI, not hand-written text. `web/scripts/capture-cli-demos.py` runs `bin/explain` (only `explain` itself, never the examples it prints; command lookups use `--no-probe`) and replays `explain browse` in a pseudo-terminal to record the search screens and key help lines into `web/src/data/cli-demos.json`, which is committed. After a change to the CLI's output, key help or the content shown there, run `just build && just cli-demos` and commit the diff; a browser test runs the script with `--check` and fails when the file is stale. The search screen's result order may change with the collection, which makes that check fail until the file is regenerated. The screen model in the script handles the sequences the browser emits, not a general terminal, so the full-reference screen is not captured, only its key help line. Python 3 and a built binary are required.

The web test command first runs a development-server regression in a temporary repository copy, verifying live Markdown edits, added/deleted entries, and recovery after invalid content. Run it alone with `npm --prefix web run test:dev`. It does not alter the authored collection. Browser tests then build a fresh CLI and production site, compare every command/implementation page with the CLI's selected model and exact code text, exercise search/filter/tag navigation and clipboard copying, check canonical URLs, test no-JavaScript content, run desktop/mobile axe checks, verify no horizontal page overflow, and check keyboard access. They save desktop/mobile screenshots under the system temporary directory for visual review. Automated accessibility checks do not replace broader user testing, now tracked in the roadmap’s future usability backlog. The source formatter is pinned; use npm --prefix web run format to apply it and just check to verify formatting and types.

## Continuous integration

The `Native Linux AMD64` workflow (`.github/workflows/native-amd64.yml`) runs on GitHub's `ubuntu-26.04` x64 runner for every pull request and push to `main`. It builds `explain`, runs the CLI smoke matrix in `scripts/cli-smoke.sh`, and runs the same commands as `just test` and `just check`. It runs the Playwright part of `just web-test` (site and CLI parity, search, copying, accessibility) (on pull requests the per-page CLI/web parity tests cover a fixed sample of commands plus the commands whose `content/en/<command>.md` the PR changes; pushes to `main` and manual runs compare every page, so a bad change the sample misses turns `main` red and the Deploy workflow does not run. Run `PARITY_SCOPE=sample PARITY_CHANGED=cat,ls node web/scripts/test-e2e.mjs` to reproduce a PR run; the sample list is `paritySample` in `web/tests/site.spec.ts`) but not its first step, the dev-server watcher test (`npm --prefix web run test:dev`), which failed on the runner for now; run `just web-test` locally when changing the content watcher. Host-tool checks there use the runner's Ubuntu tools, not BusyBox or the macOS tools. Ubuntu 26.04 runs uutils coreutils 0.10.0, a Rust reimplementation, for `cat`, `ls`, `sort` and most other coreutils names, and installs GNU coreutils as `gnu`-prefixed commands (`gnucat`); `cp`, `mv`, `rm`, `df` and `true` stay GNU, as do grep, sed, findutils, diffutils, tar and gzip. The GNU examples therefore run on the `gnu`-prefixed commands (checked 2026-11-18 in an `ubuntu:26.04` container with GNU coreutils 9.7), and the guides' `Try it` commands run on the plain names, so on uutils. No check runs a page's GNU examples against uutils. The QEMU smoke check below is not run in CI. To run the CLI smoke matrix locally, build first and pass the binary and a new output folder: `bash scripts/cli-smoke.sh bin/explain "$(mktemp -d)/cli-smoke"`.

## Known limits

- The current corpus has 198 original command and topic pages (see the [checklist](command-collection.md) for the list and the evidence for each). Unknown commands/options return an explicit error rather than generated help.
- macOS system and Homebrew GNU examples are exercised when available. An optional real Linux smoke check also validates BusyBox/GNU selection and examples. These checks cover concrete tool builds, not every BusyBox configuration or historical version.
- FreeBSD/OpenBSD variants are not shipped. FreeBSD manual links are comparative references, not Apple version guarantees.
- Version banners are evidence for implementation selection, not proof of every documented option's availability. Every page states this limitation.
- The static site cannot inspect a visitor's installed commands. Its shareable implementation URLs make that choice explicit.
- The binary cannot inspect aliases/functions in the parent shell. Unknown wrappers remain ambiguous; optional shell integration is deferred.
- The contribution checks were verified in a fresh Linux container; an independent contributor trial remains stage-5 work. All authored reference entries here are original; no third-party explanation corpus was imported.

## Optional real Linux smoke check

```sh
python3 scripts/linux-smoke.py
```

Requires Python 3, curl, Go, libarchive tar, and a separately installed qemu-system-x86_64. The script verifies the libarchive version banner and accepts bsdtar or macOS /usr/bin/tar, even when GNU tar comes first on PATH. Install bsdtar with the libarchive-tools package on Debian/Ubuntu. GNU tar does not read ISO 9660 images. This is not required for normal CLI use or the website. The script downloads the pinned Alpine 3.24.3 rootfs/virtual ISO from the official mirror and verifies their SHA-256 values, obtains GNU packages and dependency metadata over verified HTTPS, cross-compiles two static Linux test binaries, and boots a temporary RAM-only guest with networking disabled. It creates no host mounts, persistent VM disk, or cloud resources. Downloads are cached under ignored .cache/linux-smoke. APK package selection follows the branch's current index and prints exact versions; its checks are not a substitute for a signed release pipeline.

The guest also runs implementation detection against its real awk programs (BusyBox 1.37.0, gawk 5.3.2 and mawk 1.3.4 from Alpine 3.24) and prints their banners, and runs the awk page's examples with each of them. The guest tests actual BusyBox and GNU executable selection and runs every authored code example for the entries that declare BusyBox or GNU inside temporary fixtures, including expected log output and sed backup preservation. It prints LINUX_SMOKE_PASS only after those checks succeed. The test helper cmd/compat-check is not a distributed command.

The guides' `Try it` commands are run too: `go test ./internal/catalog` runs each one in a temporary folder on the host, and `scripts/linux-smoke.py` runs them in the Linux guest on BusyBox and GNU tools, checking that each succeeds, matches any output the guide shows, and avoids the commands a beginner guide must not ask for.

`go test ./content` checks that every Markdown file under `content/en`, including guides and the glossary, is in the embedded filesystem the CLI ships with.

For pages that document both a shell builtin and a program (echo, printf, pwd, true, false, test, kill), the runners run the Common examples once under Bash and once for each executable view through a shell function that calls the executable, so the shell's own builtin does not answer instead. The guest also installs Alpine's `diffutils`, `patch` and `procps-ng` packages, and runs the `procps` views against them. A GNU name that the guest resolves to procps-ng (such as `uptime`) is reported as skipped. Process examples start their own process with a number in its command line that is unique to the example and signal only that, and the examples that would signal by a common name (`killall`) are reviewed only. The probe never runs scripts, so GNU `test` (no version banner) and GNU `zcat` (a shell script) are reported as "not identified" in the guest instead of failing, and GNU `diff3` and `sdiff` get the matching GNU `diff` on their path because they run it by name. A GNU command that Alpine's coreutils package does not install (for example `groups` and `uptime`) is reported as skipped in the guest, and its GNU examples then ran on macOS only. The guest also checks that every page documented for GNU but not BusyBox (such as `join`) has no applet of that name in the guest's BusyBox, and the macOS test run checks that every page with no Apple view names a tool macOS does not ship. These keep the "not available" claims in the pages from going stale.

The guest has `/dev/zero`, `/dev/random` and `/dev/urandom`, mounts a tmpfs at `/tmp` so that file-system commands such as `df` work, and it prints BusyBox's full applet list for reference. Each example may run for up to 60 seconds, because GNU `shuf` waits for the guest's random number generator to be ready, which can take about a minute under emulation. Its `/bin/sh` is yash, so a shell example must not depend on `PATH` being empty.

Run `python3 -B scripts/test_linux_smoke.py` for extractor-selection unit tests without downloads or QEMU. These cover explicit bsdtar, macOS system tar with GNU tar first on PATH, libarchive tar on PATH, and rejection of GNU tar.

Verified locally on 2026-11-08 (expanded grep/sed/find/cd examples, and the new cat/head/tail/wc/sort/uniq/cut/tr/ls/mkdir/cp/mv/rm/chmod/xargs/gzip/tar/stat/date/awk pages (and, on 2026-11-09, touch/ln/du/basename/dirname/tee, and on 2026-11-10 rmdir/mktemp/readlink/realpath/seq/paste/comm/join/nl/fold, and on 2026-11-10 env/printenv/id/whoami/uname/hostname/df/yes/sleep/expand/unexpand, and the checksum and encoding tools md5sum/sha*sum/cksum/base64/b2sum/base32/basenc, and then tac/shuf/od/split/csplit/fmt/factor/expr/nproc/timeout/truncate, and then dd/install/link/unlink/mkfifo/nohup/nice/sync/sum/tsort/pr/pathchk, and then groups/logname/tty/users/who/uptime/hostid/pinky/chown/chgrp/shred/dir/vdir/dircolors/mknod, and then echo/printf/pwd/true/false/test/kill/arch, and then numfmt/ptx/stdbuf/stty/chroot/chcon/runcon/coreutils, and then diff/cmp/diff3/sdiff/patch/zcat, and then zgrep/zless/zmore/zcmp/zdiff/zforce/znew/uncompress/gzexe), whose Linux runs also use Alpine GNU coreutils 9.11 and Homebrew coreutils 9.11 on macOS; details in the [completed-page evidence](command-collection.md#completed-page-evidence)): macOS 26.6.2 system utilities and Homebrew GNU grep 3.12, sed 4.10, and findutils 4.10.0; Linux AMD64 under QEMU with Alpine 3.24.3, BusyBox 1.37.0, GNU grep 3.12, GNU sed 4.9, and GNU findutils 4.10.0; Bash 5.2.37 for cd. Earlier, on 2026-10-25: macOS system utilities; Homebrew GNU grep 3.12, sed 4.9, and findutils 4.10.0; the same Linux setup ran the then-current examples. The Bash cd examples also ran on the macOS host. Pure-Go cross-builds succeeded for darwin/arm64, darwin/amd64, linux/arm64, and linux/amd64; native execution was checked on darwin/arm64 and linux/amd64, not all four architectures. This records execution evidence, not a general version-support guarantee.
