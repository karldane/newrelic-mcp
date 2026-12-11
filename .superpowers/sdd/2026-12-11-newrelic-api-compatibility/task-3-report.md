# Task 3 report: authenticated live NerdGraph schema capture

## Status

Implemented and committed as `c1d787d15fad8a3ef3806c008f8def2ceee0725d` (`feat: capture New Relic NerdGraph schema baselines`).

## Files changed

- `cmd/newrelic-api-baseline/main.go`
  - Added `capture-schema` command behavior.
  - Maps `us`, `eu`, and `jp` to their NerdGraph endpoints, with an explicit `NEWRELIC_ENDPOINT` override for tests.
  - Rejects unknown regions rather than falling back.
  - Requires `NEWRELIC_API_KEY` before constructing or sending an HTTP request.
  - Sends the standard GraphQL introspection query with the `API-Key` header.
  - Handles HTTP and GraphQL errors, redacting API-key material from returned errors.
  - Normalizes JSON with stable two-space indentation.
  - Writes `schema/introspection.json` and updates the manifest endpoint, region, capture time, and SHA-256 artifact checksum.
- `cmd/newrelic-api-baseline/main_test.go`
  - Added endpoint, validation, credential ordering, request, normalization, GraphQL error, redaction, and manifest update tests.
- `Makefile`
  - Added `capture-newrelic-api-schema` target.

## TDD evidence

### Red

After writing the tests and before production implementation:

```text
$ go test ./cmd/newrelic-api-baseline -v
cmd/newrelic-api-baseline/main_test.go:18:18: undefined: endpointForRegion
cmd/newrelic-api-baseline/main_test.go:34:12: undefined: captureSchema
cmd/newrelic-api-baseline/main_test.go:34:48: undefined: captureOptions
... additional undefined-symbol errors ...
FAIL
```

The failure was caused by the requested capture interfaces not yet existing.

### Green

After implementing the command:

```text
$ go test ./cmd/newrelic-api-baseline -v
PASS
ok   github.com/karldane/newrelic-mcp/cmd/newrelic-api-baseline  0.022s
```

The complete suite also passed:

```text
$ go test ./...
ok   github.com/karldane/newrelic-mcp/cmd/newrelic-api-baseline
ok   github.com/karldane/newrelic-mcp/internal/apibaseline
ok   github.com/karldane/newrelic-mcp/newrelic
```

## Verification

- `go test ./...`: passed.
- `go test ./... -cover`: passed; command package coverage was 65.7%, existing `newrelic` package coverage was 74.6%.
- `go vet ./...`: passed.
- `git diff --check`: passed.
- No real credentialed capture was performed.

## Concerns / follow-up

- The tracked baseline manifest and schema artifact were intentionally not changed because this task explicitly prohibits requesting or using a real credential. Running `capture-schema` with the approved secret mechanism will create/update those artifacts.
- The command defaults to `docs/newrelic-api/newrelic-api-2026-12-11/manifest.json`; `NEWRELIC_MANIFEST` can select another manifest for controlled captures.

## Round 1 fix report

### Review findings addressed

- Added explicit JP routing in the primary `newrelic` client/server path:
  `https://api.jp.newrelic.com/graphql`.
- Added `EndpointForRegion` with explicit US, EU, JP, and unsupported-region
  behavior. `NewClientWithRegion` and `NewServerWithRegion` now reject an
  unsupported region instead of silently constructing a US client.
- Updated the root MCP entrypoint to use `NewServerWithRegion` for every region,
  reject a nil server for an invalid region, and report the selected region.
- Updated README region documentation to include JP.

### TDD evidence

Tests were added first in `newrelic/newrelic_test.go` for the existing
client/server path, covering US, EU, JP, and invalid regions. Before the
implementation change:

```text
$ go test ./newrelic -run 'TestNewServerWithRegion' -v
--- FAIL: TestNewServerWithRegionRoutesAllSupportedRegions/jp
    region "jp" routed to "https://api.newrelic.com/graphql"; want "https://api.jp.newrelic.com/graphql"
--- FAIL: TestNewServerWithRegionRejectsUnsupportedRegion
    NewServerWithRegion() accepted unsupported region
FAIL
```

After the implementation:

```text
$ go test ./newrelic -run 'TestNewServerWithRegion' -v
PASS
ok   github.com/karldane/newrelic-mcp/newrelic  0.067s
```

### Verification and coverage

Fix commit: `bf985e6e76586ce5a9e4fc8e1df8eb29cf64a094` (`fix: route MCP client to the JP NerdGraph endpoint`).

```text
$ go test ./...
PASS (all packages)

$ go test ./... -cover
cmd/newrelic-api-baseline: 65.7%
internal/apibaseline: 64.8%
newrelic: 74.7%

$ go vet ./...
PASS

$ git diff --check
PASS
```

The focused region-selection tests increase the existing `newrelic` package
coverage from 74.6% to 74.7%. The package remains below the repository's stated
80% threshold because this round is limited to the reviewed region-selection
behavior; no unrelated legacy code was covered with meaningless assertions.

## Final-review fix report

### Changes

- `endpointForRegion` now validates the normalized region before applying
  `NEWRELIC_ENDPOINT`. An unsupported region such as `apac` therefore fails
  even when an endpoint override is supplied.
- Added a focused test proving that invalid region plus endpoint override is
  rejected before any network access; existing US, EU, JP, and endpoint
  injection tests remain green.
- Strengthened normalization coverage by sending equivalent JSON objects with
  reversed input key order and asserting both equivalent decoded objects and
  identical deterministic output.
- Removed the extra EOF blank line from `docs/newrelic-api/README.md` without
  changing the captured manifest or schema artifact.
- Clarified that the committed `newrelic-api-2026-12-11` baseline is
  schema-inclusive for EU and that `capture-newrelic-api-schema` is the future
  refresh/update procedure.

### TDD evidence

The focused invalid-override test was added before the production change. It
failed against the prior implementation because the override bypassed region
validation:

```text
$ go test ./cmd/newrelic-api-baseline -run 'TestEndpointForRegionRejectsUnknownRegionBeforeEndpointOverride|TestCaptureSchemaNormalizesEquivalentJSONDeterministically' -v
--- FAIL: TestEndpointForRegionRejectsUnknownRegionBeforeEndpointOverride
    main_test.go:42: endpointForRegion() accepted unsupported region with an endpoint override
PASS for the normalization test
FAIL
```

After the fix, the focused suite passed:

```text
$ go test ./cmd/newrelic-api-baseline -run 'TestEndpointForRegion|TestCaptureSchemaNormalizesEquivalentJSONDeterministically' -v
PASS
ok   github.com/karldane/newrelic-mcp/cmd/newrelic-api-baseline  0.017s
```

### Final verification

```text
$ go test ./...
PASS (all packages)

$ go test ./... -cover
cmd/newrelic-api-baseline: 66.3%
internal/apibaseline: 64.8%
newrelic: 74.7%

$ go vet ./...
PASS

$ git diff --check
PASS

$ make verify-newrelic-api-baseline
schema-inclusive
Verified New Relic API baseline: schema-inclusive
All manifest artifact checksums match.
```

The committed manifest and captured schema remained unchanged. Unrelated legacy
coverage and transactional capture writes remain deferred as requested.
