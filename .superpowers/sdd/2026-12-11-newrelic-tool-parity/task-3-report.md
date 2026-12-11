# Task 3 implementation report

## Scope

Implemented and regression-tested the six existing read-only tools named by the
Task 3 brief:

- `list_synthetic_monitors`
- `get_synthetic_monitor`
- `get_alert_policy`
- `list_workflows`
- `get_workflow`
- `list_notification_channels`

No registration, mutation, credential, EU-baseline, deferred-tool, or
inventory-status changes were made. `list_nrql_alert_conditions` and
`list_workloads` remain untouched.

## Changes

- Removed the unsupported `limit` argument from the synthetic
  `entitySearch(queryBuilder: ...)` GraphQL request while retaining the
  existing `account_id`/`limit` input interface and text behavior.
- Updated the shared GraphQL read helpers (`rawGraphQuery`, `actorGraphQuery`,
  `nerdGraphQuery`, and account auto-detection) to return GraphQL errors even
  when the server also supplies partial `data`. This preserves the contract
  that GraphQL errors remain errors for all six selected tools.
- Added httptest coverage for the unsupported query argument and partial-data
  GraphQL errors across all six selected tools.

## TDD evidence

### Red

The newly added tests were run before production changes:

```text
go test ./newrelic -run 'Test(ListSyntheticMonitorsDoesNotSendUnsupportedLimitToEntitySearch|SelectedReadToolsReturnGraphQLErrorsWhenResponseHasData|GetAlertPolicyToolReturnsGraphQLErrorWhenResponseHasData|SelectedWorkflowToolsReturnGraphQLErrorsWhenResponseHasData|ListNotificationChannelsReturnsGraphQLErrorWhenResponseHasData)$'
```

They failed for the expected reasons: `list_synthetic_monitors` emitted
`limit: 10` in `entitySearch`, and all partial-data GraphQL fixtures returned
nil errors.

### Green

After the minimal production changes, the same focused command passed. The
full suite also passed after the final changes.

## Files

- `newrelic/synthetics_tools.go`
- `newrelic/synthetics_tools_test.go`
- `newrelic/newrelic.go`
- `newrelic/alert_policy_tools_test.go`
- `newrelic/workflows_tools_test.go`
- `newrelic/notifications_tools_test.go`

## Verification

- `go test ./...` — passed
- `go test ./... -cover` — passed; `newrelic` package coverage: **75.4%**
- `go vet ./...` — passed
- `git diff --check` — passed
- `./scripts/newrelic-tool-parity.sh docs/newrelic-api/newrelic-api-2026-12-11` — passed
- EU schema SHA-256 verified as
  `57001079454220eddddeb2146fa9166c421329d3be5f22907d67009746a081ec`
- `gofmt` was run on changed Go files; existing unrelated formatting was not
  expanded in the synthetic production file.

## Commit

Recorded in the implementation commit produced for this task.

## Concerns

- Repository-wide `newrelic` coverage is 75.4%, below the project-wide 80%
  guideline. The selected-tool regression tests pass, but raising overall
  package coverage would require broader unrelated test work.
- The shared helper correction affects other read-only and mutation callers by
  making partial-data GraphQL responses fail consistently; this is the
  intended safety behavior and existing full tests remain green.

## Round 1 review fix

The review identified that the original fixture matrix did not exercise
account auto-detection failure through each selected tool; it only supplied
`account_id` in tool tests and covered the helper separately. This fix adds
one direct httptest per selected tool:

- `TestListSyntheticMonitorsToolAccountDetectionFailure`
- `TestGetSyntheticMonitorToolAccountDetectionFailure`
- `TestGetAlertPolicyToolAccountDetectionFailure`
- `TestListWorkflowsToolAccountDetectionFailure`
- `TestGetWorkflowToolAccountDetectionFailure`
- `TestListNotificationChannelsToolAccountDetectionFailure`

Each omits `account_id`, returns `actor.accounts: []`, and asserts the
handler-level `failed to get account ID` error. No production code, deferred
tool, mutation, registration, inventory, or EU artifact was modified.

### Round 1 verification

- Focused six-test command — passed
- `go test ./...` — passed
- `go test ./... -cover` — passed; `newrelic` package coverage: **75.7%**
- `go vet ./...` — passed
- `gofmt` — run on the four changed test files
- `git diff --check` — passed

Round 1 fix commit is recorded after this report update.
