# NerdGraph tools next: bounded read-only refinement batch

> **Historical batch plan (superseded, 2026-12-12):** this document records an
> earlier eight-tool refinement. Some contracts and status claims below were
> superseded by the all-58-tool audit; use [`SPEC_NERDGRAPH_PARITY.md`](SPEC_NERDGRAPH_PARITY.md)
> and the [current parity inventory](../docs/newrelic-api/tool-parity-2026-12-12.md)
> for current behavior and implementation disposition.

**Status:** historical refinement proposal, not current contract
**Baseline:** `newrelic-api-2026-12-12` (EU schema carried forward)
**Schema artifact:** `docs/newrelic-api/newrelic-api-2026-12-12/schema/introspection.json`
**Schema SHA-256:** `57001079454220eddddeb2146fa9166c421329d3be5f22907d67009746a081ec`

The current server has **58 registered tools**, including async NRQL, Teams,
and cloud-provider tools. `list_workloads` remains `partial`:
the legacy `workloads`/`workloadStatus` fields are deprecated or unproven in
the pinned EU schema, so its follow-up must validate the schema-backed
`collection`/`collections` contract before claiming implementation parity.

This batch refines eight already-registered read-only tools. It MUST NOT add a
second registration for any name. It MUST NOT add mutations, bypass
`writeEnabled`, use credentials, or change the EU baseline. The implementation
currently returns text; the response contracts below describe the GraphQL
fields that text formatting must preserve and the existing `OutputSchema`
shape where one is exposed.

## Reproducible ranking

Scores are integers from the following fixed matrix: value (0–5), evidence
completeness (0–3), helper reuse (0–2), safety (0–2), and implementation
mismatch penalty (0–3). Total = value + evidence + helper + safety − penalty.
Evidence is 3 only when the pinned official topic artifact and field/type-level
schema evidence are both present. Safety is 2 for read-only, low-risk,
non-PII operations. Ties are resolved by tool name alphabetically.

| Rank | MCP tool | Value | Evidence | Helper | Safety | Penalty | Total | Decision |
|---:|---|---:|---:|---:|---:|---:|---:|---|
| 1 | `get_alert_policy` | 5 | 3 | 2 | 2 | 0 | **12** | refine current interface |
| 2 | `get_synthetic_monitor` | 5 | 3 | 2 | 2 | 0 | **12** | refine current interface |
| 3 | `list_synthetic_monitors` | 5 | 3 | 2 | 2 | 0 | **12** | refine current interface |
| 4 | `list_nrql_alert_conditions` | 5 | 3 | 2 | 2 | 2 | **10** | refine; remove schema-invalid selection before implementation |
| 5 | `get_workflow` | 4 | 3 | 2 | 2 | 0 | **11** | refine current interface |
| 6 | `list_notification_channels` | 4 | 3 | 2 | 2 | 0 | **11** | refine current interface |
| 7 | `list_workflows` | 4 | 3 | 2 | 2 | 0 | **11** | refine current interface |
| 8 | `list_workloads` | 4 | 3 | 2 | 2 | 1 | **10** | refine parameters; verify query field before implementation |

The selected parameter decision is deliberately conservative: where inventory
listed `limit` or `type` but the current Go `Schema()` does not accept or use
it, the contract is **current interface refinement**, not a future parameter
addition. Those parameters are not silently invented. Future pagination/filter
parameters require a separately evidenced implementation change.

## Shared safety contract

Every selected tool has `RiskLow`, `ImpactRead`, resource cost 2, and
`PII(false)` in the current implementation. Every tool uses account
auto-detection where `account_id` is optional, and every required identifier
must be rejected when empty. GraphQL errors remain errors; null/missing nested
containers follow each contract's explicit no-result behavior. No selected
operation is permitted to call a mutation.

## Authoritative tool contracts

Schema paths use `__schema.queryType.fields[name=actor] -> Actor`, then the
named fields/types below. `schema/introspection.json` means the pinned artifact
above; the checksum and baseline at the top apply to every entry.

### 1. `list_synthetic_monitors` (rank 1)

- **Parameters:** `account_id?: string`, `limit?: number`. `type` is **not**
  part of the current interface: inventory had it, but `ListSyntheticMonitorsTool.Schema`
  and `Handle` only implement `account_id` and `limit`.
- **Current query/helper:** `actor.entitySearch(queryBuilder: {domain: SYNTH,
  type: MONITOR})`, through `actorGraphQuery`.
- **Schema evidence:** `Actor.entitySearch -> EntitySearch`; `EntitySearch.results
  -> EntitySearchResult`; `EntitySearchResult.entities -> [EntityOutline]`;
  inline `SyntheticMonitorEntityOutline` fields `guid: EntityGuid`,
  `name: String`, `accountId: Int`, `monitorType: SyntheticMonitorType`.
- **Response:** current text formatter receives
  `{entities: [{guid, name, accountId, monitorType}]}`. Empty, missing
  `entitySearch`, missing `results`, or zero entities returns exactly
  `No synthetic monitors found`. Current `OutputSchema` names `entities` as an
  array with those four fields.
- **Official source:** pinned synthetic overview and ping-monitor artifacts
  recorded in the inventory.
- **Fixtures:** populated two-entity result; empty entities; missing result;
  GraphQL error; account auto-detection failure.

### 2. `get_synthetic_monitor` (rank 2)

- **Parameters:** required `monitor_guid: string`; optional `account_id: string`.
- **Current query/helper:** `actor.entity(guid: monitor_guid)` with an inline
  `SyntheticMonitorEntityOutline` fragment, through `actorGraphQuery`.
- **Schema evidence:** `Actor.entity -> Entity`; inline
  `SyntheticMonitorEntityOutline.guid`, `name`, `accountId`, and `monitorType`
  with the types listed above. Full `SyntheticMonitorEntity` additionally
  exposes `monitorId`, `monitoredUrl`, `period`, `reporting`, `tags`, and
  `monitorSummary`, but the current query does not select them.
- **Response:** one formatted object containing the four selected fields. A
  null/missing `entity` returns `Monitor with GUID '<id>' not found`.
  Current `OutputSchema` describes those four fields; it does not promise the
  additional full-entity fields.
- **Official source:** pinned synthetic overview and ping-monitor artifacts.
- **Fixtures:** populated entity; `entity: null`; missing GUID; GraphQL error.

### 3. `get_alert_policy` (rank 3)

- **Parameters:** required `policy_id: string`; optional `account_id: string`.
- **Current query/helper:** `actor.account(id).alerts.policy(id)` through
  `nerdGraphQuery`.
- **Schema evidence:** `Actor.account -> Account`; `Account.alerts ->
  AlertsAccountStitchedFields`; `AlertsAccountStitchedFields.policy ->
  AlertsPolicy`; `AlertsPolicy.id: ID!`, `name: String!`,
  `incidentPreference: AlertsIncidentPreference!`.
- **Response:** current text formatter receives `{policy: {id, name,
  incidentPreference}}`. A null/missing `alerts` or `policy` map returns
  `No alert policy found`. `OutputSchema` describes the `policy` object with
  those three fields.
- **Official source:** pinned `nerdgraph-api-alerts-policies.md`.
- **Fixtures:** populated policy; null policy; missing policy ID; account
  detection failure; GraphQL error.

### 4. `list_nrql_alert_conditions` (rank 4)

- **Parameters:** required `policy_id: string`; optional `account_id: string`.
- **Current query/helper:** `actor.account(id).alerts.nrqlConditionsSearch(
  filter: {policyId})`, through `nerdGraphQuery`.
- **Schema evidence:** `AlertsAccountStitchedFields.nrqlConditionsSearch ->
  AlertsNrqlConditionsSearchResultSet`; `nrqlConditions: [AlertsNrqlCondition!]!`,
  `totalCount: Int!`, `nextCursor: String`; `AlertsNrqlCondition.id: ID!`,
  `name: String!`, `enabled: Boolean!`, `nrql: AlertsNrqlConditionQuery!`;
  `AlertsNrqlConditionQuery.query: Nrql!`. The captured schema has **no
  `critical` field on `AlertsNrqlCondition`**.
- **Exact response contract:** for a schema-valid query, the selected GraphQL
  map is `alerts.nrqlConditionsSearch.nrqlConditions`, a non-null list whose
  elements have `id`, `name`, `enabled`, and `nrql.query`; `nrql` and `query`
  are non-null by schema. `alerts` may be absent/null in the decoded map;
  `nrqlConditionsSearch` may be absent/null; either yields the exact text
  `No alert conditions found`. A present empty list, a list containing no map
  objects, or a zero post-filter list also yields that text. A populated list
  is passed to `formatResults` as text. GraphQL errors are returned as errors.
  The current `OutputSchema` advertises `nrqlConditions[]` with `id`, `name`,
  `enabled`, `nrql.query`, and optional-looking `critical.thresholdDuration`
  and `critical.duration`; because the current query also requests
  `critical`, this is a **known implementation/schema mismatch**. The next
  implementation must either remove `critical` from both query and output
  contract or supply a captured schema artifact that proves it; this
  specification chooses the schema-valid four-field contract and does not
  authorize a mutation or a speculative field.
- **Official source:** pinned `nerdgraph-api-alerts-policies.md`.
- **Fixtures:** one valid condition; multiple conditions; `alerts: null`;
  `nrqlConditionsSearch: null`; empty non-null list; missing policy ID; GraphQL
  error. Include a regression fixture proving the query does not request
  `critical` until schema evidence changes.

### 5. `list_workflows` (rank 5)

- **Parameters:** `account_id?: string` only. Inventory's `limit` is not
  current: `ListWorkflowsTool.Schema` and `Handle` do not accept/use it.
- **Current query/helper:** `actor.account(id).aiWorkflows.workflows` through
  `nerdGraphQuery`, selecting `entities { id name workflowEnabled }` and
  `totalCount`.
- **Schema evidence:** `Account.aiWorkflows -> AiWorkflowsAccountStitchedFields`;
  `workflows -> AiWorkflowsWorkflows`; `entities: [AiWorkflowsWorkflow!]!`,
  `totalCount: Int!`; `AiWorkflowsWorkflow.id: ID!`, `name: String!`,
  `workflowEnabled: Boolean!`.
- **Response:** current formatter receives `{workflows: [{id, name,
  workflowEnabled}], totalCount}`. Missing containers or zero entities return
  `No workflows found`; current `OutputSchema` exposes both array and count.
  `nextCursor` is schema-available but not selected or parameterized.
- **Official source:** pinned `nerdgraph-api-workflows.md`.
- **Fixtures:** two entities/count; empty entities; missing account/workflow
  container; GraphQL error.

### 6. `get_workflow` (rank 6)

- **Parameters:** required `workflow_id: string`; optional `account_id: string`.
- **Current query/helper:** same `AiWorkflowsWorkflows`, with
  `filters: {id: workflow_id}`, through `nerdGraphQuery`.
- **Schema evidence:** same fields and non-null types as `list_workflows`;
  filter is documented by the pinned workflow artifact.
- **Response:** first entity is formatted as `{id, name, workflowEnabled}`.
  Missing containers, empty entities, or no match returns
  `Workflow '<id>' not found`; current `OutputSchema` describes those fields.
- **Official source:** pinned `nerdgraph-api-workflows.md`.
- **Fixtures:** one match; empty list; missing ID; GraphQL error.

### 7. `list_notification_channels` (rank 7)

- **Parameters:** `account_id?: string` only. Inventory's `limit` is not
  current: `ListNotificationChannelsTool.Schema` and `Handle` do not accept/use
  it.
- **Current query/helper:** `actor.account(id).aiNotifications.channels` through
  `nerdGraphQuery`, selecting `entities { id name type }` and `totalCount`.
- **Schema evidence:** `Account.aiNotifications ->
  AiNotificationsAccountStitchedFields`; `channels ->
  AiNotificationsChannelsResponse`; `entities: [AiNotificationsChannel!]!`,
  `totalCount: Int!`, `errors: [AiNotificationsResponseError!]!`;
  `AiNotificationsChannel.id: ID!`, `name: String!`, `type:
  AiNotificationsChannelType!`.
- **Response:** current formatter receives `{entities: [{id, name, type}],
  totalCount}`. Missing containers or zero entities return
  `No notification channels found`; current `OutputSchema` exposes entities
  and totalCount. The schema's `errors` and `nextCursor` are not currently
  selected and are not promised by this batch.
- **Official source:** pinned workflow artifact, which documents channel
  queries.
- **Fixtures:** Slack/email entities; empty entities; missing container;
  response errors; GraphQL error.

### 8. `list_workloads` (rank 8)

- **Parameters:** `account_id?: string` only. Inventory's `limit` is not
  current: `ListWorkloadsTool.Schema` and `Handle` do not accept/use it.
- **Current query/helper:** implementation currently sends
  `actor.account(id).workload.workloads { guid name workloadStatus }` through
  `nerdGraphQuery`.
- **Schema evidence:** `Account.workload -> WorkloadAccountStitchedFields`;
  the captured type exposes `collection: WorkloadCollection` and
  `collections: [WorkloadCollectionWithoutStatus!]`, not a `workloads` field;
  `WorkloadCollection` has non-null `guid: EntityGuid`, `name: String!`, and
  `status: WorkloadWorkloadStatus!`; `WorkloadWorkloadStatus.value:
  WorkloadStatusValue!` and `summary: String`.
- **Reconciliation decision:** preserve the current one-parameter interface
  and do not invent `limit`. The current query/response (`workloads[]` with
  `workloadStatus`) is not proven by this EU schema snapshot and must be
  schema-validated before implementation. This batch authorizes only a future
  refinement to a schema-backed `collection`/`collections` contract; it does
  not authorize changing production code in Task 2.
- **Response target:** once aligned, expose schema-backed workload collection
  identity/status fields; until then, current text behavior is the existing
  implementation only and is not a new parity promise.
- **Official source:** pinned workloads tutorial artifact.
- **Fixtures:** current implementation response for regression; schema-backed
  `collection` response; missing workload container; GraphQL error. A failing
  schema validation must block implementation rather than be hidden.

## Explicit deferrals

Async NRQL, scorecard reads, teams, secrets, data-management/log-configuration
reads, and any area without a complete pinned official artifact plus stable
field/type evidence are deferred. `list_private_locations`,
`list_destinations`, and `get_workload` are documented read follow-ons held out
for batch size. All documented-but-missing synthetic/alert/workflow candidates
are writes and remain deferred. Existing dashboard, tags, service-level,
entity, APM, infrastructure, trace, and log tools are not duplicated; areas
without complete topic artifacts remain outside this contract.

## Pinned official source URLs

These are the exact raw URLs recorded by the reviewed inventory (all at the
same pinned docs commit); no floating documentation URL is used by this spec.

- Alerting: `https://raw.githubusercontent.com/newrelic/docs-website/d78c5792e70dcb717e81aba51ff4f6cb4c1542ec/src/content/docs/apis/nerdgraph/examples/nerdgraph-api-alerts-policies.mdx`
- Synthetics overview: `https://raw.githubusercontent.com/newrelic/docs-website/d78c5792e70dcb717e81aba51ff4f6cb4c1542ec/src/content/docs/apis/nerdgraph/examples/synthetics-api/overview.mdx`
- Synthetics ping monitor: `https://raw.githubusercontent.com/newrelic/docs-website/d78c5792e70dcb717e81aba51ff4f6cb4c1542ec/src/content/docs/apis/nerdgraph/examples/synthetics-api/ping-monitor.mdx`
- Workflows and notification channel queries: `https://raw.githubusercontent.com/newrelic/docs-website/d78c5792e70dcb717e81aba51ff4f6cb4c1542ec/src/content/docs/apis/nerdgraph/examples/nerdgraph-api-workflows.mdx`
- Workloads: `https://raw.githubusercontent.com/newrelic/docs-website/d78c5792e70dcb717e81aba51ff4f6cb4c1542ec/src/content/docs/apis/nerdgraph/examples/nerdgraph-workloads-api-tutorials.mdx`

## Validation and implementation gate

From `/tmp/newrelic-tool-parity`:

```sh
python3 -m json.tool docs/newrelic-api/tool-parity-2026-12-12.json >/dev/null
python3 -m json.tool docs/newrelic-api/tool-parity-topic-map.json >/dev/null
python3 - <<'PY'
import hashlib, pathlib
p = pathlib.Path('docs/newrelic-api/newrelic-api-2026-12-12/schema/introspection.json')
assert hashlib.sha256(p.read_bytes()).hexdigest() == '57001079454220eddddeb2146fa9166c421329d3be5f22907d67009746a081ec'
PY
./scripts/newrelic-tool-parity.sh docs/newrelic-api/newrelic-api-2026-12-12 >/dev/null
go test ./...
git diff --check
```

The spec/source-link check must confirm every URL is the pinned official source
recorded by the inventory and the schema checksum matches. No validation
command contacts NerdGraph or reads credentials.
