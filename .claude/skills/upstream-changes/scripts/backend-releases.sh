#!/usr/bin/env bash
# List the entries of waroom-backend releases published after a given release (or time), oldest first.
#
# Usage: backend-releases.sh <since-tag | since ISO 8601 time>
#   BACKEND_REPO overrides the repository (default: topotal/waroom-backend).
#
# Output (TSV, one line per "- " entry of each release body):
#   tag  published_at  prs  type  title
#   prs   comma-separated PR numbers from "(#123)" (empty if none)
#   type  conventional-commit type of the entry (feat, fix, ci, ...; "-" if none)
#   title the entry without the leading "- " and the trailing "@author (#123)"
set -euo pipefail

repo=${BACKEND_REPO:-topotal/waroom-backend}
since=${1:?usage: backend-releases.sh <since-tag | since ISO 8601 time>}

if [[ $since =~ ^[0-9]{4}-[0-9]{2}-[0-9]{2} ]]; then
  since_at=$since
else
  since_at=$(gh api "repos/$repo/releases/tags/$since" -q .published_at)
fi
[[ $since_at =~ ^[0-9T:.Z+-]+$ ]] || { echo "unexpected time: $since_at" >&2; exit 1; }

printf 'tag\tpublished_at\tprs\ttype\ttitle\n'
gh api --paginate "repos/$repo/releases?per_page=100" -q '
  .[] | select(.draft | not) | select(.published_at > "'"$since_at"'")
  | .tag_name as $t | .published_at as $p
  | (.body // "" | split("\n")[] | sub("\r$"; "") | select(startswith("- "))) as $l
  | [ $t, $p,
      ([$l | scan("#([0-9]+)\\)") | .[0]] | join(",")),
      (($l | capture("^- (?<type>[a-z]+)(\\([^)]*\\))?!?:")? | .type) // "-"),
      ($l | sub("^- "; "") | sub(" *@[A-Za-z0-9-]+( \\(#[0-9]+\\))*$"; "") | sub(" *\\(#[0-9]+\\)$"; ""))
    ] | @tsv
' | sort -t$'\t' -k2,2 -s
