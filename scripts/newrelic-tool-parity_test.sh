#!/usr/bin/env bash
set -euo pipefail

repo_root=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
script="$repo_root/scripts/newrelic-tool-parity.sh"
baseline="$repo_root/docs/newrelic-api/newrelic-api-2026-12-12"
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

map="$repo_root/docs/newrelic-api/tool-parity-topic-map.json"
test -s "$map"
python3 - "$map" <<'PY'
import json, sys
from pathlib import Path

def unique_object(pairs):
    result = {}
    for key, value in pairs:
        if key in result:
            raise SystemExit(f"duplicate JSON object key: {key}")
        result[key] = value
    return result

json.loads(Path(sys.argv[1]).read_text(encoding="utf-8"), object_pairs_hook=unique_object)
PY

json1="$tmp/one.json"
json2="$tmp/two.json"
bash "$script" "$baseline" >"$json1"
bash "$script" "$baseline" >"$json2"
cmp "$json1" "$json2"

# Compare the checked-in contract against the actual local MCP tools/list response.
python3 - "$repo_root" <<'PY'
import json, os, subprocess, sys
from pathlib import Path

repo = Path(sys.argv[1])
env = os.environ.copy()
env["NEWRELIC_API_KEY"] = "local-contract-capture-only"
env["NEWRELIC_REGION"] = "eu"
env.pop("WRITE_ENABLED", None)
requests = "\n".join([
    json.dumps({"jsonrpc": "2.0", "id": 1, "method": "initialize", "params": {
        "protocolVersion": "2025-03-26", "capabilities": {},
        "clientInfo": {"name": "contract-capture", "version": "1.0"},
    }}),
    json.dumps({"jsonrpc": "2.0", "method": "notifications/initialized"}),
    json.dumps({"jsonrpc": "2.0", "id": 2, "method": "tools/list", "params": {}}),
]) + "\n"
proc = subprocess.run(["go", "run", "."], cwd=repo, env=env, input=requests,
                      text=True, capture_output=True, check=True, timeout=120)
response = next((json.loads(line) for line in proc.stdout.splitlines()
                 if line.startswith("{") and json.loads(line).get("id") == 2), None)
if response is None or "tools" not in response.get("result", {}):
    raise SystemExit("local MCP server did not return a tools/list result")
actual = sorted(response["result"]["tools"], key=lambda tool: tool["name"])
snapshot = json.loads((repo / "docs/newrelic-api/tool-list-contracts-2026-12-12.json").read_text(encoding="utf-8"))
expected = sorted(snapshot.get("tools", []), key=lambda tool: tool["name"])
if actual != expected:
    actual_names = {tool["name"] for tool in actual}
    expected_names = {tool["name"] for tool in expected}
    missing = sorted(actual_names - expected_names)
    extra = sorted(expected_names - actual_names)
    changed = sorted(name for name in actual_names & expected_names
                     if next(tool for tool in actual if tool["name"] == name)
                     != next(tool for tool in expected if tool["name"] == name))
    raise SystemExit(f"local tools/list contract mismatch: missing={missing}, extra={extra}, changed={changed}")
PY

# Checked-in inventory artifacts must be reproducible from the current source.
cmp "$json1" "$repo_root/docs/newrelic-api/tool-parity-2026-12-12.json"
markdown="$tmp/inventory.md"
bash "$script" --markdown "$baseline" >"$markdown"
cmp "$markdown" "$repo_root/docs/newrelic-api/tool-parity-2026-12-12.md"

python3 - "$json1" "$repo_root" <<'PY'
import hashlib, json, sys
import re
from pathlib import Path

data = json.load(open(sys.argv[1], encoding="utf-8"))
repo_root = Path(sys.argv[2])
tool_contract_path = repo_root / "docs/newrelic-api/tool-list-contracts-2026-12-12.json"
tool_contract_sha = hashlib.sha256(tool_contract_path.read_bytes()).hexdigest()
assert data["toolContractSnapshot"]["sha256"] == tool_contract_sha
registered_count = len(data["registeredTools"])
assert data["registeredCount"] == registered_count, data["registeredCount"]
assert data["toolContractSnapshot"]["registrationCount"] == registered_count
readme = (repo_root / "README.md").read_text(encoding="utf-8")
readme_count = re.search(r"\*\*(\d+) registered MCP tools\*\*", readme)
assert readme_count and int(readme_count.group(1)) == registered_count, readme_count
group_totals = [int(total) for total in re.findall(r"^- \*\*(\d+) [^*]+\*\*:", readme, re.MULTILINE)]
assert sum(group_totals) == data["registeredCount"], group_totals
server = json.load((repo_root / "server.json").open(encoding="utf-8"))
assert f"{registered_count} tools" in server["description"], server["description"]
entries = data["entries"]
assert len({entry["name"] for entry in entries}) == len(entries)
assert all(set(("name", "status", "category", "registered", "schemaEvidence", "documentation", "parameters", "safety", "notes")) <= set(entry) for entry in entries)
actionable = sorted(entry["name"] for entry in entries if entry["registered"] and entry["status"] in {"partial", "incorrectly-implemented"})
assert not actionable, f"registered actionable parity gaps remain: {actionable}"
implemented = next(entry for entry in entries if entry["name"] == "nrql_query")
assert implemented["status"] == "implemented" and implemented["registered"] is True
exact_names = {item["name"] for item in implemented["schemaEvidence"] if item["kind"] == "exact-operation-name"}
assert not exact_names.intersection({"account", "nrql"}), exact_names
alert_create = next(entry for entry in entries if entry["name"] == "create_alert_policy")
alert_exact = {item["name"] for item in alert_create["schemaEvidence"] if item["kind"] == "exact-operation-name"}
assert "alertsPolicyCreate" in alert_exact, alert_exact
for name in ("create_email_channel", "create_slack_channel", "delete_notification_channel"):
    entry = next(entry for entry in entries if entry["name"] == name)
    assert entry["category"] == "notifications", entry
    assert entry["documentation"], entry
search = next(entry for entry in entries if entry["name"] == "search_entities")
assert search["category"] == "entities" and search["documentation"], search
cloud = next(entry for entry in entries if entry["name"] == "list_cloud_providers")
assert cloud["status"] == "implemented" and cloud["category"] == "cloud-integrations", cloud
assert cloud["documentation"] and cloud["safety"] == "read", cloud
contract = {item["path"]: item for item in cloud["schemaEvidence"] if item["kind"] == "nested-schema-field"}
expected_paths = {
    "__schema.types[name=Actor].fields[name=account]": "Account",
    "__schema.types[name=Account].fields[name=cloud]": "CloudAccountFields",
    "__schema.types[name=CloudAccountFields].fields[name=providers]": "CloudProvider",
    "__schema.types[name=CloudProvider].fields[name=id]": "Int",
    "__schema.types[name=CloudProvider].fields[name=name]": "String",
    "__schema.types[name=CloudProvider].fields[name=slug]": "String",
}
assert set(contract) == set(expected_paths), contract
for path, type_name in expected_paths.items():
    type_ref = contract[path]["type"]
    while type_ref.get("ofType"):
        type_ref = type_ref["ofType"]
    assert type_ref.get("name") == type_name, (path, contract[path])
workloads = next(entry for entry in entries if entry["name"] == "list_workloads")
assert workloads["status"] == "implemented" and "entitysearch" in workloads["notes"].lower(), workloads
dispositions = json.loads((repo_root / "docs/newrelic-api/tool-parity-dispositions.json").read_text(encoding="utf-8"))["tools"]
by_name = {entry["name"]: entry for entry in entries}
for name, audit in dispositions.items():
    assert by_name[name]["status"] == audit["status"], (name, by_name[name]["status"], audit["status"])
    assert audit["finding"] and audit["requiredDisposition"] and audit["verificationCases"], (name, audit)
assert by_name["search_entities"]["status"] == "implemented"
assert by_name["add_dashboard_widget"]["status"] == "implemented"
assert by_name["get_transaction_traces"]["status"] == "unsupported"
assert by_name["acknowledge_alert_violation"]["status"] == "unsupported"
assert by_name["get_alert_violations"]["status"] == "unsupported"
assert by_name["list_workflows"]["parameters"] == ["account_id"]
assert by_name["list_notification_channels"]["parameters"] == ["account_id"]
assert by_name["create_ping_monitor"]["parameters"] == ["account_id", "locations", "name", "period", "status", "uri"]
assert by_name["create_simple_browser_monitor"]["status"] == "implemented" and by_name["create_simple_browser_monitor"]["registered"] is True
assert by_name["mute_alert_condition"]["status"] == "deferred" and by_name["mute_alert_condition"]["registered"] is False
assert by_name["update_synthetic_monitor"]["status"] == "deferred" and by_name["update_synthetic_monitor"]["registered"] is False
for entry in entries:
    for doc in entry["documentation"]:
        assert doc["baseline"] == data["baseline"]
        assert doc["sha256"]
        assert doc["sourceUrl"].startswith("https://")
PY

# The selected baseline must contain every mapped artifact and manifest entry.
broken_baseline="$tmp/broken-baseline"
cp -a "$baseline" "$broken_baseline"
rm "$broken_baseline/docs/apis/nerdgraph/examples/nerdgraph-dashboards.md"
if bash "$script" "$broken_baseline" >"$tmp/broken.json" 2>"$tmp/broken.err"; then
    echo "expected absent mapped artifact to fail" >&2
    exit 1
fi
grep -q "mapped artifact missing" "$tmp/broken.err"

# A duplicate registration fixture must be rejected rather than silently counted.
fixture_newrelic="$tmp/newrelic"
cp -a "$repo_root/newrelic" "$fixture_newrelic"
python3 - "$fixture_newrelic/newrelic.go" <<'PY'
from pathlib import Path
import sys
p = Path(sys.argv[1])
s = p.read_text()
needle = 's.RegisterTool(&NRQLQueryTool{client: s.client})'
p.write_text(s.replace(needle, needle + '\n\t' + needle, 1))
PY
if NEWRELIC_PARITY_SOURCE_ROOT="$fixture_newrelic" bash "$script" "$baseline" >"$tmp/duplicate.json" 2>"$tmp/duplicate.err"; then
    echo "expected duplicate registration to fail" >&2
    exit 1
fi
grep -q "duplicate registered tool name" "$tmp/duplicate.err"

echo "newrelic tool parity tests: PASS"

# The comprehensive semantic specification must cover every registered tool
# and every documented-but-missing inventory candidate.
generated_spec="$tmp/spec.md"
python3 "$repo_root/scripts/generate-newrelic-parity-spec.py" >"$generated_spec"
cmp "$generated_spec" "$repo_root/devdocs/SPEC_NERDGRAPH_PARITY.md"
bash "$repo_root/scripts/newrelic-parity-spec_test.sh"
