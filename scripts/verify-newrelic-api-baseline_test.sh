#!/usr/bin/env bash
set -euo pipefail

script_dir=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
script="$script_dir/verify-newrelic-api-baseline.sh"
fixture=$(mktemp -d)
trap 'rm -rf "$fixture"' EXIT

python3 - "$fixture" <<'PY'
import hashlib, json, pathlib, sys

root = pathlib.Path(sys.argv[1])
docs = root / "docs" / "intro.md"
docs.parent.mkdir(parents=True)
docs.write_text("# fixture\n", encoding="utf-8")
commit = "0123456789abcdef0123456789abcdef01234567"
manifest = {
    "baseline_id": "fixture",
    "docs_repository": "https://github.com/newrelic/docs-website",
    "docs_commit": commit,
    "retrieved_at": "2026-12-11T00:00:00Z",
    "source_urls": [f"https://raw.githubusercontent.com/newrelic/docs-website/{commit}/src/content/docs/intro.mdx"],
    "artifacts": [{"path": "docs/intro.md", "sha256": hashlib.sha256(docs.read_bytes()).hexdigest()}],
}
(root / "manifest.json").write_text(json.dumps(manifest), encoding="utf-8")

schema = root / "schema" / "introspection.json"
schema.parent.mkdir()
schema.write_text('{"data": {"__schema": {}}}\n', encoding="utf-8")
schema_manifest = dict(manifest)
schema_manifest["artifacts"] = manifest["artifacts"] + [{"path": "schema/introspection.json", "sha256": hashlib.sha256(schema.read_bytes()).hexdigest()}]
schema_manifest.update({"schema_endpoint": "https://api.newrelic.com/graphql", "region": "us", "captured_at": "2026-12-11T01:00:00Z"})
(root / "schema-manifest.json").write_text(json.dumps(schema_manifest), encoding="utf-8")

bad_schema = dict(manifest)
bad_schema.update({"schema_endpoint": "https://api.newrelic.com/graphql", "region": "us"})
(root / "bad-schema-manifest.json").write_text(json.dumps(bad_schema), encoding="utf-8")
PY

"$script" "$fixture/manifest.json" "$fixture"
"$script" "$fixture/schema-manifest.json" "$fixture"

# A custom ROOT is the directory containing the manifest's relative artifact
# paths, not the repository root. Keep the documented Make invocation covered.
baseline_manifest="docs/newrelic-api/newrelic-api-2026-12-12/manifest.json"
baseline_root="docs/newrelic-api/newrelic-api-2026-12-12"
make_output=$(make verify-newrelic-api-baseline MANIFEST="$baseline_manifest" ROOT="$baseline_root")
grep -F "Verified New Relic API baseline: schema-inclusive" <<<"$make_output" >/dev/null

cp "$fixture/manifest.json" "$fixture/checksum-manifest.json"
printf 'tampered\n' > "$fixture/docs/intro.md"
if "$script" "$fixture/checksum-manifest.json" "$fixture" >/dev/null 2>&1; then
  echo "checksum mismatch was accepted" >&2
  exit 1
fi

rm "$fixture/docs/intro.md"
if "$script" "$fixture/checksum-manifest.json" "$fixture" >/dev/null 2>&1; then
  echo "missing artifact was accepted" >&2
  exit 1
fi

printf '{not-json\n' > "$fixture/malformed.json"
if "$script" "$fixture/malformed.json" "$fixture" >/dev/null 2>&1; then
  echo "malformed manifest was accepted" >&2
  exit 1
fi

if "$script" "$fixture/bad-schema-manifest.json" "$fixture" >/dev/null 2>&1; then
  echo "inconsistent schema metadata was accepted" >&2
  exit 1
fi

echo "verify-newrelic-api-baseline_test.sh: PASS"
