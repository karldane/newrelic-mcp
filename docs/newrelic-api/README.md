# New Relic API compatibility baseline

This directory stores captured New Relic API documentation and schemas used to
track compatibility. The `manifest.json` file identifies the source revision,
retrieval time, and SHA-256 checksum for every captured artifact.

The compatibility identifier is `baseline_id`; it is stable for one captured
source revision and changes when the baseline is intentionally refreshed.

Artifacts are stored beneath this directory using the relative paths listed in
the manifest. A manifest may optionally record a schema endpoint, region, and
schema capture timestamp when schema material is included.

