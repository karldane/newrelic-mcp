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
