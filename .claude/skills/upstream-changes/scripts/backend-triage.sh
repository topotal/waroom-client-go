#!/usr/bin/env bash
# Collect everything the upstream-changes skill can decide mechanically about the waroom-backend releases
# published after <since-tag>: which PRs touch the public API, which backend issues they close, and which
# waroom-client-go issues they are linked to. PRs that close the same backend issue are grouped.
#
# Usage: backend-triage.sh <since-tag | since ISO 8601 time>
#   BACKEND_REPO overrides the backend repository (default: topotal/waroom-backend).
#   Must run inside the waroom-client-go repository (for `gh api repos/{owner}/{repo}/...`).
#
# Output (TSV, one line per group, oldest release first):
#   group     I<backend issue> or P<PR> when the PR closes no issue
#   tags      releases containing the group's entries
#   prs       backend PRs (comma-separated)
#   types     conventional-commit types of the entries
#   files     changed files over the group's PRs (0 = an empty duplicate PR)
#   api       yes if a PR touches openapi/v0/ or app/controllers/api/v0/
#   spec      yes if a PR touches openapi/v0/
#   issues    backend issues closed by the PRs
#   open      open client-go issues linked to the group, as #<n>(<rules>); rules: pr = backend PR body,
#             issue = backend issue body/comments, back = client-go issue body, marker = api-change marker
#   closed    closed client-go issues linked to the group, as #<n>(<state_reason>)
#   downstream waroomctl / terraform-provider-waroom issues or PRs linked from the backend PRs or issues
#   title     title of the first entry (backend text: never copy it to GitHub)
set -euo pipefail

repo=${BACKEND_REPO:-topotal/waroom-backend}
owner=${repo%/*}
name=${repo#*/}
since=${1:?usage: backend-triage.sh <since-tag | since ISO 8601 time>}
here=$(cd "$(dirname "$0")" && pwd)

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

# 1. release entries: tag published_at prs type title
"$here/backend-releases.sh" "$since" | tail -n +2 > "$tmp/entries"

# 2. backend PRs, 20 per GraphQL query: pr nfiles api spec closes pr_refs issue_refs downstream_refs
cut -f3 "$tmp/entries" | tr ',' '\n' | grep -E '^[0-9]+$' | sort -un > "$tmp/prs" || true
: > "$tmp/prinfo"
cg='waroom-client-go(?:/issues/|#)([0-9]+)'
dn='(waroomctl|terraform-provider-waroom)(?:/(?:issues|pull)/|#)([0-9]+)'
split -l 20 "$tmp/prs" "$tmp/batch."
for b in "$tmp"/batch.*; do
  [ -s "$b" ] || continue
  fields=""
  while read -r n; do
    fields+=" p$n: pullRequest(number: $n) { number body files(first: 100) { totalCount nodes { path } }
      closingIssuesReferences(first: 10) { nodes { number body comments(first: 100) { nodes { body } } } } }"
  done < "$b"
  gh api graphql -f query="query { repository(owner: \"$owner\", name: \"$name\") { $fields } }" --jq '
    .data.repository | to_entries[] | .value | select(. != null)
    | [ .number,
        .files.totalCount,
        (if any(.files.nodes[].path; test("^(openapi/v0/|app/controllers/api/v0/)")) then "yes" else "no" end),
        (if any(.files.nodes[].path; startswith("openapi/v0/")) then "yes" else "no" end),
        ([.closingIssuesReferences.nodes[].number] | map(tostring) | join(",")),
        ([(.body // "") | scan("'"$cg"'") | .[0]] | unique | join(",")),
        ([.closingIssuesReferences.nodes[] | ((.body // "") + " " + ([.comments.nodes[].body] | join(" "))) | scan("'"$cg"'") | .[0]] | unique | join(",")),
        ([(.body // ""), (.closingIssuesReferences.nodes[] | (.body // ""), .comments.nodes[].body)]
         | map(scan("'"$dn"'") | "\(.[0])#\(.[1])") | unique | join(","))
      ] | @tsv' >> "$tmp/prinfo"
done

# 3. trusted client-go issues: number state state_reason backend_refs marker_prs
gh api --paginate 'repos/{owner}/{repo}/issues?state=all&per_page=100' --jq '
  .[] | select(.pull_request | not)
  | select(.author_association == "OWNER" or .author_association == "MEMBER" or .author_association == "COLLABORATOR")
  | [ .number, .state, (.state_reason // "-"),
      ([(.body // "") | scan("waroom-backend(?:/(?:issues|pull)/|#)([0-9]+)") | .[0]] | unique | join(",")),
      (if any(.labels[]; .name == "api-change")
       then ([(.body // "") | capture("<!-- upstream-change: backend-prs=(?<p>[0-9,]+) ")?.p] | first // "")
       else "" end)
    ] | @tsv' > "$tmp/cgissues"

# 4. join and group
printf 'group\ttags\tprs\ttypes\tfiles\tapi\tspec\tissues\topen\tclosed\tdownstream\ttitle\n'
awk -F'\t' -v OFS='\t' '
  function add(list, v) { if (v == "" || index("," list ",", "," v ",")) return list; return list == "" ? v : list "," v }
  function link(g, n, rule) { lk[g, n] = add(lk[g, n], rule); if (!((g, n) in seen)) { seen[g, n] = 1; ln[g] = add(ln[g], n) } }
  FILENAME ~ /cgissues$/ {
    st[$1] = $2; sr[$1] = $3
    m = split($4, r, ","); for (i = 1; i <= m; i++) back[r[i]] = add(back[r[i]], $1)
    m = split($5, r, ","); for (i = 1; i <= m; i++) mark[r[i]] = add(mark[r[i]], $1)
    next
  }
  FILENAME ~ /prinfo$/ { nf[$1] = $2; api[$1] = $3; spec[$1] = $4; closes[$1] = $5; prref[$1] = $6; isref[$1] = $7; dnref[$1] = $8; next }
  {
    m = split($3, r, ",")
    for (i = 1; i <= m; i++) {
      p = r[i]; if (p == "") continue
      split(closes[p], c, ","); g = (c[1] != "" ? "I" c[1] : "P" p)
      if (!(g in order)) { order[g] = ++ng; key[ng] = g; title[g] = $5 }
      tags[g] = add(tags[g], $1); prs[g] = add(prs[g], p); types[g] = add(types[g], $4)
      files[g] += nf[p]; if (api[p] == "yes") A[g] = "yes"; if (spec[p] == "yes") S[g] = "yes"
      k = split(closes[p], c, ","); for (j = 1; j <= k; j++) { iss[g] = add(iss[g], c[j]); k2 = split(back[c[j]], b, ","); for (x = 1; x <= k2; x++) link(g, b[x], "back") }
      k = split(prref[p], c, ","); for (j = 1; j <= k; j++) link(g, c[j], "pr")
      k = split(isref[p], c, ","); for (j = 1; j <= k; j++) link(g, c[j], "issue")
      k = split(back[p], c, ","); for (j = 1; j <= k; j++) link(g, c[j], "back")
      k = split(mark[p], c, ","); for (j = 1; j <= k; j++) link(g, c[j], "marker")
      k = split(dnref[p], c, ","); for (j = 1; j <= k; j++) down[g] = add(down[g], c[j])
    }
  }
  END {
    for (i = 1; i <= ng; i++) {
      g = key[i]; o = ""; cl = ""
      k = split(ln[g], c, ",")
      for (j = 1; j <= k; j++) {
        n = c[j]
        if (!(n in st)) continue          # not a trusted client-go issue (or a PR number)
        if (st[n] == "open") o = add(o, "#" n "(" lk[g, n] ")")
        else cl = add(cl, "#" n "(" sr[n] ")")
      }
      print g, tags[g], prs[g], types[g], files[g] + 0, (A[g] ? A[g] : "no"), (S[g] ? S[g] : "no"), iss[g], o, cl, down[g], title[g]
    }
  }
' "$tmp/cgissues" "$tmp/prinfo" "$tmp/entries"
