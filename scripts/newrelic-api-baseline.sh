#!/usr/bin/env bash
set -euo pipefail

DOCS_REPOSITORY=${DOCS_REPOSITORY:-https://github.com/newrelic/docs-website}
RAW_BASE=${RAW_BASE:-https://raw.githubusercontent.com/newrelic/docs-website}
OUTPUT_DIR=${OUTPUT_DIR:-docs/newrelic-api}
RETRIEVED_AT=${RETRIEVED_AT:-$(date -u +%Y-%m-%dT%H:%M:%SZ)}
SOURCE_BASE_URL=${SOURCE_BASE_URL:-}

if [[ -z "${DOCS_COMMIT:-}" || -z "${BASELINE_ID:-}" ]]; then
  echo "DOCS_COMMIT and BASELINE_ID are required" >&2
  exit 2
fi
if [[ ! "$DOCS_COMMIT" =~ ^[0-9a-fA-F]{40}$ ]]; then
  echo "DOCS_COMMIT must be a 40-character hexadecimal commit" >&2
  exit 2
fi
if [[ ! "$BASELINE_ID" =~ ^[A-Za-z0-9][A-Za-z0-9._-]*$ ]]; then
  echo "BASELINE_ID contains unsupported characters" >&2
  exit 2
fi
if [[ ! "$RETRIEVED_AT" =~ ^[0-9]{4}-[0-9]{2}-[0-9]{2}T[^[:space:]]+Z$ ]]; then
  echo "RETRIEVED_AT must be an RFC3339 UTC timestamp" >&2
  exit 2
fi

if [[ -z "${BASELINE_FILES:-}" ]]; then
  BASELINE_FILES="src/content/docs/apis/nerdgraph/get-started/introduction-new-relic-nerdgraph.mdx
src/content/docs/apis/nerdgraph/get-started/nerdgraph-explorer.mdx
src/content/docs/apis/nerdgraph/nerdgraph-usage-limits.mdx
src/content/docs/apis/nerdgraph/examples/synthetics-api/overview.mdx
src/content/docs/apis/nerdgraph/examples/synthetics-api/ping-monitor.mdx
src/content/docs/apis/nerdgraph/examples/synthetics-api/private-locations.mdx
src/content/docs/apis/nerdgraph/examples/nerdgraph-dashboards.mdx
src/content/docs/apis/nerdgraph/examples/nerdgraph-api-alerts-policies.mdx
src/content/docs/apis/nerdgraph/examples/nerdgraph-api-workflows.mdx
src/content/docs/apis/nerdgraph/examples/nerdgraph-tagging-api-tutorial.mdx
src/content/docs/apis/nerdgraph/examples/nerdgraph-slm.mdx
src/content/docs/apis/nerdgraph/examples/nerdgraph-entities-api-tutorial.mdx
src/content/docs/apis/nerdgraph/examples/nerdgraph-workloads-api-tutorials.mdx"
fi

baseline_dir="$OUTPUT_DIR/$BASELINE_ID"
mkdir -p "$baseline_dir/docs"
source_urls=()
artifact_paths=()
artifact_hashes=()

while IFS= read -r source_path; do
  [[ -z "$source_path" ]] && continue
  if [[ "$source_path" == /* || "$source_path" == *'..'* ]]; then
    echo "BASELINE_FILES must contain relative paths without .. components: $source_path" >&2
    exit 2
  fi
  if [[ "$source_path" != src/content/docs/*.mdx && "$source_path" != src/content/docs/*.md ]]; then
    echo "unsupported source path: $source_path" >&2
    exit 2
  fi
  relative=${source_path#src/content/docs/}
  artifact_path="docs/${relative%.mdx}"
  artifact_path="${artifact_path%.md}.md"
  destination="$baseline_dir/$artifact_path"
  destination_abs=$(realpath -m "$destination")
  baseline_abs=$(realpath -m "$baseline_dir")
  if [[ "$destination_abs" != "$baseline_abs"/* ]]; then
    echo "baseline destination escapes selected baseline directory: $source_path" >&2
    exit 2
  fi
  mkdir -p "$(dirname "$destination")"
  source_url="$RAW_BASE/$DOCS_COMMIT/$source_path"
  fetch_url="$SOURCE_BASE_URL/$DOCS_COMMIT/$source_path"
  if [[ -z "${SOURCE_BASE_URL:-}" ]]; then
    fetch_url="$source_url"
  fi
  curl --fail --location --silent --show-error "$fetch_url" -o "$destination"
  source_urls+=("$source_url")
  artifact_paths+=("$artifact_path")
  artifact_hashes+=("$(sha256sum "$destination" | awk '{print $1}')")
done <<< "$BASELINE_FILES"

if ((${#artifact_paths[@]} == 0)); then
  echo "BASELINE_FILES must contain at least one documentation path" >&2
  exit 2
fi

python3 - "$baseline_dir/manifest.json" "$DOCS_REPOSITORY" "$DOCS_COMMIT" "$BASELINE_ID" "$RETRIEVED_AT" "${source_urls[@]}" -- "${artifact_paths[@]}" "${artifact_hashes[@]}" <<'PY'
import json
import sys
from pathlib import Path

manifest_path, repository, commit, baseline_id, retrieved_at, *values = sys.argv[1:]
separator = values.index("--")
sources = values[:separator]
artifact_values = values[separator + 1:]
count = len(artifact_values) // 2
artifacts = [
    {"path": artifact_values[i], "sha256": artifact_values[count + i]}
    for i in range(count)
]
manifest = {
    "baseline_id": baseline_id,
    "docs_repository": repository,
    "docs_commit": commit,
    "retrieved_at": retrieved_at,
    "source_urls": sources,
    "artifacts": artifacts,
}
Path(manifest_path).write_text(json.dumps(manifest, indent=2) + "\n", encoding="utf-8")
PY

go run ./internal/apibaseline/verifycmd "$baseline_dir/manifest.json" "$baseline_dir"

echo "Captured ${#artifact_paths[@]} New Relic documentation artifacts in $baseline_dir"
