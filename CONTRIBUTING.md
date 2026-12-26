# Contributing

Contributions are welcome. stackexpiry answers one question: what in a project stops working, or stops being safe,
in the next 12 months? Most contributions fall into a few groups: adding a deadline, adding a detector for a file
type, improving how findings are matched to products, adding an output format, or fixing a bug.

Setup should never be the hard part. There is no database, no server, no API key and no `.env` file.

The project is early. Scanning runtime versions, GitHub runner images and AI model IDs, lookups, the crypto
deadlines and the joint report work.

## Picking an issue

Every issue open to contributors, first-time or returning, is labelled
[`contributions welcome`](https://github.com/FarukValjevac/stackexpiry/labels/contributions%20welcome). The small, easy ones also carry
[`good first issue`](https://github.com/FarukValjevac/stackexpiry/labels/good%20first%20issue), a good place to
start. To take an issue, comment that you take it and start working; you do not need to wait for
permission. An issue someone has taken in a comment is theirs, so pick one nobody has claimed. If you stop working on
an issue, say so in a comment and it becomes free again. Take an issue only when you can finish it soon: open a pull
request within 12 hours of your comment. Without one, the issue is unassigned and becomes free again.

## Development loop

You need one thing: [Go](https://go.dev/dl/) 1.21 or newer. `go.mod` pins the exact Go version, and Go downloads it
on first use. The linter is pinned in `go.mod` too, so there is nothing else to install.

```bash
git clone https://github.com/FarukValjevac/stackexpiry
cd stackexpiry
go test ./...                          # all tests, offline, a few seconds
go tool golangci-lint run ./...        # lint, same as CI
go run ./cmd/stackexpiry registry check  # validate every deadline file
go run ./cmd/stackexpiry lookup nodejs 18  # try the command
```

CI checks every pull request: tests with the race detector, a linter for Go best practices (`.golangci.yml`),
known vulnerabilities and a tidy `go.mod`. GitHub's CodeQL scans the code, and dependency review blocks new
dependencies with known vulnerabilities. You do not have to run these yourself before pushing; if a check fails,
its log says what to fix. `go tool golangci-lint fmt ./...` fixes formatting in one go.

If Go reports `go.mod requires go >= ...`, your environment sets `GOTOOLCHAIN=local` (the official `golang` Docker
images do). Run `export GOTOOLCHAIN=auto` and try again.

Prefer not to install Go? Open the repository in GitHub Codespaces, or in VS Code with the Dev Containers
extension. The `.devcontainer/` folder gives you a ready environment in one click.

### What you do not need

- **No database.** Deadlines are YAML files in `registry/`. Data from endoflife.date is cached as plain files in
  your user cache folder, under `stackexpiry/eol/`; deleting it is always safe. A snapshot of all endoflife.date
  products is built into the binary (`internal/eol/snapshot.json.gz`); refresh it with `go generate ./internal/eol`.
- **No network for tests.** Tests run offline. Any test that tries to reach the network fails with
  "tests must not use the network", and CI runs the whole suite with the network turned off.
- **No accounts or tokens.** Nothing in development needs a secret.

## Tests

Every pull request should include a test and keep `go test ./...` green.

- **Shared helpers** live in `internal/testkit`. Importing it blocks network access through the default HTTP
  client, so a stray request fails with a clear message.
- **Golden files** hold expected output. Compare with `testkit.Golden(t, path, got)`. After an intended output
  change, rewrite them with `UPDATE_GOLDEN=1 go test ./...` and review the diff before you commit.
- **Recorded data** goes in the `testdata/` folder of the package that uses it, never fetched in a test:
  - `internal/eol/testdata/`: recorded endoflife.date API responses.
  - `internal/cli/testdata/`: golden files and sample registries for the commands.
  - `internal/detect/testdata/<detector>/<sample>/`: a small sample project per detector, plus `expected.json` with
    the findings it must produce.

## Deadlines

Every deadline stackexpiry keeps itself is one small YAML file in `registry/<area>/<product>.yaml`, with no code
change needed to add one. You can add or fix one in the GitHub web editor; CI checks it and tells you which field
is wrong and why. Locally: `go run ./cmd/stackexpiry registry check`. Scans look these files up before
endoflife.date.

The shape:

```yaml
product: example-api            # short, lowercase, unique in its area
title: Example API              # how it is shown in reports
match:                          # what a detector must find for this to apply
  - "example-api@v1"
entries:
  - version: "v1"
    date: 2027-01-31            # the day it stops working or stops being supported
    status: retirement          # announced | deprecation | retirement | distrust
    source: https://example.com/changelog/v1-sunset
    fix: Move to v2. See the migration guide in the source link.
    last_verified: 2026-12-05
```

Every field is required. Dates are `YYYY-MM-DD`, with or without quotes. A misspelled field is an error, not
ignored.

Rules for every entry:

- **The source is a primary source**: the vendor's own deprecation page, changelog or a standards body. Not a blog
  post, not a forum answer, not a model's memory.
- **The date is the one the source states.** If the source only gives a month or a quarter, use the first day and
  say so in `fix`.
- **`fix` says what to do**, in one or two short sentences.
- **`version` is matched exactly.** Every version or variant with a date needs its own entry.

If the product fits [endoflife.date](https://endoflife.date), contribute it there instead. stackexpiry reads
endoflife.date directly, so everyone benefits, not only stackexpiry users.

## Crypto deadlines (kept in pq-readiness)

A deadline is a published date after which cryptography that is acceptable today stops being acceptable: a browser
distrusts a key type, a standards body deprecates or disallows an algorithm. Every crypto deadline is one entry in
pq-readiness's [`src/pq_readiness/deadlines.yaml`](https://github.com/FarukValjevac/pq-readiness/blob/main/src/pq_readiness/deadlines.yaml),
with no code change needed to add one. Add or fix one there, in the GitHub web editor if you like; its CI checks it
against `src/pq_readiness/deadlines.schema.json` and tells you which field is wrong.

stackexpiry imports this file from the latest pq-readiness release every day into
`internal/deadlines/crypto.yaml`, a generated copy that is never edited by hand, so an entry added in pq-readiness
reaches both tools. Its header ends with `# source:`, the first pq-readiness release with this content, and
`# sha256:`, the SHA-256 of pq-readiness's file, which follows unchanged (D38).

The shape of an entry:

```yaml
schema_version: 1
deadlines:
  - id: example-rsa-2048-ca             # kebab-case, unique, never renamed or reused
    title: Example browser stops trusting RSA-2048 CA keys
    date: 2028-01-01                    # the day the change takes effect
    status: announced                   # how certain the date is: final | announced | draft
    kind: distrust                      # what happens on the date: distrust | deprecation | disallowed
    applies_to:                         # at least one of the two
      certificates: {role: ca, key_types: [RSA], key_details: [2048 bits]}  # role: ca | any
      algorithms: [RSA]                 # algorithms found in code
    fix: Get a certificate chain without RSA-2048 CA keys before the date.
    source: https://example.com/announcement
    last_verified: 2026-12-07           # the day you checked the source
```

Every field is required except `key_details` and one of the two `applies_to` keys. Dates are `YYYY-MM-DD`.

Rules for every entry:

- **The source is a primary source**: the browser's, vendor's or standards body's own announcement. Not a blog post
  about it, not a forum answer, not a model's memory.
- **The date is the one the source states.** "After 2030" means 2031-01-01. If the source only gives a month or a
  quarter, use its first day and say so in `fix`.
- **`status` follows the source**: `draft` for a draft or a proposal, `announced` for a stated plan, `final` for a
  published standard or a shipped change.
- **`fix` says what to do**, in one or two short sentences.
- **`last_verified` is the day you read the source.** When you check an entry and nothing changed, update only this
  date. When a draft is published as final, update `status`, `source` and anything that changed.

What counts as a breaking change: renaming or removing a field, changing what a field or a value means, renaming or
reusing an `id`. It needs an issue first, because stackexpiry reads the file, and it raises `schema_version`. Removing a
withdrawn entry needs an issue too, but no version bump. Adding an entry, fixing a date or a source, extending
`applies_to` and adding a new optional field are not breaking changes.

## Pull requests

- The pull request form asks what you change and why, and how you tested it; the same form is used in
  [pq-readiness](https://github.com/FarukValjevac/pq-readiness).
- Never expose a secret: no tokens, keys, passwords, `.env` contents, private repository names, local paths or
  private contact data in code, tests, docs, commits, issues, pull requests or pasted logs. Test data uses made-up
  values. If you find a secret, do not repeat it anywhere; report it privately as [SECURITY.md](SECURITY.md)
  describes.
- Keep each pull request to one change. Small pull requests get reviewed and merged faster.
- Use prefixed commit messages: `feat:`, `fix:`, `test:`, `docs:`, `refactor:`, `ci:`, `chore:`.
- Keep the code minimal. If the same result works with less code, prefer less code.
- Run `go test ./...` and the linter before you push. CI runs the same commands.
- Every pull request needs green `test` and `lint` checks before it can be merged (D36). No approval review is
  required; the maintainer still reads every pull request from outside before turning on auto-merge.
- Pull requests are squash merged: your commits become one commit on `main`, titled with the pull request's
  title, so give the pull request a prefixed title.
- Pull requests merge by themselves once the required checks pass (D32): the maintainer turns on auto-merge after
  reviewing yours. Dependabot pull requests turn it on themselves, and the scheduled data refreshes merge once
  their whole CI run is green. An agent merges the release pull request once it is reviewed and green (D41); the
  maintainer's approval merges it too (D40).

## Releases

A release starts from the release pull request (D30). The `release-please` workflow keeps one pull request titled
`chore: release x.y.z` up to date with every merged `feat:` and `fix:` pull request: the next version,
`CHANGELOG.md` and the versions in the README's examples. Every other merge updates its branch to the newest `main`
too; merges made by a workflow are picked up with the next one. It also starts CI on that pull request. To release, an
agent reviews the release pull request (the version and the changelog match what was merged since the last release)
and squash-merges it once every check on its newest commit is green (D41). The maintainer's approval is the other
way: the `release-approval` workflow waits for CI on the approved commit and merges it (D40), and a change before
that needs a new approval. release-please then creates the tag, publishes the GitHub release with the notes and
starts the release workflow on the tag (D39). Nothing is published by hand. One fallback: the release workflow can
be run on a tag from the Actions tab; pushing a tag starts nothing. The release workflow builds the binaries and
the `.deb` and `.rpm` packages with GoReleaser (`.goreleaser.yaml`), attaches them to the GitHub release,
updates the Homebrew cask in [homebrew-tap](https://github.com/FarukValjevac/homebrew-tap) and pushes the winget
manifests to [the winget-pkgs fork](https://github.com/FarukValjevac/winget-pkgs). From v1.0.0 on,
the `winget-queue` workflow checks
`microsoft/winget-pkgs` every day (D31, D33): once no stackexpiry pull request is open there and the newest version
is not in winget yet, it opens an issue in this repository with a link that opens the pull request from the fork
branch, with winget's title, description and checklist filled in (`.github/winget-pr-link.sh`). The maintainer opens
it by hand. Microsoft reviews each one for about a week, so only one is open at a time and none for 0.x releases
(D26). The release run's summary also has the link. The cask and the manifests are pushed with the `PACKAGES_TOKEN`
secret, a token limited to the tap and the winget fork. To try the build
locally: `go run github.com/goreleaser/goreleaser/v2@v2.20.5 release --snapshot --clean` (output in `dist/`, which
is ignored).

The [Marketplace listing](https://github.com/marketplace/actions/stackexpiry) of the Action is updated only by a
release saved in the web interface with "Publish this Action to the GitHub Marketplace" ticked. GitHub
[documents no other way](https://docs.github.com/en/actions/how-tos/create-and-publish-actions/publish-in-github-marketplace),
and publishing needs two-factor authentication and the Marketplace terms accepted, so a workflow cannot do it: after
a release is published, the maintainer edits it and ticks the box. Until then the release is complete everywhere
else, but the listing shows the previous version.

The endoflife.date data built into stackexpiry is refreshed by the `refresh-data` workflow on the 1st of every month,
or on demand from the Actions tab. After the tests pass, it pushes the new data to a branch, opens a pull request
and starts CI on it. It merges the pull request when every CI job passed (`.github/merge-when-green.sh`);
otherwise the workflow run fails and the pull request stays open until someone fixes and merges it by hand. The
crypto deadlines come from pq-readiness: the `refresh-deadlines` workflow checks its newest release every day and does
the same, but only when a deadline changed. A new release that leaves the file unchanged opens no pull request.

## Good first pull requests

Each good first issue names the files to change, an example to copy and how to test. Most are one
of these:

- **Detectors**: read a version file that is not covered yet, such as `.go-version` or `mise.toml`. Copy a
  detector in `internal/detect/`, add a sample project, write its expected findings with `UPDATE_GOLDEN=1`.
- **Deadlines**: add one to `registry/`, with a primary source. No Go code needed.
- **Tests and docs**: clearer steps, more examples, fixes to unclear wording.

## AI-assisted contributions

AI-assisted pull requests are welcome. The bar is the same as for any other pull request: you are responsible for
what you submit.

If you work with a coding agent, point it to [AGENTS.md](AGENTS.md): the commands, layout and checks it must pass.
Also give it the [agent skills](https://github.com/FarukValjevac/agent-skills) this
project is built with:

- [github-story-to-merge](https://github.com/FarukValjevac/agent-skills/tree/main/skills/github-story-to-merge):
  one issue, one branch, prefixed commits, a pull request that closes the issue, green CI. This is how changes to
  stackexpiry are made.
- [agents-md-from-codebase](https://github.com/FarukValjevac/agent-skills/tree/main/skills/agents-md-from-codebase):
  gives your agent the project's real commands and conventions before it starts.

Installation for each agent is in the [skills README](https://github.com/FarukValjevac/agent-skills#installation).

- **Understand your diff.** If a reviewer asks why a line is there, you should be able to answer.
- **Test it for real.** Run the scanner on a real project, not only the generated tests.
- **Keep it scoped.** Remove unrelated reformatting and renames before you open the pull request.
- **No invented dates.** This matters more here than anywhere else. Every date and every model ID must be checked
  against its primary source. A wrong date is a bug that ships to every user.

You do not need to label a pull request as AI-assisted. Pull requests that are clearly unreviewed output (large
unexplained diffs, dates without sources, tests that do not run) will get change requests or be closed.

## Reporting issues

[Open an issue](https://github.com/FarukValjevac/stackexpiry/issues/new/choose) and pick a form:

- **Bug report**: the version (`stackexpiry --version`), the command, the scanned file or a minimal copy of it, what
  happened and what you expected.
- **Wrong date**: the date shown, the correct one, and its primary source.
- **New deadline**: product, versions, date, primary source and the fix.

Security problems go through private reporting, not a public issue: see [SECURITY.md](SECURITY.md).
