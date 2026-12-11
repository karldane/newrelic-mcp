# New Relic NerdGraph tool parity inventory (2026-12-11)

Baseline: `newrelic-api-2026-12-11` (`eu` schema). Registered tools measured from `newrelic/newrelic.go`: **54**.

The JSON file is the canonical deterministic record. Registration is established only from `Server.registerTools`; schema operation evidence is exact only when a README operation token appears in a field on the resolved `__schema.queryType` or `__schema.mutationType` object. Nested/type names are not labeled exact root operations. Documentation evidence is fail-closed against the checked-in topic map, selected baseline filesystem, manifest paths, source URLs, and checksums.

| Name | Status | Category | Registered | Schema/implementation evidence | Documentation | Safety |
|---|---|---|---:|---|---|---|
| `acknowledge_alert_violation` | implemented | alerting | yes | newrelic/newrelic_tools.go:1021, alertsViolationAcknowledge | docs/apis/nerdgraph/examples/nerdgraph-api-alerts-policies.md (a6d00751d655) | write |
| `add_dashboard_widget` | implemented | dashboards | yes | dashboardUpdate, newrelic/newrelic_tools.go:1167 | docs/apis/nerdgraph/examples/nerdgraph-dashboards.md (81803e0cd2c4) | write |
| `add_entity_tags` | implemented | tags | yes | taggingAddTagsToEntity, newrelic/tags_tools.go:110 | docs/apis/nerdgraph/examples/nerdgraph-tagging-api-tutorial.md (24be6fc0bd7d) | write |
| `create_alert_condition` | implemented | alerting | yes | newrelic/alert_policy_tools.go:501, alertsNrqlConditionCreate | docs/apis/nerdgraph/examples/nerdgraph-api-alerts-policies.md (a6d00751d655) | write |
| `create_alert_policy` | implemented | alerting | yes | alertsPolicyCreate, newrelic/alert_policy_tools.go:107 | docs/apis/nerdgraph/examples/nerdgraph-api-alerts-policies.md (a6d00751d655) | write |
| `create_dashboard` | implemented | dashboards | yes | dashboardCreate, newrelic/dashboard_crud_tools.go:151 | docs/apis/nerdgraph/examples/nerdgraph-dashboards.md (81803e0cd2c4) | write |
| `create_email_channel` | implemented | other | yes | aiNotificationsCreateChannel, newrelic/notifications_tools.go:316 | none recorded | write |
| `create_ping_monitor` | implemented | synthetics | yes | syntheticsCreateSimpleMonitor, newrelic/synthetics_tools.go:271 | docs/apis/nerdgraph/examples/synthetics-api/overview.md (a80531065e34), docs/apis/nerdgraph/examples/synthetics-api/ping-monitor.md (2c061927a1d0), docs/apis/nerdgraph/examples/synthetics-api/private-locations.md (f15683c99f0e) | write |
| `create_private_location` | documented-but-missing | synthetics | no | none recorded | docs/apis/nerdgraph/examples/synthetics-api/overview.md (a80531065e34), docs/apis/nerdgraph/examples/synthetics-api/ping-monitor.md (2c061927a1d0), docs/apis/nerdgraph/examples/synthetics-api/private-locations.md (f15683c99f0e) | write |
| `create_scripted_api_monitor` | documented-but-missing | synthetics | no | none recorded | docs/apis/nerdgraph/examples/synthetics-api/overview.md (a80531065e34), docs/apis/nerdgraph/examples/synthetics-api/ping-monitor.md (2c061927a1d0), docs/apis/nerdgraph/examples/synthetics-api/private-locations.md (f15683c99f0e) | write |
| `create_scripted_browser_monitor` | documented-but-missing | synthetics | no | none recorded | docs/apis/nerdgraph/examples/synthetics-api/overview.md (a80531065e34), docs/apis/nerdgraph/examples/synthetics-api/ping-monitor.md (2c061927a1d0), docs/apis/nerdgraph/examples/synthetics-api/private-locations.md (f15683c99f0e) | write |
| `create_service_level` | implemented | service-levels | yes | serviceLevelCreate, newrelic/service_levels_tools.go:120 | docs/apis/nerdgraph/examples/nerdgraph-slm.md (dc1b50ba9f58) | write |
| `create_simple_browser_monitor` | documented-but-missing | synthetics | no | none recorded | docs/apis/nerdgraph/examples/synthetics-api/overview.md (a80531065e34), docs/apis/nerdgraph/examples/synthetics-api/ping-monitor.md (2c061927a1d0), docs/apis/nerdgraph/examples/synthetics-api/private-locations.md (f15683c99f0e) | write |
| `create_slack_channel` | implemented | other | yes | aiNotificationsCreateChannel, newrelic/notifications_tools.go:199 | none recorded | write |
| `create_webhook_channel` | documented-but-missing | other | no | none recorded | none recorded | write |
| `create_workflow` | implemented | workflows | yes | aiWorkflowsCreateWorkflow, newrelic/workflows_tools.go:210 | docs/apis/nerdgraph/examples/nerdgraph-api-workflows.md (736de4bf8db5) | write |
| `cross_account_nrql` | implemented | querying | yes | actor, newrelic/cross_account_tools.go:16 | docs/apis/nerdgraph/get-started/introduction-new-relic-nerdgraph.md (753df898c9d4) | read |
| `delete_alert_condition` | documented-but-missing | alerting | no | none recorded | docs/apis/nerdgraph/examples/nerdgraph-api-alerts-policies.md (a6d00751d655) | write |
| `delete_alert_policy` | implemented | alerting | yes | alertsPolicyDelete, newrelic/alert_policy_tools.go:292 | docs/apis/nerdgraph/examples/nerdgraph-api-alerts-policies.md (a6d00751d655) | write |
| `delete_dashboard` | implemented | dashboards | yes | dashboardDelete, newrelic/dashboard_crud_tools.go:423 | docs/apis/nerdgraph/examples/nerdgraph-dashboards.md (81803e0cd2c4) | write |
| `delete_entity` | implemented | entities | yes | entityDelete, newrelic/entity_ops_tools.go:125 | docs/apis/nerdgraph/examples/nerdgraph-entities-api-tutorial.md (c937011ace87) | write |
| `delete_notification_channel` | implemented | notifications | yes | aiNotificationsDeleteChannel, newrelic/notifications_tools.go:428 | docs/apis/nerdgraph/examples/nerdgraph-api-workflows.md (736de4bf8db5) | write |
| `delete_synthetic_monitor` | implemented | synthetics | yes | syntheticsDeleteMonitor, newrelic/synthetics_tools.go:387 | docs/apis/nerdgraph/examples/synthetics-api/overview.md (a80531065e34), docs/apis/nerdgraph/examples/synthetics-api/ping-monitor.md (2c061927a1d0), docs/apis/nerdgraph/examples/synthetics-api/private-locations.md (f15683c99f0e) | write |
| `delete_workflow` | implemented | workflows | yes | aiWorkflowsDeleteWorkflow, newrelic/workflows_tools.go:476 | docs/apis/nerdgraph/examples/nerdgraph-api-workflows.md (736de4bf8db5) | write |
| `get_alert_conditions` | implemented | alerting | yes | actor, newrelic/newrelic_tools.go:113 | docs/apis/nerdgraph/examples/nerdgraph-api-alerts-policies.md (a6d00751d655) | read |
| `get_alert_policy` | implemented | alerting | yes | actor, newrelic/alert_policy_tools.go:16 | docs/apis/nerdgraph/examples/nerdgraph-api-alerts-policies.md (a6d00751d655) | read |
| `get_alert_violations` | implemented | alerting | yes | actor, newrelic/newrelic_tools.go:375 | docs/apis/nerdgraph/examples/nerdgraph-api-alerts-policies.md (a6d00751d655) | read |
| `get_apm_metrics` | implemented | apm | yes | actor, newrelic/newrelic.go:566 | none recorded | read |
| `get_application_metrics` | implemented | apm | yes | actor, newrelic/newrelic_tools.go:306 | none recorded | read |
| `get_dashboard` | implemented | dashboards | yes | actor, newrelic/dashboard_crud_tools.go:16 | docs/apis/nerdgraph/examples/nerdgraph-dashboards.md (81803e0cd2c4) | read |
| `get_dashboard_data` | implemented | dashboards | yes | actor, newrelic/newrelic_tools.go:898 | docs/apis/nerdgraph/examples/nerdgraph-dashboards.md (81803e0cd2c4) | read |
| `get_entity_tags` | implemented | tags | yes | actor, newrelic/tags_tools.go:16 | docs/apis/nerdgraph/examples/nerdgraph-tagging-api-tutorial.md (24be6fc0bd7d) | read |
| `get_infrastructure_metrics` | implemented | infrastructure | yes | actor, newrelic/newrelic_tools.go:684 | none recorded | read |
| `get_synthetic_monitor` | implemented | synthetics | yes | actor, newrelic/synthetics_tools.go:113 | docs/apis/nerdgraph/examples/synthetics-api/overview.md (a80531065e34), docs/apis/nerdgraph/examples/synthetics-api/ping-monitor.md (2c061927a1d0), docs/apis/nerdgraph/examples/synthetics-api/private-locations.md (f15683c99f0e) | read |
| `get_trace_details` | implemented | traces | yes | newrelic/newrelic_tools.go:520, NRQL | none recorded | read |
| `get_transaction_traces` | implemented | traces | yes | newrelic/newrelic_tools.go:444, NRQL | none recorded | read |
| `get_workflow` | implemented | workflows | yes | actor, newrelic/workflows_tools.go:119 | docs/apis/nerdgraph/examples/nerdgraph-api-workflows.md (736de4bf8db5) | read |
| `get_workload` | implemented | workloads | yes | actor, newrelic/workloads_tools.go:107 | docs/apis/nerdgraph/examples/nerdgraph-workloads-api-tutorials.md (1fe59ea6bf2a) | read |
| `list_alerts` | implemented | alerting | yes | actor, newrelic/newrelic.go:476 | docs/apis/nerdgraph/examples/nerdgraph-api-alerts-policies.md (a6d00751d655) | read |
| `list_applications` | implemented | apm | yes | actor, newrelic/newrelic_tools.go:17 | none recorded | read |
| `list_dashboards` | implemented | dashboards | yes | actor, newrelic/newrelic_tools.go:809 | docs/apis/nerdgraph/examples/nerdgraph-dashboards.md (81803e0cd2c4) | read |
| `list_destinations` | implemented | notifications | yes | actor, newrelic/notifications_tools.go:106 | docs/apis/nerdgraph/examples/nerdgraph-api-workflows.md (736de4bf8db5) | read |
| `list_notification_channels` | implemented | notifications | yes | actor, newrelic/notifications_tools.go:15 | docs/apis/nerdgraph/examples/nerdgraph-api-workflows.md (736de4bf8db5) | read |
| `list_nrql_alert_conditions` | implemented | alerting | yes | actor, newrelic/alert_policy_tools.go:364 | docs/apis/nerdgraph/examples/nerdgraph-api-alerts-policies.md (a6d00751d655) | read |
| `list_private_locations` | implemented | synthetics | yes | actor, newrelic/synthetics_tools.go:183 | docs/apis/nerdgraph/examples/synthetics-api/overview.md (a80531065e34), docs/apis/nerdgraph/examples/synthetics-api/ping-monitor.md (2c061927a1d0), docs/apis/nerdgraph/examples/synthetics-api/private-locations.md (f15683c99f0e) | read |
| `list_service_levels` | implemented | service-levels | yes | actor, newrelic/service_levels_tools.go:15 | docs/apis/nerdgraph/examples/nerdgraph-slm.md (dc1b50ba9f58) | read |
| `list_synthetic_monitors` | implemented | synthetics | yes | actor, newrelic/synthetics_tools.go:16 | docs/apis/nerdgraph/examples/synthetics-api/overview.md (a80531065e34), docs/apis/nerdgraph/examples/synthetics-api/ping-monitor.md (2c061927a1d0), docs/apis/nerdgraph/examples/synthetics-api/private-locations.md (f15683c99f0e) | read |
| `list_workflows` | implemented | workflows | yes | actor, newrelic/workflows_tools.go:16 | docs/apis/nerdgraph/examples/nerdgraph-api-workflows.md (736de4bf8db5) | read |
| `list_workloads` | implemented | workloads | yes | actor, newrelic/workloads_tools.go:15 | docs/apis/nerdgraph/examples/nerdgraph-workloads-api-tutorials.md (1fe59ea6bf2a) | read |
| `mute_alert_condition` | documented-but-missing | alerting | no | none recorded | docs/apis/nerdgraph/examples/nerdgraph-api-alerts-policies.md (a6d00751d655) | write |
| `nrql_query` | implemented | querying | yes | actor, newrelic/newrelic.go:418 | docs/apis/nerdgraph/get-started/introduction-new-relic-nerdgraph.md (753df898c9d4) | read |
| `query_traces` | implemented | traces | yes | actor, newrelic/newrelic_tools.go:224 | none recorded | read |
| `remove_entity_tags` | implemented | tags | yes | taggingDeleteTagFromEntity, newrelic/tags_tools.go:219 | docs/apis/nerdgraph/examples/nerdgraph-tagging-api-tutorial.md (24be6fc0bd7d) | write |
| `replace_entity_tags` | implemented | tags | yes | taggingReplaceTagsOnEntity, newrelic/tags_tools.go:321 | docs/apis/nerdgraph/examples/nerdgraph-tagging-api-tutorial.md (24be6fc0bd7d) | write |
| `search_entities` | implemented | other | yes | actor, newrelic/entity_ops_tools.go:16 | none recorded | read |
| `search_logs` | implemented | logs | yes | actor, newrelic/newrelic.go:635 | none recorded | read |
| `tail_logs` | implemented | logs | yes | actor, newrelic/newrelic_tools.go:591 | none recorded | read |
| `test_workflow` | documented-but-missing | workflows | no | none recorded | docs/apis/nerdgraph/examples/nerdgraph-api-workflows.md (736de4bf8db5) | write |
| `update_alert_condition` | documented-but-missing | alerting | no | none recorded | docs/apis/nerdgraph/examples/nerdgraph-api-alerts-policies.md (a6d00751d655) | write |
| `update_alert_policy` | implemented | alerting | yes | alertsPolicyUpdate, newrelic/alert_policy_tools.go:197 | docs/apis/nerdgraph/examples/nerdgraph-api-alerts-policies.md (a6d00751d655) | write |
| `update_dashboard` | implemented | dashboards | yes | dashboardUpdate, newrelic/dashboard_crud_tools.go:301 | docs/apis/nerdgraph/examples/nerdgraph-dashboards.md (81803e0cd2c4) | write |
| `update_service_level` | implemented | service-levels | yes | serviceLevelUpdate, newrelic/service_levels_tools.go:260 | docs/apis/nerdgraph/examples/nerdgraph-slm.md (dc1b50ba9f58) | write |
| `update_synthetic_monitor` | documented-but-missing | synthetics | no | none recorded | docs/apis/nerdgraph/examples/synthetics-api/overview.md (a80531065e34), docs/apis/nerdgraph/examples/synthetics-api/ping-monitor.md (2c061927a1d0), docs/apis/nerdgraph/examples/synthetics-api/private-locations.md (f15683c99f0e) | write |
| `update_workflow` | implemented | workflows | yes | aiWorkflowsUpdateWorkflow, newrelic/workflows_tools.go:358 | docs/apis/nerdgraph/examples/nerdgraph-api-workflows.md (736de4bf8db5) | write |

## Evidence and scope

- **Implemented:** 54 unique tool names extracted from Go registration calls; the count is independent of README prose.
- **Documented-but-missing:** 10 candidates remain in the historical 46-candidate specification without a registration call. They require separate implementation work and are not asserted to be absent from NerdGraph.
- **Out of scope:** live API calls, credential validation, undocumented capabilities outside the pinned schema/docs snapshot, and tool implementation changes.

See `docs/newrelic-api/tool-parity-topic-map.json` for the reviewed category-to-artifact map, [`devdocs/SPEC_NERDGRAPH_TOOLS_NEXT.md`](../../devdocs/SPEC_NERDGRAPH_TOOLS_NEXT.md) for the authoritative bounded read-only refinement batch, and `scripts/newrelic-tool-parity.sh` for validation/extraction.

## Task 2 next-batch reconciliation

The authoritative next-batch contract selects eight existing read-only tools
for refinement rather than duplicate registration. It reconciles the current
Go interfaces with this inventory: `list_synthetic_monitors` accepts
`account_id` and `limit` (not `type`); `list_workflows`,
`list_notification_channels`, and `list_workloads` accept only `account_id`
(not the inventory-only `limit`). Each selected entry in the JSON includes
field/type-level evidence from the pinned EU schema artifact and its checksum.
The NRQL-condition contract records the current text-result and OutputSchema
behavior, including the captured-schema mismatch for the currently requested
`critical` field. No production, credential, mutation, or baseline changes are
authorized by this specification. The authoritative ranking order is
`get_alert_policy`, `get_synthetic_monitor`, `list_synthetic_monitors`,
`list_nrql_alert_conditions`, `get_workflow`, `list_notification_channels`,
`list_workflows`, `list_workloads`; equal-score groups use alphabetical tool
names as their tie-break.
