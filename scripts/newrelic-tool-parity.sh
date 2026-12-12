#!/usr/bin/env bash
set -euo pipefail

markdown=false
if [[ "${1:-}" == "--markdown" ]]; then
    markdown=true
    shift
fi
baseline=${1:-}
if [[ -z "$baseline" || ! -d "$baseline" ]]; then
  echo "usage: $0 BASELINE_DIRECTORY" >&2
  exit 2
fi

repo_root=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
python3 - "$repo_root" "$baseline" "$markdown" <<'PY'
import json
import re
import sys
import hashlib
import os
from pathlib import Path

repo = Path(sys.argv[1])
baseline = Path(sys.argv[2]).resolve()
render_markdown = sys.argv[3] == "true"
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
disposition_path = repo / "docs" / "newrelic-api" / "tool-parity-dispositions.json"
disposition_data = json.loads(disposition_path.read_text(encoding="utf-8"))
if disposition_data.get("baseline") != manifest.get("baseline_id"):
    raise SystemExit("parity disposition baseline does not match selected baseline")
dispositions = disposition_data.get("tools", {})
tool_contract_path = repo / "docs" / "newrelic-api" / "tool-list-contracts-2026-12-12.json"
tool_contract_data = json.loads(tool_contract_path.read_text(encoding="utf-8"))
tool_contracts = {tool["name"]: tool for tool in tool_contract_data.get("tools", [])}
if tool_contract_data.get("registration_count") != len(registered) or set(tool_contracts) != set(registered):
    raise SystemExit("tool-list contract snapshot does not match registered tools")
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
    "nrql_query": "querying", "nrql_async_query": "querying", "nrql_query_progress": "querying", "cross_account_nrql": "querying",
    "list_applications": "apm", "list_teams": "teams", "get_apm_metrics": "apm", "get_application_metrics": "apm",
    "query_traces": "traces", "get_transaction_traces": "traces", "get_trace_details": "traces",
    "search_logs": "logs", "tail_logs": "logs", "get_infrastructure_metrics": "infrastructure",
    "list_cloud_providers": "cloud-integrations",
}
prefix_categories = {
    "alert": "alerting", "nrql_alert": "alerting", "synthetic": "synthetics",
    "private_location": "synthetics", "dashboard": "dashboards", "workflow": "workflows",
    "notification": "notifications", "destination": "notifications", "service_level": "service-levels",
    "entity_tag": "tags", "search_entity": "entities", "delete_entity": "entities", "workload": "workloads",
}
schema = json.loads((baseline / "schema" / "introspection.json").read_text(encoding="utf-8"))
schema_root_names = set()
schema_root_fields = {}
schema_root_field_paths = {}
schema_definition = schema.get("data", {}).get("__schema", {})
schema_types = {item.get("name"): item for item in schema_definition.get("types", [])
                 if isinstance(item, dict) and isinstance(item.get("name"), str)}

def schema_field(type_name, field_name):
    type_definition = schema_types.get(type_name)
    if not type_definition:
        raise SystemExit(f"schema type missing for cloud provider contract: {type_name}")
    for field in type_definition.get("fields", []) or []:
        if isinstance(field, dict) and field.get("name") == field_name:
            return field
    raise SystemExit(f"schema field missing for cloud provider contract: {type_name}.{field_name}")

def cloud_provider_contract_evidence():
    chain = [
        ("Actor", "account"),
        ("Account", "cloud"),
        ("CloudAccountFields", "providers"),
    ]
    result = []
    for type_name, field_name in chain:
        field = schema_field(type_name, field_name)
        result.append({"source": "schema/introspection.json", "kind": "nested-schema-field",
                       "name": field_name, "path": f"__schema.types[name={type_name}].fields[name={field_name}]",
                       "type": field.get("type", {})})
    for field_name in ("id", "name", "slug"):
        field = schema_field("CloudProvider", field_name)
        result.append({"source": "schema/introspection.json", "kind": "nested-schema-field",
                       "name": field_name, "path": f"__schema.types[name=CloudProvider].fields[name={field_name}]",
                       "type": field.get("type", {})})
    return result
for root_kind in ("queryType", "mutationType"):
    root = schema_definition.get(root_kind) or {}
    root = schema_types.get(root.get("name"), root)
    for field in root.get("fields", []) or []:
        if isinstance(field, dict) and isinstance(field.get("name"), str):
            schema_root_names.add(field["name"])
            schema_root_fields[field["name"]] = field
            schema_root_field_paths[field["name"]] = f"__schema.{root_kind}.fields[name={field['name']}]"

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
    explicit = {
        "create_email_channel": "notifications", "create_slack_channel": "notifications",
        "create_webhook_channel": "notifications",
        "delete_notification_channel": "notifications", "list_notification_channels": "notifications",
        "list_destinations": "notifications", "search_entities": "entities",
        "list_log_parsing_rules": "logs", "list_data_partition_rules": "logs",
    }
    if name in explicit: return explicit[name]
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
    for token in sorted(set(exact)):
        result.append({"source": "schema/introspection.json", "kind": "schema-field",
                       "path": schema_root_field_paths.get(token, f"__schema.root.fields[name={token}]"), "name": token,
                       "type": schema_root_fields.get(token, {}).get("type", {})})
    if typ in implementation_lines:
        result.append({"source": implementation_files[typ], "line": implementation_lines[typ], "kind": "implementation-source"})
    if name == "list_cloud_providers":
        result.extend(cloud_provider_contract_evidence())
    if not exact and tokens:
        result.append({"source": "README.md", "kind": "generic-operation-token", "name": tokens[0], "cautious": True})
    return result

def status_for(name, exact, docs, registered):
    audited = dispositions.get(name)
    if audited:
        return audited["status"]
    if not registered:
        return "documented-but-missing"
    if name == "list_workloads":
        return "partial"
    if exact and docs:
        return "implemented"
    return "partial"

def docs_for(cat):
    return [{"path": path, "baseline": manifest["baseline_id"], "source": "pinned official New Relic docs",
             "sourceUrl": source_urls[path], "sha256": manifest_artifacts[path]["sha256"]}
            for path, mapped_categories in sorted(mapped.items()) if cat in mapped_categories]

entries = []
for name in registered:
    cat = category(name)
    info = candidate_info.get(name, {})
    tool_contract = tool_contracts[name]
    parameters = sorted(tool_contract.get("inputSchema", {}).get("properties", {}))
    tool_evidence = evidence(name, registered_types[registered.index(name)])
    docs = docs_for(cat)
    exact = [item for item in tool_evidence if item["kind"] == "exact-operation-name"]
    notes = "Registered by newrelic.Server.registerTools; status requires schema and documentation evidence."
    if name == "list_workloads":
        notes += " Known EU schema mismatch: current workload fields are deprecated/unproven; follow up by validating collection/collections against a refreshed contract before changing the tool."
    entry = {"name": name, "status": status_for(name, exact, docs, True), "category": cat, "registered": True,
                    "schemaEvidence": tool_evidence, "documentation": docs,
                    "parameters": parameters,
                    "safety": "write" if name.startswith(("create_", "update_", "delete_", "add_", "remove_", "replace_", "acknowledge_")) else "read",
                    "notes": notes}
    if name in dispositions:
        entry["auditDisposition"] = dispositions[name]
        entry["notes"] = dispositions[name]["finding"]
    entries.append(entry)
for name in sorted(candidate_info):
    if name in registered: continue
    cat = category(name)
    entry = {"name": name, "status": status_for(name, [], docs_for(cat), False), "category": cat, "registered": False,
                    "schemaEvidence": evidence(name, ""), "documentation": docs_for(cat),
                    "parameters": candidate_info[name]["parameters"], "safety": candidate_info[name].get("type", "read"),
                    "notes": "Candidate appears in devdocs/SPEC_NERDGRAPH_TOOLS.md; no registration line was found. This is not a claim that the NerdGraph capability is absent."}
    if name in dispositions:
        entry["auditDisposition"] = dispositions[name]
        entry["notes"] = dispositions[name]["finding"]
    entries.append(entry)
entries.sort(key=lambda item: item["name"])
result = {"baseline": manifest["baseline_id"], "region": manifest.get("region"), "registeredCount": len(registered),
          "registeredTools": sorted(registered), "entries": entries,
          "toolContractSnapshot": {"snapshotId": tool_contract_data.get("snapshot_id"),
                                   "path": str(tool_contract_path.relative_to(repo)),
                                   "sourceCommit": tool_contract_data.get("source_commit"),
                                   "capturedAt": tool_contract_data.get("captured_at"),
                                   "registrationCount": tool_contract_data.get("registration_count"),
                                   "sha256": hashlib.sha256(tool_contract_path.read_bytes()).hexdigest()},
          "outOfScope": ["Live API calls and credential validation", "Capabilities not represented by the pinned schema or official-doc snapshot", "Tool implementation changes"]}
if not render_markdown:
    print(json.dumps(result, indent=2, sort_keys=True), end="\n")
else:
    audit_date = result["baseline"].removeprefix("newrelic-api-")
    print(f"# New Relic NerdGraph tool parity inventory ({audit_date})\n\nBaseline: `{result['baseline']}` (`{result['region']}` schema). Registered tools measured from `newrelic/newrelic.go`: **{result['registeredCount']}** (including async NRQL, Teams, cloud, and other read tools).\n\nThe complete tool-by-tool audit, corrective contracts, missing candidates, and external hosted-MCP distinctions are specified in `devdocs/SPEC_NERDGRAPH_PARITY.md`.\n\nThe JSON file is the canonical deterministic record; this table is rendered from the same generated entries. Registration is separate from semantic status. Status overrides are evidence-reviewed in `docs/newrelic-api/tool-parity-dispositions.json`. Documentation evidence is fail-closed against the checked-in topic map, baseline filesystem, manifest paths, source URLs, and checksums.\n\n| Name | Status | Category | Registered | Schema/implementation evidence | Documentation | Safety | Audit finding |\n|---|---|---|---:|---|---|---|---|")
    for entry in result["entries"]:
        evidence_text = ", ".join((item.get("name") or item.get("path") or item.get("source", "")) + (f":{item['line']}" if "line" in item else "") for item in entry["schemaEvidence"]) or "none recorded"
        docs_text = ", ".join(f"{doc['path']} ({doc['sha256'][:12]})" for doc in entry["documentation"]) or "none recorded"
        registered_text = "yes" if entry["registered"] else "no"
        audit_text = entry.get("auditDisposition", {}).get("finding", "—").replace("|", "\\|").replace("\n", " ")
        print(f"| `{entry['name']}` | {entry['status']} | {entry['category']} | {registered_text} | {evidence_text} | {docs_text} | {entry['safety']} | {audit_text} |")
    print(f"\n## Evidence and scope\n\n- **Registered:** {result['registeredCount']} unique tool names extracted from Go registration calls; the count is independent of README prose.\n- **Status:** `implemented` means no known contract defect was recorded in the complete audit; `partial` means the contract is incomplete or evidence-limited; `incorrectly-implemented` means runtime behavior contradicts the documented/schema contract; `documented-but-missing` means a candidate is unregistered, not that NerdGraph lacks the capability.\n- **Out of scope:** live API calls, credential validation, and account/permission semantics not established by the pinned schema/docs snapshot.")
PY
