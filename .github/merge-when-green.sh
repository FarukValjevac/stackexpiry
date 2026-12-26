#!/usr/bin/env bash
# Usage: merge-when-green.sh <branch>, run on that branch's pushed commit, with its pull request open.
# Starts CI on the branch, waits for the whole run and squash-merges the pull request only if every job passed. A
# failed, cancelled or missing run merges nothing, and neither does a commit pushed in the meantime.
set -euo pipefail

branch=$1
sha=$(git rev-parse HEAD)

# A pull request opened with the built-in token runs no checks by itself, but a workflow_dispatch does, so this CI run
# is the only one to wait for. Its checks do not count for the pull request; ci.yml reports them as commit statuses.
gh workflow run ci.yml --ref "$branch"
run=""
for _ in $(seq 30); do
  run=$(gh run list --workflow ci.yml --event workflow_dispatch --commit "$sha" --limit 1 --json databaseId --jq '.[].databaseId')
  [ -z "$run" ] || break
  sleep 10
done
[ -n "$run" ] || { echo "::error::No CI run for $sha, so $branch was not merged."; exit 1; }
gh run watch "$run" --exit-status --interval 30
# GitHub does not delete the branch by itself after a merge with the built-in token. --repo keeps gh from switching
# branches in the local clone.
gh pr merge "$branch" --repo "$GITHUB_REPOSITORY" --squash --delete-branch --match-head-commit "$sha"
