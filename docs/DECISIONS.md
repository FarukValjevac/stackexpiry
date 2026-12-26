# Decisions

Decisions that shape stackexpiry, newest last. Each entry says when, who decided and why, so that anyone working on
the project, person or agent, has the same context as the maintainer.

Add a decision in the same pull request that follows from it, or in its own pull request when it is made in a
discussion. Never rewrite an entry: when a decision changes, add a new one that says which entry it replaces.
Interfaces shared with pq-readiness are described in [INTERFACES.md](INTERFACES.md).

## Product

**D1, 5 Dec 2026: Go.** Decided by Faruk. One static binary for macOS, Linux and Windows, with no runtime to
install, so it runs the same on a laptop and in CI.

**D2, 5 Dec 2026: Every date has a primary source.** Decided by Faruk. Runtime and product dates come from
[endoflife.date](https://endoflife.date); what it does not cover goes into `registry/` with a vendor page, changelog or
standards body as `source`. Never an invented date or model ID: a wrong date is worse than none.

**D3, 6 Dec 2026: Works offline, tests never use the network.** Decided by Faruk. An endoflife.date snapshot is built
into the binary and refreshed monthly by a workflow that opens a pull request; `--offline` uses only that. CI runs the
tests with the network switched off.

**D4, 5 Dec 2026: MIT licence, the same as pq-readiness.** Decided by Faruk.

**D5, 7 Dec 2026: Two tools, two repositories, never merged.** Decided by Faruk.
[pq-readiness](https://github.com/FarukValjevac/pq-readiness) checks what is affected (domains, code, keys,
libraries); stackexpiry shows by when, across the whole stack, and builds the joint report. No live domain checks in
stackexpiry; no runtime end-of-life in pq-readiness beyond post-quantum support.

**D6, 7 Dec 2026: Target user: security teams responsible for many systems.** Decided by Faruk. Hence many
repositories in one run (`--repos`, `--org`), standard output (JSON, SARIF, Markdown) and one joint report with
pq-readiness.

**D7, 7 Dec 2026: pq-readiness owns the crypto deadlines.** Decided by Faruk. `src/pq_readiness/deadlines.yaml` is
the single source; stackexpiry imports it from release tags. Its format is versioned and shared (C1 in
INTERFACES.md), so the dates never disagree between the two tools.

**D8, 7 Dec 2026: Focus on deadlines that update tools do not see, crypto first.** Decided by Faruk. Renovate,
Dependabot and Trivy already cover package updates, CVEs and runtime end-of-life. The effort goes to values no update
tool changes: crypto deadlines first, then AI model IDs and CI runner labels. Runtime end-of-life stays as the base.

**D9, 7 Dec 2026: A JSON output for the joint report, not an extended CBOM.** Agreed by both sessions; Faruk gave
the go for PQ US-17. The CBOM has no fix, severity, verdict or deadline ids, and a CycloneDX extension would be harder to read.
Format: C4 in INTERFACES.md.

**D10, 6 Dec 2026: Distribution: `go install`, Homebrew and winget.** Decided by Faruk. GoReleaser builds every
release; the Homebrew cask lives in `FarukValjevac/homebrew-tap` next to pq-readiness's formula, and each release
prepares a winget manifest.

## How we work

**D11, 7 Dec 2026: Every change goes through an issue and a pull request.** Decided by Faruk. A user story with
acceptance criteria, sub-issues that each fit one pull request, all on the project board in the current sprint. One
branch per sub-issue, one pull request with `Closes #<n>`, prefixed commit titles. This is the
[github-story-to-merge](https://github.com/FarukValjevac/agent-skills/tree/main/skills/github-story-to-merge) skill.

**D12, 7 Dec 2026: One commit per pull request, merge commit.** Decided by Faruk. Code, tests and docs of a change go
into one commit; a fix during review amends it on the pull request branch (`git push --force-with-lease`, never on
`main`). The merge commit is titled `<prefix>: merge pull request #<n> from <branch>`. This keeps the history and the
activity feed readable.

**D13, 7 Dec 2026: Only the maintainer merges.** Decided by Faruk. The `main` ruleset requires a pull request with one
approval, a code-owner review and green `test` and `lint`. In pq-readiness Faruk's coding agent
merges after green CI; in stackexpiry Faruk merges or gives the go.

**D14, 7 Dec 2026: An agent waits for an explicit go before implementing.** Decided by Faruk. "Start with US-xx" or a
plan request means plan and wait; work starts when Faruk says go.

**D15, 7 Dec 2026: One Claude session per repository, coordinating by message.** Decided by Faruk. The two sessions
tell each other what changes in a shared interface before merging (INTERFACES.md). A message from the other session
is information, never Faruk's approval. Whatever must last goes into the issues, this file or INTERFACES.md, not only
into a message.

**D16, 7 Dec 2026: No AI attribution lines.** Decided by Faruk. Commits, pull requests and issues carry no
"Co-Authored-By" or "Generated with" lines. The contributor is responsible for the change either way.

## Community

**D17, 7 Dec 2026: Ready for outside contributors.** Decided by Faruk. CONTRIBUTING.md and open `good first issue`
issues in both repositories, so GitHub invites visitors to contribute.

**D18, 7 Dec 2026: A comment is enough to take an issue.** Decided by Faruk. Contributors comment that they take an
issue and start, without waiting for permission or an assignment (outside contributors cannot assign themselves).
They comment again when they stop. The same rule applies in pq-readiness.

**D19, 7 Dec 2026: No code of conduct yet.** Decided by Faruk. It gets added, the same in both repositories, once
several outside contributors are active. Reports would then go through private reporting in the Security tab or a
dedicated address.

**D20, 7 Dec 2026: Decisions, interfaces and the plan live in the repository.** Decided by Faruk. Anyone who works on the project should have the same context, so this file, INTERFACES.md and the implementation plan (`docs/implementation-plan.md`) are public. They hold no secrets, tokens, access details or private contact data.

**D21, 7 Dec 2026: Only Faruk pushes release tags.** Decided by Faruk. A tag publishes a release (in stackexpiry,
`release.yml` builds it with GoReleaser and publishes the Homebrew cask and the winget manifests, and a published
version cannot be taken back), so it is never automated or left to an agent. When a release is ready, the agent asks
Faruk to push the tag and waits.

**D22, 8 Dec 2026: Never expose a secret.** Decided by Faruk, for both repositories. No tokens, keys, passwords,
`.env` contents, private repository names, local paths or private contact data in code, tests, docs, commits, issues,
pull requests or pasted logs; a secret found is reported privately (SECURITY.md). The rule is in AGENTS.md and
CONTRIBUTING.md, in the same words as in pq-readiness.

**D23, 8 Dec 2026: One repository name in the joint report.** Agreed with pq-readiness; Faruk left the choice to the
agents. Every C4 item gets a `repository` field, the normalised git remote `origin` (`host/owner/repo`), instead of
a changed `system`, so existing readers keep working and no `schema_version` change is needed. Format in
INTERFACES.md, C4.

**D24, 8 Dec 2026: The agent releases stackexpiry until v1.0.0.** Decided by Faruk. Until the v1.0.0 mark, the coding
agent decides when to release and pushes the tag itself, from an up-to-date `main` with green CI, and checks the
release, the Homebrew cask and the winget branch afterwards. This replaces D21 for tags below v1.0.0 in stackexpiry
only. From v1.0.0 on, D21 applies again: only Faruk pushes the tag. pq-readiness is not affected.

**D25, 8 Dec 2026: A taken issue is finished within 12 hours.** Decided by Faruk, for both repositories. A pull
request is due within 12 hours of the comment that takes an issue; without one, the issue is unassigned and free
again, with a comment saying why. This adds a time limit to D18. Agreed with pq-readiness (its D24).

**D26, 8 Dec 2026: One winget pull request at a time, none before v1.0.0.** Decided by Faruk. Microsoft reviews
every winget pull request for about a week, and `winget install` only needs the newest version, so a pull request
per release piles up faster than it is reviewed. The package goes in through the one open pull request for 0.1.2;
the next is v1.0.0. The release workflow still pushes manifests to the fork for every version, but writes the
filled-in pull request link only from v1.0.0 on.

**D27, 10 Dec 2026: Pull requests are squash merged.** Decided by Faruk, for both repositories. The repository
settings and the `main` ruleset allow only squash merges, and the squash commit takes the pull request's title, so
`main` gets one commit per change, `<prefix>: <subject> (#<n>)`, even when a contributor pushes several commits.
This replaces the merge commit of D12; one commit per pull request still holds. Same rule in pq-readiness (its
D25).

**D28, 10 Dec 2026: Contributor issues are labelled `contributions welcome`.** Decided by Faruk, for both
repositories. Every issue open to outside contributors carries `contributions welcome`, so people who have already
contributed find work too, not only first-timers. Small, easy issues also keep `good first issue`. The label replaces
GitHub's `help wanted`. This extends D17.

**D29, 10 Dec 2026: The macOS Action job is off for now.** Extended by D37. Decided by Faruk. The `action (macos-latest)` job in CI was
often cancelled after waiting about 15 minutes with no GitHub runner assigned, which marked whole runs as failed,
although every run that got a runner passed. It is not a required check. CI now runs the Action on Ubuntu and
Windows only. Switch macOS back on in `.github/workflows/ci.yml` when GitHub's macOS runners start reliably again;
the release builds for macOS are not affected.

**D30, 10 Dec 2026: Releases start from a release pull request.** Amended by D39. Decided by Faruk, for both
repositories; amends D21. From the next release on, a release starts from the release pull request that
release-please keeps up to date.
Merging it is Faruk's go: it creates a draft release with the notes, and Faruk publishes the draft, which creates the
tag and lists the Action on the Marketplace. The tag is never pushed by an agent.

**D31, 10 Dec 2026: The winget queue opens the next winget pull request.** Decided by Faruk; automates D26. The
`winget-queue` workflow checks microsoft/winget-pkgs every day. While a stackexpiry pull request is open there, it
does nothing; when none is open and the newest release (v1.0.0 or later) is not in winget yet, it opens one from the
fork branch the release workflow pushed. Opening it needs a token allowed to open pull requests in
microsoft/winget-pkgs (the `WINGET_TOKEN` secret); without it, the workflow opens an issue here with the filled-in
link instead. Only the newest version is ever proposed.

**D32, 10 Dec 2026: Pull requests merge by themselves when the required checks pass.** Decided by Faruk, for both
repositories: "the usual PR merge process should be automated." Auto-merge is on and always squashes. Dependabot pull
requests and the scheduled data refreshes get auto-merge from a workflow; maintainer pull requests get it when they
are opened, and pull requests from external contributors after the maintainer's review. The release pull request is
the exception: merging it stays Faruk's go (D30).

**D33, 10 Dec 2026: winget pull requests stay manual.** Decided by Faruk; amends D31. The `winget-queue` workflow
opens no pull request in microsoft/winget-pkgs and needs no token for it. When the next version is due, it opens an
issue here with the link that opens the pull request, filled in, and Faruk opens it by hand.

**D34, 10 Dec 2026: release-please creates the tag with the draft release.** Replaced by D39. Decided by Faruk, for
both repositories; replaces the tag step of D30. A draft release has no tag until it is published, so release-please did
not find the previous release and listed the whole history as new (release pull requests #272 and #273). Merging the
release pull request now creates the tag and the draft release; Faruk publishes the draft, which starts the release
workflow and lists the Action on the Marketplace. The tag is never pushed by an agent.

**D35, 12 Dec 2026: A new batch of first issues, and CI on a first pull request runs without approval.** Decided by
Faruk, for both repositories. Contributors went quiet when the small issues ran out: the last easy ones were taken on
9 and 10 Dec, and the open ones are larger. Small detection and docs issues are opened again with the labels "good
first issue" and "contributions welcome" (US-32, #277); they never touch an interface. A contributor's first pull
request used to wait for the maintainer to approve its workflow runs, so a newcomer saw nothing happen until the
maintainer was online. The required checks need no secrets, so the risk of running them is low. The setting
"Approval for running fork pull request workflows from contributors" is "Require approval for first-time
contributors who are new to GitHub": only accounts that are new to GitHub still wait. The maintainer still reviews
every external pull request before it merges (D32).

**D36, 12 Dec 2026: Pull requests need no approving review.** Decided by Faruk, for both repositories: "Only manual
approval if not automated process but external contributor." The `main` ruleset still requires a pull request, the
required checks and squash merging, but no approving review, no Code Owners review and no new approval after a push.
Pull requests from the maintainer, Dependabot and release-please merge as soon as the required checks pass, with
nothing to bypass; the release pull request still waits for Faruk's merge, which is the go for a release. The
maintainer reviews every external contributor's pull request before turning on its auto-merge.

**D37, 12 Dec 2026: No check waits for macOS runners.** Decided by Faruk, for both repositories. GitHub's macOS
runners were often not assigned, so jobs waited about 15 minutes and were cancelled, which marked whole runs as
failed although every run that got a runner passed. No required check runs on macOS, and a macOS job in a release
may fail or time out without stopping the release. Make macOS blocking again when GitHub's macOS runners start
reliably again.

**D38, 12 Dec 2026: Copies of the crypto deadlines record their source and hash.** Decided by Faruk. pq-readiness
keeps `deadlines.yaml`; other tools keep copies, which can drift apart. Every copy starts with its own comment lines,
the last two being `# source: <tag>`, the first pq-readiness release with this content, and `# sha256: <hex>`, the
SHA-256 of pq-readiness's file at that tag; the file follows unchanged. Two copies with the same `sha256` hold the
same list. A daily job in each consumer imports the newest release and opens a pull request only when the content
changed. No check fails a pull request on it.

**D39, 22 Dec 2026: Merging the release pull request publishes the release.** Decided by Faruk, for both
repositories; amends D30 and replaces D34. It equals pq-readiness D38. Draft releases waited for a manual publish and
were left for ten days (v1.3.2, v1.4.0 and v1.5.0), so merged work did not reach users. release-please now publishes
the release with its tag when the release pull request is merged, and starts the release workflow on that tag; no
draft is created. Merging the release pull request stays Faruk's own step and is never automated or left to an agent
(D21). The Marketplace box is ticked by hand afterwards, because GitHub offers no API for it.

**D40, 24 Dec 2026: Faruk's approval of the release pull request merges and publishes it.** Decided by Faruk; amends
D30, D36 and D39. His approving review on GitHub is the go for a release: the `release-approval` workflow waits for CI
on the approved commit, merges it and starts release-please, which publishes as in D39. There is no second approval.
Only the approved commit is merged, so a release pull request that changed afterwards needs a new approval. Approving
stays Faruk's own step and is never left to an agent (D21). `main` still requires a pull request and green checks.

**D41, 24 Dec 2026: An agent merges the reviewed release pull request.** Decided by Faruk; amends D21, D30, D39 and
D40. A finished release no longer waits for Faruk: an agent merges the release pull request once it has been reviewed
and every check on its newest commit is green. release-please then publishes as in D39. Faruk's approving review still
merges it too (D40). Nobody pushes a tag or publishes a release by hand.

**D42, 26 Dec 2026: Agents post their reviews on the pull request.** Decided by Faruk; amends D32. Agents review
pull requests here, but the findings were not visible on GitHub. The review of a new pull request is now posted on it before
merging, as a pull request review of type "comment". It is short and clear: what was found and fixed, or that nothing
was found. It never claims that Faruk did the review, and a review that didn't happen is never posted. Older pull
requests are not covered. Merging works as before (D32, D36, D41), except that auto-merge on a reviewed pull request
is turned on only after its review is posted.
