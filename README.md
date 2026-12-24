# stackexpiry

[![ci](https://github.com/FarukValjevac/stackexpiry/actions/workflows/ci.yml/badge.svg)](https://github.com/FarukValjevac/stackexpiry/actions/workflows/ci.yml)

**What in your project stops working, or stops being safe, in the next 12 months?**

[pq-readiness](https://github.com/FarukValjevac/pq-readiness) checks what is affected by the move to post-quantum
cryptography; [stackexpiry](https://github.com/FarukValjevac/stackexpiry) shows by when each part of your stack has
to change.

## Why stackexpiry

Dependabot and Renovate tell you that a newer version exists. [endoflife.date](https://endoflife.date) lists when
versions lose support, but does not read your project. None of them tells you which parts of your project stop being
supported, and when.

stackexpiry reads your project and lists each deadline with its date, the file and line, and the source of the date.

## What it covers

Today: Go, Node.js, Python, Ruby and Terraform versions, GitHub-hosted runner images and AI model IDs in one project, several
folders or every repository of a GitHub organisation, as a table, JSON, SARIF or Markdown; crypto deadlines kept by
[pq-readiness](https://github.com/FarukValjevac/pq-readiness); and one report that joins both tools' results by
date. Next: cloud runtimes and API versions. Dates come from endoflife.date, pq-readiness and a sourced
[registry](registry/) in this repository.

## Status

Early, and in active development. This README describes only what works today.

## How to use

Install it the way you install other tools:

| System | Command |
| --- | --- |
| macOS, Linux | `brew install --cask FarukValjevac/tap/stackexpiry` |
| Windows | `winget install FarukValjevac.stackexpiry` (waiting for Microsoft's [approval](https://github.com/microsoft/winget-pkgs/pull/498813); until then use `go install` or the `.zip` below) |
| Any, with Go 1.21 or newer | `go install github.com/FarukValjevac/stackexpiry/cmd/stackexpiry@latest` |

Each new release reaches Homebrew right away. winget gets an older version first and then only v1.0.0 and later,
because Microsoft reviews every version; for the newest one on Windows, use `go install` or the `.zip`.

You can also download a binary for Linux, macOS or Windows from the
[latest release](https://github.com/FarukValjevac/stackexpiry/releases/latest), unpack it and put `stackexpiry` in a
folder on your `PATH`. `checksums.txt` on the release page lists the SHA-256 of every file.

Releases after v1.5.0 also have `.deb` and `.rpm` packages for Linux. Download the one for your system from the same
page and run the line below in the download folder, with the version you downloaded; on ARM, use `arm64` instead of
`amd64`. To update, install the package of a newer release the same way.

| System | Command |
| --- | --- |
| Debian, Ubuntu | `sudo dpkg -i stackexpiry_<version>_linux_amd64.deb` |
| Fedora, RHEL | `sudo dnf install ./stackexpiry_<version>_linux_amd64.rpm` |

With `go install`, the binary lands in `$(go env GOPATH)/bin`, usually `~/go/bin`. If your shell then says
`command not found`, add that folder to your `PATH` (for zsh: `echo 'export PATH="$HOME/go/bin:$PATH"' >> ~/.zshrc`,
then open a new terminal). To try it without installing, run `go run ./cmd/stackexpiry <command>` in a clone of this
repository.

The Homebrew cask also installs tab completion for commands and flags; your shell must be
[set up for Homebrew's completions](https://docs.brew.sh/Shell-Completion). For any other installation, add one line to
your shell's startup file and open a new terminal:

| Shell | Line |
| --- | --- |
| bash (`~/.bashrc`) | `eval "$(stackexpiry completion bash)"` |
| zsh (`~/.zshrc`, after `autoload -Uz compinit && compinit`) | `eval "$(stackexpiry completion zsh)"` |
| fish (`~/.config/fish/config.fish`) | `stackexpiry completion fish \| source` |

Basic commands:

```bash
stackexpiry scan                     # scan the current folder
stackexpiry scan ~/my-project        # scan another folder
stackexpiry scan api web worker      # several folders, one timeline
stackexpiry scan --repos repos.txt   # every folder or Git URL listed in a file, one per line
stackexpiry scan --org my-company    # every repository of a GitHub organisation or user
stackexpiry scan --exclude tests/fixtures --exclude "**/vendor"   # leave paths out
stackexpiry scan --offline .         # no network: use the end-of-life data built into stackexpiry
stackexpiry scan --lookahead 6m      # only what ends within 6 months (default 1y; all = everything)
stackexpiry scan --fail              # exit code 1 if something has ended or ends within the window
stackexpiry scan --format json       # every result as JSON, for other tools
stackexpiry scan --format sarif      # alerts for GitHub code scanning
stackexpiry scan --format markdown   # the table as Markdown, for issues and pull requests
stackexpiry scan --no-color          # plain text in a terminal too (or set NO_COLOR)
stackexpiry lookup nodejs            # every release cycle of a product, with its end of life
stackexpiry lookup python 3.11       # one release cycle
stackexpiry deadlines crypto         # crypto deadlines, such as Chrome's P-256 distrust, with the fix
stackexpiry report a.json b.json     # one report from scan and pq-readiness JSON results
stackexpiry completion zsh           # tab completion script for bash, zsh or fish
stackexpiry help                     # all commands and flags
stackexpiry --version                # the installed version
```

In a terminal, `scan` groups the rows by state (ended, due, later, no date, unmatched), marks ended, due and later with
a colour and a symbol, and ends with a summary that also counts the versions outside the window. While it clones
repositories or reads endoflife.date, one line on stderr says so and disappears before the results. It shows only when
stderr is a terminal, even if stdout goes to a file. Pipes, files and CI logs get the plain table, which looks like this:

```
$ stackexpiry scan
End of life  Status  Uses     Found               Where     Confidence
2026-02-10   ended   Go 1.24  go 1.24.0           go.mod:3  range
  fix: Move to Go 1.26 or newer.
2026-08-19   ended   Go 1.25  toolchain go1.25.3  go.mod:5  exact
  fix: Move to Go 1.26 or newer.

Sources:
  Go  https://endoflife.date/go

1 more version ends after 2027-12-06 or has no end date announced; --lookahead all lists them.
```

Soonest end of life first. A scan lists what has ended or ends within the next year (`--lookahead` changes the
window) and counts the rest in the last line; `not announced` means the vendor has not announced an end date. `range` means the file allows several versions and the row shows the lowest
(`go 1.24.0` in `go.mod` is a minimum); `exact` means the file pins one. A version that matches no release cycle is
listed as `unknown` with the reason. When the source of a date says what to do, such as the runner image to move
to, a `fix:` line follows the row. A runtime that ends within a year gets the oldest newer release that is still
supported a year from now as its fix; Markdown has a `Fix` column, and SARIF adds it to the alert.

With several systems, `Where` starts with the system, such as `api/go.mod:3`. Git URLs in a `--repos` file
(`https://`, `git@`) are cloned with `git clone --depth 1` into a temporary folder that is removed afterwards; your
Git credentials decide which private repositories work. A system that cannot be read is reported and skipped, and
the scan exits with code 1 at the end.

`--org` lists the repositories of a GitHub organisation or user, without archived repositories and forks, and
scans them like a `--repos` file. Without a token it sees public repositories and GitHub allows 60 requests an hour;
set `GITHUB_TOKEN` (or `GH_TOKEN`) to a token with read access to include private ones. stackexpiry only reads the
repository list and clones; it never writes to GitHub.

`--format json` writes every result, not only the window, with `schema_version`, `tool`, `version`, `generated`,
`lookahead_until` and `items`. Each item has `system` (the folder or URL as given), `repository` (the
repository's `origin` remote as `host/owner/repo`, or `null`), `product`, `label`, `cycle`, `value`,
`version`, `confidence`, `location` (`file`, `line`), `end_of_life`, `days_left`, `source`, `fix` (`null` when there
is none), `note` and `state`:
`ended`, `due` (ends within the window), `later`, `no-date` or `unmatched`. New fields may appear without a new
`schema_version`, so ignore the ones you do not know.

`deadlines crypto` lists the published dates after which today's cryptography stops being acceptable: what happens
(distrust, deprecation, disallowed), how certain the date is (final, announced, draft), what it affects, the fix and
the source with the day it was last verified. [pq-readiness](https://github.com/FarukValjevac/pq-readiness)
maintains these dates and checks which of your domains and code are affected; stackexpiry ships a copy of its list.

`report` joins JSON results into one Markdown report for planning: findings that need action now, then every
deadline by date with the affected systems, file and line, the fix and the source (for crypto deadlines with the day
it was last verified), then a table per system. It reads `stackexpiry scan --format json` and the JSON output of
pq-readiness (domains and code), so post-quantum findings and end-of-life dates land in one timeline. Both tools
name a repository by its `origin` remote, so a repository scanned by both, or once as a folder and once by URL,
appears once:

```bash
stackexpiry scan --org my-company --format json > stackexpiry.json
stackexpiry report stackexpiry.json pq-readiness.json > report.md
```

To keep the timeline current, run both tools on a schedule. This workflow scans the repository every Monday, builds
the joint report, shows it in the run summary and keeps it as an artifact:

```yaml
name: deadlines
on:
  schedule:
    - cron: "0 6 * * 1"
  workflow_dispatch:
permissions:
  contents: read
jobs:
  timeline:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v7
      - uses: actions/setup-go@v7
        with:
          go-version: stable
      - uses: astral-sh/setup-uv@v7
      - name: Scan with both tools and join the results
        run: |
          go run github.com/FarukValjevac/stackexpiry/cmd/stackexpiry@latest scan --format json > stackexpiry.json
          uvx --python 3.15 pq-readiness repo . --json pq-readiness.json > /dev/null || [ $? -eq 1 ]
          go run github.com/FarukValjevac/stackexpiry/cmd/stackexpiry@latest report stackexpiry.json pq-readiness.json > report.md
          cat report.md >> "$GITHUB_STEP_SUMMARY"
      - uses: actions/upload-artifact@v7
        with:
          name: deadline-report
          path: report.md
```

pq-readiness exits with `1` when something needs action; `|| [ $? -eq 1 ]` keeps the job going so the report is
still built.

In GitHub Actions, the [stackexpiry Action](https://github.com/marketplace/actions/stackexpiry) builds stackexpiry,
prints the table, writes a SARIF report and fails the step when something has ended or ends within the window:

<!-- x-release-please-start-version -->
```yaml
- uses: actions/checkout@v7
- uses: FarukValjevac/stackexpiry@v1.6.0
  with:
    lookahead: 90d
    upload-sarif: "true"   # code scanning alerts: an error per version that has ended, a warning per one that is due
```
<!-- x-release-please-end -->

| Input | Default | What it does |
| --- | --- | --- |
| `path` | `.` | Folder to scan |
| `lookahead` | `1y` | How far ahead a deadline counts as due: `90d`, `6m`, `1y` or `all` |
| `exclude` | | Paths to leave out, one glob per line, as `--exclude` |
| `fail-on-findings` | `true` | Fail the step when something has ended or ends within the window |
| `sarif-file` | `stackexpiry.sarif` | Where to write the SARIF report |
| `upload-sarif` | `false` | Upload the report to GitHub code scanning |

The inputs have the same names as in
[pq-readiness's Action](https://github.com/marketplace/actions/pq-readiness).

Exit codes: `0` done, `1` something has ended or ends within the window (only with `--fail`) or a system could not
be read, `2` wrong usage.

### Other CI systems

These examples use Linux x86-64 runners. They verify the release archive before running the scan.
Update the pinned version when you want to use a newer release.

<!-- x-release-please-start-version -->
**GitLab CI** (`.gitlab-ci.yml`):

```yaml
stackexpiry:
  image: debian:bookworm-slim
  before_script:
    - apt-get update && apt-get install -y --no-install-recommends ca-certificates curl
  script:
    - |
      set -eu
      version=1.6.0
      archive="stackexpiry_${version}_linux_amd64.tar.gz"
      release="https://github.com/FarukValjevac/stackexpiry/releases/download/v${version}"
      work=$(mktemp -d)
      trap 'rm -rf -- "$work"' EXIT
      cd "$work"
      curl -fsSLO "$release/$archive"
      curl -fsSLO "$release/checksums.txt"
      awk -v file="$archive" '$2 == file' checksums.txt | sha256sum --strict --check
      tar -xzf "$archive" stackexpiry
      ./stackexpiry scan --fail "$CI_PROJECT_DIR"
```

**Azure Pipelines** (`azure-pipelines.yml`):

```yaml
pool:
  vmImage: ubuntu-latest
steps:
  - bash: |
      set -eu
      version=1.6.0
      archive="stackexpiry_${version}_linux_amd64.tar.gz"
      release="https://github.com/FarukValjevac/stackexpiry/releases/download/v${version}"
      work=$(mktemp -d)
      trap 'rm -rf -- "$work"' EXIT
      cd "$work"
      curl -fsSLO "$release/$archive"
      curl -fsSLO "$release/checksums.txt"
      awk -v file="$archive" '$2 == file' checksums.txt | sha256sum --strict --check
      tar -xzf "$archive" stackexpiry
      ./stackexpiry scan --fail "$BUILD_SOURCESDIRECTORY"
    displayName: Check runtime support deadlines
```

**CircleCI** (`.circleci/config.yml`):

```yaml
version: 2.1
jobs:
  stackexpiry:
    docker:
      - image: debian:bookworm-slim
    steps:
      - checkout
      - run:
          name: Check runtime support deadlines
          command: |
            set -eu
            apt-get update && apt-get install -y --no-install-recommends ca-certificates curl
            project=$PWD
            version=1.6.0
            archive="stackexpiry_${version}_linux_amd64.tar.gz"
            release="https://github.com/FarukValjevac/stackexpiry/releases/download/v${version}"
            work=$(mktemp -d)
            trap 'rm -rf -- "$work"' EXIT
            cd "$work"
            curl -fsSLO "$release/$archive"
            curl -fsSLO "$release/checksums.txt"
            awk -v file="$archive" '$2 == file' checksums.txt | sha256sum --strict --check
            tar -xzf "$archive" stackexpiry
            ./stackexpiry scan --fail "$project"
workflows:
  stackexpiry:
    jobs:
      - stackexpiry
```

**Bitbucket Pipelines** (`bitbucket-pipelines.yml`):

```yaml
image: debian:bookworm-slim

pipelines:
  default:
    - step:
        name: Check runtime support deadlines
        script:
          - apt-get update && apt-get install -y --no-install-recommends ca-certificates curl
          - |
            set -eu
            version=1.6.0
            archive="stackexpiry_${version}_linux_amd64.tar.gz"
            release="https://github.com/FarukValjevac/stackexpiry/releases/download/v${version}"
            work=$(mktemp -d)
            trap 'rm -rf -- "$work"' EXIT
            cd "$work"
            curl -fsSLO "$release/$archive"
            curl -fsSLO "$release/checksums.txt"
            awk -v file="$archive" '$2 == file' checksums.txt | sha256sum --strict --check
            tar -xzf "$archive" stackexpiry
            ./stackexpiry scan --fail "$BITBUCKET_CLONE_DIR"
```

<!-- x-release-please-end -->

Add `--format sarif` to write a SARIF report.

Supported files:

| What | Files |
| --- | --- |
| Go | `go.mod` (`go` line as a minimum, `toolchain` line as exact), `go.work` (`go` line as a minimum, `toolchain` line as exact), `.go-version` of goenv (exact, with or without a leading `go`) |
| Node.js | `.nvmrc`, `.node-version` (exact; trailing `#` comments ignored), `package.json` `engines.node` (range: `>=18`, `^20.1`, `18.x \|\| 20.x`) and `volta.node` (exact) |
| Python | `.python-version` (including pyenv-virtualenv entries like `3.12.1/envs/myenv`), `runtime.txt`, `Pipfile` `[requires]` (exact), `pyproject.toml` `requires-python` or Poetry's `python` (range: `>=3.10,<4`, `^3.9`, `~=3.11`) |
| PHP | `composer.json` `require.php` (range: `>=8.1`, `^8.2`, `^8.2 \| ^7.4`) |
| Ruby | `.ruby-version` (exact, with or without the `ruby-` prefix), literal `ruby` directives in `Gemfile` (exact or range) |
| .NET | `global.json` `sdk.version` (exact) |
| Rust | `rust-toolchain.toml` and `rust-toolchain` (`channel`, exact; `stable`, `beta` and `nightly` leave the version unknown) |
| Terraform | `.terraform-version` (exact when pinned; selectors like `latest` and `min-required` leave the version unknown), `required_version` in the `terraform` block of `.tf` files (range: `>= 1.5`, `~> 1.5`) |
| Several | `.tool-versions` of asdf and mise, and the `[tools]` table of `mise.toml` (exact): Node.js, Python, Go, PHP, Ruby, .NET, Rust and Terraform; other tools are skipped |
| Docker base runtimes | `FROM` in `Dockerfile`, `Dockerfile.*`, and `*.Dockerfile`: official Node.js, Python, Go, Ruby, and PHP images, including `docker.io/library/`. Tags like `18-alpine` give an exact runtime version; unpinned tags, build arguments and digest-only references leave the version unknown |
| GitHub Actions | `runs-on` in `.github/workflows/*.yml`: GitHub-hosted labels such as `ubuntu-22.04`, also from a `matrix` in the same job, with GitHub's announced retirement date. `*-latest` labels and self-hosted runners are skipped. Also reads version inputs for `actions/setup-node`, `actions/setup-python`, and `actions/setup-go`, including values from the job matrix. |
| AI models | Model IDs of Anthropic, OpenAI and Google Gemini: a quoted string in code (`.py`, `.js`, `.ts`, `.go`, `.java`, `.json` and more) or a value in configuration (`.yaml`, `.toml`, `.ini`, `.env` files), with the vendor's retirement date and replacement. Amazon Bedrock IDs of these vendors, such as `us.anthropic.claude-sonnet-4-20250514-v1:0`, get Amazon's own end-of-life date. On Google Cloud Vertex AI (a Claude ID with `@`, such as `claude-3-haiku@20240307`, or a Claude or Gemini ID in a file that uses a Vertex AI client), they get Google Cloud's date. OpenAI IDs in a file that uses Azure OpenAI (a client such as `AzureOpenAI`, an `openai.azure.com` endpoint or an `azurerm_cognitive_deployment`) get Microsoft's date, also when the file uses OpenAI directly too; names only OpenAI uses, such as `gpt-3.5-turbo`, keep OpenAI's date. IDs inside longer strings and in Markdown are skipped; a model without an announced date shows `not announced` |

Folders with other people's code are skipped: `node_modules`, `vendor`, `.git`, virtualenvs and `testdata`. To leave out more, such as test fixtures,
add `--exclude` once per pattern. A pattern is matched against the path relative to the scanned folder, with `/` as
separator; `*` and `**` also match `/`, and a pattern that matches a folder leaves out everything under it. The rules
are the same as in pq-readiness.

Look up a product, or one release cycle of it, on [endoflife.date](https://endoflife.date):

```
$ stackexpiry lookup nodejs 18
Node.js  Released    End of life
18       2022-04-19  2025-04-30  ended
Source: https://endoflife.date/nodejs
```

Both commands take `--offline`. Answers are cached for 24 hours in your user cache folder. With `--offline`, stackexpiry uses only the
endoflife.date data built into it (refreshed every month) and says how old that data is. Without network, it falls back to the cache and
then to the built-in data by itself.

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md): setup takes one tool (Go), and there is no database, server or API key.
Pick an issue labelled [contributions welcome](https://github.com/FarukValjevac/stackexpiry/issues?q=is%3Aissue%20state%3Aopen%20label%3A%22contributions%20welcome%22),
or [good first issue](https://github.com/FarukValjevac/stackexpiry/issues?q=is%3Aissue%20state%3Aopen%20label%3A%22good%20first%20issue%22) for a first change.
Found a bug or a wrong date? [Open an issue](https://github.com/FarukValjevac/stackexpiry/issues/new/choose) and
pick a form. Security problems are reported privately, as [SECURITY.md](SECURITY.md) describes. CI runs every check on your pull request, and Dependabot keeps the Go modules and GitHub Actions
current with one grouped pull request a month. Working with a coding agent? Give it the
[agent skills](https://github.com/FarukValjevac/agent-skills) this project is built with; the guide explains which.

## Related

- [pq-readiness](https://github.com/FarukValjevac/pq-readiness): post-quantum readiness checks for domains and
  code, where the "fine today, must change soon" idea started. The post-quantum migration brings many deadlines of
  this kind, such as Chrome's distrust of P-256 certificate authority keys on 15 March 2027. Background:
  [An AI found a crack in post-quantum crypto: what developers should do now](https://www.faruk-valjevac.at/blog/ai-found-a-crack-in-post-quantum-crypto/).

## License

[MIT](LICENSE) © Faruk Valjevac
