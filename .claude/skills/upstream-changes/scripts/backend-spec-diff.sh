#!/usr/bin/env bash
# Print the part of each backend PR's diff that touches the OpenAPI source (openapi/v0/).
# The source is split into components, so this is far shorter than diffing the published (bundled) spec,
# and it tells which PR made which spec change.
#
# Usage: backend-spec-diff.sh <PR>...
#   BACKEND_REPO overrides the repository (default: topotal/waroom-backend).
set -euo pipefail

repo=${BACKEND_REPO:-topotal/waroom-backend}
[ $# -gt 0 ] || { echo "usage: backend-spec-diff.sh <PR>..." >&2; exit 1; }

for pr in "$@"; do
  [[ $pr =~ ^[0-9]+$ ]] || { echo "not a PR number: $pr" >&2; exit 1; }
  echo "##### $repo#$pr"
  gh pr diff "$pr" -R "$repo" | awk '/^diff --git /{ keep = ($3 ~ /^a\/openapi\/v0\//) } keep'
done
