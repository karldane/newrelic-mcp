# Final parity fix wave — 2026-12-11

## Scope

This fix wave reconciles the checked-in parity inventory with the current
source and the review findings. It does not add tools, change credentials, or
modify the EU schema artifact/checksum.

## Fixes

- Made `scripts/newrelic-tool-parity.sh` the single deterministic producer for
  both inventory artifacts. The default mode emits JSON and `--markdown` emits
  the Markdown table from the same generated record. Generated entries now
  include implementation source lines and resolved schema root-field evidence,
  and the regression script compares both generated files byte-for-byte with
  their checked-in counterparts.
- Kept the measured registration count at 54 while separating `registered`
  from semantic `status`. Registered entries are `implemented` only when
  schema and documentation evidence is present; otherwise they are `partial`.
  `list_workloads` remains `partial` because its legacy/deprecated field
  history requires a follow-up contract review. The inventory now reports 42
  implemented, 12 partial, and 10 documented-but-missing entries.
- Preserved rejection of top-level GraphQL errors even when mutation data is
  present. The shared mutation helper now documents the uncertain-outcome
  rule and returns explicit guidance not to retry blindly. Added a representative
  Slack-channel mutation regression fixture.
- Added explicit topic mappings for email/Slack/delete notification channel
  tools and `search_entities`; generated documentation/category evidence now
  comes from those mappings rather than falling back to `other`.
- Corrected the README coverage statement to the measured 76.2% baseline and
  retained 80% as a pending target. Documented `list_synthetic_monitors`
  `limit` as a compatibility no-op, and documented deprecated workload fields
  plus the required schema-backed follow-up. Marked the earlier Task 2 report
  as historical/reference.

## Verification

- `bash scripts/newrelic-tool-parity_test.sh` — PASS, including JSON/Markdown
  equality and 54-registration assertions.
- `go test ./newrelic -run TestCreateSlackChannelTopLevelGraphQLErrorHasUncertainOutcome -count=1` — PASS.
- `go test ./...` — PASS.
- `go test ./newrelic -coverprofile=/tmp/opencode/newrelic-tool-parity-cover.out` — PASS; 76.3% measured package coverage.
- `go vet ./...` — PASS.
- `gofmt -w newrelic/newrelic.go newrelic/notifications_tools_test.go` — PASS.
- `git diff --check` — PASS.
- EU schema SHA-256 verified unchanged: `57001079454220eddddeb2146fa9166c421329d3be5f22907d67009746a081ec`.

## Concerns

- Package coverage remains below the 80% target; this wave corrects the claim
  and does not add low-value tests solely to inflate coverage.
- `list_workloads` is intentionally retained as `partial` until the deprecated
  workload field contract is refreshed and independently evidenced.
