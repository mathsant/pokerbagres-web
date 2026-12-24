#!/usr/bin/env bash
# Fails when the server or the front changed without a new version, an entry in
# its changelog and an update of its docs (docs/versioning.md).
#
#   bash scripts/check-versions.sh [base]      base is origin/main when missing
#
# DOCS_UNCHANGED=true skips the check of the docs, and only that one: on GitHub
# it comes from the label "docs-unchanged" of the pull request.
set -euo pipefail
cd "$(dirname "$0")/.."

base=${1:-origin/main}
# Assigned on its own line, so that a wrong base stops the script.
files=$(git diff --name-only --no-renames "$base...HEAD")
failed=0

changed() { grep -qE "$1" <<<"$files"; }

# SemVer without pre-releases, so that sort -V orders it.
newer() { [[ $1 != "$2" && $(printf '%s\n%s\n' "$1" "$2" | sort -V | tail -n 1) == "$1" ]]; }

fail() {
  echo "::error::$1"
  failed=1
}

# check <name> <file with the version> <pattern before it> <docs folder> <changed code>
check() {
  local name=$1 file=$2 pattern=$3 docs=$4 code=$5 now before
  if [[ -z $code ]]; then
    echo "$name: no change"
    return
  fi
  read_version() { sed -nE "s/^$pattern\"([^\"]*)\".*/\1/p" | head -n 1; }
  now=$(git show "HEAD:$file" | read_version)
  before=""
  if git cat-file -e "$base:$file" 2>/dev/null; then
    before=$(git show "$base:$file" | read_version)
  fi

  if [[ ! $now =~ ^(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$ ]]; then
    fail "$name: $file has no version like 1.2.3 (found \"$now\")"
  elif [[ -n $before ]] && ! newer "$now" "$before"; then
    fail "$name changed: raise the version in $file above $before (it is $now)"
  fi
  if ! changed "^$docs/CHANGELOG\.md$" ||
    ! git show "HEAD:$docs/CHANGELOG.md" | grep -qF "## [$now]"; then
    fail "$name changed: describe it in $docs/CHANGELOG.md, under \"## [$now]\""
  fi
  if [[ ${DOCS_UNCHANGED:-false} != true ]] && ! grep -E "^$docs/" <<<"$files" | grep -qv '/CHANGELOG\.md$'; then
    fail "$name changed: update $docs/, or add the label docs-unchanged if nothing written there changed"
  fi
  echo "$name: ${before:-none} -> $now"
}

# What goes into production of each side: no tests, and no generated types,
# which only repeat a change of the server.
server=$(grep -E '^(cmd|internal|db)/|^go\.(mod|sum)$|^web/embed\.go$' <<<"$files" |
  grep -vE '_test\.go$|/testdata/|^internal/(dbtest|account/googletest|mail/mailtest|table/tabletest)/' || true)
web=$(grep -E '^web/(src|public)/|^web/(index\.html|package\.json|pnpm-lock\.yaml|vite\.config\.ts)$' <<<"$files" |
  grep -vE '\.test\.tsx?$|^web/src/(test|generated)/' || true)

check server cmd/server/version.go 'const version = ' docs/backend "$server"
check web web/package.json '  "version": ' docs/frontend "$web"
exit "$failed"
