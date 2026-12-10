#!/usr/bin/env bash
# Prints a link that opens the pull request to microsoft/winget-pkgs for one release, with winget's template filled
# in: the maintainer only clicks "Create pull request" (the release token cannot open it there). Only checklist items
# that are true are ticked; validating and installing with winget on Windows stays with Microsoft's bot.
# With --create, it opens the pull request instead, with GH_TOKEN, which must be allowed to open pull requests in
# microsoft/winget-pkgs (the winget-queue workflow does this).
# Usage: .github/winget-pr-link.sh 0.4.0 [--create]
set -euo pipefail
version=$1
id=FarukValjevac.stackexpiry
branch=stackexpiry-$version
tick() { if "$@" >/dev/null 2>&1; then echo x; else echo " "; fi; }

# A package that is not in winget yet is a new package; after that every version is an update.
if gh api "repos/microsoft/winget-pkgs/contents/manifests/f/FarukValjevac/stackexpiry" >/dev/null 2>&1; then
  title="Update: $id to $version"
  kind="New version"
else
  title="New package: $id version $version"
  kind="New package"
fi
schema=$(gh api "repos/FarukValjevac/winget-pkgs/contents/manifests/f/FarukValjevac/stackexpiry/$version/$id.yaml?ref=$branch" \
  -q .content | base64 -d | sed -n 's/^ManifestVersion: //p')
others=$(gh api -X GET search/issues -f q="repo:microsoft/winget-pkgs is:pr is:open $id $version in:title" -q .total_count)

body="## 📖 Description

$kind: $id $version, a command-line tool that lists what in a project loses support, with the date and its source. \
Portable zip for x64 and arm64 from the GitHub release: https://github.com/FarukValjevac/stackexpiry/releases/tag/v$version

## ✅ Checklist

- [x] Signed the [Contributor License Agreement](https://cla.opensource.microsoft.com)
- [ ] Linked to an issue (if applicable)

## 📦 Manifest Checklist

- [$(tick test "$others" = 0)] Checked that there aren't other open [pull requests](https://github.com/microsoft/winget-pkgs/pulls) for the same manifest update/change
- [x] This PR only modifies one (1) manifest
- [ ] Validated manifest locally with \`winget validate --manifest <path>\` ([validation guide](https://github.com/microsoft/winget-pkgs/blob/master/doc/ValidationFailureGuide.md))
- [ ] Tested manifest locally with \`winget install --manifest <path>\`
- [$(tick test "$schema" = 1.28.0)] Manifest conforms to the [1.28 schema](https://github.com/microsoft/winget-pkgs/tree/master/doc/manifest/schema/1.28.0)"

if [ "${2:-}" = --create ]; then
  gh pr create --repo microsoft/winget-pkgs --base master --head "FarukValjevac:$branch" --title "$title" --body "$body"
  exit
fi
enc() { jq -rn --arg s "$1" '$s|@uri'; }
echo "https://github.com/microsoft/winget-pkgs/compare/master...FarukValjevac:winget-pkgs:$branch?quick_pull=1&title=$(enc "$title")&body=$(enc "$body")"
