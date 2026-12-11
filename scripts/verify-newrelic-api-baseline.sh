#!/usr/bin/env bash
set -euo pipefail

if [[ $# -lt 1 || $# -gt 2 ]]; then
  echo "usage: $0 MANIFEST [ROOT]" >&2
  exit 2
fi

manifest=$1
root=${2:-$(cd "$(dirname "$manifest")" && pwd)}

# Keep metadata checks here so a syntactically valid manifest cannot silently
# describe a different documentation revision or a half-recorded schema.
python3 - "$manifest" <<'PY'
import json
import re
import sys
from pathlib import Path
from urllib.parse import urlparse

path = Path(sys.argv[1])
try:
    value = json.loads(path.read_text(encoding="utf-8"))
except (OSError, UnicodeDecodeError, json.JSONDecodeError) as exc:
    raise SystemExit(f"manifest metadata: cannot read JSON: {exc}")

if not isinstance(value, dict):
    raise SystemExit("manifest metadata: top-level value must be an object")
required = ("baseline_id", "docs_repository", "docs_commit", "retrieved_at", "source_urls", "artifacts")
missing = [key for key in required if key not in value]
if missing:
    raise SystemExit("manifest metadata: missing required field(s): " + ", ".join(missing))
commit = value["docs_commit"]
if not isinstance(commit, str) or not re.fullmatch(r"[0-9a-fA-F]{40}", commit):
    raise SystemExit("manifest metadata: docs_commit must be a 40-character hexadecimal commit")
repository = value["docs_repository"]
if not isinstance(repository, str) or not urlparse(repository).scheme or not urlparse(repository).netloc:
    raise SystemExit("manifest metadata: docs_repository must be an absolute URL")
sources = value["source_urls"]
if not isinstance(sources, list) or not sources:
    raise SystemExit("manifest metadata: source_urls must be a non-empty list")
for source in sources:
    if not isinstance(source, str) or commit.lower() not in source.lower():
        raise SystemExit("manifest metadata: every source URL must pin docs_commit " + commit)

artifacts = value["artifacts"]
if not isinstance(artifacts, list) or not artifacts:
    raise SystemExit("manifest metadata: artifacts must be a non-empty list")
schema_fields = [value.get(key) for key in ("schema_endpoint", "region", "captured_at")]
schema_count = sum(item not in (None, "") for item in schema_fields)
schema_artifacts = [item for item in artifacts if isinstance(item, dict) and item.get("path") == "schema/introspection.json"]
if schema_count not in (0, 3):
    raise SystemExit("manifest metadata: schema_endpoint, region, and captured_at must be recorded together")
if schema_count == 3:
    endpoint, region, captured = schema_fields
    parsed = urlparse(endpoint)
    if parsed.scheme not in ("http", "https") or not parsed.netloc or parsed.username or parsed.password or parsed.query or parsed.fragment:
        raise SystemExit("manifest metadata: schema_endpoint must be an absolute URL")
    if region not in ("us", "eu", "jp"):
        raise SystemExit("manifest metadata: region must be us, eu, or jp")
    if not isinstance(captured, str) or not captured.endswith("Z"):
        raise SystemExit("manifest metadata: captured_at must be a UTC timestamp")
    if len(schema_artifacts) != 1:
        raise SystemExit("manifest metadata: schema-inclusive baseline must include schema/introspection.json")
elif schema_artifacts:
    raise SystemExit("manifest metadata: schema artifact requires schema capture metadata")

print("schema-inclusive" if schema_count == 3 else "docs-only")
PY

classification=$(python3 - "$manifest" <<'PY'
import json, sys
value = json.load(open(sys.argv[1], encoding="utf-8"))
print("schema-inclusive" if value.get("schema_endpoint") else "docs-only")
PY
)

if ! output=$(go run ./internal/apibaseline/verifycmd "$manifest" "$root" 2>&1); then
  echo "verification failed: $output" >&2
  exit 1
fi
echo "Verified New Relic API baseline: $classification"
echo "All manifest artifact checksums match."
