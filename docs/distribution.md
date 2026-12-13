# Distribution and release plan

The CLI can be built locally with just build and the Astro site can be previewed locally. The website is live, and `v0.1.0` has been published. Verify each install route for every new release; see the release procedure below.

The repository was private through stages 1–4 and became public on 2026-11-17. Stage 5 continues with contribution guidance and publishing release artifacts. Development builds do not constitute a public release. Binary distributions must include the MIT and CC BY 4.0 license texts and applicable attribution for embedded content and third-party dependencies. See [third-party notices](third-party-notices.md) for the inventory and release checks, and the [roadmap](roadmap.md) for the sequence and authorization boundaries.

## Release artifacts

Start with macOS and Linux on ARM64 and AMD64. Publish versioned GitHub release archives containing the executable named `explain`, relevant notices, and documentation. Include SHA-256 checksums and later verifiable provenance/signatures. Test Linux compatibility explicitly; avoid accidental dependencies on a build host's libc or C libraries.

Embed the Markdown-derived reference bundle so normal lookup works offline without Python, Node, a database, or an AI API. Release the content revision alongside the binary. Keep unknown/missing content responses useful. A future content-update mechanism must be explicit, verified, and compatible with the binary schema; it is not required for version one.

Release automation is a plain script and a workflow, not a release tool, so there is nothing extra to pin or trust:

- `scripts/build-release.sh VERSION [OUTDIR]` (or `just release-build VERSION`) cross-compiles pure-Go binaries (`CGO_ENABLED=0`, `-trimpath`, version set with `-X main.version`) for darwin and linux on arm64 and amd64. Each archive is `explain_<version>_<os>_<arch>.tar.gz` with `explain` at the top level next to `LICENSE`, `LICENSE-CC-BY-4.0`, `README.md`, `docs/third-party-notices.md` and `third-party/`. A `checksums.txt` lists the SHA-256 of every archive. Archives are reproducible for a commit (GNU tar with fixed order, owner, times and modes, and `gzip -n`). It refuses to build with a Go toolchain that `docs/third-party-notices.md` does not mention, so the shipped runtime notices stay accurate.
- `.github/workflows/release.yml` runs when a `v*` tag is pushed. It checks that the tag is a version on `main`, runs the Go checks and the script tests, builds the archives, smoke-tests the archive for each of linux/amd64, linux/arm64, darwin/arm64 and darwin/amd64 on a native runner, attests build provenance, and creates a **draft** release containing the archives, `checksums.txt` and `install.sh`. A person reviews and publishes the draft. Running the workflow by hand from the Actions tab is a dry run: it builds and smoke-tests a `v0.0.0-dispatch` build and creates no release.
- Keep the Go version in the workflow, `docs/third-party-notices.md` and `third-party/go-runtime` in step when the toolchain changes.

Verify a download with `shasum -a 256 -c checksums.txt` (or `sha256sum -c`) and, for provenance, `gh attestation verify <archive> --repo ninegene/shell-explain`. Checksums from the same release prove only that the files were not corrupted; the attestation is the signed statement of where they were built.

### Release procedure

1. Check the third-party notices against the toolchain and dependencies, and that `main` has passed CI.
2. Tag the release commit on `main` (`git tag -a v0.1.0 -m v0.1.0 && git push origin v0.1.0`). Pushing a tag is the publishing decision and needs explicit authorization.
3. Review the draft release: the archives, checksums, notes and provenance. Publish it.
4. Publishing a stable release starts the Homebrew update job in `.github/workflows/release.yml`. Check that it opened a PR in `ninegene/homebrew-tap` for the same tag, review and test the formula, and merge it. The job only updates the latest stable release; prereleases and older releases do not change the stable formula. If the job fails, investigate and rerun it before treating the release as complete.
5. Test curl, mise and Homebrew from clean environments, check `explain --version` matches the published tag in each, and verify their install documentation. The tap PR must be merged before the Homebrew check. Curl and mise use the release binaries; Homebrew builds from the source archive for the same tag.

The Homebrew job needs a repository Actions secret named `HOMEBREW_TAP_TOKEN`. Use a fine-grained token limited to `ninegene/homebrew-tap` with contents and pull requests read/write permissions, and access to public repositories for the release lookup. Provisioning or changing repository secrets requires separate authorization; renew the token before it expires. The job opens a PR; it does not merge it or publish a release. A release published while the secret is missing fails visibly and must be retried after setup. GitHub Actions uses the workflow on the default branch for release events.

Before each stable release, check the token's expiration in [GitHub's fine-grained token settings](https://github.com/settings/personal-access-tokens). GitHub's Actions secret page does not show the credential's value or expiration. If renewal is needed, create a replacement with the same limited repository access and permissions, update `HOMEBREW_TAP_TOKEN` in the [repository's Actions secrets](https://github.com/ninegene/shell-explain/settings/secrets/actions), and revoke the old token after verifying the replacement. Do not put token values in the repository, workflow logs, or chat. Treat secret changes as repository settings changes requiring explicit authorization.

The Release workflow's manual `verify_homebrew` input runs a read-only check of the stored token against the latest published release, tap metadata and pull request list, and verifies the current formula's source archive checksum. It does not run the build or open a PR. GitHub's reported account push access is not proof of the token's fine-grained write permissions; the actual release-event update and PR creation still need verification on a published release.

GitHub's latest release is not necessarily the highest version number. If it points to a version older than the Homebrew formula, the job fails rather than proposing a downgrade. Resolve which release should be latest before completing the cross-channel checks.

GoReleaser was considered and not adopted: it adds a tool and an action to pin and a token to store for tap updates, for no feature this project needs.

## curl-based installer

Provide an HTTPS installer (`scripts/install.sh`, attached to each release) and a manual archive-download alternative. Detect OS/CPU, select an immutable versioned artifact, verify its digest, and install to a user-writable destination such as `~/.local/bin`. Support version and destination flags, useful errors, and a dry-run mode. Avoid sudo and automatic shell startup edits by default.

Downloading an installer to inspect before running should be documented alongside any one-line pipe-to-shell shortcut. Checksums obtained from the same compromised source do not independently establish authenticity; signed release metadata/provenance improves the trust story.

Do not overwrite an existing command or managed installation silently. Explain PATH conflicts, including a pre-existing explain alias/function. Uninstallation should remove only files owned by this tool and should be documented.

## Homebrew

The public `ninegene/homebrew-tap` maintains a source-built formula. Install it with `brew install ninegene/tap/shell-explain`; the package name is shell-explain, while the installed executable is explain. The stable formula is pinned to a release tag, and its update PR requires review and merge.

Use immutable sources, declared build dependencies, meaningful tests, and checksums. Official Homebrew inclusion is a separate acceptance process; it is not required for initial availability. Follow current policy rather than assuming a generated binary-only cask is appropriate for an open-source CLI. References: [tap maintenance](https://docs.brew.sh/How-to-Create-and-Maintain-a-Tap), [adding software](https://docs.brew.sh/Adding-Software-to-Homebrew), and [acceptable formulae](https://docs.brew.sh/Acceptable-Formulae).

## mise

Install with `mise use -g github:ninegene/shell-explain`. Use consistent release asset naming so the backend selects the right executable/architecture. Verify the release installation from a clean environment.

A central registry entry is only a convenience shorthand and may require adoption evidence. Current guidance supports using the GitHub backend without one. Avoid designing new integration around the deprecated ubi backend. References: [GitHub backend](https://mise.jdx.dev/dev-tools/backends/github.html) and [registry policy](https://mise.jdx.dev/contributing/registry.html).

## Upgrade notice

The CLI never upgrades itself. It tells users that a newer release exists and which command upgrades their install; `internal/update` implements it.

- **Check:** a GET of `https://github.com/ninegene/shell-explain/releases/latest`, reading the redirect to `/releases/tag/vX.Y.Z` (the same source as `install.sh`, not rate limited by the API). No cookies, body or identifiers; the User-Agent is `explain-update-check`. Only a stable `vX.Y.Z` tag counts, so drafts and prereleases are ignored. The result is cached for 24 hours in `explain/update-check.json` under the user cache directory; a failure is not retried for an hour and is silent. `EXPLAIN_UPDATE_URL` replaces the URL, for tests.
- **When:** the terminal UI starts the check in the background (3 second limit) and shows `update available: vX.Y.Z` on the list's title row when it fits; the full notice is printed after the UI closes, only if the check had finished. `explain update-check [--format json]` checks live (8 seconds), ignores the cache and the opt-out, and exits 0 (current or development build), 10 (newer release) or 1 (could not check). Lookups, pipes, `--json`, non-terminals and CI never check.
- **Opt out:** `EXPLAIN_NO_UPDATE_CHECK=1`, `CI` set, or `update_check = false` in the preferences file (`explain/config` in the user config directory). Development builds (`dev`, `0.1.0-dev`, dirty) are never told to upgrade.
- **Install method** is guessed from the executable path after symlinks: `/Cellar/shell-explain/` is Homebrew, `/mise/installs/` (or `$MISE_DATA_DIR/installs/`) is mise, `~/.local/bin` is the install script (flagged as a guess); anything else lists all three.
- **Commands shown:** Homebrew `brew update && brew upgrade ninegene/tap/shell-explain` (the formula can lag a release until its PR is merged, so brew may report nothing yet); mise `mise upgrade github:ninegene/shell-explain` (keeps the configured range, so a pinned exact version needs `mise use -g github:ninegene/shell-explain@latest`); script `curl -fsSL .../install.sh | sh -s -- --force` (the installer refuses to replace an existing `explain` without `--force` and verifies the SHA-256). Keep these in step with `internal/update/install.go`.

## Website publishing

Host the static Astro site at **shell-explain.ninegene.com** on AWS: a private S3 bucket behind CloudFront with an ACM certificate, defined in Pulumi under `infra/pulumi` and deployed by GitHub Actions through an OIDC role (no stored keys). It reuses the account, Pulumi state backend and `ninegene.com` Route 53 zone of the personal site; see [infra/README.md](../infra/README.md). It costs a few cents a month. No application server or database is planned. This replaces the earlier GitHub Pages plan, which would have required making the repository public first.

The hosting does not depend on repository visibility. Publishing the site and making the repository public were separate decisions, each with its own authorization.

The publication checklist is to apply the Pulumi stack, configure the `production` GitHub environment, run the deploy workflow (minimal permissions, OIDC), and verify routes, search and assets on the live host. Astro's site URL is the custom domain; do not carry over a repository-name base path.

Test canonical URLs, the trailing-slash redirect and the 404 page after the first deploy. Applying the stack, deployment and DNS updates require separate authorization; this documentation does not perform them. Store CLI downloads in GitHub Releases rather than bundling release archives into the website.

The site should show its content revision, link matching CLI releases, and label unreleased installation instructions. Prefer tagged release content for reproducibility; if deploying newer content from the default branch, label the difference clearly. Do not silently claim parity with an older installed binary.
