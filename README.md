# stackexpiry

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

Dependabot and Renovate tell you when a newer version of a package exists and open a pull request for it. They do
not tell you the date on which the version you run stops getting security fixes, or stops working at all.

Those dates sit in many places: [endoflife.date](https://endoflife.date) for runtimes and frameworks, vendor
deprecation pages for AI models, the GitHub changelog for runner images, cloud provider docs for Lambda runtimes,
browser root programs for certificate distrust, and API changelogs for version shutdowns. Many of them never show up
as an update, because there is no newer package to install. When a provider retires an AI model ID, the API starts
returning errors on that date, although the code that calls it has not changed. Teams find out when something
breaks, or by reading changelogs by hand.

Other tools cover parts of this. endoflife.date publishes the dates but does not read your project.
[xeol](https://github.com/xeol-io/xeol) finds end-of-life packages in container images, folders and SBOMs, from a
database it downloads, but it covers software only. Renovate and Dependabot update packages without saying when the
old version loses support. We know of no tool that reads a
project's code and configuration and lists every known deadline in one place.

stackexpiry reads the project and puts each deadline on one timeline, with the date, the file and line where the
version is declared, and a link to the source of the date, so you can check it yourself. It only reads files, needs
no account, and works offline.

Today it covers Go, Node.js and Python versions. AI model IDs, CI runners, container images and cloud runtimes come
next: that is where most of the deadlines no other tool reports are.

## Where the dates come from

- **[endoflife.date](https://endoflife.date)** for runtimes and frameworks. It is an open, community-maintained
  dataset of more than 400 products, each linked to the vendor's support policy. stackexpiry asks its API and
  caches each answer for 24 hours.
- **A copy of endoflife.date built into stackexpiry**, used with `--offline` and whenever the API cannot be reached.
  The output says how old that copy is. Maintainers refresh it with `go generate ./internal/eol`.
- **The [registry](registry/) in this repository** for deadlines endoflife.date does not cover, such as AI model
  retirements and GitHub runner images. Each entry is a YAML file with the date, a link to the vendor's own
  announcement and the date someone last checked it, and CI rejects entries without a source. The registry is new:
  it has no entries yet, and `scan` does not read it yet.

stackexpiry never estimates a date. When the vendor has not announced one, the row says `no date yet`.

For comparison, xeol builds its database from endoflife.date, package registries (npm, PyPI, Maven, NuGet, Cargo,
RubyGems), vendor lifecycle pages and browser release data, and serves it as a SQLite file from its own server.


Early. What works today: scanning a project for its Go, Node.js and Python versions, and looking up end-of-life dates from
endoflife.date. Container images, CI and AI models come next. This README describes only what works.

## How to use

Install with Go 1.21 or newer:

```bash
go install github.com/FarukValjevac/stackexpiry/cmd/stackexpiry@latest
```

The binary lands in `$(go env GOPATH)/bin`, usually `~/go/bin`. If your shell then says `command not found`, add
that folder to your `PATH` (for zsh: `echo 'export PATH="$HOME/go/bin:$PATH"' >> ~/.zshrc`, then open a new
terminal). To try it without installing, run `go run ./cmd/stackexpiry <command>` in a clone of this repository.

Basic commands:

```bash
stackexpiry scan                     # scan the current folder
stackexpiry scan ~/my-project        # scan another folder
stackexpiry scan --offline .         # no network: use the end-of-life data built into stackexpiry
stackexpiry lookup nodejs            # every release cycle of a product, with its end of life
stackexpiry lookup python 3.11       # one release cycle
stackexpiry help                     # all commands and flags
stackexpiry --version                # the installed version
```

A scan looks like this:

```
$ stackexpiry scan
End of life  Status  Uses     Found               Where           Confidence
2026-02-10   ended   Go 1.24  go 1.24.0           go.mod:3        range
2026-08-19   ended   Go 1.25  toolchain go1.25.3  go.mod:5        exact
no date yet          Go 1.27  go 1.27             tools/go.mod:3  range

Sources:
  Go  https://endoflife.date/go
```

Soonest end of life first. `range` means the file allows several versions and the row shows the lowest
(`go 1.24.0` in `go.mod` is a minimum); `exact` means the file pins one. A version that matches no release cycle is
listed as `unknown` with the reason.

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
endoflife.date data built into it and says how old that data is. Without network, it falls back to the cache and
then to the built-in data by itself.

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md): setup takes one tool (Go), and there is no database, server or API key.
New here? Pick an issue labelled [good first issue](https://github.com/FarukValjevac/stackexpiry/issues?q=is%3Aissue%20state%3Aopen%20label%3A%22good%20first%20issue%22).
Found a bug or a wrong date? [Open an issue](https://github.com/FarukValjevac/stackexpiry/issues/new/choose) and
pick a form. CI runs every check on your pull request. Working with a coding agent? Give it the
[agent skills](https://github.com/FarukValjevac/agent-skills) this project is built with; the guide explains which.

## Related

- [pq-readiness](https://github.com/FarukValjevac/pq-readiness): post-quantum readiness checks for domains and
  code, where the "fine today, must change soon" idea started.

## License

[MIT](LICENSE) © Faruk Valjevac
