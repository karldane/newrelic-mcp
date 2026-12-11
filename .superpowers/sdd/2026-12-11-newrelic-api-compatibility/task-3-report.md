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
