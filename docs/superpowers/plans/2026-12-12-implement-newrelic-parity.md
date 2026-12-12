# New Relic Parity Implementation Plan

> **For agentic workers:** Execute inline with `superpowers:executing-plans`; every implementation task uses TDD and ends with a local commit. Push only at the named verified checkpoints on `feat/newrelic-tool-parity`.

**Goal:** Implement every actionable contract in `devdocs/SPEC_NERDGRAPH_PARITY.md`, with schema-valid behavior and tests, while making explicitly unsupported/deferred operations fail or remain unregistered instead of claiming false parity.

**Architecture:** Keep the existing Go MCP server and helpers. Implement each NerdGraph call against the pinned EU schema using GraphQL variables for external inputs; preserve the server's write gate and safety profiles. Split changes by domain, then regenerate the runtime tool-contract snapshot, parity inventory, and final status dispositions from the completed implementation.

**Tech Stack:** Go, `httptest`, current `mcp-framework`, pinned NerdGraph EU introspection/docs, Python parity/spec generators.

**Spec:** `devdocs/SPEC_NERDGRAPH_PARITY.md` (authoritative implementation authority); pinned baseline `docs/newrelic-api/newrelic-api-2026-12-12/`.

## Global Constraints

- Preserve write protection: mutations remain disabled by default; no handler may report success without a confirmed mutation response.
- Use only the captured EU schema and official docs pinned at `2d7945a5678785ab85c6afadc8be262ddddb6c80`; do not change the EU schema artifact or checksum.
- Use GraphQL variables for user-controlled identifiers, strings, filters, and NRQL wherever the client permits; validate numeric IDs and bounded values before network calls.
- Preserve EnforcerProfile safety/idempotency/PII metadata and make new tools write-gated with appropriate risk/impact.
- Do not implement hosted OAuth-only notebook tools or the spec's deferred high-impact data export/access-control, cloud-write, scorecard, secret-write, or alert-muting surfaces without new approval/evidence.
- No live New Relic calls or credentials in tests; use `httptest` fixtures and schema-backed query assertions.
- Finish with `go test ./... -cover` at or above 80%, `go vet ./...`, parity/spec tests, and verified docs/schema checksums.

## Review Focus

- Opaque IDs or NRQL containing quotes, backslashes, newlines, or GraphQL metacharacters must be encoded as variables, not interpolated into documents (Tasks 1, 3, 4, 6).
- Dashboard metadata edits and workflow name edits must preserve existing pages/widgets/destinations unless the caller explicitly requests replacement/deletion (Tasks 2, 4).
- A write response with GraphQL errors or application-level errors must never be reported as success or retried automatically (Tasks 2–5).
- Empty/null entity lists and optional account IDs must have stable, documented behavior; entity GUID operations must not pretend `account_id` scopes an account-global query (Tasks 1, 5, 7).
- Unsupported surfaces (acknowledgment, violations, generic workload listing, generic condition mute, dashboard widget data if deprecated) must fail explicitly or be marked deprecated/unregistered rather than emit fabricated success (Tasks 2, 3, 7, 8).

---

## File Structure

- `newrelic/entity_ops_tools.go`, `newrelic/newrelic_tools.go`, `newrelic/synthetics_tools.go`: entity search, list scoping, bounds, and query filters.
- `newrelic/dashboard_crud_tools.go`, `newrelic/dashboard_crud_tools_test.go`: dashboard preservation, widget writes, and widget-data behavior/deprecation.
- `newrelic/alert_policy_tools.go`, `newrelic/newrelic_tools.go`, `newrelic/alert_policy_tools_test.go`, `newrelic/write_tools_test.go`: alert condition/violation contracts and explicit unsupported behavior.
- `newrelic/service_levels_tools.go`, `newrelic/service_levels_tools_test.go`: service-level input mapping.
- `newrelic/notifications_tools.go`, `newrelic/notifications_tools_test.go`, `newrelic/workflows_tools.go`, `newrelic/workflows_tools_test.go`: typed notification/workflow mutations and output metadata.
- `newrelic/synthetics_tools.go`, `newrelic/synthetic_monitor_crud_tools.go`, `newrelic/synthetics_tools_test.go`: typed monitor/private-location operations.
- `newrelic/async_nrql_tools.go`, `newrelic/newrelic.go`, `newrelic/log_query.go`, `newrelic/telemetry_validation.go`, and corresponding `_test.go` files (including `newrelic/telemetry_contracts_test.go`): safe NRQL/trace/log/APM/infrastructure behavior.
- New `newrelic/log_configuration_tools.go` and `newrelic/log_configuration_tools_test.go`: read-only log parsing/data partition inspection.
- `newrelic/workloads_tools.go`, `newrelic/workloads_tools_test.go`: supported workload list behavior or explicit unsupported/deprecated handling.
- `docs/newrelic-api/tool-list-contracts-2026-12-12.json`, `tool-parity-dispositions.json`, inventory files, `devdocs/SPEC_NERDGRAPH_PARITY.md`, and generator tests: refreshed only after implementation tasks settle.

## Checkpoint Strategy

- **Checkpoint 0 (baseline):** push the already verified specification commit before implementation.
- **Checkpoint A (P0 correctness):** after Tasks 1–3, run focused and full tests, commit, and push.
- **Checkpoint B (write safety and missing mutations):** after Tasks 4–5, run tests/vet/coverage, commit, and push.
- **Checkpoint C (bounded reads and final contract):** after Tasks 6–8, regenerate artifacts, run the full gate, commit, and push.
- Never push a failing or unverified checkpoint. Keep the known deferred/OAuth-only surfaces out of these pushes unless their spec disposition changes.

## Tasks

### Task 1: Schema-valid entity search and bounded lists

**Files:** `newrelic/entity_ops_tools.go`, `newrelic/newrelic_tools.go`, `newrelic/synthetics_tools.go`, `newrelic/newrelic.go`; their existing tests and `newrelic/graph_query_regression_test.go`.

**Interfaces:** Consumes `Client.Query(ctx, query, variables)` and the existing entity-query helpers. Produces schema-valid `SearchEntitiesTool` and consistent list query-builder/options behavior. MCP tool names remain stable.

- [ ] Add failing tests `TestActorAndRawGraphQueryWithVariables`, `TestSearchEntitiesUsesQueryAndOptions`, `TestSearchEntitiesCapsLimitAtEntitySearchMaximum`, `TestSearchEntitiesRejectsNonPositiveLimit`, `TestListApplicationsAppliesLimitAndAccountScope`, `TestListApplicationsRejectsMalformedAccountIDBeforeRequest`, `TestListDashboardsAppliesLimitAndAccountScope`, `TestListSyntheticMonitorsAppliesLimit`, `TestListPrivateLocationsAppliesLimitAndAccountScope`, `TestDeleteEntityRequiresExplicitForceDelete`, `TestDeleteEntityRejectsUnusedAccountID`, and `TestDeleteEntityPassesExplicitForceDelete`. Capture GraphQL documents and variables; assert account filters and limits are effective, malformed inputs fail before request, force-delete is never implicit, and empty results remain explicit.
- [ ] Run the targeted tests and confirm failures are caused by the current invalid `queryBuilder.query`/`limit` shape or omitted filters.
- [ ] Implement using `entitySearch(query: ..., options: {limit: ...})` / schema-valid queryBuilder fields as supported by the pinned schema. Do not pass an account filter through queryBuilder; use the documented freeform query form. Clamp limits to the schema/service maximum and reject nonsensical values.
- [ ] Run focused tests and `go test ./newrelic`; verify no live API call is made.
- [ ] Commit as `fix(newrelic): use schema-valid entity search inputs`.

### Task 2: Dashboard safety and honest data behavior

**Files:** `newrelic/dashboard_crud_tools.go`, `newrelic/dashboard_crud_tools_test.go`, `newrelic/newrelic_tools.go`, `newrelic/newrelic.go`, `newrelic/graph_query_regression_test.go`, `newrelic/write_tools_test.go`.

**Interfaces:** Consumes the account/entity GraphQL helpers and existing dashboard input/output schema. Produces non-destructive `update_dashboard`, functional `add_dashboard_widget`, and per-widget NRQL data for `get_dashboard_data` with the existing bounded duration input.

- [ ] Add failing tests `TestUpdateDashboardPreservesExistingPagesWidgetsAndVariables`, `TestAddDashboardWidgetPreservesExistingDashboardContent`, `TestGetDashboardDataQueriesEachNRQLWidget`, and `TestExecuteNRQLWithVariables`. Include multi-page dashboards, widgets, dashboard variables, invalid GUIDs, query-bearing widgets, multiple account IDs, unsupported widget configurations, duration, per-widget NRQL errors, mutation errors, and write-disabled behavior; verify NRQL text remains a GraphQL variable.
- [ ] Run the tests and verify the current `Page 1` replacement and success-like widget stub cause the expected failures.
- [ ] Implement update as a read/merge/write that preserves pages, widgets, and dashboard variables. Implement widget addition as a read/merge/write through the documented `dashboardUpdate` path because `dashboardAddWidgetsToPage` has no pinned usage guide/page-scope contract. For widget data, fetch each widget's raw NRQL configuration, execute its documented NRQL query for the requested duration/account, and return a bounded per-widget result; report unsupported widgets/errors explicitly rather than returning dashboard configuration as “data”. Use GraphQL variables for get/create/update/delete dashboard GUIDs and names.
- [ ] Run focused tests and `go test ./newrelic`.
- [ ] Commit as `fix(newrelic): preserve dashboard content and report widget behavior honestly`.

### Task 3: Alert conditions and unsupported alert actions

**Files:** `newrelic/alert_policy_tools.go`, `newrelic/newrelic_tools.go`, alert/write tests.

**Interfaces:** Consumes `rawGraphQuery` uncertain-outcome behavior and the pinned Static/Baseline condition inputs. Produces schema-valid NRQL condition listing/create/update/delete operations; unsupported acknowledgment/violation tools cannot claim success.

- [ ] Add failing tests `TestGetAlertConditionsUsesNrqlConditionsSearch`, `TestCreateAlertConditionDispatchesStaticAndBaseline`, `TestUpdateAlertConditionDispatchesStaticAndBaseline`, `TestDeleteAlertConditionUsesAlertsConditionDelete`, `TestAcknowledgeViolationReturnsUnsupportedError`, and `TestAlertViolationsRequireVerifiedEventContract`. Assert exact argument names/types, output fields, GraphQL variables, API errors, uncertain mutation outcomes, and write gating.
- [ ] Run the targeted tests and verify current absent mutation/field paths and placeholder success are reproduced.
- [ ] Implement `nrqlConditionsSearch`; add schema-backed static/baseline create/update and generic condition delete. Use variables for policy/condition IDs, condition names, and NRQL. For `acknowledge_alert_violation` and `get_alert_violations`, implement only if the pinned schema/docs provide a supported operation; otherwise return explicit unsupported errors and update statuses/descriptions. Do not infer an operation from its name.
- [ ] Run focused tests and `go test ./newrelic`.
- [ ] Commit as `fix(newrelic): align alert tools with supported NerdGraph operations`.

**Checkpoint A:** after Tasks 1–3, run the full suite, parity tests, vet, and coverage; update the plan ledger; commit and push to `origin/feat/newrelic-tool-parity`.

### Task 4: Typed notification and workflow mutations

**Files:** `newrelic/notifications_tools.go`, `newrelic/notifications_tools_test.go`, `newrelic/workflows_tools.go`, `newrelic/workflows_tools_test.go`.

**Interfaces:** Consumes typed `AiNotificationsChannelInput` and `AiWorkflows*Input` schema types. Produces schema-valid create/delete/test operations and destination-safe workflow updates.

- [ ] Add failing tests `TestCreateSlackChannelUsesChannelInput`, `TestCreateEmailChannelUsesChannelInput`, `TestCreateWebhookChannelUsesTypedChannelInput`, `TestDeleteNotificationChannelUsesChannelId`, `TestCreateWorkflowUsesRealDestinationsAndMutingHandling`, `TestUpdateWorkflowPreservesDestinations`, `TestDeleteWorkflowRequiresDeleteChannelsDecision`, `TestTestWorkflowUsesTestWorkflowData`, and list tests that either expose `totalCount` or remove unused selections.
- [ ] Run tests to observe current GraphQL argument validation failures, blank destination IDs, and missing count behavior.
- [ ] Implement with GraphQL variables; preserve existing workflow destinations on a name-only update; require explicit safe cascade choices for workflow/channel deletion; check application-level errors and do not return success on an error array.
- [ ] Run focused tests and `go test ./newrelic`.
- [ ] Commit as `fix(newrelic): use typed notification and workflow inputs`.

### Task 5: Service levels and synthetic monitor operations

**Files:** `newrelic/service_levels_tools.go`, `newrelic/service_levels_tools_test.go`, `newrelic/synthetics_tools.go`, `newrelic/synthetic_monitor_crud_tools.go`, `newrelic/synthetics_tools_test.go`, `newrelic/newrelic.go` registration.

**Interfaces:** Consumes `ServiceLevelIndicator*Input` and type-specific `synthetics*` mutations from the pinned schema. Produces corrected SLI create/update and registered typed missing synthetic create/update tools.

- [ ] Add failing tests `TestCreateServiceLevelUsesEntityGuidAndIndicator`, `TestUpdateServiceLevelUsesIdAndIndicatorObjectives`, and table-driven tests for private-location, simple-browser, scripted-API, scripted-browser create plus type-specific synthetic updates. Verify required GraphQL args, defaults, input enums, account IDs, write gate, secret redaction, and mutation errors.
- [ ] Run focused tests and observe current service-level argument mismatch and absent synthetic registrations.
- [ ] Implement typed SLI operations. Register missing synthetic operations only where docs/schema provide typed contracts; map script secrets to secure-credential references (do not accept raw credentials as ordinary strings). Keep secure-credential write operations deferred.
- [ ] Run focused tests and `go test ./newrelic`.
- [ ] Commit as `feat(newrelic): add schema-typed service and synthetic operations`.

**Checkpoint B:** after Tasks 4–5, run full tests/vet/coverage and parity tests; commit and push the verified branch checkpoint.

### Task 6: NRQL, APM, infrastructure, traces, and logs

**Files:** `newrelic/newrelic.go`, `newrelic/newrelic_tools.go`, `newrelic/async_nrql_tools.go`, `newrelic/cross_account_tools.go`, `newrelic/log_query.go`, `newrelic/telemetry_validation.go`, `newrelic/telemetry_contracts_test.go`, and the corresponding tests.

**Interfaces:** Consumes shared account detection, NRQL helper, and output formatters. Produces bounded, escaped, explicit behavior for the remaining partial/misleading read tools.

- [ ] Add failing tests for `nrql_query`, async NRQL, progress, and cross-account query variable encoding; `get_apm_metrics` optional app behavior and duration; `get_application_metrics` required app name/output contract; `get_infrastructure_metrics` metric enum/fields/duration; `query_traces` event/filters/time range; `get_transaction_traces` bounded Transaction NRQL only if the pinned docs support each selected field; `get_trace_details` trace-ID schema path; `search_logs` supported grammar; and `tail_logs.include_timestamp`/limit cap.
- [ ] Run each focused test and verify the specific no-op/validation/escaping defects fail.
- [ ] Implement variables for GraphQL values; validate time windows, numeric limits, metric types, and log field names; use only documented NRQL attributes. Implement `get_trace_details` via `actor.distributedTracing.trace`; implement transaction search only for evidenced fields. Mark violations unsupported if docs cannot establish the event contract.
- [ ] Run focused tests, `go test ./newrelic -cover`, and `go vet ./...`.
- [ ] Commit as `fix(newrelic): make telemetry queries bounded and schema-backed`.

### Task 7: Workload disposition and read-only log configuration

**Files:** `newrelic/workloads_tools.go`, `newrelic/workloads_tools_test.go`, new `newrelic/log_configuration_tools.go` and test file, registration, safety metadata.

**Interfaces:** Consumes pinned `logConfigurations.parsingRules` and `dataPartitionRules` paths; produces data-minimized read tools. Workload list must use a supported path or become explicitly unsupported/deprecated.

- [ ] Add failing tests `TestListWorkloadsUsesSupportedEntitySearchOrUnsupported`, `TestListLogParsingRulesDataMinimizesIdentityFields`, and `TestListDataPartitionRulesOmitsDeprecatedMatchingCriteria`. Cover populated, empty/null containers, account autodetection, GraphQL errors, and no mutations.
- [ ] Run targeted tests to demonstrate deprecated workload behavior and missing log read registrations.
- [ ] Implement read-only log configuration with exact fields from the spec, omit `createdBy`/`updatedBy` and deprecated `matchingCriteria`, and resolve workload listing against the schema/docs before retaining it.
- [ ] Run focused tests, full tests, parity and coverage.
- [ ] Commit as `feat(newrelic): expose safe log configuration reads`.

### Task 8: Safe GraphQL variable migration for remaining tools

**Files:** `newrelic/alert_policy_tools.go`, `newrelic/dashboard_crud_tools.go`, `newrelic/entity_ops_tools.go`, `newrelic/tags_tools.go`, `newrelic/synthetics_tools.go`, `newrelic/service_levels_tools.go`, `newrelic/workflows_tools.go`, `newrelic/notifications_tools.go`, and corresponding tests.

**Interfaces:** Consumes the schema-backed variable patterns introduced in Tasks 1–7. Produces a consistent rule that user-controlled values are variables or are validated enum/numeric tokens, never interpolated into GraphQL source.

- [ ] Add failing regression tests for quoted/backslashed entity GUIDs, policy/workflow/monitor IDs, tag keys/values, page/widget labels, and NRQL strings across existing read/write tools that were not changed earlier. Assert the outgoing document shape is stable and all external values appear only in the variables payload.
- [ ] Run those focused tests and verify the current interpolated builders fail on the hostile/edge strings.
- [ ] Convert the remaining alert-policy, tags, CRUD, and entity GUID queries/mutations to GraphQL variables. Keep schema-required enums validated against explicit allowed values; do not broaden mutation scopes.
- [ ] Run the focused tests and `go test ./newrelic`.
- [ ] Commit as `fix(newrelic): bind remaining GraphQL inputs as variables`.

### Task 9: Refresh current contracts and final parity status

**Files:** runtime tools/list snapshot, parity inventory/dispositions/generator/tests, `devdocs/SPEC_NERDGRAPH_PARITY.md`, README.

**Interfaces:** Consumes corrected handlers and tests; produces a regenerated local `tools/list` contract snapshot matching current registration, a deterministic inventory, and updated statuses. OAuth-only and explicitly deferred surfaces remain clearly deferred.

- [ ] Add failing tests that compare current registration and tool schemas with the regenerated snapshot and require no actionable `partial`/`incorrectly-implemented` entries; retain explicit `unsupported`/`deferred` statuses where the spec lacks API-key schema/docs evidence.
- [ ] Capture the current local tools/list contract from the running code without New Relic credentials/API calls; regenerate inventory and spec from the pinned baseline.
- [ ] Update README counts and priorities from generated results; do not silently classify deferred hosted tools as missing.
- [ ] Run `go test ./... -cover` (>=80%), `go vet ./...`, parity/spec tests, baseline verification, schema checksum comparison, local link check, and diff checks (excluding immutable source whitespace only).
- [ ] Commit and push the final verified checkpoint; confirm the worktree is clean and the pushed branch matches HEAD.

## Acceptance

- Every actionable partial/incorrect entry is fixed and covered by TDD; tools with no supported API operation are explicitly unsupported/deprecated and never fake success.
- Every schema-backed candidate selected for implementation is registered with a typed input/output and safety profile; remaining candidates are explicitly deferred by the spec's evidence/permission boundaries.
- No production mutation bypasses `writeEnabled`; no tests use live credentials/accounts.
- Parity artifacts reproduce from current runtime contracts and all pinned source/schema checksums remain valid.
- Coverage is at least 80%; tests/vet pass; checkpoint pushes succeed.
