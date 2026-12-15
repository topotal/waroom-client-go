#!/usr/bin/env bash
# Summarize the difference between two OpenAPI specs per operation: operations added / removed and
# response status codes added / removed. Use it to find which operations a change touches before reading
# the full `diff -u`.
#
# Usage: spec-diff.sh <old spec> <new spec>
#
# Output (TSV): change  operationId  detail
#   op-added       operationId  METHOD path
#   op-removed     operationId  METHOD path
#   code-added     operationId  status code
#   code-removed   operationId  status code
# Relies on the layout of the published spec: paths at 2 spaces, methods at 4, fields at 6, status codes at 8.
set -euo pipefail

old=${1:?usage: spec-diff.sh <old spec> <new spec>}
new=${2:?usage: spec-diff.sh <old spec> <new spec>}

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

# ops: operationId<TAB>METHOD path ; codes: operationId<TAB>code
extract() {
  awk -v ops="$2" -v codes="$3" '
    /^paths:/ { f = 1; next }
    /^[^ ]/   { f = 0 }
    !f        { next }
    /^  [^ ]/ { path = $1; sub(/:$/, "", path); gsub(/"/, "", path); next }
    /^    (get|post|put|patch|delete):/ { method = toupper(substr($1, 1, length($1) - 1)); op = ""; next }
    /^      operationId:/ { op = $2; print op "\t" method " " path > ops; for (i = 1; i <= n; i++) print op "\t" pending[i] > codes; n = 0; next }
    /^        .[0-9][0-9][0-9].:/ { c = $1; gsub(/[^0-9]/, "", c); if (op != "") print op "\t" c > codes; else pending[++n] = c }
  ' "$1"
  sort -u -o "$2" "$2"; sort -u -o "$3" "$3"
}

extract "$old" "$tmp/old-ops" "$tmp/old-codes"
extract "$new" "$tmp/new-ops" "$tmp/new-codes"

printf 'change\toperationId\tdetail\n'
join -t$'\t' -v2 <(cut -f1 "$tmp/old-ops") "$tmp/new-ops" | sed 's/^/op-added\t/'
join -t$'\t' -v1 "$tmp/old-ops" <(cut -f1 "$tmp/new-ops") | sed 's/^/op-removed\t/'
# code changes only for operations present in both specs
in_both() { awk -F'\t' 'FNR == NR { keep[$1] = 1; next } $1 in keep' <(comm -12 <(cut -f1 "$tmp/old-ops") <(cut -f1 "$tmp/new-ops")) -; }
comm -13 "$tmp/old-codes" "$tmp/new-codes" | in_both | sed 's/^/code-added\t/'
comm -23 "$tmp/old-codes" "$tmp/new-codes" | in_both | sed 's/^/code-removed\t/'
