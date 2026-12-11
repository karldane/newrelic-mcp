#!/usr/bin/env bash
set -euo pipefail

script_dir=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
script="$script_dir/newrelic-api-baseline.sh"
fixture=$(mktemp -d)
output=$(mktemp -d)
trap 'rm -rf "$fixture" "$output"' EXIT

commit=0123456789abcdef0123456789abcdef01234567
mkdir -p "$fixture/$commit/src/content/docs/apis/nerdgraph/get-started"
cat > "$fixture/$commit/src/content/docs/apis/nerdgraph/get-started/introduction-new-relic-nerdgraph.mdx" <<'EOF'
# NerdGraph fixture
EOF

if DOCS_COMMIT=not-a-commit BASELINE_ID=fixture OUTPUT_DIR="$output" SOURCE_BASE_URL="file://$fixture" \
  BASELINE_FILES="src/content/docs/apis/nerdgraph/get-started/introduction-new-relic-nerdgraph.mdx" \
  "$script" >/dev/null 2>&1; then
  echo "invalid commit was accepted" >&2
  exit 1
fi

DOCS_COMMIT="$commit" BASELINE_ID=fixture OUTPUT_DIR="$output" SOURCE_BASE_URL="file://$fixture" \
  BASELINE_FILES="src/content/docs/apis/nerdgraph/get-started/introduction-new-relic-nerdgraph.mdx" \
  RETRIEVED_AT=2026-12-11T00:00:00Z "$script"

artifact="$output/fixture/docs/apis/nerdgraph/get-started/introduction-new-relic-nerdgraph.md"
manifest="$output/fixture/manifest.json"
test -f "$artifact"
test -f "$manifest"
grep -F "$commit" "$manifest" >/dev/null
grep -F "https://raw.githubusercontent.com/newrelic/docs-website/$commit/" "$manifest" >/dev/null
test "$(find "$output/fixture/docs" -type f -name '*.md' | sort | sed -n '1p')" = "$artifact"
grep -F '"sha256": "' "$manifest" >/dev/null

second=$(mktemp -d)
trap 'rm -rf "$fixture" "$output" "$second"' EXIT
DOCS_COMMIT="$commit" BASELINE_ID=fixture OUTPUT_DIR="$second" SOURCE_BASE_URL="file://$fixture" \
  BASELINE_FILES="src/content/docs/apis/nerdgraph/get-started/introduction-new-relic-nerdgraph.mdx" \
  RETRIEVED_AT=2026-12-11T00:00:00Z "$script" >/dev/null
cmp "$manifest" "$second/fixture/manifest.json"

if DOCS_COMMIT="$commit" BASELINE_ID=unsafe BASELINE_FILES='../escape.mdx' OUTPUT_DIR="$output" SOURCE_BASE_URL="$fixture" "$script" >/dev/null 2>&1; then
  echo "path traversal in BASELINE_FILES was accepted" >&2
  exit 1
fi
if DOCS_COMMIT="$commit" BASELINE_ID=unsafe-absolute BASELINE_FILES='/tmp/escape.mdx' OUTPUT_DIR="$output" SOURCE_BASE_URL="$fixture" "$script" >/dev/null 2>&1; then
  echo "absolute BASELINE_FILES path was accepted" >&2
  exit 1
fi
cmp "$artifact" "$second/fixture/docs/apis/nerdgraph/get-started/introduction-new-relic-nerdgraph.md"

echo "newrelic-api-baseline_test.sh: PASS"
