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

## Status

Early. The project skeleton, CI and test conventions are in place; scanning is not implemented yet. This README
describes only what works.

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md): setup takes one tool (Go), and there is no database, server or API key.

## Related

- [pq-readiness](https://github.com/FarukValjevac/pq-readiness): post-quantum readiness checks for domains and
  code, where the "fine today, must change soon" idea started.

## License

[MIT](LICENSE) © Faruk Valjevac
