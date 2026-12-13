#!/usr/bin/env bash
# Fails when shipped code contains content the kickoff brief forbids (docs/PLAN.md, M1-04):
#   - TODO, FIXME, XXX or "placeholder" markers outside tests
#   - "coming soon" screens or labels outside tests
#   - em dashes in any tracked text file
#   - app code that imports the test fixtures or the removed fake-data switch
#   - provider.ErrNotImplemented outside the adapter stubs that milestone M2 replaces
# Tests (*_test.go, *.test.ts, testdata/, test/) may use fakes and fixtures.
# The HTML input attribute `placeholder=` and the Tailwind `placeholder:` variant are allowed.
set -euo pipefail
cd "$(git rev-parse --show-toplevel)"

fail=0
# Runs git grep; prints matches. Exit 0 with matches, 1 without, and aborts on a git error.
find_hits() {
  local out rc=0
  out=$(git grep "$@") || rc=$?
  if [ "$rc" -gt 1 ]; then
    echo "git grep failed ($rc): $*" >&2
    exit 2
  fi
  printf '%s' "$out"
  return "$rc"
}

report() {
  echo "::error::$1"
  echo "$2" | cut -c1-200 | head -n 40 | sed 's/^/  /'
  fail=1
}

# Paths that are never shipped code.
not_shipped=(':!docs' ':!design' ':!*_test.go' ':!*.test.ts' ':!**/testdata/**' ':!**/test/**'
  ':!packages/fixtures/**' ':!scripts/check-forbidden.sh')
# Lock and checksum files hold hashes, not prose.
not_text=(':!go.sum' ':!pnpm-lock.yaml' ':!**/Cargo.lock' ':!gen/**' ':!packages/api-client/src/gen/**')

if hits=$(find_hits -nIE '\b(TODO|FIXME|XXX)\b' -- . "${not_shipped[@]}" "${not_text[@]}"); then
  report "TODO, FIXME or XXX markers in shipped code" "$hits"
fi

if hits=$(find_hits -nIiE 'coming soon' -- . "${not_shipped[@]}" "${not_text[@]}"); then
  report "\"Coming soon\" in shipped code (out of scope means absent)" "$hits"
fi

if hits=$(find_hits -nIiE 'placeholder' -- . "${not_shipped[@]}" "${not_text[@]}" |
  sed -E 's/(::)?placeholder(=|:|-shown)//g' | grep -iE '^[^:]+:[0-9]+:.*placeholder'); then
  report "the word placeholder in shipped code" "$hits"
fi

em_dash=$(printf '\342\200\224')
# design/ is the earlier clickable prototype, kept as a visual reference only (DECISIONS D-010).
if hits=$(find_hits -nIF "$em_dash" -- . ':!design' "${not_text[@]}"); then
  report "em dashes" "$hits"
fi

app_code=('apps/client/src' 'apps/mobile/src' 'apps/desktop/src-tauri/src' ':!*.test.ts')
if hits=$(find_hits -nIE "@yari/fixtures|PUBLIC_USE_FAKE_DATA" -- "${app_code[@]}"); then
  report "app code imports test fixtures or the fake-data switch" "$hits"
fi

# Stubs allowed until milestone M2 replaces them. Shrink this list, never grow it.
not_implemented_allowed=(
  ':!internal/provider/provider.go'
  ':!internal/provider/unimplemented.go'
  ':!internal/provider/railway/**'
  ':!internal/provider/vercel/**'
  ':!internal/provider/supabase/**'
  ':!internal/provider/s3compat/**'
  ':!internal/orchestrator/run.go'
)
if hits=$(find_hits -nI 'ErrNotImplemented' -- '*.go' "${not_shipped[@]}" "${not_implemented_allowed[@]}"); then
  report "ErrNotImplemented outside the allowed adapter stubs" "$hits"
fi

if [ "$fail" -ne 0 ]; then
  echo "Forbidden content found. See docs/PLAN.md (M1-04) and the kickoff brief, section 2.1."
  exit 1
fi
echo "check-forbidden: clean"
