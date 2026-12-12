#!/usr/bin/env python3
"""Render the authoritative New Relic tool parity specification from pinned evidence."""

from __future__ import annotations

import json
import re
from pathlib import Path


ROOT = Path(__file__).resolve().parents[1]
BASELINE_ID = "newrelic-api-2026-12-12"
BASELINE = ROOT / "docs/newrelic-api" / BASELINE_ID
INVENTORY_PATH = ROOT / "docs/newrelic-api/tool-parity-2026-12-12.json"
CONTRACT_PATH = ROOT / "docs/newrelic-api/tool-list-contracts-2026-12-12.json"
DISPOSITION_PATH = ROOT / "docs/newrelic-api/tool-parity-dispositions.json"
TOPIC_MAP_PATH = ROOT / "docs/newrelic-api/tool-parity-topic-map.json"
HISTORICAL_PATH = ROOT / "devdocs/SPEC_NERDGRAPH_TOOLS.md"

inventory = json.loads(INVENTORY_PATH.read_text(encoding="utf-8"))
contract_snapshot = json.loads(CONTRACT_PATH.read_text(encoding="utf-8"))
dispositions = json.loads(DISPOSITION_PATH.read_text(encoding="utf-8"))["tools"]
topic_map = json.loads(TOPIC_MAP_PATH.read_text(encoding="utf-8"))
manifest = json.loads((BASELINE / "manifest.json").read_text(encoding="utf-8"))
schema = json.loads((BASELINE / "schema/introspection.json").read_text(encoding="utf-8"))["data"]["__schema"]
schema_types = {item["name"]: item for item in schema.get("types", []) if item.get("name")}
tools_by_name = {item["name"]: item for item in contract_snapshot["tools"]}

if inventory.get("baseline") != BASELINE_ID or topic_map.get("baseline_id") != BASELINE_ID:
    raise SystemExit("parity artifacts do not share the selected baseline")
registered_names = set(inventory.get("registeredTools", []))
if contract_snapshot.get("registration_count") != len(registered_names) or set(tools_by_name) != registered_names:
    raise SystemExit("tools/list snapshot does not match the unique registration inventory")
if set(inventory.get("registeredTools", [])) != set(tools_by_name):
    raise SystemExit("tools/list snapshot differs from the canonical registration inventory")


def type_name(type_ref: dict | None) -> str:
    if not type_ref:
        return "?"
    kind = type_ref.get("kind")
    if kind == "NON_NULL":
        return type_name(type_ref.get("ofType")) + "!"
    if kind == "LIST":
        return "[" + type_name(type_ref.get("ofType")) + "]"
    return type_ref.get("name") or "?"


def named_type(type_ref: dict | None) -> str | None:
    while type_ref and type_ref.get("kind") in {"NON_NULL", "LIST"}:
        type_ref = type_ref.get("ofType")
    return type_ref.get("name") if type_ref else None


def argument_type_text(argument: dict) -> str:
    value = f"`{argument['name']}: {type_name(argument.get('type'))}`"
    if argument.get("defaultValue") is not None:
        value += f" (default `{argument['defaultValue']}`)"
    nested_name = named_type(argument.get("type"))
    nested = schema_types.get(nested_name or "", {})
    if nested.get("kind") == "INPUT_OBJECT":
        nested_fields = ", ".join(f"{field['name']}: {type_name(field.get('type'))}" for field in nested.get("inputFields", []) or [])
        value += f" {{{nested_fields}}}"
    return value


def fields_of(type_name_value: str, kind: str) -> list[dict]:
    definition = schema_types.get(type_name_value, {})
    return definition.get("inputFields" if kind == "input" else "fields", []) or []


def root_operation(operation: str) -> tuple[str, str] | None:
    match = re.search(r"`([^`]+)`", operation or "")
    if not match:
        return None
    raw = match.group(1).strip()
    if raw.startswith("NRQL via"):
        return None
    if raw.startswith("actor."):
        return "query", raw
    if re.fullmatch(r"[A-Za-z_][A-Za-z0-9_]*", raw):
        return "mutation", raw
    return None


def path_evidence(operation: str) -> str:
    resolved = root_operation(operation)
    if not resolved:
        return "No concrete GraphQL field path recorded in README; see the handler audit below."
    root_kind, raw = resolved
    type_hints = re.findall(r"\(([A-Za-z_][A-Za-z0-9_]*)\)", operation)
    root_name = schema.get("queryType" if root_kind == "query" else "mutationType", {}).get("name", "?")
    current_type = root_name
    chain = []
    for component in raw.split("."):
        current = schema_types.get(current_type, {})
        field = next((item for item in current.get("fields", []) or [] if item.get("name") == component), None)
        if not field:
            for hinted_type in type_hints:
                hinted = schema_types.get(hinted_type, {})
                implements = {item.get("name") for item in hinted.get("interfaces", []) or []}
                possible_types = {item.get("name") for item in current.get("possibleTypes", []) or []}
                hinted_field = next((item for item in hinted.get("fields", []) or [] if item.get("name") == component), None)
                if hinted_field and (current_type in implements or hinted_type in possible_types):
                    chain.append(f"`... on {hinted_type}`")
                    current_type = hinted_type
                    current = hinted
                    field = hinted_field
                    break
        if not field:
            attempted = " -> ".join(chain + [f"{current_type}.{component} (NOT IN PINNED SCHEMA)"])
            return f"`{raw}` is **not schema-valid**: {attempted}."
        entry = f"`{current_type}.{component}: {type_name(field.get('type'))}`"
        args = field.get("args", []) or []
        if args:
            arg_text = ", ".join(argument_type_text(arg) for arg in args)
            entry += f" (arguments: {arg_text})"
        if field.get("isDeprecated"):
            reason = field.get("deprecationReason") or "deprecated; no reason supplied"
            entry += f" **DEPRECATED** ({reason})"
        chain.append(entry)
        current_type = named_type(field.get("type")) or "?"
    return "GraphQL path: " + " → ".join(chain) + "."


def operation_field_signature(operation_name: str) -> str:
    root_type = schema_types.get(schema.get("mutationType", {}).get("name", ""), {})
    field = next((item for item in root_type.get("fields", []) or [] if item.get("name") == operation_name), None)
    if not field:
        return f"`{operation_name}` is absent from `RootMutationType` in the pinned EU schema."
    args = ", ".join(argument_type_text(arg).strip("`") for arg in field.get("args", []) or [])
    result = f"`RootMutationType.{operation_name}({args}): {type_name(field.get('type'))}`"
    if field.get("isDeprecated"):
        result += f" — deprecated: {field.get('deprecationReason') or 'no reason supplied'}"
    return result


def property_summary(properties: dict, required: list[str] | None = None) -> str:
    required = set(required or [])
    if not properties:
        return "none"
    rows = []
    for name in sorted(properties):
        prop = properties[name]
        details = [prop.get("type", "object")]
        if name in required:
            details.append("required")
        if "default" in prop:
            details.append("default=" + json.dumps(prop["default"], ensure_ascii=False))
        if prop.get("enum"):
            details.append("enum=" + ", ".join(map(str, prop["enum"])))
        description = prop.get("description")
        suffix = f" — {description}" if description else ""
        rows.append(f"`{name}` ({'; '.join(details)}){suffix}")
    return "; ".join(rows)


def output_summary(tool: dict) -> str:
    output = tool.get("outputSchema") or {}
    props = output.get("properties") or {}
    if not props:
        return "No outputSchema is advertised in the captured tools/list contract."
    return property_summary(props, output.get("required", []))


def source_index() -> tuple[dict[str, tuple[str, str, int]], dict[str, str]]:
    sources: dict[str, tuple[str, str, int]] = {}
    registered_types = re.findall(r"RegisterTool\(&([A-Za-z0-9_]+)\{", (ROOT / "newrelic/newrelic.go").read_text())
    type_to_name: dict[str, str] = {}
    for path in sorted((ROOT / "newrelic").glob("*.go")):
        text = path.read_text(encoding="utf-8")
        for typ, name in re.findall(r'func \(t \*([A-Za-z0-9_]+)\) Name\(\) string\s*\{\s*return "([^"]+)"', text):
            type_to_name[typ] = name
    for typ in registered_types:
        name = type_to_name.get(typ)
        if not name:
            continue
        for path in sorted((ROOT / "newrelic").glob("*.go")):
            text = path.read_text(encoding="utf-8")
            match = re.search(rf"func \(t \*{re.escape(typ)}\) Handle\([^\n]*", text)
            if match:
                line = text.count("\n", 0, match.start()) + 1
                sources[name] = (typ, str(path.relative_to(ROOT)), line)
                break
    return sources, type_to_name


SOURCES, _ = source_index()


def observed_handler_strings(name: str) -> tuple[str, str]:
    source = SOURCES.get(name)
    if not source:
        return "not registered", "not registered"
    typ, relative, _ = source
    text = (ROOT / relative).read_text(encoding="utf-8")
    match = re.search(rf"func \(t \*{re.escape(typ)}\) Handle\([^\n]*", text)
    if not match:
        return "not found", "not found"
    next_func = re.search(r"\nfunc ", text[match.start() + 1 :])
    body = text[match.start() : match.start() + 1 + next_func.start()] if next_func else text[match.start() :]
    text_values = re.findall(r"framework\.TextResult\((?:fmt\.Sprintf\()?\s*`([^`]+)`|framework\.TextResult\((?:fmt\.Sprintf\()?\s*\"([^\"]*)\"", body)
    empty_values = sorted({a or b for a, b in text_values if (a or b).lower().startswith(("no ", "workflow '", "monitor with", "dashboard with", "entity '", "trace details for", "transaction traces for"))})
    error_values = sorted(set(re.findall(r"fmt\.Errorf\(\"([^\"]+)\"", body)))
    return (", ".join(f"`{item}`" for item in empty_values) or "No explicit empty-result literal detected; see the linked handler.",
            ", ".join(f"`{item}`" for item in error_values) or "Errors propagate from the shared GraphQL/client helper or validation branch.")


def handler_body(name: str) -> str:
    source = SOURCES.get(name)
    if not source:
        return ""
    typ, relative, _ = source
    text = (ROOT / relative).read_text(encoding="utf-8")
    match = re.search(rf"func \(t \*{re.escape(typ)}\) Handle\([^\n]*", text)
    if not match:
        return ""
    next_func = re.search(r"\nfunc ", text[match.start() + 1 :])
    return text[match.start() : match.start() + 1 + next_func.start()] if next_func else text[match.start() :]


def account_region_behavior(name: str, tool: dict | None, entry: dict) -> str:
    if not tool:
        return "No current account/region contract exists because the candidate is unregistered. Future inputs must follow the typed operation arguments; the only pinned schema is EU while runtime region is configured by the server."
    properties = tool.get("inputSchema", {}).get("properties", {})
    body = handler_body(name)
    has_single_account = "account_id" in properties
    has_multiple_accounts = "account_ids" in properties
    account_helper = r"(?:getOrDetectAccountID(?:Int32)?|resolveAccountIDInt32|alertAccountID)"
    runtime_detection = bool(re.search(
        rf"\b{account_helper}\s*\(\s*ctx\s*,(?:\s*(?:t\.)?client\s*,)?\s*accountID\s*\)", body
    ))
    if has_multiple_accounts:
        behavior = "`account_ids` is the declared cross-account selector; no single-account autodetection is implied."
    elif has_single_account and runtime_detection:
        operation = ""
        readme = (ROOT / "README.md").read_text(encoding="utf-8")
        row = re.search(rf"^\|\s*`{re.escape(name)}`\s*\|[^\n]*", readme, re.MULTILINE)
        if row:
            columns = [part.strip() for part in row.group(0).strip().strip("|").split("|")]
            operation = columns[2] if len(columns) >= 3 else ""
        resolved = root_operation(operation)
        mutation_has_account = False
        if resolved and resolved[0] == "mutation":
            mutation_root = schema_types.get(schema.get("mutationType", {}).get("name", ""), {})
            mutation = next((field for field in mutation_root.get("fields", []) or [] if field.get("name") == resolved[1]), None)
            mutation_has_account = any(arg.get("name") == "accountId" for arg in (mutation or {}).get("args", []) or [])
        if "actor.entity" in operation or (resolved and resolved[0] == "mutation" and not mutation_has_account):
            behavior = "Optional `account_id` is read by the handler for account autodetection/validation but is not part of the GraphQL operation; the operation is GUID/root-field scoped rather than account-scoped."
        else:
            behavior = "Optional `account_id` is used when supplied; omission selects/caches the first accessible account returned for the API key."
    elif has_single_account:
        behavior = "`account_id` is declared, but the handler does not call the shared account auto-detection helper; confirm behavior in the source link before treating it as an account selector."
    elif runtime_detection:
        behavior = "The handler attempts to read an undeclared optional `account_id`; the captured MCP schema does not advertise it, so callers should treat the API-key default account as the supported contract."
    elif "actor.entity" in (entry.get("notes", "") + " "):
        behavior = "No account input is declared; entity lookup is by GUID."
    else:
        behavior = "No explicit account input is declared; account behavior follows the GraphQL path and API-key permissions."
    return f"{behavior} Runtime region is selected by server configuration; only the EU schema is pinned here."


def existing_test_evidence(name: str) -> str:
    matches = []
    registered_type = SOURCES.get(name, ("", "", 0))[0]
    for path in sorted((ROOT / "newrelic").glob("*_test.go")):
        text = path.read_text(encoding="utf-8")
        if path.name != "newrelic_test.go" and (name in text or (registered_type and registered_type in text)):
            matches.append(f"[`{path.relative_to(ROOT)}`](../{path.relative_to(ROOT)})")
    metadata = "`TestServerInitializesMetadataForAllRegisteredTools` in `newrelic/newrelic_test.go` covers registration and metadata initialization for every tool."
    if matches:
        return metadata + " Tool-specific test files: " + ", ".join(matches) + "."
    if name in SOURCES:
        return metadata + " No tool-specific test file directly mentions this registration; required cases below are acceptance coverage, not claimed existing coverage."
    return "No existing test file covers this unregistered candidate; required cases below are proposed acceptance coverage."


def docs_markdown(entry: dict) -> str:
    docs = entry.get("documentation", [])
    if not docs:
        return "No mapped official document; absence from the docs map is not proof of API absence."
    items = []
    for doc in docs:
        local = f"../docs/newrelic-api/{BASELINE_ID}/{doc['path']}"
        items.append(f"[`{doc['path']}`]({local}) (SHA-256 `{doc['sha256']}`; [pinned source]({doc['sourceUrl']}))")
    return "\n".join(f"- {item}" for item in items)


def safety_markdown(tool: dict | None, entry: dict) -> str:
    if not tool:
        return f"Historical proposed class: `{entry.get('safety', 'unclassified')}`. This is not a live safety profile; define a current `EnforcerProfile` before implementation."
    profile = tool.get("_meta", {}).get("enforcer_profile", {})
    annotations = tool.get("annotations", {})
    keys = ("risk_level", "impact_scope", "resource_cost", "pii_exposure", "idempotent", "approval_req")
    profile_text = ", ".join(f"`{key}={profile.get(key, 'unspecified')}`" for key in keys)
    return f"Captured `EnforcerProfile`: {profile_text}. MCP hints: `readOnlyHint={annotations.get('readOnlyHint', 'unspecified')}`, `destructiveHint={annotations.get('destructiveHint', 'unspecified')}`, `idempotentHint={annotations.get('idempotentHint', 'unspecified')}`. Mutations are disabled unless the server is started with `--write-enabled`; tool metadata is not a substitute for server-side write gating."


def tool_entry(entry: dict) -> str:
    name = entry["name"]
    tool = tools_by_name.get(name)
    audit = dispositions.get(name, {})
    status = entry["status"]
    result = [f"### Tool: `{name}`", "", f"- **Registration:** {'registered' if entry['registered'] else 'not registered'} in the {inventory['registeredCount']}-tool server.",
              f"- **Parity status:** `{status}`.", f"- **Safety:** {safety_markdown(tool, entry)}"]
    if tool:
        input_schema = tool.get("inputSchema", {})
        result.append(f"- **Current contract:** MCP input properties: {property_summary(input_schema.get('properties', {}), input_schema.get('required', []))}. Runtime handler returns `TextResult`; advertised OutputSchema top-level properties: {output_summary(tool)}. Full nested input/output JSON Schema is in [`{CONTRACT_PATH.relative_to(ROOT)}`](../docs/newrelic-api/tool-list-contracts-2026-12-12.json), entry `{name}`. OutputSchema metadata does not prove the handler emits structured content.")
        operation = next((item.get("name", "") for item in entry.get("schemaEvidence", []) if item.get("kind") == "exact-operation-name"), "")
        readme = (ROOT / "README.md").read_text(encoding="utf-8")
        row = re.search(rf"^\|\s*`{re.escape(name)}`\s*\|[^\n]*", readme, re.MULTILINE)
        operation_description = ""
        if row:
            columns = [part.strip() for part in row.group(0).strip().strip("|").split("|")]
            if len(columns) >= 3:
                operation_description = columns[2]
        operation = operation_description or operation
        result.append(f"- **Schema evidence:** {path_evidence(operation)}")
    else:
        result.append(f"- **Historical proposed inputs:** `{', '.join(entry.get('parameters', [])) or 'not specified'}`; these are legacy proposal names, not an MCP input schema. The exact upstream contract must use the current typed root arguments shown below.")
        result.append("- **Current contract:** none; the tool is not registered, so no current MCP input/output schema or runtime response exists.")
        candidate_ops = CANDIDATE_OPERATIONS.get(name, [])
        if candidate_ops:
            signatures = "; ".join(operation_field_signature(op) for op in candidate_ops)
            result.append(f"- **Schema evidence:** {signatures}")
        else:
            result.append("- **Schema evidence:** no operation is approved by the pinned schema/docs evidence; see disposition.")
    result.append(f"- **Account/region behavior:** {account_region_behavior(name, tool, entry)}")
    result.append(f"- **Official documentation:**\n{docs_markdown(entry)}")
    source = SOURCES.get(name)
    if source:
        _, file, line = source
        result.append(f"- **Current implementation:** [`{file}:{line}`](../{file}#L{line}); shared client error handling is described in the cross-cutting contract.")
        empty_text, errors = observed_handler_strings(name)
        result.append(f"- **Observed empty/missing behavior:** {empty_text}")
        result.append(f"- **Observed validation/error prefixes:** {errors}")
    else:
        result.append("- **Current implementation:** none; this candidate is not registered.")
    result.append(f"- **Existing test evidence:** {existing_test_evidence(name)}")
    if audit:
        result.append(f"- **Audit finding:** {audit['finding']}")
        result.append(f"- **Required disposition:** {audit['requiredDisposition']}")
        cases = audit["verificationCases"]
    elif entry["registered"]:
        result.append("- **Required disposition:** No additional parity correction was identified in this static audit. Preserve the captured tool contract; this status is not a claim of live-account verification or exhaustive behavioral test coverage.")
        cases = ["populated/success response", "empty/null response", "missing required input", "transport or GraphQL error"]
        if entry.get("safety") == "write":
            cases.extend(["write disabled", "write enabled with API success", "API-level mutation errors"])
    else:
        result.append("- **Audit finding:** Historical unregistered candidate. Its absence from this server is not evidence that New Relic lacks the capability.")
        result.append("- **Required disposition:** Confirm the typed input, account scope, return/error behavior, and safety profile before registration; do not copy the historical generic operation name without schema validation.")
        cases = ["schema-valid operation and argument set", "permission/API error", "empty or not-found result"]
    result.append(f"- **Verification cases:** {'; '.join(cases)}")
    result.append("")
    return "\n".join(result)


CANDIDATE_OPERATIONS = {
    "create_private_location": ["syntheticsCreatePrivateLocation"],
    "create_scripted_api_monitor": ["syntheticsCreateScriptApiMonitor"],
    "create_scripted_browser_monitor": ["syntheticsCreateScriptBrowserMonitor"],
    "create_simple_browser_monitor": ["syntheticsCreateSimpleBrowserMonitor"],
    "create_webhook_channel": ["aiNotificationsCreateChannel"],
    "delete_alert_condition": ["alertsConditionDelete"],
    "mute_alert_condition": ["alertsMutingRuleCreate", "alertsMutingRuleUpdate", "alertsMutingRuleDelete"],
    "test_workflow": ["aiWorkflowsTestWorkflow"],
    "update_alert_condition": ["alertsNrqlConditionStaticUpdate", "alertsNrqlConditionBaselineUpdate"],
    "update_synthetic_monitor": [
        "syntheticsUpdateSimpleMonitor", "syntheticsUpdateSimpleBrowserMonitor",
        "syntheticsUpdateScriptApiMonitor", "syntheticsUpdateScriptBrowserMonitor",
        "syntheticsUpdateStepMonitor", "syntheticsUpdateCertCheckMonitor",
        "syntheticsUpdateBrokenLinksMonitor", "syntheticsUpdatePrivateLocation",
    ],
}


CAPABILITY_DISPOSITIONS = {
    "alerting": "Policy and NRQL-condition reads/writes use the pinned operations. Acknowledgment and violation reads remain explicitly unsupported; direct-condition muting remains deferred because muting-rule operations are not a one-to-one condition-mute contract.",
    "apm": "Application listing is bounded and account-scoped with entitySearch. APM metrics use bounded Transaction NRQL; application metrics require app_name, and both use validated duration/account inputs and query variables.",
    "dashboards": "Dashboard metadata and widget edits use read/merge/write to preserve existing pages/widgets; get_dashboard_data executes each supported widget NRQL query for the requested duration. Live URLs and snapshots remain outside the registered tool set.",
    "cloud-integrations": "`list_cloud_providers` is read-only and schema-backed. Authentication/link/configure/disable/unlink operations exist in NerdGraph but are write-side integration management and deferred pending explicit account/credential/safety contracts.",
    "data-management": "Historical/streaming export and data-access-control topics are documented but are data-egress/governance capabilities, not current MCP parity scope; handle as separate, permission-reviewed work.",
    "entities": "Entity search uses the schema-valid freeform query/options arguments; entity deletion exposes the forceDelete decision and reports per-entity failures. Entity collections and relationship management are separate documented capabilities, deferred.",
    "infrastructure": "Infrastructure metrics use the documented `SystemSample` event and validated metric fields, enum values, duration, and entity filters. Cloud-provider enumeration is separately supported.",
    "hosted-mcp": "The official hosted New Relic MCP catalog is a separate MCP tool interface with mixed authentication. Its tool reference explicitly classifies notebook `search_notebooks` and `get_notebook` as OAuth-only; these names are not NerdGraph operations evidenced for this API-key-based standalone server.",
    "logs": "`search_logs` accepts a constrained documented filter grammar; `tail_logs` honors include_timestamp and caps the result count. Parsing-rule and data-partition-rule reads are registered with data-minimized selections; configuration writes remain deferred as high-impact data-routing changes.",
    "notifications": "Channel mutations use typed inputs, channel deletion uses channelId, and channel/destination/workflow lists expose counts. Webhook channel creation and workflow testing are registered; unimplemented destination mutation/testing surfaces remain out of scope unless separately evidenced.",
    "querying": "Synchronous/asynchronous NRQL and progress are registered. Preserve account scoping, query timeouts/limits, and PII metadata; require GraphQL variables for interpolated external values and respect pinned usage/concurrency limits.",
    "scorecards": "Scorecard APIs are documented and present in entity-management schema, but have no registered tool contract in this parity batch; defer pending product-scope and write-safety design.",
    "secrets": "Secure-credential operations are documented for synthetics and schema-backed, but no current MCP tool exists. Defer until secret transport, redaction, PII exposure, and write confirmation are explicitly designed.",
    "service-levels": "Reads and create/update operations map to the pinned entityGuid/id and typed indicator inputs with validated objective windows and targets.",
    "traces": "Bounded Span queries and trace-ID detail lookup are implemented. The unsupported error_only Span filter is rejected; transaction-trace breakdown and alert-violation contracts remain unsupported where pinned evidence is insufficient.",
    "synthetics": "Entity-search lists are bounded and account-scoped; private location and monitor create/update operations use typed schema inputs. Secure-credential writes and generic monitor updates remain deferred; transaction-specific trace data is unsupported.",
    "tags": "Get/add/remove/replace are registered and map to current tagging schema operations. Keep entity identifiers and tag values safely encoded and preserve mutation errors.",
    "workflows": "List/get expose workflow metadata through typed filters. Create/update/delete use typed inputs, preserve destinations on name-only updates, require an explicit channel-deletion choice, and test_workflow uses the schema-backed test operation.",
    "workloads": "`get_workload` uses a GUID lookup; `list_workloads` uses documented entitySearch filtering for the validated account and WORKLOAD type with a bounded limit.",
    "teams": "`list_teams` uses the documented entity-management search path; no write operations are in this batch.",
}


def capability_section() -> str:
    lines = ["## Official capability and topic disposition", "", "Each topic below is present in the pinned topic map. A documented NerdGraph field is evidence of an API surface, not automatic authorization to add a tool. Hosted MCP, key-based NerdGraph, and unrelated high-impact products remain distinct.", "", "| Topic | Pinned official artifacts | Disposition |", "|---|---|---|"]
    for topic, paths in topic_map.get("categories", {}).items():
        artifacts = ", ".join(f"`{path}`" for path in paths)
        disposition = CAPABILITY_DISPOSITIONS.get(topic, "Documented capability reviewed; no matching server tool or actionable parity gap was established in this pass. Keep deferred/out of scope until an API-key NerdGraph operation, schema fields, and use case are evidenced.")
        lines.append(f"| `{topic}` | {artifacts} | {disposition} |")
    lines.extend(["", "### Log-configuration read tools (implemented)", "", "The pinned baseline exposes `actor.account(id: Int!).logConfigurations.parsingRules` and `dataPartitionRules`; both read-only tools are registered. Parsing-rule results retain the documented rule fields while excluding creator/updater identity. Data-partition results omit deprecated `matchingCriteria` and creator/updater identity. Empty/null containers and GraphQL errors are covered by local tests. Writes that change routing, retention, or partitions remain deferred as high-impact data-routing changes.", "", "The focused design note [`log-configuration-read-tools-design.md`](../docs/newrelic-api/log-configuration-read-tools-design.md) is supporting material; the pinned schema, official docs, runtime snapshot, and tests are authoritative.", "", "### Hosted New Relic MCP boundary", "", "The hosted tool reference is a separate MCP interface with mixed authentication. Its OAuth-only section explicitly lists notebook `search_notebooks` and `get_notebook`; those names are not NerdGraph operations for this API-key server and do not appear as `documented-but-missing` inventory candidates. They remain **deferred/out of scope**, along with secure credential writes and high-impact export/access-control/cloud-write/scorecard surfaces, pending API-key evidence and reviewed safety contracts.", ""])
    return "\n".join(lines)


def main() -> None:
    schema_artifact = next((item for item in manifest.get("artifacts", []) if item["path"] == "schema/introspection.json"), {})
    lines = [
        "# New Relic NerdGraph MCP parity specification", "",
        f"> **Status:** authoritative documentation baseline for the {inventory['registeredCount']} registered tools and {len(inventory['entries']) - inventory['registeredCount']} historical unregistered candidates. No production Go behavior is changed by this specification.", "",
        "## Purpose and status semantics", "",
        "This is the evidence-backed contract/disposition record after implementation Tasks 1–8. `implemented` means no known discrepancy remains in the pinned static contract and regression coverage; it does not mean live-account verification. `unsupported` means a registered handler fails explicitly because the advertised operation lacks sufficient API-key schema/docs evidence. `deferred` means the capability is intentionally outside this server's current authorization/safety scope. `documented-but-missing` means a historical candidate is unregistered; it does **not** prove New Relic lacks the capability. No registered tool should remain `partial` or `incorrectly-implemented`.", "",
        "## Pinned evidence", "",
        f"- Official documentation repository: `{manifest['docs_repository']}` at commit `{manifest['docs_commit']}`; baseline ID `{BASELINE_ID}`.",
        f"- EU GraphQL introspection: [`schema/introspection.json`](../docs/newrelic-api/{BASELINE_ID}/schema/introspection.json), SHA-256 `{schema_artifact.get('sha256', 'not recorded')}`. This artifact was carried forward byte-for-byte; it is not a new live schema capture.",
        f"- Exact local MCP `tools/list` contract snapshot: [`{CONTRACT_PATH.relative_to(ROOT)}`](../docs/newrelic-api/tool-list-contracts-2026-12-12.json), snapshot `{contract_snapshot['snapshot_id']}`, source commit `{contract_snapshot['source_commit']}`, captured `{contract_snapshot['captured_at']}`, SHA-256 `{inventory['toolContractSnapshot']['sha256']}`. It contains {contract_snapshot['registration_count']} input schemas, output schemas, annotations, and safety profiles; capture made no New Relic API call.",
        f"- Canonical deterministic inventory: [`tool-parity-2026-12-12.json`](../docs/newrelic-api/tool-parity-2026-12-12.json) and rendered [Markdown](../docs/newrelic-api/tool-parity-2026-12-12.md). The inventory is regenerated from the pinned manifest, topic map, Go registrations, status dispositions, and MCP snapshot.",
        "- Each listed official page is linked to its local pinned copy and commit-pinned raw source with SHA-256 in the corresponding tool entry.", "",
        "## Cross-cutting runtime contract", "",
        "- The server sends NerdGraph GraphQL to the configured US/EU/JP endpoint with an API key. The only schema baseline used here is EU; account-specific live behavior and US/JP schema drift are not established by this pass.",
        "- When an optional account ID is omitted, `Client.getOrDetectAccountID` uses the first account returned for the key and caches it. A supplied account ID is used where the GraphQL operation accepts it; several GUID/entity operations only perform this detection/validation and do not scope their subsequent request by account.",
        "- Registered mutations are protected by the server's `writeEnabled` gate, disabled by default. The captured safety profile is recorded per tool but is not a replacement for the gate or a human confirmation policy.",
        "- Shared query helpers reject transport/GraphQL errors and absent data. `rawGraphQuery` rejects GraphQL errors with an uncertain-mutation-outcome message and explicitly says not to retry automatically. Per-tool application-level error arrays may also be checked; see each handler and tests.",
        "- MCP handlers return text results. Captured `OutputSchema` is metadata and must not be mistaken for proof of structured runtime content. Empty-result text and error prefixes are recorded from the current handler where detectable.",
        "- GraphQL external values should be passed as typed variables and identifiers validated, rather than interpolated into query documents. Preserve PII/risk/resource/idempotency metadata captured in `tools/list` and test write-disabled and uncertain-outcome behavior.", "",
        "## Inventory summary", "",
        f"Registered: **{inventory['registeredCount']}**. Historical candidates: **{len(inventory['entries']) - inventory['registeredCount']}**.", "",
        "| Disposition | Count |", "|---|---:|"]
    counts = {}
    for entry in inventory["entries"]:
        counts[entry["status"]] = counts.get(entry["status"], 0) + 1
    for status in ("implemented", "unsupported", "deferred", "documented-but-missing", "partial", "incorrectly-implemented"):
        lines.append(f"| `{status}` | {counts.get(status, 0)} |")
    lines.extend(["", "## Per-tool contracts and dispositions", "", "Input/output summaries are emitted from the exact tools/list snapshot. Required markers are contract properties from that capture; full nested JSON Schema is retained in the linked snapshot. GraphQL type wrappers (`!`, `[]`) and deprecations come from the immutable EU introspection artifact.", ""])
    for entry in inventory["entries"]:
        lines.append(tool_entry(entry))
    lines.append(capability_section())
    lines.extend(["## Final implementation status", "",
                  "Tasks 1–8 completed the actionable schema-backed contracts and added regression tests using local HTTP fixtures only. Remaining registered unsupported operations fail explicitly. Remaining deferred capabilities are outside the current API-key evidence or safety scope; they are not classified as actionable implementation gaps.",
                  "", "### Remaining unsupported registered tools", "",
                  "- `acknowledge_alert_violation`: no supported API-key acknowledgment operation is established by the pinned schema/docs.",
                  "- `get_alert_violations`: the pinned baseline does not establish the advertised event and field contract.",
                  "- `get_transaction_traces`: the pinned trace docs do not establish the legacy slow-transaction breakdown fields.",
                  "", "### Deferred capabilities", "",
                  "Hosted OAuth-only notebook tools, direct alert-condition mute, the generic synthetic-monitor update alias, secure-credential writes, historical/streaming data export, data-access-control, cloud writes, scorecards, and muting-rule semantics remain deferred until API-key applicability and reviewed permission/safety contracts are established.",
                  "", "## Scope boundaries", "",
                  "No live New Relic calls, credentials, mutation executions, or account-permission claims were used. Implementation is validated against the pinned EU schema/docs and local test fixtures; the EU schema artifact and checksum remain unchanged. Re-capture and approve a schema separately if a future API change requires it.", ""])
    print("\n".join(lines).rstrip())


if __name__ == "__main__":
    main()
