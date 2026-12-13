# Command popularity ranks

Every command page has a `popularity` front-matter field from 1 to 5. It sets the order in which commands are listed.

## Default order: a weighted shuffle

Lists start in a **random order that favours popular commands**: the website's command list (`/commands/`, tag pages), `explain list`, the terminal UI (`explain`, `explain browse`) before any search text is typed, and the ties and first screen of `explain search`. Fuzzy-search relevance is unchanged: popularity (and the shuffle) only decide the default order and ties.

- **Scheme:** weighted shuffle (Efraimidis–Spirakis). Each command gets the key `-ln(u) / weight`, `u` uniform in (0, 1], and the list is sorted by ascending key. The weight of a tier is `3^(5 - tier)`: **81, 27, 9, 3, 1** for tiers 1 to 5 (`catalog.PopularityWeight`). Between two commands, the chance that one comes first is its weight over the sum of both: tier 1 beats tier 2 three times in four, tier 3 beats tier 5 nine times in ten. With today's tier sizes the first command is tier 1 about half the time and tier 4 or 5 about 5% of the time. Rare commands still get a turn, so the list differs from view to view.
- **CLI seed:** a new seed on every run, so each `explain list`, `explain search` or `explain browse` differs (`catalog.Catalog.ShuffleByPopularity`, called from `cli.Run`; the same seed always gives the same order, which the Go tests use).
- **Fixed order (old behaviour):** tier, then name (`catalog.ComparePopularity`, applied in `Load`). Ask for it with `--order=popularity` (CLI) or `?order=popularity` (website), or set `EXPLAIN_ORDER=popularity` in the environment for the CLI.
- **Always fixed:** `--format json` (a script must get the same answer every time, so `--order=random` is ignored there), `explain COMMAND`, `learn` and `glossary`, the Go and browser tests (the library default is the fixed order; the binary turns the shuffle on), the generated catalog, any script that captures CLI output (for example the website's CLI demo capture, which depends on result order and is compared with the built binary, must run `explain` with `--order=popularity` or `EXPLAIN_ORDER=popularity`), and the pages' HTML.
- **Website:** shuffled **in the browser, on every page view**, not at build time, because a static build would fix one order for every visitor until the next deploy. The page is built in the fixed order, which is what search engines, no-JavaScript visitors and `?order=popularity` get. `web/public/shuffle-order.js` (an external script, since the Content-Security-Policy allows no inline scripts) is loaded in the head, hides the grid with `visibility: hidden` (so it keeps its space) until it has reordered the cards, then shows it: the old order is never painted and nothing moves. It uses the weights exported in `web/src/data/catalog.json` (`popularity_weights`, from Go), so both sides use the same numbers. A link under the count switches between the two orders; `?seed=N` makes the shuffle repeatable (the Playwright tests use it).

The authoritative order of ties and the fixed order is `catalog.ComparePopularity`, which `catalog.Load` applies to `Catalog.Entries`; `web/src/lib/catalog.ts` repeats the same comparison for the site's build.

**The ranks are approximate.** They are a reviewed judgment informed by the evidence below, not a measured ranking. Neighbouring commands in a tier are not ordered by popularity, and a command can sit one tier away from where another reviewer would put it. Revisit a rank when a command clearly rises or falls (a new tool, a deprecation), and say why in the PR.

## Tiers

| Tier | Meaning | Count |
| ---- | ------- | ----- |
| 1 | Daily commands: at or near the top of shell histories and search interest | 22 |
| 2 | Common: used weekly by most developers or admins, or a major tool of a popular ecosystem | 39 |
| 3 | Occasional: useful and well known, or a popular modern tool used by a smaller group | 61 |
| 4 | Specialist: file-format, checksum and text-formatting utilities, project tools used by few | 54 |
| 5 | Rare: system-level or historical commands most people never type | 17 |

The authoritative list is the `popularity` field in each `content/en/<command>.md`; `grep -H '^popularity:' content/en/*.md` shows it.

## Method

Research date: 2026-12-12. Evidence was combined by judgment; no single source decides a rank.

1. **Shell-history analyses** (personal and blog-post studies): `git`, `cd`, `ls`, `cat`, `grep`, `ssh`, `rm`, `cp`, `mv`, `curl`, `vim`, `npm`, `docker`, `make` recur at the top. These formed tier 1. Sources: [Karan's notes](https://notes.mrkaran.dev/Shell/Most%20used%20shell%20commands/), [mkdev](https://mkdev.me/posts/top-10-linux-commands-beginners-should-know-as-analysed-from-my-bash-history-of-30-thousand-lines), [DEV Community thread](https://dev.to/abhinav/which-is-the-most-used-command-in-your-shell-history-5ca1), [Jerry Ng](https://jerrynsh.com/i-explored-my-z-shell-history/). These are small, self-selected samples, skewed to developers, so they set tier 1 and the top of tier 2 only.
2. **Stack Overflow tag counts** (Stack Exchange API `tags/{tags}/info`, read 2026-12-12), using the tag that names the tool: `git` 153,600; `docker` 138,902; `go` 74,447; `npm` 49,763; `curl` 43,655; `awk` 33,261; `docker-compose` 32,214; `ssh` 29,960; `sed` 28,986; `vim` 28,218; `pip` 24,270; `grep` 16,601; `find` 11,235; `homebrew` 6,973; `jq` 6,922; `gcloud` 4,588; `aws-cli` 4,486; `wget` 3,829; `tar` 2,725; `rsync` 2,446; `scp` 1,849; `kill` 1,600; `cat` 1,515; `xargs` 1,329; `ls` 1,320; `chmod` 1,306. Tags for ordinary words (`sort`, `date`, `join`, `split`, `tree`, `sum`, `sync`, `install`, `echo`) count unrelated questions, so they were ignored or read with the command's meaning in mind (`sort`, `date`, `split` and `sum` are tag names for general programming topics). Counts also favour tools that cause trouble over tools that simply work (`cd`, `cp`, `mv` have few questions but are tier 1).
3. **Developer surveys:** the Stack Overflow Developer Survey reports Git used by about 94% of respondents (2022), Docker as the most-used and most-wanted tool among professional developers (2024), and Bash/shell at 49% (2025), see the [2024 technology page](https://survey.stackoverflow.co/2024/technology). It does not list `curl`, `jq` or `ripgrep`.
4. **GitHub repository stars** (`gh api repos/<owner>/<repo>`, 2026-12-12) for tools with their own project: `fzf` 85k, `ripgrep` 71k, `bat` 62k, `starship` 61k, `fd` 45k, `zoxide` 41k, `shellcheck` 40k, `vim` 41k, `just` 37k, `mise` 37k, `jq` 37k, `uv` 93k, `prettier` 53k, `gh` 48k, `colima` 32k, `gitleaks` 32k, `pulumi` 26k, `lefthook` 9k, `actionlint` 4.5k, `markdownlint-cli2` 1k. Stars show interest, not daily use, so a popular modern tool lands in tier 2 or 3 (`uv` tier 2; the others tier 3) and a niche linter in tier 4.
5. **Judgment** for the rest, mainly the GNU coreutils pages: well-known tools every shell user meets (`pwd`, `sleep`, `uname`, `whoami`, `basename`) sit in tiers 2 and 3; checksum, encoding and formatting tools (`sha512sum`, `fold`, `numfmt`) in tier 4; system-administration and historical commands (`chroot`, `mknod`, `ptx`, `tsort`, `uncompress`, `znew`) in tier 5.

### Search terms for ambiguous names

Only two web searches were run: "most used Linux commands shell history analysis survey ranking top commands" and "most popular command line tools developers survey Stack Overflow Developer Survey git docker curl ripgrep jq". Per-command evidence came from exact Stack Exchange tag names instead of free-text search, which avoids the ambiguity: `go` (the Go language tag), `python-3.x` for `python3`, `node.js` for `node`, `github-cli` for `gh`, `ripgrep`, `homebrew` for `brew`, `azure-cli` for `az`, `aws-cli` for `aws`, `docker-compose`, `ssh-keygen`, `ssh-agent`. For tool projects, the GitHub repository of the tool (for example `BurntSushi/ripgrep`, `astral-sh/uv`, `jqlang/jq`). Tags that name an everyday word (`sort`, `date`, `join`, `split`, `tree`, `sum`, `sync`, `install`, `echo`) were not trusted. A future revision can add disambiguated searches ("Go programming language", "tar command", "find command linux") per command.

## Not verified

- No usage telemetry exists for the commands themselves; the evidence measures questions asked, project interest and a few personal histories.
- Google Trends was not queried (no stable API), so search interest enters only through the sources above.
- The 2026 listicle and aggregator pages that turned up in searches (for example commandlinux.com) state no method and were not used.
