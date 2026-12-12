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
assert data["registeredCount"] == 58, data["registeredCount"]
readme = (repo_root / "README.md").read_text(encoding="utf-8")
assert "**58 registered MCP tools**" in readme
assert "- **1 Cloud integration tool**: list_cloud_providers" in readme
assert "- **1 Teams tool**: list_teams" in readme
group_totals = [int(total) for total in re.findall(r"^- \*\*(\d+) [^*]+\*\*:", readme, re.MULTILINE)]
assert sum(group_totals) == data["registeredCount"], group_totals
server = json.load((repo_root / "server.json").open(encoding="utf-8"))
assert "58 tools" in server["description"], server["description"]
entries = data["entries"]
assert len({entry["name"] for entry in entries}) == len(entries)
assert all(set(("name", "status", "category", "registered", "schemaEvidence", "documentation", "parameters", "safety", "notes")) <= set(entry) for entry in entries)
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
assert workloads["status"] == "partial" and "deprecated" in workloads["notes"].lower(), workloads
dispositions = json.loads((repo_root / "docs/newrelic-api/tool-parity-dispositions.json").read_text(encoding="utf-8"))["tools"]
by_name = {entry["name"]: entry for entry in entries}
for name, audit in dispositions.items():
    assert by_name[name]["status"] == audit["status"], (name, by_name[name]["status"], audit["status"])
    assert audit["finding"] and audit["requiredDisposition"] and audit["verificationCases"], (name, audit)
assert by_name["search_entities"]["status"] == "incorrectly-implemented"
assert by_name["add_dashboard_widget"]["status"] == "incorrectly-implemented"
assert by_name["get_transaction_traces"]["status"] == "incorrectly-implemented"
for name in (
    "get_alert_conditions", "create_service_level", "update_service_level",
    "create_slack_channel", "create_email_channel", "delete_notification_channel",
    "create_workflow", "update_workflow", "delete_workflow", "delete_entity",
    "update_dashboard",
):
    assert by_name[name]["status"] == "incorrectly-implemented", (name, by_name[name]["status"])
assert by_name["get_alert_violations"]["status"] == "partial"
assert by_name["list_workloads"]["status"] == "partial"
assert by_name["list_workflows"]["parameters"] == ["account_id"]
assert by_name["list_notification_channels"]["parameters"] == ["account_id"]
assert by_name["create_ping_monitor"]["parameters"] == ["account_id", "locations", "name", "period", "status", "uri"]
missing = next(entry for entry in entries if entry["name"] == "create_simple_browser_monitor")
assert missing["status"] == "documented-but-missing" and missing["registered"] is False
assert missing["documentation"], missing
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
