# Task 4 implementation report

## Scope

Implemented only the existing `list_nrql_alert_conditions` and
`list_workloads` read tools. No registrations, mutations, credentials,
other tools, or EU schema artifacts were changed.

## TDD evidence

Added failing httptest/regression tests before production changes. The first
focused run failed for the expected reasons:

- `TestListNRQLAlertConditionsToolDoesNotRequestCritical`: captured query
  still contained `critical { thresholdDuration duration }`.
- `TestListNRQLAlertConditionsOutputSchemaOmitsCritical`: output schema still
  advertised `critical`.
- `TestListWorkloadsToolUsesSchemaBackedCollections`: schema-backed response
  was treated as empty because implementation read `workloads`.
- `TestListWorkloadsOutputSchemaUsesCollections`: output schema still
  advertised unproven `workloads`.

After the minimal implementation, the focused suite passed:

```text
go test ./newrelic -run 'TestList(NRQLAlertConditions|Workloads)'
ok   github.com/karldane/newrelic-mcp/newrelic
```

## Query and response decisions

`list_nrql_alert_conditions` now selects only the schema-proven `id`, `name`,
`enabled`, and `nrql { query }`; `critical` was removed from both the query
and `OutputSchema`. Existing account auto-detection, required `policy_id`,
empty-container handling, text formatting, GraphQL error propagation, and
read-only enforcer metadata remain unchanged.

`list_workloads` now selects the captured EU schema's `workload { collection
{ guid name status { value summary } } collections { guid name } }`. The
formatter returns the selected workload container as text and treats a null
container or both empty collection fields as `No workloads found`. The output
contract now exposes `collection` (including schema-backed status `value` and
`summary`) and `collections` (guid/name), with only optional `account_id`.
The old unproven `workloads` field and `workloadStatus` selection are not
accepted as the new contract.

## Verification

Passed:

- `go test ./newrelic -run 'TestList(NRQLAlertConditions|Workloads)'`
- `go test ./...`
- `go vet ./...`
- `git diff --check`
- `gofmt` applied to changed Go files

Coverage command:

```text
go test ./newrelic -coverprofile=/tmp/opencode/task4-cover.out
coverage: 75.8% of statements
```

Package coverage is below the repository's 80% target because the existing
package contains broad unrelated tools; the changed list handlers themselves
are covered for populated, empty, missing-container, required-parameter, and
query-contract paths. No parity inventory status was changed because this
task did not alter inventory metadata.

## Commit

Implementation commit hash: `46ecce8c`

## Concerns

- The captured schema marks `collection`/`collections` deprecated, but these
  are the explicitly authorized and verified fields in the task specification.
- Repository-wide package coverage remains 75.8%, below the stated 80% goal;
  raising it would require unrelated test work outside this task's scope.

## Round 1 test-fixture fix

Added focused httptest coverage for both changed tools without changing
production code or any other tool:

- `list_nrql_alert_conditions`: omitted-account auto-detection failure with an
  empty accounts response, GraphQL error propagation with the stable handler
  prefix, and explicit `alerts: null` / `nrqlConditionsSearch: null` no-result
  behavior.
- `list_workloads`: omitted-account auto-detection failure with an empty
  accounts response, GraphQL error propagation with the stable handler prefix,
  and explicit `workload: null` / null `collection` and `collections`
  no-result behavior.
- Existing populated, empty, schema-query-shape, required-parameter, and
  output-contract tests were preserved.

Round 1 verification passed:

```text
go test ./newrelic -run 'TestList(NRQLAlertConditions|Workloads)'
go test ./...
go vet ./...
git diff --check
```

Round 1 coverage:

```text
go test ./newrelic -coverprofile=/tmp/opencode/task4-round1-cover.out
coverage: 76.2% of statements
```

The repository package remains below the 80% target because the uncovered
code is predominantly outside these two changed handlers.
