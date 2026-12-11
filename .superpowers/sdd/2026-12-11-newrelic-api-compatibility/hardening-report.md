# New Relic API compatibility hardening report

## Scope

Implemented the requested consolidated hardening changes without rewriting the
committed EU schema artifact. The artifact checksum remains
`57001079454220eddddeb2146fa9166c421329d3be5f22907d67009746a081ec`.

## TDD evidence

Focused regression tests were added first for unsafe endpoint overrides,
missing `data.__schema`, reordered introspection arrays, symlinked capture
paths, atomic preparation, manifest metadata completeness, pinned source URLs,
and traversing artifact paths. The initial focused run failed in the expected
places (unrestricted endpoint overrides, missing schema validation, unstable
array ordering, symlink traversal, and incomplete manifest validation). The
implementation was then added and the focused suite passed.

## Implemented controls

- Endpoint region validation occurs before applying an override. Overrides are
  limited to HTTP(S) localhost/loopback URLs and reject userinfo, query or
  fragment data, unsupported schemes, and non-loopback hosts.
- The normal CLI uses a 30-second HTTP client timeout and validates manifest
  paths beneath the current working repository directory. Symlinked path
  components are rejected for capture and checksum verification.
- Capture stages both schema and manifest data in temporary files and only
  replaces destination files after both stages succeed.
- Default region is derived from existing manifest metadata; a manifest with no
  region requires explicit `NEWRELIC_REGION` rather than silently selecting US.
- Successful responses must contain a non-null `data.__schema` object.
- A targeted introspection canonicalizer sorts the order-insensitive arrays in
  the introspection object (including nested arrays), making equivalent
  captures stable. It intentionally does not sort arbitrary non-introspection
  response arrays.
- Go manifest validation now enforces `us|eu|jp`, all-or-none schema metadata,
  the schema artifact requirement, pinned source URLs, and non-traversing
  artifact paths. The JSON Schema and shell verifier are aligned on the
  metadata contract.
- The docs snapshot script rejects absolute and `..` source paths and checks
  that generated destinations remain beneath the selected baseline directory.

## Verification

- `go test ./cmd/newrelic-api-baseline ./internal/apibaseline` — PASS
- `bash scripts/newrelic-api-baseline_test.sh` — PASS
- `bash scripts/verify-newrelic-api-baseline_test.sh` — PASS
- `go test ./...` — PASS
- `go test ./... -cover` — PASS; package coverage reported: newrelic 74.7%,
  apibaseline 74.8%, capture CLI 64.6% (repository-wide coverage remains below
  the repository's aspirational 80% target)
- `go vet ./...` — PASS
- `git diff --check` — PASS
- committed-baseline verification — PASS (`schema-inclusive`)
- schema artifact checksum before/after — identical

## Deferred concerns

The requested implementation is complete. No security or contract finding was
deferred. Existing package-level coverage remains below 80%; raising that
baseline would require a separate broad test-coverage task beyond this
hardening change.

## Final hardening fix wave

The follow-up review identified three Important findings and all three were
addressed:

1. `data.__schema` is now decoded as a JSON object and must be non-empty.
   Arrays, strings, numbers, booleans, null, and `{}` are rejected before
   capture loads or writes any files. Table-driven regression tests cover each
   invalid JSON type.
2. Capture now preserves the prior schema bytes before replacement. If the
   manifest replacement fails after the schema replacement, the old schema is
   staged and restored (or the newly-created schema is removed when there was
   no prior schema). A forced second-replacement failure test verifies the old
   manifest/schema pair remains unchanged and consistent.
3. The published JSON Schema now declares the region enum, metadata coupling,
   exact schema artifact requirements for schema-inclusive manifests, the
   prohibition on that artifact for docs-only manifests, source URL commit
   shape, artifact traversal restrictions, and endpoint URL exclusions for
   credentials/query/fragment data. The shell verifier applies the same
   endpoint exclusions. Exact equality between a source URL's commit and the
   `docs_commit` field remains enforced by Go/shell because standard JSON
   Schema has no cross-field-value equality operator; the schema requires a
   40-character hexadecimal commit-shaped URL component.

The EU schema artifact remains byte-for-byte unchanged with checksum
`57001079454220eddddeb2146fa9166c421329d3be5f22907d67009746a081ec`.
