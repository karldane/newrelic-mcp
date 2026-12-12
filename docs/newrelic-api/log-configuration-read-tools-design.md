# Log Configuration Read Tools — Design

## Intent

Add read-only visibility into New Relic log parsing rules and data-partition rules. These capabilities are documented by pinned official NerdGraph tutorials and present in the captured EU schema, but are not exposed by the current MCP server. The tools should help operators inspect log routing/configuration without enabling changes to it.

## Goals

- Add `list_log_parsing_rules` and `list_data_partition_rules` as read-only MCP tools.
- Preserve existing account auto-detection and text-result conventions.
- Expose schema-backed fields and matching `OutputSchema` definitions.
- Keep output data-minimized: do not request `createdBy` or `updatedBy` user identity objects.
- Include fixture coverage for populated, empty/null-container, account-detection failure, and GraphQL-error behavior.
- Record the pinned official docs and schema evidence in the parity inventory.

## Non-goals

- Creating, updating, enabling, disabling, or deleting any log rules.
- Adding destination, webhook, or other notification mutations.
- Implementing subscriptions/streaming or changing the existing `search_logs` / `tail_logs` tools.
- Claiming all New Relic log-management APIs are now covered.

## Constraints

- Docs source repository: `newrelic/docs-website`, pinned to commit `2d7945a5678785ab85c6afadc8be262ddddb6c80` in baseline `newrelic-api-2026-12-12`.
- EU schema baseline: `newrelic-api-2026-12-12`; its artifact checksum remains `57001079454220eddddeb2146fa9166c421329d3be5f22907d67009746a081ec` and must not change in this batch.
- Parsing rules query: `actor.account(id).logConfigurations.parsingRules`, using `nerdGraphQuery`.
- Data-partition rules query: `actor.account(id).logConfigurations.dataPartitionRules`, using `nerdGraphQuery`.
- Account IDs must be validated as decimal integers before GraphQL interpolation; omitted IDs use existing account auto-detection.
- `matchingCriteria` is deprecated and must not be selected. `createdBy` and `updatedBy` are omitted to avoid unnecessary PII exposure.
- Both tools remain read-only (`ImpactRead`, low risk, no PII) and do not depend on `writeEnabled`.

## Approaches

1. **Add both list tools in one batch (selected).** They share the account-scoped `logConfigurations` path, are both read-only, and have dedicated pinned tutorials. One implementation batch can reuse the same client/helper and fixture patterns while keeping each query/response independently tested.
2. **Add parsing rules first, data partitions later.** Smaller initial diff, but duplicates setup and leaves a closely related read-only log-configuration surface split without a technical reason.
3. **Implement full log-configuration management.** This would include mutations and substantially broader risk, permission, and rollback concerns. It is not needed to meet the immediate inspect-only use case and is explicitly out of scope.

## Tool contracts

### `list_log_parsing_rules`

- Input: optional `account_id` string; absent means use existing account detection.
- Query fields: `accountId`, `attribute`, `deleted`, `description`, `enabled`, `grok`, `id`, `lucene`, `nrql`, `source`, `updatedAt`.
- Excluded: `createdBy`, `updatedBy` (PII-minimizing); no mutation fields.
- Empty/null `logConfigurations` or `parsingRules` returns `No log parsing rules found`.
- GraphQL errors are returned as tool errors even if partial data is present.

### `list_data_partition_rules`

- Input: optional `account_id` string; absent means use existing account detection.
- Query fields: `createdAt`, `deleted`, `description`, `enabled`, `id`, `nrql`, `retentionPolicy`, `targetDataPartition`, `updatedAt`.
- Excluded: deprecated `matchingCriteria`, `createdBy`, `updatedBy`.
- Empty/null `logConfigurations` or `dataPartitionRules` returns `No data partition rules found`.
- GraphQL errors are returned as tool errors even if partial data is present.

## Safety and errors

Both tools use only GraphQL query operations, carry read-only/low-risk/non-PII safety metadata, validate provided account IDs before request construction, and reject malformed input without network activity. They do not retry mutations or perform any write operation.

## Verification

Use TDD with `httptest` fixtures for populated results, empty results, each null-container boundary, malformed account IDs before network access, account auto-detection failure, and GraphQL errors. Verify the emitted GraphQL query selects only the listed fields and excludes PII/deprecated fields. Run focused tests, `go test ./...`, `go vet ./...`, parity generation/equality, committed-baseline checksum verification, formatting, and `git diff --check`.
