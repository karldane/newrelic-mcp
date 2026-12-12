# New Relic API compatibility baseline

This directory stores captured New Relic API documentation and schemas used to
track compatibility. The `manifest.json` file identifies the source revision,
retrieval time, and SHA-256 checksum for every captured artifact.

The compatibility identifier is `baseline_id`; it is stable for one captured
source revision and changes when the baseline is intentionally refreshed.

Artifacts are stored beneath this directory using the relative paths listed in
the manifest. A manifest may optionally record a schema endpoint, region, and
schema capture timestamp when schema material is included.

## Compatibility identity

NerdGraph does not provide a semver release that can identify the complete API
surface. This repository therefore identifies a compatibility baseline with
the pinned New Relic documentation commit, schema-capture metadata (when
present), the NerdGraph endpoint and region, and SHA-256 checksums for every
committed artifact. A `baseline_id` is a repository label, not a New Relic API
version.

The current snapshot in `newrelic-api-2026-12-12/` is **schema-inclusive**:
its documentation is pinned to official `newrelic/docs-website` commit
`2d7945a5678785ab85c6afadc8be262ddddb6c80`, and its schema was captured from the EU endpoint
(`https://api.eu.newrelic.com/graphql`) with `region: eu`. A schema-inclusive
manifest must contain `schema_endpoint`, `region`, `captured_at`, and
`schema/introspection.json`; the verifier rejects partial metadata or an
unaccounted-for schema artifact. A future documentation-only snapshot simply
omits all schema metadata and the schema artifact.

The earlier `newrelic-api-2026-12-11/` baseline remains available for historical
comparison. The current schema artifact is carried forward byte-for-byte from
that capture; its capture time remains the original timestamp in the manifest.
The current full tool audit is in `../../devdocs/SPEC_NERDGRAPH_PARITY.md`.
The exact local MCP input/output contract capture is in
`tool-list-contracts-2026-12-12.json`; parity and status dispositions are in
`tool-parity-2026-12-12.json` and `tool-parity-dispositions.json`.

## Verify and refresh

Verify the selected baseline locally or in CI:

```sh
make verify-newrelic-api-baseline
make verify-newrelic-api-baseline MANIFEST=docs/newrelic-api/newrelic-api-2026-12-12/manifest.json ROOT=docs/newrelic-api/newrelic-api-2026-12-12
```

When `ROOT` is supplied, it is the directory containing the artifact paths
listed by the manifest. The default target derives that directory from the
manifest automatically; the explicit form above is useful for CI and custom
baseline selection.

The verifier checks the manifest shape and pinned documentation metadata,
ensures every artifact exists under the selected root, and compares each
SHA-256 checksum. It reports whether the baseline is docs-only or
schema-inclusive and fails clearly for malformed, missing, or tampered files.

To refresh documentation, choose a full 40-character `DOCS_COMMIT` and a new
`BASELINE_ID`, then run `make newrelic-api-baseline`. The capture command stores
the source URLs and checksums; review the resulting files before committing.

To refresh or update a future baseline's live schema, set `NEWRELIC_MANIFEST` to
the selected manifest, choose `NEWRELIC_REGION` (`us`, `eu`, or `jp`), and run
`make capture-newrelic-api-schema`. That command uses the credentialed
`NEWRELIC_API_KEY` environment variable only; do not put a key in a manifest,
shell script, repository file, or command-line argument. `NEWRELIC_ENDPOINT`
may be used for a test endpoint. Run the verifier again and commit the refreshed
schema only after checking its endpoint, region, capture time, and checksum.
