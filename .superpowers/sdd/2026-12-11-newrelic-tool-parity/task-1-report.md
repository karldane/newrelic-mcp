# Task 1 report: New Relic NerdGraph tool parity inventory

## Status

Implemented and verified in `/tmp/newrelic-tool-parity`. The inventory measures
54 unique registered tools and records 10 candidates from the historical
specification that have no registration line. The latter are explicitly
classified as `documented-but-missing`; this does not assert that the upstream
NerdGraph capabilities are unavailable.

## Files

- `docs/newrelic-api/tool-parity-2026-12-11.json` — deterministic canonical inventory.
- `docs/newrelic-api/tool-parity-2026-12-11.md` — human-readable evidence table and scope statement.
- `scripts/newrelic-tool-parity.sh` — credential-free extractor. It accepts a baseline directory, extracts Go registration calls and `Name()` methods, cross-references the pinned schema and official-doc topic map, and emits sorted JSON.
- `scripts/newrelic-tool-parity_test.sh` — shell regression tests for count, duplicate detection, required fields, implemented/missing classifications, and deterministic repeatability.
- `README.md` — corrected the root count from 55 to 54 and linked the inventory.
- `devdocs/SPEC_NERDGRAPH_TOOLS.md` — marked the 46-candidate document historical and partially superseded.

## TDD evidence

1. **Red:** wrote `scripts/newrelic-tool-parity_test.sh` before the generator. Running it failed with `.../scripts/newrelic-tool-parity.sh: No such file or directory` (exit 127), demonstrating that the inventory command was absent.
2. **Green:** implemented the minimum extractor and ran the same test. It passed with `newrelic tool parity tests: PASS`.
3. **Refinement:** added the documented candidate category/type handling, regenerated both inventory formats, and reran the parity test successfully.

## Verification results

- `scripts/newrelic-tool-parity_test.sh` — PASS.
- `go test ./...` — PASS (all packages).
- `git diff --check` — PASS.
- Generated JSON is repeatable: two consecutive script outputs compare byte-for-byte with `cmp`.
- Measured registered count: 54; unique entry names: 64 total (54 implemented, 10 documented-but-missing).

## Evidence and scope concerns

- Registration status is based on Go registration calls, not README or specification prose.
- Schema evidence is limited to names found in the pinned EU introspection snapshot (`newrelic-api-2026-12-11`); no credentials or live API calls were used.
- Documentation evidence is limited to the checked-in official New Relic topic snapshot and the historical repository specification.
- The inventory intentionally does not evaluate live endpoint availability, credential validity, undocumented API areas, or implement any missing tools.
- The older specification contains 46 candidates, while only 10 remain unregistered after comparing against the current code. This is expected historical/partial supersession, not a claim that the 36 overlapping entries are identical in semantics.

## Commit

Implementation commit: `d085ffcefe471f668f99e55c81230bab4d893d2d`.
Report-finalization commit: `2dda03cbbc6580aa2e3b9b865e49d00a0c5eb93a`.

## Round 1 fixes

Review findings were addressed in the follow-up fix:

- Added `docs/newrelic-api/tool-parity-topic-map.json`, a reviewed category-to-artifact map tied to `newrelic-api-2026-12-11`. The script now loads it and fails closed unless every mapped path exists in both the selected baseline and `manifest.json`, has a matching SHA-256 checksum, and has a manifest source URL. Documentation evidence now includes baseline ID, source URL, and checksum.
- Improved schema evidence: each registered entry records an implementation source file/line, exact schema operation-name evidence where available, and a cautious generic-token classification when exact evidence is unavailable. Missing candidates remain cautious and do not claim upstream absence.
- Added fixture-based negative tests for an absent mapped artifact and duplicate registration. The duplicate fixture uses `NEWRELIC_PARITY_SOURCE_ROOT`; the absent-artifact fixture copies the baseline and removes a mapped file. These complement the positive count/uniqueness/determinism checks rather than claiming broad negative-path coverage.

### Round 1 TDD and verification

- **Red:** the new test initially failed immediately because the required topic map did not exist (exit 1), before the loader or validation implementation was added.
- **Green:** after the map loader, fail-closed validation, source evidence, and fixtures were implemented, `scripts/newrelic-tool-parity_test.sh` passed, including both negative fixtures.
- `go test ./...` passed.
- `git diff --check` passed.

Round 1 concern: the topic map intentionally covers only the reviewed artifacts in the pinned official snapshot; categories without a mapped artifact retain empty documentation evidence rather than inferred coverage.

## Round 2 fix

The schema evidence false-positive finding was fixed. The extractor no longer
recursively collects every introspection object's `name`. It now reads only
`data.__schema.queryType.fields` and `data.__schema.mutationType.fields` as the
set of exact root operation names. Nested/type matches are not exact evidence;
when a README token cannot be established as a root field it is recorded only
as `generic-operation-token` with `cautious: true` (or omitted when no token is
available).

### Round 2 TDD and verification

- **Red:** added a regression assertion that `nrql_query` cannot report
  `actor`, `account`, or `nrql` as `exact-operation-name`. Before the fix the
  test failed with `{'nrql', 'actor', 'account'}`.
- **Green:** restricted schema traversal to query/mutation root fields; the
  assertion and the full parity test then passed. The regenerated inventory
  records `actor` only as cautious generic evidence for `nrql_query`.
- `scripts/newrelic-tool-parity_test.sh` — PASS.
- `go test ./...` — PASS.
- `git diff --check` — PASS.

Round 2 concern: exact root evidence is intentionally conservative for tools
whose README operation text is a dotted helper path rather than a root GraphQL
field; this avoids overstating schema support.

## Round 3 fix

The selected schema's `queryType` and `mutationType` objects contain only a
`name` (`RootQueryType` and `RootMutationType`); their fields live in matching
objects under `__schema.types`. The extractor now resolves each root type name
through `__schema.types` before collecting root fields. The regenerated
inventory therefore records valid root mutations such as `alertsPolicyCreate`
and `dashboardCreate` as exact operation evidence while keeping nested
`account` and `nrql` names non-exact. `actor` is exact only because this
baseline explicitly exposes `actor` as a query root field; the regression
continues to permit it only under that schema-root condition.

### Round 3 TDD and verification

- **Red:** added an assertion requiring `alertsPolicyCreate` to be exact. It
  failed before the resolver with an empty exact-operation set.
- **Green:** resolved `queryType.name`/`mutationType.name` through
  `__schema.types`, then regenerated the JSON and Markdown inventory. The
  assertion passed, and `account`/`nrql` remain absent from `nrql_query` exact
  evidence.
- `scripts/newrelic-tool-parity_test.sh` — PASS.
- `go test ./...` — PASS.
- `git diff --check` — PASS.

Round 3 concern: `actor` is a legitimate root query field in the pinned EU
schema, so it is correctly exact evidence for the dotted `actor.account.nrql`
path; nested `account` and `nrql` are not promoted to exact root operations.
