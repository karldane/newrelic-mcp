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
import hashlib
import os
from pathlib import Path

repo = Path(sys.argv[1])
baseline = Path(sys.argv[2]).resolve()
manifest = json.loads((baseline / "manifest.json").read_text(encoding="utf-8"))
source_root = Path(os.environ.get("NEWRELIC_PARITY_SOURCE_ROOT", str(repo / "newrelic")))
source = (source_root / "newrelic.go").read_text(encoding="utf-8")
registered_types = re.findall(r'RegisterTool\(&([A-Za-z0-9_]+)\{', source)
names = {}
for path in sorted(source_root.glob("*.go")):
    text = path.read_text(encoding="utf-8")
    for typ, name in re.findall(r'func \(t \*([A-Za-z0-9_]+)\) Name\(\) string\s*\{\s*return "([^"]+)"', text):
        names[typ] = name
registered = [names[typ] for typ in registered_types]
if len(registered) != len(set(registered)):
    raise SystemExit("duplicate registered tool name")
missing_types = [typ for typ in registered_types if typ not in names]
if missing_types:
    raise SystemExit("missing tool name for registered type: " + ", ".join(missing_types))

topic_map_path = repo / "docs" / "newrelic-api" / "tool-parity-topic-map.json"
topic_map = json.loads(topic_map_path.read_text(encoding="utf-8"))
if topic_map.get("baseline_id") != manifest.get("baseline_id"):
    raise SystemExit("topic map baseline_id does not match selected baseline")
manifest_artifacts = {item["path"]: item for item in manifest.get("artifacts", [])}
source_urls = {url.rsplit("/src/content/", 1)[-1].replace(".mdx", ".md"): url for url in manifest.get("source_urls", [])}
mapped = {}
for cat, paths in topic_map.get("categories", {}).items():
    for path in paths:
        mapped.setdefault(path, []).append(cat)
        artifact = manifest_artifacts.get(path)
        if artifact is None:
            raise SystemExit("mapped artifact missing from manifest: " + path)
        if not (baseline / path).is_file():
            raise SystemExit("mapped artifact missing from baseline: " + path)
        actual = hashlib.sha256((baseline / path).read_bytes()).hexdigest()
        if actual != artifact.get("sha256"):
            raise SystemExit("mapped artifact checksum mismatch: " + path)
        if path not in source_urls:
            raise SystemExit("mapped artifact missing source URL in manifest: " + path)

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
schema = json.loads((baseline / "schema" / "introspection.json").read_text(encoding="utf-8"))
schema_root_names = set()
schema_definition = schema.get("data", {}).get("__schema", {})
schema_types = {item.get("name"): item for item in schema_definition.get("types", [])
                if isinstance(item, dict) and isinstance(item.get("name"), str)}
for root_kind in ("queryType", "mutationType"):
    root = schema_definition.get(root_kind) or {}
    root = schema_types.get(root.get("name"), root)
    for field in root.get("fields", []) or []:
        if isinstance(field, dict) and isinstance(field.get("name"), str):
            schema_root_names.add(field["name"])

readme = (repo / "README.md").read_text(encoding="utf-8")
operations = {}
for line in readme.splitlines():
    match = re.match(r'^\|\s*`?([a-z0-9_]+)`?\s*\|.*?\|\s*`?([^|]+)', line)
    if match and match.group(1) in registered:
        operations[match.group(1)] = match.group(2).strip()

implementation_lines = {}
implementation_files = {}
for path in sorted(source_root.glob("*.go")):
    lines = path.read_text(encoding="utf-8").splitlines()
    for typ in registered_types:
        marker = f"func (t *{typ})"
        for number, line in enumerate(lines, 1):
            if marker in line:
                implementation_lines[typ] = number
                implementation_files[typ] = str(path.relative_to(repo)) if path.is_relative_to(repo) else str(path)
                break

def category(name):
    if name in section_categories: return section_categories[name]
    for prefix, value in prefix_categories.items():
        if prefix in name: return value
    if any(token in name for token in ("synthetic", "ping_monitor", "browser_monitor", "api_monitor", "private_location")): return "synthetics"
    return "other"

def evidence(name, typ):
    operation = operations.get(name, "")
    tokens = re.findall(r"[A-Za-z_][A-Za-z0-9_]*", operation)
    exact = [token for token in tokens if token in schema_root_names]
    result = [{"source": "schema/introspection.json", "kind": "exact-operation-name", "name": token} for token in sorted(set(exact))]
    if typ in implementation_lines:
        result.append({"source": implementation_files[typ], "line": implementation_lines[typ], "kind": "implementation-source"})
    if not exact and tokens:
        result.append({"source": "README.md", "kind": "generic-operation-token", "name": tokens[0], "cautious": True})
    return result

def docs_for(cat):
    return [{"path": path, "baseline": manifest["baseline_id"], "source": "pinned official New Relic docs",
             "sourceUrl": source_urls[path], "sha256": manifest_artifacts[path]["sha256"]}
            for path, mapped_categories in sorted(mapped.items()) if cat in mapped_categories]

entries = []
for name in registered:
    cat = category(name)
    info = candidate_info.get(name, {})
    entries.append({"name": name, "status": "implemented", "category": cat, "registered": True,
                   "schemaEvidence": evidence(name, registered_types[registered.index(name)]), "documentation": docs_for(cat),
                   "parameters": info.get("parameters", []),
                   "safety": "write" if name.startswith(("create_", "update_", "delete_", "add_", "remove_", "replace_", "acknowledge_")) else "read",
                   "notes": "Registered by newrelic.Server.registerTools; implementation status is based on registration, not prose."})
for name in sorted(candidate_info):
    if name in registered: continue
    cat = category(name)
    entries.append({"name": name, "status": "documented-but-missing", "category": cat, "registered": False,
                   "schemaEvidence": evidence(name, ""), "documentation": docs_for(cat),
                   "parameters": candidate_info[name]["parameters"], "safety": candidate_info[name].get("type", "read"),
                   "notes": "Candidate appears in devdocs/SPEC_NERDGRAPH_TOOLS.md; no registration line was found. This is not a claim that the NerdGraph capability is absent."})
entries.sort(key=lambda item: item["name"])
result = {"baseline": manifest["baseline_id"], "region": manifest.get("region"), "registeredCount": len(registered),
          "registeredTools": sorted(registered), "entries": entries,
          "outOfScope": ["Live API calls and credential validation", "Capabilities not represented by the pinned schema or official-doc snapshot", "Tool implementation changes"]}
print(json.dumps(result, indent=2, sort_keys=True) + "\n")
PY
