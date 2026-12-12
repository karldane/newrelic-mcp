# Final New Relic parity fix report

- Date: 2026-12-12
- Scope: current tool-count documentation, registration-count regression coverage, and high-value tests for changed/shared New Relic paths.

## Fixes

- Updated `README.md` from 57 to the measured 58 `Server.registerTools` registrations and explicitly identified the Teams and cloud-provider tools in the overview.
- Updated the current `server.json` description from 54 to 58 tools.
- Extended `scripts/newrelic-tool-parity_test.sh` to require the current 58-tool README/server descriptions and the `list_teams` and `list_cloud_providers` groupings. The check is driven by the generated inventory's existing `registeredCount == 58` assertion, so documentation and registration drift fail together.
- Added behavior-focused tests for async NRQL invalid GraphQL options, unsupported GraphQL input values, missing/empty progress containers, NRQL errors, actor-query missing actors, and mutation responses containing both partial data and top-level GraphQL errors.

## Coverage

The initial `newrelic` package profile measured 76.6%. After the added tests it measured **76.9%**. The changed async NRQL paths now cover the option-validation and error branches, and shared GraphQL handling covers the partial-mutation safety behavior. Reaching the 80% target would require broader tests for legacy tool metadata methods and unexercised handlers across alert policy, dashboard, entity, workload, notification, synthetic, service-level, and tag tool files; those are unrelated to this final parity wave and were not inflated with trivial assertions.

## Protected scope

No EU schema, async/Teams/cloud documentation checksums, credentials, deferred tool scope, write-protection semantics, or existing API behavior were changed.

## Follow-up cleanup

- Added the `list_teams` entry to the README Tool Inventory and made the parity test assert that all documented category totals sum to the generated 58-tool registration count.
- Updated the parity test's embedded Python checks to read `README.md` and `server.json` through the computed repository root, so the test is independent of the caller's working directory.
- Verified parity from the repository root and `/tmp`, Go tests, coverage, vet, baseline checks, and diff whitespace. Existing unrelated Go files remain unformatted under `gofmt -l`; no unrelated formatting changes were made.
