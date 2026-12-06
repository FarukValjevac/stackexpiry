# Security policy

## Reporting a vulnerability

Report it privately: open the repository's **Security** tab and choose **Report a vulnerability**
([direct link](https://github.com/FarukValjevac/stackexpiry/security/advisories/new)). Please do not open a public
issue for it.

Include what you found, the stackexpiry version (`stackexpiry --version`), and the steps or the file that triggers
it. You will get a first answer within a week. Once a fix is released, the advisory is published with credit to you,
unless you prefer otherwise.

## What counts

stackexpiry reads files in the folder you scan, asks the endoflife.date API, and writes a cache in your user cache
folder. Problems in those areas count, for example:

- a scanned file that makes stackexpiry crash, hang or use unbounded memory;
- reading or writing files outside the scanned folder and its cache folder;
- a response from the network that makes it run code or write unexpected files;
- a vulnerable dependency that stackexpiry actually calls.

A wrong or missing date is not a vulnerability. Use the
[wrong date form](https://github.com/FarukValjevac/stackexpiry/issues/new?template=wrong-date.yml) for it.

## Supported versions

Fixes go into the latest release. Until 1.0, older releases get no separate fixes; update to the latest one.
