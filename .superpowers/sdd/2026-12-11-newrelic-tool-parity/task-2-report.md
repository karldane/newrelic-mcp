# Task 2 — bounded read-only NerdGraph batch (historical/reference)

> Historical planning report. The generated parity inventory and the
> authoritative `SPEC_NERDGRAPH_TOOLS_NEXT.md` supersede its ranking table;
> consult those artifacts for current status and ordering.

## Decision

This specification selects **eight existing read-only MCP tools for contract
hardening and fixture coverage**. It does not add registrations or production
code. The historical snapshot reviewed 54 registered tools; every candidate already
registered in the inventory is either implemented or is a write operation.
Consequently, a “new” first batch would either duplicate an existing tool or
require undocumented schema assumptions. The selected names below are the
highest-value refinement batch. “Fully evidenced” in the original draft was
overbroad for known mismatch candidates (especially `list_workloads`); the
current inventory must be used for evidence and status decisions.

The 54-tool count predates the async NRQL registrations and is a historical
snapshot, not the current 56-tool registration count.

The source baseline is `newrelic-api-2026-12-11`, using the captured EU
introspection snapshot. Schema evidence distinguishes the exact root operation
`actor` from nested fields and object types; nested names below are not claimed
to be root operations.

## Ranking rationale

Ranking weighs (1) operational value, (2) breadth of reusable response
patterns, (3) completeness of pinned official documentation and schema evidence,
(4) compatibility with existing `actorGraphQuery`/`nerdGraphQuery` helpers, and
(5) low safety impact. All eight are read-only, `RiskLow`, `ImpactRead`,
`ResourceCost(2)`, and `PII(false)` in the current implementation. No
credential or live API validation is needed.

1. **`list_synthetic_monitors`** — common inventory entry point; exercises
   entity-search list handling and monitor-type normalization.
2. **`get_synthetic_monitor`** — high-value drill-down paired with (1);
   exercises GUID lookup and typed synthetic entity fields.
3. **`get_alert_policy`** — direct alert-policy lookup with a small stable
   response; useful for safe policy inspection.
4. **`list_nrql_alert_conditions`** — pairs with policy lookup and covers the
   alert-condition search response without mutation.
5. **`list_workflows`** — exposes notification routing inventory and pagination
   metadata through the existing account helper.
6. **`get_workflow`** — deterministic ID-filtered workflow drill-down and
   not-found behavior.
7. **`list_notification_channels`** — read-only notification inventory, useful
   before any future write work and a reusable entity-list fixture.
8. **`list_workloads`** — high-level service ownership/status inventory with a
   distinct account-scoped response shape.

`list_private_locations`, `list_destinations`, and `get_workload` are valid
follow-on refinements, but are held out to keep the first batch bounded. They
remain explicitly classified in the deferral section.

## Contracts

The response descriptions are the normalized MCP payloads currently exposed by
the tools (the implementation formats the selected GraphQL maps as text); the
fixture must preserve the named GraphQL fields so a future structured output
refinement cannot silently lose data.

### 1. `list_synthetic_monitors`

- **Parameters:** `account_id` (optional string; auto-detected when omitted),
  `limit` (optional number, positive maximum).
- **GraphQL evidence:** exact root `Query.actor` in
  `schema/introspection.json`; nested `Actor.entitySearch` and the
  `SyntheticMonitorEntityOutline` fields `guid`, `name`, `accountId`, and
  `monitorType`. Existing query uses `actor.entitySearch(queryBuilder:
  {domain: SYNTH, type: MONITOR})` and `actorGraphQuery`.
- **Response shape:** `{entities: [{guid, name, accountId, monitorType}]}`;
  empty/missing results produce the existing “No synthetic monitors found”
  text result.
- **Safety:** read-only; `RiskLow`, `ImpactRead`, resource cost 2, no PII.
- **Priority:** operational inventory and the canonical entity-list fixture.
- **Sources:** [overview](https://raw.githubusercontent.com/newrelic/docs-website/d78c5792e70dcb717e81aba51ff4f6cb4c1542ec/src/content/docs/apis/nerdgraph/examples/synthetics-api/overview.mdx),
  [ping monitor](https://raw.githubusercontent.com/newrelic/docs-website/d78c5792e70dcb717e81aba51ff4f6cb4c1542ec/src/content/docs/apis/nerdgraph/examples/synthetics-api/ping-monitor.mdx),
  schema `docs/newrelic-api/newrelic-api-2026-12-11/schema/introspection.json`.
- **Fixture:** `actor.entitySearch.results.entities` with two monitor outlines;
  empty `entities`; GraphQL error; omitted required account auto-detection
  failure.

### 2. `get_synthetic_monitor`

- **Parameters:** required `monitor_guid` string; optional `account_id` string.
- **GraphQL evidence:** exact root `actor`; nested `Actor.entity(guid:)` and
  `SyntheticMonitorEntityOutline` fields `guid`, `name`, `accountId`,
  `monitorType`. The full typed entity in the snapshot is
  `SyntheticMonitorEntity`, which additionally exposes `monitorId`,
  `monitoredUrl`, `period`, `reporting`, `tags`, and `monitorSummary`.
- **Response shape:** one monitor object with the four selected outline fields;
  absent entity returns the existing GUID-specific not-found text.
- **Safety:** read-only; `RiskLow`, `ImpactRead`, resource cost 2, no PII.
- **Priority:** safe drill-down paired with monitor inventory; no mutation or
  secure-credential access.
- **Sources:** same pinned synthetic overview and ping-monitor URLs as (1),
  plus the captured schema above.
- **Fixture:** `actor.entity` populated; `entity: null`; malformed/missing
  `monitor_guid`; GraphQL error.

### 3. `get_alert_policy`

- **Parameters:** required `policy_id` string; optional `account_id` string.
- **GraphQL evidence:** exact root `actor`; nested `Actor.account`,
  `Account.alerts`, and `AlertsAccountStitchedFields.policy`; response type
  `AlertsPolicy` fields `id`, `name`, and `incidentPreference` are present in
  the captured schema. Uses `nerdGraphQuery`.
- **Response shape:** `{policy: {id, name, incidentPreference}}`; null policy
  is a non-error “No alert policy found” result.
- **Safety:** read-only; `RiskLow`, `ImpactRead`, resource cost 2, no PII.
- **Priority:** direct policy inspection is a prerequisite for safe alert
  tooling and has a compact, stable fixture.
- **Sources:** [official alert policies](https://raw.githubusercontent.com/newrelic/docs-website/d78c5792e70dcb717e81aba51ff4f6cb4c1542ec/src/content/docs/apis/nerdgraph/examples/nerdgraph-api-alerts-policies.mdx),
  captured schema.
- **Fixture:** `actor.account.alerts.policy` object; null policy; missing ID;
  account-detection failure; GraphQL error.

### 4. `list_nrql_alert_conditions`

- **Parameters:** required `policy_id` string; optional `account_id` string.
- **GraphQL evidence:** exact root `actor`; nested `Account.alerts` and
  `AlertsAccountStitchedFields.nrqlConditionsSearch`, whose schema type is
  `AlertsNrqlConditionsSearchResultSet`; result entities use the
  `AlertsNrqlCondition` interface. Uses `nerdGraphQuery`.
- **Response shape:** a list/search result containing NRQL condition objects
  for the selected policy, preserving condition identifiers, names, enabled
  state, and NRQL fields returned by the existing selection; empty result is a
  normal empty response.
- **Safety:** read-only; `RiskLow`, `ImpactRead`, resource cost 2, no PII.
- **Priority:** highest-value read complement to policy lookup; validates the
  interface/list fixture without opening condition mutation scope.
- **Sources:** pinned [official alert policies](https://raw.githubusercontent.com/newrelic/docs-website/d78c5792e70dcb717e81aba51ff4f6cb4c1542ec/src/content/docs/apis/nerdgraph/examples/nerdgraph-api-alerts-policies.mdx),
  captured schema.
- **Fixture:** one condition, multiple conditions, empty result, null result
  container, malformed policy ID, and GraphQL error.

### 5. `list_workflows`

- **Parameters:** optional `account_id` string.
- **GraphQL evidence:** exact root `actor`; nested `Account.aiWorkflows`,
  `AiWorkflowsAccountStitchedFields.workflows`, and type
  `AiWorkflowsWorkflows`; selected fields are `entities { id name
  workflowEnabled }` and `totalCount`. Uses `nerdGraphQuery`.
- **Response shape:** `{workflows: [{id, name, workflowEnabled}], totalCount}`;
  empty/missing containers produce the existing no-workflows text.
- **Safety:** read-only; `RiskLow`, `ImpactRead`, resource cost 2, no PII.
- **Priority:** alert-routing inventory with a reusable paginated collection
  shape and no channel/workflow mutation.
- **Sources:** [official workflows](https://raw.githubusercontent.com/newrelic/docs-website/d78c5792e70dcb717e81aba51ff4f6cb4c1542ec/src/content/docs/apis/nerdgraph/examples/nerdgraph-api-workflows.mdx),
  captured schema.
- **Fixture:** two entities with `totalCount`; empty entities; missing
  `aiWorkflows`; GraphQL error.

### 6. `get_workflow`

- **Parameters:** required `workflow_id` string; optional `account_id` string.
- **GraphQL evidence:** exact root `actor`; nested workflow query with
  `filters: {id: ...}` and the same `AiWorkflowsWorkflows` type and fields as
  (5). Uses `nerdGraphQuery`.
- **Response shape:** one `{id, name, workflowEnabled}` object; no matching
  entity returns a workflow-specific not-found text.
- **Safety:** read-only; `RiskLow`, `ImpactRead`, resource cost 2, no PII.
- **Priority:** deterministic read-after-list path and a focused fixture for
  filter semantics.
- **Sources:** pinned official workflows URL and captured schema.
- **Fixture:** one matching entity; empty entities; missing workflow ID;
  GraphQL error.

### 7. `list_notification_channels`

- **Parameters:** optional `account_id` string.
- **GraphQL evidence:** exact root `actor`; nested `Account.aiNotifications`
  and `AiNotificationsAccountStitchedFields.channels`, type
  `AiNotificationsChannelsResponse`; selected entity fields are `id`, `name`,
  `type`, plus `totalCount`. Uses `nerdGraphQuery`.
- **Response shape:** `{entities: [{id, name, type}], totalCount}`.
- **Safety:** read-only; `RiskLow`, `ImpactRead`, resource cost 2, no PII.
- **Priority:** enables safe inspection of notification topology before any
  future write implementation; reuses the workflow collection fixture.
- **Sources:** pinned workflows topic (which documents channel queries),
  captured schema.
- **Fixture:** Slack and email channel entities; empty result; missing account
  container; GraphQL error.

### 8. `list_workloads`

- **Parameters:** optional `account_id` string.
- **GraphQL evidence:** exact root `actor`; nested `Account.workload` and
  `WorkloadAccountStitchedFields.collections`; the captured
  `WorkloadEntity` type provides `guid`, `name`, and `workloadStatus`-related
  fields. Existing query uses `workload { workloads { ... } }` and
  `nerdGraphQuery`.
- **Response shape:** `{workloads: [{guid, name, workloadStatus}]}`.
- **Safety:** read-only; `RiskLow`, `ImpactRead`, resource cost 2, no PII.
- **Priority:** high-level ownership/status view with no entity or workload
  mutation.
- **Sources:** [official workloads](https://raw.githubusercontent.com/newrelic/docs-website/d78c5792e70dcb717e81aba51ff4f6cb4c1542ec/src/content/docs/apis/nerdgraph/examples/nerdgraph-workloads-api-tutorials.mdx),
  captured schema.
- **Fixture:** populated workload list; empty list; missing account/workload
  container; GraphQL error.

## Deferred areas and rationale

The following are deliberately not silently omitted:

| Area | Classification | Reason deferred |
|---|---|---|
| Async/long-running NRQL | documented in the official introduction topic map; schema has `nrqlQueryProgress`/`queryProgress` types | No pinned async tutorial artifact or complete request/poll/terminal-response contract is in the reviewed topic map; do not infer one from type names. |
| Scorecards | documented topic-map link; mutation roots exist | No captured scorecard documentation/type contract for a read query; mutation roots are out of this read-only batch. |
| Teams | documented topic-map link; `entityManagementCreateTeam` and update roots exist | No captured teams tutorial artifact or stable read field contract. |
| Secrets management | documented topic-map link; secret mutation roots exist | Reads could expose sensitive material; no captured read contract and high security impact. All secret writes remain deferred. |
| Data management and log configuration | official introduction lists the areas; schema exposes account/mutation namespaces | No complete pinned area-specific query documentation in the reviewed artifacts; mutations are out of scope. |
| Logs/data queries | registered `search_logs` and `tail_logs` are read-only | No area-specific official artifact is recorded in the inventory, so they fail the complete-documentation gate for this specification. Existing tools are not duplicated or changed. |
| Synthetics private-location read | `list_private_locations` is implemented and documented | Held for the next bounded batch; its entity-search response is stable but not needed to validate the first eight contracts. |
| Notifications destinations read | `list_destinations` is implemented and documented | Held with private locations to control batch size. |
| Workload drill-down | `get_workload` is implemented and documented | Held with the follow-on read refinements; list coverage is sufficient for this batch. |
| Missing synthetic and alert candidates | documented-but-missing inventory entries | They are writes (`create_*`, `update_*`, `delete_*`, `mute_*`) and have no schema evidence in the reviewed inventory; explicitly excluded. |
| Existing dashboard, tags, service-level, entity, APM, infrastructure, trace, and basic NRQL reads | implemented/read or incomplete documentation evidence | No duplication is specified. Dashboard/tags/service-level reads can be refined in later batches where their pinned docs and typed response contracts are audited. |

## Validation commands

Run from `/tmp/newrelic-tool-parity`:

```sh
python3 -m json.tool docs/newrelic-api/tool-parity-2026-12-11.json >/dev/null
python3 -m json.tool docs/newrelic-api/tool-parity-topic-map.json >/dev/null
./scripts/newrelic-tool-parity.sh
go test ./...
git diff --check
git status --short
```

The first two commands validate the reviewed evidence inputs; the parity
script verifies the inventory extraction contract; Go tests are a regression
check only (this task adds no production code); and `git diff --check` guards
the specification formatting. No command contacts NerdGraph or reads
credentials.

## Scope guard

This report is specification-only. It intentionally does not modify the EU
baseline, inventory, topic map, production tools, tests, credentials, or
runtime behavior. The next implementation task should first confirm whether
the desired outcome is refinement of these existing names or a new, separately
evidenced capability batch.

## Round 1 fix report (2026-12-11)

The original round omitted the required project deliverables and overstated
the inventory as if it were the authoritative contract. The fix adds and
links [`devdocs/SPEC_NERDGRAPH_TOOLS_NEXT.md`](../../../../devdocs/SPEC_NERDGRAPH_TOOLS_NEXT.md),
which is now authoritative, and updates both inventory representations to
point to it.

The fix reconciles the four parameter discrepancies against the current Go
interfaces: `list_synthetic_monitors` keeps `account_id` and `limit` and
drops inventory-only `type`; `list_workflows`,
`list_notification_channels`, and `list_workloads` keep only `account_id` and
drop inventory-only `limit`. No future parameter is inferred. Every selected
entry now carries field/type-level schema paths, stable type names, the pinned
schema artifact path, baseline ID, and schema SHA-256.

The fix also makes the `list_nrql_alert_conditions` contract exact: the
schema-backed result is `nrqlConditions: [AlertsNrqlCondition!]!` with
non-null `id`, `name`, `enabled`, `nrql`, and `nrql.query`; absent nested maps,
empty lists, and zero decoded objects return the current text
`No alert conditions found`; GraphQL failures remain errors. It records that
the current query and OutputSchema request `critical`, which is absent from
the captured schema, so implementation is blocked until that selection is
removed or separately evidenced.

A reproducible integer ranking matrix is included in the authoritative spec.
The batch remains read-only with existing low-risk metadata, write protection,
explicit deferred areas, and no production or EU-baseline changes.

Fix validation from `/tmp/newrelic-tool-parity`:

```sh
python3 -m json.tool docs/newrelic-api/tool-parity-2026-12-11.json >/dev/null
python3 -m json.tool docs/newrelic-api/tool-parity-topic-map.json >/dev/null
python3 - <<'PY'
import hashlib, pathlib
p = pathlib.Path('docs/newrelic-api/newrelic-api-2026-12-11/schema/introspection.json')
assert hashlib.sha256(p.read_bytes()).hexdigest() == '57001079454220eddddeb2146fa9166c421329d3be5f22907d67009746a081ec'
PY
./scripts/newrelic-tool-parity.sh docs/newrelic-api/newrelic-api-2026-12-11 >/dev/null
go test ./...
git diff --check
```

## Round 2 fix report (2026-12-11)

The authoritative ranking table had two equal-score groups in non-alphabetical
order despite stating an alphabetical tie-break. The table now orders the
12-point group as `get_alert_policy`, `get_synthetic_monitor`,
`list_synthetic_monitors`, and the 11-point group as `get_workflow`,
`list_notification_channels`, `list_workflows`. The 10-point group was already
alphabetical. The JSON selected-tool reference and inventory Markdown now
repeat the same canonical order; scores and contracts are unchanged.
