#!/usr/bin/env bash
set -euo pipefail

repo_root=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
script="$repo_root/scripts/newrelic-tool-parity.sh"
baseline="$repo_root/docs/newrelic-api/newrelic-api-2026-12-11"
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

json1="$tmp/one.json"
json2="$tmp/two.json"
bash "$script" "$baseline" >"$json1"
bash "$script" "$baseline" >"$json2"
cmp "$json1" "$json2"

python3 - "$json1" <<'PY'
import json, sys

data = json.load(open(sys.argv[1], encoding="utf-8"))
assert data["registeredCount"] == 54, data["registeredCount"]
entries = data["entries"]
assert len({entry["name"] for entry in entries}) == len(entries)
assert all(set(("name", "status", "category", "registered", "schemaEvidence", "documentation", "parameters", "safety", "notes")) <= set(entry) for entry in entries)
implemented = next(entry for entry in entries if entry["name"] == "nrql_query")
assert implemented["status"] == "implemented" and implemented["registered"] is True
missing = next(entry for entry in entries if entry["name"] == "create_simple_browser_monitor")
assert missing["status"] == "documented-but-missing" and missing["registered"] is False
assert missing["documentation"], missing
PY

echo "newrelic tool parity tests: PASS"
