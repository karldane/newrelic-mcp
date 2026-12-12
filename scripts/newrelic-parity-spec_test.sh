#!/usr/bin/env bash
set -euo pipefail

repo_root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
spec_file="$repo_root/devdocs/SPEC_NERDGRAPH_PARITY.md"
inventory_file="$repo_root/docs/newrelic-api/tool-parity-2026-12-12.json"
tool_contract_file="$repo_root/docs/newrelic-api/tool-list-contracts-2026-12-12.json"

if [[ ! -f "$spec_file" ]]; then
  echo "missing authoritative parity spec: devdocs/SPEC_NERDGRAPH_PARITY.md" >&2
  exit 1
fi

python3 - "$spec_file" "$inventory_file" "$tool_contract_file" "$repo_root" <<'PY'
import json
import re
import sys
from pathlib import Path

spec_path, inventory_path, tool_contract_path, repo_root = map(Path, sys.argv[1:])
text = spec_path.read_text(encoding="utf-8")
inventory = json.loads(inventory_path.read_text(encoding="utf-8"))
tool_contract = json.loads(tool_contract_path.read_text(encoding="utf-8"))
entries = inventory.get("entries", [])
registered = set(inventory.get("registeredTools", []))
contract_tools = tool_contract.get("tools", [])
contract_names = {tool.get("name") for tool in contract_tools}
if tool_contract.get("registration_count") != inventory.get("registeredCount") or contract_names != registered:
    raise SystemExit("tool-list contract snapshot does not match the registered tool inventory")

sections = re.split(r"^### Tool: `([^`]+)`$", text, flags=re.MULTILINE)
headings = sections[1::2]
if len(headings) != len(set(headings)):
    raise SystemExit("parity spec contains duplicate tool sections")
by_name = {sections[i]: sections[i + 1] for i in range(1, len(sections), 2)}

names = {entry.get("name") for entry in entries}
if None in names:
    raise SystemExit("inventory entry missing name")
missing = sorted(names - set(by_name))
extra = sorted(set(by_name) - names)
if missing or extra:
    raise SystemExit(f"spec/inventory coverage mismatch: missing={missing}; extra={extra}")

required_labels = (
    "**Registration:**",
    "**Parity status:**",
    "**Safety:**",
    "**Official documentation:**",
    "**Schema evidence:**",
    "**Current contract:**",
    "**Account/region behavior:**",
    "**Existing test evidence:**",
    "**Required disposition:**",
    "**Verification cases:**",
)
for name in sorted(names):
    body = by_name[name]
    absent = [label for label in required_labels if label not in body]
    if absent:
        raise SystemExit(f"tool {name} missing required spec fields: {absent}")
    if name in registered and "TestServerInitializesMetadataForAllRegisteredTools" not in body:
        raise SystemExit(f"tool {name} missing all-tool metadata initialization test evidence")

delete_entity = by_name["delete_entity"]
if "forceDelete: Boolean!" not in delete_entity or "default `false`" not in delete_entity:
    raise SystemExit("delete_entity contract must document the schema default and the explicit MCP confirmation input")

get_workload = by_name["get_workload"]
if "WorkloadEntity.workloadStatus: WorkloadStatus" not in get_workload or "not schema-valid" in get_workload:
    raise SystemExit("get_workload schema evidence must follow the WorkloadEntity inline fragment")

for name in ("list_alerts", "list_cloud_providers", "create_workflow", "get_alert_policy"):
    account_tool = by_name[name]
    if "Optional `account_id` is used when supplied" not in account_tool:
        raise SystemExit(f"{name} must document the handler's account selection behavior")

if len(registered) != inventory.get("registeredCount"):
    raise SystemExit(f"inventory registration count is inconsistent: {inventory.get('registeredCount')} vs {len(registered)}")
if not registered.issubset(names):
    raise SystemExit(f"registered inventory names missing from spec: {sorted(registered - names)}")

actionable = sorted(
    f"{entry.get('name')}={entry.get('status')}"
    for entry in entries
    if entry.get("registered") and entry.get("status") in {"partial", "incorrectly-implemented"}
)
if actionable:
    raise SystemExit("registered actionable parity gaps remain: " + ", ".join(actionable))

dispositions_path = repo_root / "docs/newrelic-api/tool-parity-dispositions.json"
dispositions = json.loads(dispositions_path.read_text(encoding="utf-8"))
for tool_name, disposition in dispositions.get("tools", {}).items():
    if tool_name not in by_name:
        raise SystemExit(f"audited disposition missing spec section: {tool_name}")
    if f"**Parity status:** `{disposition['status']}`" not in by_name[tool_name]:
        raise SystemExit(f"parity status mismatch between disposition and spec: {tool_name}")

print(f"parity spec coverage: PASS ({len(registered)} registered, {len(names)-len(registered)} candidates)")
PY
