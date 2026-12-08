# Interfaces between pq-readiness and stackexpiry

[pq-readiness](https://github.com/FarukValjevac/pq-readiness) checks what is affected;
[stackexpiry](https://github.com/FarukValjevac/stackexpiry) shows by when. They are separate repositories that read
each other's files and output. This page lists everything one repository relies on in the other, and how to change
it without breaking the other side. It is the same, word for word, in both repositories (`docs/INTERFACES.md`):
change both copies in the same day.

## The interfaces

| | Interface | Owner → reader |
| --- | --- | --- |
| C1 | `src/pq_readiness/deadlines.yaml` and `deadlines.schema.json` next to it: path, top-level shape, field names and meaning, ids, `schema_version` | pq-readiness → stackexpiry |
| C2 | pq-readiness release tags `vX.Y.Z`: stackexpiry imports `deadlines.yaml` from the latest release tag, never from `main` | pq-readiness → stackexpiry |
| C3 | The README sentence that links the two tools, the same in both READMEs | both |
| C4 | JSON output for the joint report: pq-readiness `domain --json` and `repo --json`, stackexpiry `scan --format json` | each → `stackexpiry report` |
| C5 | `FarukValjevac/homebrew-tap`: stackexpiry writes only `Casks/stackexpiry.rb`, pq-readiness only `Formula/pq-readiness.rb`; whoever changes the tap's README tells the other side first | both |
| C6 | The "Deadlines" section of CONTRIBUTING.md, the same words in both repositories | both |
| C7 | `action.yml` inputs: inputs that mean the same thing have the same name in both actions | each |

Not an interface: anything else in a repository (CI, issue forms, settings, AGENTS.md, code that changes none of the
above). New `deadlines.yaml` entries with the existing fields are not a change to C1 either.

## C1: `deadlines.yaml`

```yaml
schema_version: 1
deadlines:
  - id: chrome-p256-ca           # kebab-case, never renamed or reused
    title: ...
    date: 2027-03-15             # YYYY-MM-DD
    status: announced            # how certain the date is: final | announced | draft
    kind: distrust               # what happens on the date: distrust | deprecation | disallowed
    applies_to: [...]            # what the deadline covers; stackexpiry only displays it
    fix: ...
    source: https://...          # primary source, https only
    last_verified: 2026-12-07    # when someone last checked the source
```

- `schema_version` is an integer and goes up only for a breaking change: renaming or removing a field, changing a
  field's meaning, or renaming, reusing or removing an `id`.
- New optional fields need no new version: stackexpiry ignores fields it does not know.
- stackexpiry refuses a `schema_version` it does not know and keeps its last good copy. It skips tags released
  before `schema_version` existed (v1.2.0 and older).
- pq-readiness checks the file against `deadlines.schema.json` in CI.

## C4: JSON for the joint report

```json
{
  "schema_version": 1,
  "tool": "pq-readiness",
  "version": "1.3.0",
  "generated": "2026-12-07T13:00:00Z",
  "items": [
    {
      "system": "example.com:443",
      "repository": null,
      "check": "tls-key-exchange",
      "verdict": "not-ready",
      "severity": "high",
      "algorithm": "x25519",
      "component": "TLSv1.3",
      "location": null,
      "deadline_ids": [],
      "fix": "...",
      "status": "needs-action"
    }
  ]
}
```

- `system`: host:port for a domain, the path as given for a repository.
- `repository`: the repository an item belongs to, so that the joint report lists it once. It is the git remote
  `origin` in lowercase as `host/owner/repo`, without scheme, user info, credentials, port, trailing `.git` or `/`;
  `git@host:owner/repo` becomes `host/owner/repo`. It is read from `.git/config` of the git root that contains a
  scanned folder, or from the clone URL of a repository given as a URL. `null` for domains and when there is no
  `origin` remote (another remote is not used). Both tools write lowercase, so readers compare it as is;
  `stackexpiry report` groups items by `repository`, and by `system` when it is `null`.
- `check`: a rule id, or `tls-key-exchange`, `certificate-chain`, `library`, `runtime`, `key-file`.
- `verdict`: `ready`, `partly-ready`, `needs-action`, `not-ready`, `error`; `null` for repository items.
- `severity`: `high`, `medium`, `low`. `status`: `needs-action` or `ok`.
- `component`: what the item is about (a TLS version, a certificate subject, "name version" of a library or
  runtime, the kind of key file). `location`: `{file, line}`, `line` `null` when there is none; `null` for domains.
- `deadline_ids` refer to C1 ids; readers look up date, status and source there, so they are not repeated.
- Every field is always present, `null` when empty. Values are lowercase kebab-case. `generated` is RFC 3339 in UTC.
- Versioning works as in C1. stackexpiry's `scan --format json` uses the same top level with its own `tool`.

## Changing an interface

1. Before opening the pull request, tell the other repository what changes, why, and whether it breaks readers,
   with the issue link. Between the two Claude sessions this is a message in the form
   `[C1] PQ US-14 #<issue>: what changes, does it break you (yes/no), what you need to do`.
2. Merge only after the other side has answered "ok" (meaning "this does not break me") or the maintainer has
   decided. Never merge a breaking change that the other side has not acknowledged.
3. After a release that changes C1 or C4, send the tag and the `schema_version`.
4. Each side changes only its own repository and asks the other side for changes there.
5. Story numbers across the two repositories always carry their prefix: "PQ US-14", "SE US-07".

Decisions about interfaces are the maintainer's and are recorded in `docs/DECISIONS.md` of the repository that owns
the interface.
