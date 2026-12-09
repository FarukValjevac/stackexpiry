# Implementation plan

What comes next for stackexpiry, story by story. Why things are as they are is in [DECISIONS.md](DECISIONS.md); what
stackexpiry and pq-readiness rely on in each other is in [INTERFACES.md](INTERFACES.md). Finished work is in the
[closed user stories](https://github.com/FarukValjevac/stackexpiry/issues?q=is%3Aissue%20state%3Aclosed%20label%3A%22User%20Story%22)
and the release notes, not here.

## The picture

Two tools, one question: **what is affected, and by when?**

| | pq-readiness | stackexpiry |
| --- | --- | --- |
| Question | What is affected? | By when must it change? |
| Looks at | Domains (TLS key exchange, certificates) and the cryptography in code | Projects and configuration: runtimes, CI, AI models, crypto settings |
| Result | Inventory: what is vulnerable and why | Timeline: each deadline with date, source and fix |

They stay separate repositories (D5) and share one deadline format (D7, C1), so a date is maintained in one place.
The target user is a security team responsible for many systems (D6). The effort goes to deadlines that update tools
do not see, crypto first (D8).

Story numbers carry a prefix across the two repositories: "SE US-16" here, "PQ US-17" in pq-readiness.

## What counts as expiring

| Area | Examples | Data source |
| --- | --- | --- |
| Runtimes and frameworks | Node.js 20, Python 3.10, Django, Spring Boot | endoflife.date |
| Operating systems and container images | `FROM ubuntu:20.04`, `node:18-alpine` | endoflife.date |
| CI | runner labels such as `ubuntu-20.04`, actions that run on a retired Node.js | `registry/` |
| Cloud and infrastructure as code | Lambda runtimes, database engines, Kubernetes versions in Terraform | endoflife.date and `registry/` |
| AI models | model IDs in code and configuration, including cloud provider variants | endoflife.date and `registry/` |
| Crypto and certificates | Chrome's P-256 CA distrust, NIST IR 8547 | pq-readiness `deadlines.yaml` (D7) |
| Third-party APIs | API versions with an announced end date | `registry/` |

## Principles

1. **Reuse data, don't copy it.** What fits endoflife.date is contributed there; `registry/` holds only what it does
   not cover.
2. **Parse real files.** Read version files, manifests, Dockerfiles, Terraform and workflow YAML with real parsers.
   Every finding has a confidence level and the source of its date.
3. **A timeline, not a list.** Deadlines in date order, each with the fix.
4. **It follows up.** In CI, a check that fails before a deadline, not after.
5. **Easy contributions.** A new deadline is one small data file with date, status, source and fix, no code.

## Related tools

| Tool | What it covers |
| --- | --- |
| [endoflife.date](https://endoflife.date) | Curated end-of-life data for hundreds of products; stackexpiry's main data source |
| [xeol](https://github.com/xeol-io/xeol) | End-of-life scanner for container images, file systems and SBOMs |
| [norwegianblue](https://github.com/hugovk/norwegianblue) | Command line lookup of endoflife.date |
| Trivy, Renovate, Dependabot | CVEs, package updates and migrations; stackexpiry does not repeat them (D8) |

Several small tools find retired AI model IDs or runtime end-of-life on their own. stackexpiry puts these deadlines,
and the crypto deadlines, on one timeline with a source for every date.

## Minimum complete product (v1.0)

The two tools are complete for v1.0 when a security team can run both on a schedule and get one timeline with date,
source and fix for every finding. Everything else stays under "Later".

Together:

- An example workflow runs both tools on a schedule and builds the joint report. One copy, in stackexpiry's README;
  pq-readiness's README links to it (done).
- A repository has the same name in both tools (C4), settled through the INTERFACES process (done).
- The same `--exclude` and the same Action input names (C7) (done).
- Crypto deadlines checked every month, and reports show when each was last verified (PQ US-18) (done).

stackexpiry:

- Runtimes and CI runner images (done).
- AI model IDs ([SE US-16](https://github.com/FarukValjevac/stackexpiry/issues/134)) (done).
- A fix line for every finding ([SE US-12](https://github.com/FarukValjevac/stackexpiry/issues/146)) (done).
- GitHub Action ([SE US-13](https://github.com/FarukValjevac/stackexpiry/issues/150)) (done; Marketplace listing with v1.0.0).
- `--exclude`, same as pq-readiness ([SE US-19](https://github.com/FarukValjevac/stackexpiry/issues/153)) (done).
- Tested on three real public repositories, false positives noted ([SE US-16](https://github.com/FarukValjevac/stackexpiry/issues/134)) (done).
- Homebrew and `go install` (done); winget after Microsoft's approval, one pull request at a time (D26).

pq-readiness:

- Domains, code, CBOM, SARIF, baseline and Action (done).
- JSON output and many domains in one run (`--json`, `--hosts-file`) (done, v1.4.0).
- PyPI (done, v1.4.0).
- Homebrew (PQ US-16) (done).
- `--exclude` ([#129](https://github.com/FarukValjevac/pq-readiness/issues/129)) (done, v1.6.0).
- Tested on three real public repositories, false positives noted (done).

After v1.0, under "Later": cloud runtimes, API sunsets, the public report, OpenSSF Scorecard and badge.

## Stories, in order

Each story lists its sub-issues on GitHub.

### [SE US-12](https://github.com/FarukValjevac/stackexpiry/issues/146) Every finding says what to do

- A fix line per finding: the registry `fix` (done), or for runtimes the oldest version still supported 12 months
  later (done).
- `not announced` instead of `no date yet` (done).

### [SE US-16](https://github.com/FarukValjevac/stackexpiry/issues/134) AI model and CI deadlines

- Retired runner images from `runs-on` (done).
- Deadline files for retired AI models from the vendors' deprecation pages, with the replacement as fix (done).
- Model IDs in code and configuration, with confidence levels, and the cloud providers' forms of the same models (done).
- Tested on three real public repositories, false positives noted (done).

### [SE US-13](https://github.com/FarukValjevac/stackexpiry/issues/150) GitHub Action

- `action.yml`: scan with `--lookahead` and `--fail`, upload SARIF, with the same input names as pq-readiness (C7)
  (done).

### [SE US-19](https://github.com/FarukValjevac/stackexpiry/issues/153) Leave folders out of a scan

- `scan --exclude GLOB`, with the same rules as pq-readiness's `--exclude` (done).

### [SE US-20](https://github.com/FarukValjevac/stackexpiry/issues/155) One workflow, one timeline for both tools

- The same repository name in both tools (C4), and when each crypto deadline was last verified (done).
- One example workflow for both tools in the README (done).
- The v1.0 check (done, 2026-12-08), then Faruk pushes the v1.0.0 tag (D21, D24).

### [SE US-15](https://github.com/FarukValjevac/stackexpiry/issues/128) More version files, open for first-time contributors

- Good first issues: Terraform `required_version`, `.go-version`, `volta.node`, `mise.toml` (done).

### [SE US-22](https://github.com/FarukValjevac/stackexpiry/issues/200) Two more version files, for first-time contributors

- `go.work`, its `toolchain` line (#212) and the `ruby` line of a `Gemfile`, each small enough to finish within 12
  hours (D25). Keep at least one `good first issue` open, so GitHub invites visitors to contribute (D17).

### Later

- Actions that run on a retired Node.js (`uses` in workflows); estimates where a vendor publishes a support
  policy.
- Cloud runtimes in Terraform and Kubernetes manifests; API version sunsets (RFC 8594); container images (low
  priority, Trivy covers end-of-life operating systems).
- A public report on popular repositories and domains.
- OpenSSF Scorecard: pinned actions, signed releases, fuzz tests; then the OpenSSF Best Practices badge.
- Missing products contributed upstream to endoflife.date.
- A code of conduct, the same in both repositories, once several outside contributors are active (D19).

## Risks

| Risk | Effect | Mitigation |
| --- | --- | --- |
| Two tools are harder to explain than one | Users get only half | One sentence in both READMEs, the joint report |
| The deadline format drifts between the repositories | Dates disagree | One source of truth (D7), a versioned format (C1), the same CONTRIBUTING section (C6) |
| Wrong or stale dates | Loss of trust | A primary source per entry, `last_verified`, CI checks |
| Announced dates move | Deadlines shift | `status` shown in the output; entries reviewed when the source changes |
| Organisation-wide scans need tokens | Security teams hesitate | Read-only token, documented scopes, offline mode for the analysis |
| One maintainer for two repositories | Slow progress | Small pull requests, `AGENTS.md` in both, good first issues |
