#!/usr/bin/env bash
set -euo pipefail

baseline=${1:-}
if [[ -z "$baseline" || ! -d "$baseline" ]]; then
  echo "usage: $0 BASELINE_DIRECTORY" >&2
  exit 2
fi

repo_root=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
python3 - "$repo_root" "$baseline" <<'PY'
import json
import re
import sys
from pathlib import Path

repo = Path(sys.argv[1])
baseline = Path(sys.argv[2]).resolve()
manifest = json.loads((baseline / "manifest.json").read_text(encoding="utf-8"))
source = (repo / "newrelic" / "newrelic.go").read_text(encoding="utf-8")
registered_types = re.findall(r'RegisterTool\(&([A-Za-z0-9_]+)\{', source)
names = {}
for path in sorted((repo / "newrelic").glob("*.go")):
    text = path.read_text(encoding="utf-8")
    for typ, name in re.findall(r'func \(t \*([A-Za-z0-9_]+)\) Name\(\) string\s*\{\s*return "([^"]+)"', text):
        names[typ] = name
registered = [names[typ] for typ in registered_types]
if len(registered) != len(set(registered)):
    raise SystemExit("duplicate registered tool name")

spec_text = (repo / "devdocs" / "SPEC_NERDGRAPH_TOOLS.md").read_text(encoding="utf-8")
candidate_rows = re.findall(r'^\|\s*\d+\s*\|\s*`([^`]+)`\s*\|([^\n]+)', spec_text, re.M)
candidate_info = {}
for name, rest in candidate_rows:
    columns = [part.strip() for part in rest.split("|")]
    candidate_info[name] = {
        "parameters": [p.strip(" `") for p in columns[1].split(",") if p.strip()] if len(columns) > 1 else [],
        "description": columns[0] if columns else "",
        "type": columns[3] if len(columns) > 3 else "read",
    }

section_categories = {
    "nrql_query": "querying", "cross_account_nrql": "querying",
    "list_applications": "apm", "get_apm_metrics": "apm", "get_application_metrics": "apm",
    "query_traces": "traces", "get_transaction_traces": "traces", "get_trace_details": "traces",
    "search_logs": "logs", "tail_logs": "logs", "get_infrastructure_metrics": "infrastructure",
}
prefix_categories = {
    "alert": "alerting", "nrql_alert": "alerting", "synthetic": "synthetics",
    "private_location": "synthetics", "dashboard": "dashboards", "workflow": "workflows",
    "notification": "notifications", "destination": "notifications", "service_level": "service-levels",
    "entity_tag": "tags", "search_entity": "entities", "delete_entity": "entities", "workload": "workloads",
}
topic_map = {
    "synthetics": ["docs/apis/nerdgraph/examples/synthetics-api/overview.md", "docs/apis/nerdgraph/examples/synthetics-api/ping-monitor.md", "docs/apis/nerdgraph/examples/synthetics-api/private-locations.md"],
    "dashboards": ["docs/apis/nerdgraph/examples/nerdgraph-dashboards.md"],
    "alerting": ["docs/apis/nerdgraph/examples/nerdgraph-api-alerts-policies.md"],
    "workflows": ["docs/apis/nerdgraph/examples/nerdgraph-api-workflows.md"],
    "notifications": ["docs/apis/nerdgraph/examples/nerdgraph-api-workflows.md"],
    "tags": ["docs/apis/nerdgraph/examples/nerdgraph-tagging-api-tutorial.md"],
    "service-levels": ["docs/apis/nerdgraph/examples/nerdgraph-slm.md"],
    "entities": ["docs/apis/nerdgraph/examples/nerdgraph-entities-api-tutorial.md"],
    "workloads": ["docs/apis/nerdgraph/examples/nerdgraph-workloads-api-tutorials.md"],
    "querying": ["docs/apis/nerdgraph/get-started/introduction-new-relic-nerdgraph.md"],
}
schema = json.loads((baseline / "schema" / "introspection.json").read_text(encoding="utf-8"))
schema_names = set()
def collect(value):
    if isinstance(value, dict):
        if isinstance(value.get("name"), str): schema_names.add(value["name"])
        for item in value.values(): collect(item)
    elif isinstance(value, list):
        for item in value: collect(item)
collect(schema)

readme = (repo / "README.md").read_text(encoding="utf-8")
operations = {}
for line in readme.splitlines():
    match = re.match(r'^\|\s*`?([a-z0-9_]+)`?\s*\|.*?\|\s*`?([^|]+)', line)
    if match and match.group(1) in registered:
        operations[match.group(1)] = match.group(2).strip()

def category(name):
    if name in section_categories: return section_categories[name]
    for prefix, value in prefix_categories.items():
        if prefix in name: return value
    if any(token in name for token in ("synthetic", "ping_monitor", "browser_monitor", "api_monitor", "private_location")): return "synthetics"
    return "other"

def evidence(name):
    operation = operations.get(name, "")
    tokens = [token for token in re.findall(r"[A-Za-z_][A-Za-z0-9_]*", operation) if token in schema_names]
    return [{"source": "schema/introspection.json", "kind": "field-name", "name": token} for token in sorted(set(tokens))]

def docs_for(cat):
    return [{"path": path, "baseline": manifest["baseline_id"], "source": "pinned official New Relic docs"} for path in topic_map.get(cat, [])]

entries = []
for name in registered:
    cat = category(name)
    info = candidate_info.get(name, {})
    entries.append({"name": name, "status": "implemented", "category": cat, "registered": True,
                   "schemaEvidence": evidence(name), "documentation": docs_for(cat),
                   "parameters": info.get("parameters", []),
                   "safety": "write" if name.startswith(("create_", "update_", "delete_", "add_", "remove_", "replace_", "acknowledge_")) else "read",
                   "notes": "Registered by newrelic.Server.registerTools; implementation status is based on registration, not prose."})
for name in sorted(candidate_info):
    if name in registered: continue
    cat = category(name)
    entries.append({"name": name, "status": "documented-but-missing", "category": cat, "registered": False,
                   "schemaEvidence": evidence(name), "documentation": docs_for(cat),
                   "parameters": candidate_info[name]["parameters"], "safety": candidate_info[name].get("type", "read"),
                   "notes": "Candidate appears in devdocs/SPEC_NERDGRAPH_TOOLS.md; no registration line was found. This is not a claim that the NerdGraph capability is absent."})
entries.sort(key=lambda item: item["name"])
result = {"baseline": manifest["baseline_id"], "region": manifest.get("region"), "registeredCount": len(registered),
          "registeredTools": sorted(registered), "entries": entries,
          "outOfScope": ["Live API calls and credential validation", "Capabilities not represented by the pinned schema or official-doc snapshot", "Tool implementation changes"]}
print(json.dumps(result, indent=2, sort_keys=True) + "\n")
PY
