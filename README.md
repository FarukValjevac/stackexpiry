# stackexpiry

[![ci](https://github.com/FarukValjevac/stackexpiry/actions/workflows/ci.yml/badge.svg)](https://github.com/FarukValjevac/stackexpiry/actions/workflows/ci.yml)
[![OpenSSF Scorecard](https://api.scorecard.dev/projects/github.com/FarukValjevac/stackexpiry/badge)](https://scorecard.dev/viewer/?uri=github.com/FarukValjevac/stackexpiry)

**What in your project stops working, or stops being safe, in the next 12 months?**

stackexpiry will scan a project and list everything with a known end date, each with the date, the source of
that date and the fix:

- runtimes and frameworks (Node.js, Python, Django, Spring Boot …)
- container base images (`FROM ubuntu:20.04`, `node:18-alpine` …)
- CI (retired GitHub runners, actions on retired Node.js versions)
- cloud and infrastructure as code (Lambda runtimes, database engines, Kubernetes versions)
- AI model IDs in code and configuration, including cloud-hosted variants
- cryptography and certificates (for example Chrome's distrust of P-256 CA keys on 15 March 2027)
- third-party API versions with announced end dates

Dates come from [endoflife.date](https://endoflife.date) where it covers a product, and from a small, sourced
registry in this repository for everything else.

## Why stackexpiry

Dependabot and Renovate tell you that a newer version exists. [endoflife.date](https://endoflife.date) lists when
versions lose support, but does not read your project. None of them tells you which parts of your project stop being
supported, and when.

stackexpiry reads your project and lists each deadline with its date, the file and line, and the source of the date.
Today it covers Go, Node.js and Python versions. AI model IDs, CI runners, container images and cloud runtimes come
next.

## Status

Early. What works today: scanning a project for its Go, Node.js and Python versions, and looking up end-of-life dates from
endoflife.date. Container images, CI and AI models come next. This README describes only what works.

## How to use

Install it the way you install other tools:

| System | Command |
| --- | --- |
| macOS, Linux | `brew install --cask FarukValjevac/tap/stackexpiry` |
| Windows | `winget install FarukValjevac.stackexpiry` (waiting for Microsoft's [approval](https://github.com/microsoft/winget-pkgs/pull/498813); until then use `go install` or the `.zip` below) |
| Any, with Go 1.21 or newer | `go install github.com/FarukValjevac/stackexpiry/cmd/stackexpiry@latest` |

Each new release reaches Homebrew right away. winget takes longer, because Microsoft reviews every version before it
appears.

You can also download a binary for Linux, macOS or Windows from the
[latest release](https://github.com/FarukValjevac/stackexpiry/releases/latest), unpack it and put `stackexpiry` in a
folder on your `PATH`. `checksums.txt` on the release page lists the SHA-256 of every file.

With `go install`, the binary lands in `$(go env GOPATH)/bin`, usually `~/go/bin`. If your shell then says
`command not found`, add that folder to your `PATH` (for zsh: `echo 'export PATH="$HOME/go/bin:$PATH"' >> ~/.zshrc`,
then open a new terminal). To try it without installing, run `go run ./cmd/stackexpiry <command>` in a clone of this
repository.

Basic commands:

```bash
stackexpiry scan                     # scan the current folder
stackexpiry scan ~/my-project        # scan another folder
stackexpiry scan --offline .         # no network: use the end-of-life data built into stackexpiry
stackexpiry scan --lookahead 6m      # only what ends within 6 months (default 1y; all = everything)
stackexpiry scan --fail              # exit code 1 if something has ended or ends within the window
stackexpiry lookup nodejs            # every release cycle of a product, with its end of life
stackexpiry lookup python 3.11       # one release cycle
stackexpiry help                     # all commands and flags
stackexpiry --version                # the installed version
```

A scan looks like this:

```
$ stackexpiry scan
End of life  Status  Uses     Found               Where     Confidence
2026-02-10   ended   Go 1.24  go 1.24.0           go.mod:3  range
2026-08-19   ended   Go 1.25  toolchain go1.25.3  go.mod:5  exact

Sources:
  Go  https://endoflife.date/go

1 more version ends after 2027-12-06 or has no date yet; --lookahead all lists them.
```

Soonest end of life first. A scan lists what has ended or ends within the next year (`--lookahead` changes the
window) and counts the rest in the last line; `no date yet` means the vendor has not announced an end date. `range` means the file allows several versions and the row shows the lowest
(`go 1.24.0` in `go.mod` is a minimum); `exact` means the file pins one. A version that matches no release cycle is
listed as `unknown` with the reason.

In CI, `--fail` makes the job fail when something is due. For GitHub Actions, after installing stackexpiry:

```yaml
- run: stackexpiry scan --fail --lookahead 90d
```

Supported files:

| Runtime | Files |
| --- | --- |
| Go | `go.mod` (`go` line as a minimum, `toolchain` line as exact) |
| Node.js | `.nvmrc`, `.node-version` (exact), `package.json` `engines.node` (range: `>=18`, `^20.1`, `18.x \|\| 20.x`) |
| Python | `.python-version`, `runtime.txt` (exact), `pyproject.toml` `requires-python` or Poetry's `python` (range: `>=3.10,<4`, `^3.9`, `~=3.11`) |

Folders with other people's code are skipped: `node_modules`, `vendor`, `.git`, virtualenvs and `testdata`.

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
New here? Pick an issue labelled [good first issue](https://github.com/FarukValjevac/stackexpiry/issues?q=is%3Aissue%20state%3Aopen%20label%3A%22good%20first%20issue%22).
Found a bug or a wrong date? [Open an issue](https://github.com/FarukValjevac/stackexpiry/issues/new/choose) and
pick a form. Security problems are reported privately, as [SECURITY.md](SECURITY.md) describes. CI runs every check on your pull request, and Dependabot keeps the Go modules and GitHub Actions
current with one grouped pull request a month. Working with a coding agent? Give it the
[agent skills](https://github.com/FarukValjevac/agent-skills) this project is built with; the guide explains which.

## Related

- [pq-readiness](https://github.com/FarukValjevac/pq-readiness): post-quantum readiness checks for domains and
  code, where the "fine today, must change soon" idea started.

## License

[MIT](LICENSE) © Faruk Valjevac
