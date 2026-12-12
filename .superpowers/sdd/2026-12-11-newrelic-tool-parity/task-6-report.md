# Task 6 report: `list_teams`

## Outcome

Added the read-only `list_teams` MCP tool backed by
`actor.entityManagement.entitySearch`, including the captured
`EntityManagementTeamEntity` fields (`id`, `name`, `description`, `aliases`,
`hierarchyLevelId`, `parentId`, and `type`). The tool is registered in
`Server.registerTools`, defaults to `type = 'TEAM'`, safely escapes custom
queries, returns the stable `No teams found` result for empty/null containers,
and propagates GraphQL errors.

## TDD evidence

- **RED:** Added `newrelic/list_teams_test.go` first and ran
  `go test ./newrelic -run 'TestListTeams'`; all five initial tests failed with
  `tool 'list_teams' not found`.
- **GREEN:** Implemented `newrelic/teams_tools.go` and registration, then the
  focused suite passed. Added the blank-query case and re-ran the complete suite.
- Fixtures cover populated teams, empty entities, null search containers,
  GraphQL errors, default query, custom query escaping, non-string query, and
  blank query.

## Evidence and checksums

- Pinned docs source:
  `https://raw.githubusercontent.com/newrelic/docs-website/d78c5792e70dcb717e81aba51ff4f6cb4c1542ec/src/content/docs/apis/nerdgraph/examples/nerdgraph-teams-tutorial.mdx`
- Docs artifact:
  `docs/newrelic-api/newrelic-api-2026-12-11/docs/apis/nerdgraph/examples/nerdgraph-teams-tutorial.md`
- Docs SHA-256:
  `206031d75504e89a66d8f282f2622e5428876a649f5669a0a09de3d5915f00d4`
- EU schema SHA-256 (preserved):
  `57001079454220eddddeb2146fa9166c421329d3be5f22907d67009746a081ec`
- Updated `manifest.json`, topic map, and generated JSON/Markdown parity
  inventory. Generated JSON and Markdown were each compared byte-for-byte with
  fresh generator output.

## Verification

- `go test ./newrelic -run 'TestListTeams'`: PASS
- `go test ./...`: PASS
- `go test ./newrelic -coverprofile=/tmp/opencode/task6-full-cover.out`:
  PASS, package coverage **76.3%** (repository baseline remains below the
  project-wide 80% target)
- `go vet ./...`: PASS
- `gofmt` on changed Go files: PASS
- `./scripts/verify-newrelic-api-baseline.sh docs/newrelic-api/newrelic-api-2026-12-11/manifest.json docs/newrelic-api/newrelic-api-2026-12-11`:
  PASS (`schema-inclusive`; all artifact checksums match)
- parity JSON/Markdown regeneration and `cmp`: PASS
- `git diff --check`: PASS

## Commit

Commit hash: `043ec855ba866edc1514c04b6ba2e90e848187cc`

## Concerns

The package coverage result is 76.3%, below the repository instruction target
of 80%; this task adds focused coverage but does not expand unrelated tool
coverage. No changes were made to credentials, mutations, unrelated tools, or
the EU schema artifact.
