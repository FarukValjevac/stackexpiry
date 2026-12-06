# Registry

Deadlines that [endoflife.date](https://endoflife.date) does not cover: CI runners, AI model specifics, third-party
API versions, cloud services and cryptography deadlines.

One file per product: `registry/<area>/<product>.yaml`, for example `registry/ci/github-runners.yaml`.

To add or fix a deadline, edit or add a file here, in the GitHub web editor if you like, and open a pull request.
CI checks every file and names the file, field and reason for each problem. Locally:

```bash
go run ./cmd/stackexpiry registry check
```

The fields and the rules for sources are in [CONTRIBUTING.md](../CONTRIBUTING.md#deadlines).
