# New Relic NerdGraph tool parity inventory (2026-12-11)

Baseline: `newrelic-api-2026-12-11` (`eu` schema). Registered tools measured from `newrelic/newrelic.go`: **58** (including `nrql_async_query` and `nrql_query_progress`).

**Workload limitation:** `list_workloads` remains **partial**. Its legacy `workloads`/`workloadStatus` fields are deprecated or unproven against the pinned EU schema; validate the schema-backed `collection`/`collections` contract before changing that status.

The JSON file is the canonical deterministic record; this table is rendered from the same generated entries. Registration is separate from semantic status: registered tools require schema and documentation evidence. Schema evidence includes exact root operation, schema-field, and implementation source line when available. Documentation evidence is fail-closed against the checked-in topic map, baseline filesystem, manifest paths, source URLs, and checksums.

| Name | Status | Category | Registered | Schema/implementation evidence | Documentation | Safety |
|---|---|---|---:|---|---|---|
| `acknowledge_alert_violation` | partial | alerting | yes | newrelic/newrelic_tools.go:1021, alertsViolationAcknowledge | docs/apis/nerdgraph/examples/nerdgraph-api-alerts-policies.md (a6d00751d655) | write |
| `add_dashboard_widget` | implemented | dashboards | yes | dashboardUpdate, dashboardUpdate, newrelic/newrelic_tools.go:1167 | docs/apis/nerdgraph/examples/nerdgraph-dashboards.md (81803e0cd2c4) | write |
| `add_entity_tags` | implemented | tags | yes | taggingAddTagsToEntity, taggingAddTagsToEntity, newrelic/tags_tools.go:110 | docs/apis/nerdgraph/examples/nerdgraph-tagging-api-tutorial.md (24be6fc0bd7d) | write |
| `create_alert_condition` | partial | alerting | yes | newrelic/alert_policy_tools.go:486, alertsNrqlConditionCreate | docs/apis/nerdgraph/examples/nerdgraph-api-alerts-policies.md (a6d00751d655) | write |
| `create_alert_policy` | implemented | alerting | yes | alertsPolicyCreate, alertsPolicyCreate, newrelic/alert_policy_tools.go:107 | docs/apis/nerdgraph/examples/nerdgraph-api-alerts-policies.md (a6d00751d655) | write |
| `create_dashboard` | implemented | dashboards | yes | dashboardCreate, dashboardCreate, newrelic/dashboard_crud_tools.go:151 | docs/apis/nerdgraph/examples/nerdgraph-dashboards.md (81803e0cd2c4) | write |
| `create_email_channel` | implemented | notifications | yes | aiNotificationsCreateChannel, aiNotificationsCreateChannel, newrelic/notifications_tools.go:316 | docs/apis/nerdgraph/examples/nerdgraph-api-workflows.md (736de4bf8db5) | write |
| `create_ping_monitor` | implemented | synthetics | yes | syntheticsCreateSimpleMonitor, syntheticsCreateSimpleMonitor, newrelic/synthetics_tools.go:266 | docs/apis/nerdgraph/examples/synthetics-api/overview.md (a80531065e34), docs/apis/nerdgraph/examples/synthetics-api/ping-monitor.md (2c061927a1d0), docs/apis/nerdgraph/examples/synthetics-api/private-locations.md (f15683c99f0e) | write |
| `create_private_location` | documented-but-missing | synthetics | no | none recorded | docs/apis/nerdgraph/examples/synthetics-api/overview.md (a80531065e34), docs/apis/nerdgraph/examples/synthetics-api/ping-monitor.md (2c061927a1d0), docs/apis/nerdgraph/examples/synthetics-api/private-locations.md (f15683c99f0e) | write |
| `create_scripted_api_monitor` | documented-but-missing | synthetics | no | none recorded | docs/apis/nerdgraph/examples/synthetics-api/overview.md (a80531065e34), docs/apis/nerdgraph/examples/synthetics-api/ping-monitor.md (2c061927a1d0), docs/apis/nerdgraph/examples/synthetics-api/private-locations.md (f15683c99f0e) | write |
| `create_scripted_browser_monitor` | documented-but-missing | synthetics | no | none recorded | docs/apis/nerdgraph/examples/synthetics-api/overview.md (a80531065e34), docs/apis/nerdgraph/examples/synthetics-api/ping-monitor.md (2c061927a1d0), docs/apis/nerdgraph/examples/synthetics-api/private-locations.md (f15683c99f0e) | write |
| `create_service_level` | implemented | service-levels | yes | serviceLevelCreate, serviceLevelCreate, newrelic/service_levels_tools.go:120 | docs/apis/nerdgraph/examples/nerdgraph-slm.md (dc1b50ba9f58) | write |
| `create_simple_browser_monitor` | documented-but-missing | synthetics | no | none recorded | docs/apis/nerdgraph/examples/synthetics-api/overview.md (a80531065e34), docs/apis/nerdgraph/examples/synthetics-api/ping-monitor.md (2c061927a1d0), docs/apis/nerdgraph/examples/synthetics-api/private-locations.md (f15683c99f0e) | write |
| `create_slack_channel` | implemented | notifications | yes | aiNotificationsCreateChannel, aiNotificationsCreateChannel, newrelic/notifications_tools.go:199 | docs/apis/nerdgraph/examples/nerdgraph-api-workflows.md (736de4bf8db5) | write |
| `create_webhook_channel` | documented-but-missing | other | no | none recorded | none recorded | write |
| `create_workflow` | implemented | workflows | yes | aiWorkflowsCreateWorkflow, aiWorkflowsCreateWorkflow, newrelic/workflows_tools.go:210 | docs/apis/nerdgraph/examples/nerdgraph-api-workflows.md (736de4bf8db5) | write |
| `cross_account_nrql` | implemented | querying | yes | actor, actor, newrelic/cross_account_tools.go:16 | docs/apis/nerdgraph/examples/async-queries-nrql-tutorial.md (3c1311420ba2), docs/apis/nerdgraph/get-started/introduction-new-relic-nerdgraph.md (753df898c9d4) | read |
| `delete_alert_condition` | documented-but-missing | alerting | no | none recorded | docs/apis/nerdgraph/examples/nerdgraph-api-alerts-policies.md (a6d00751d655) | write |
| `delete_alert_policy` | implemented | alerting | yes | alertsPolicyDelete, alertsPolicyDelete, newrelic/alert_policy_tools.go:292 | docs/apis/nerdgraph/examples/nerdgraph-api-alerts-policies.md (a6d00751d655) | write |
| `delete_dashboard` | implemented | dashboards | yes | dashboardDelete, dashboardDelete, newrelic/dashboard_crud_tools.go:423 | docs/apis/nerdgraph/examples/nerdgraph-dashboards.md (81803e0cd2c4) | write |
| `delete_entity` | implemented | entities | yes | entityDelete, entityDelete, newrelic/entity_ops_tools.go:125 | docs/apis/nerdgraph/examples/nerdgraph-entities-api-tutorial.md (c937011ace87) | write |
| `delete_notification_channel` | implemented | notifications | yes | aiNotificationsDeleteChannel, aiNotificationsDeleteChannel, newrelic/notifications_tools.go:428 | docs/apis/nerdgraph/examples/nerdgraph-api-workflows.md (736de4bf8db5) | write |
| `delete_synthetic_monitor` | implemented | synthetics | yes | syntheticsDeleteMonitor, syntheticsDeleteMonitor, newrelic/synthetics_tools.go:382 | docs/apis/nerdgraph/examples/synthetics-api/overview.md (a80531065e34), docs/apis/nerdgraph/examples/synthetics-api/ping-monitor.md (2c061927a1d0), docs/apis/nerdgraph/examples/synthetics-api/private-locations.md (f15683c99f0e) | write |
| `delete_workflow` | implemented | workflows | yes | aiWorkflowsDeleteWorkflow, aiWorkflowsDeleteWorkflow, newrelic/workflows_tools.go:476 | docs/apis/nerdgraph/examples/nerdgraph-api-workflows.md (736de4bf8db5) | write |
| `get_alert_conditions` | implemented | alerting | yes | actor, actor, newrelic/newrelic_tools.go:113 | docs/apis/nerdgraph/examples/nerdgraph-api-alerts-policies.md (a6d00751d655) | read |
| `get_alert_policy` | implemented | alerting | yes | actor, actor, newrelic/alert_policy_tools.go:16 | docs/apis/nerdgraph/examples/nerdgraph-api-alerts-policies.md (a6d00751d655) | read |
| `get_alert_violations` | implemented | alerting | yes | actor, actor, newrelic/newrelic_tools.go:375 | docs/apis/nerdgraph/examples/nerdgraph-api-alerts-policies.md (a6d00751d655) | read |
| `get_apm_metrics` | partial | apm | yes | actor, actor, newrelic/newrelic.go:575 | none recorded | read |
| `get_application_metrics` | partial | apm | yes | actor, actor, newrelic/newrelic_tools.go:306 | none recorded | read |
| `get_dashboard` | implemented | dashboards | yes | actor, actor, newrelic/dashboard_crud_tools.go:16 | docs/apis/nerdgraph/examples/nerdgraph-dashboards.md (81803e0cd2c4) | read |
| `get_dashboard_data` | implemented | dashboards | yes | actor, actor, newrelic/newrelic_tools.go:898 | docs/apis/nerdgraph/examples/nerdgraph-dashboards.md (81803e0cd2c4) | read |
| `get_entity_tags` | implemented | tags | yes | actor, actor, newrelic/tags_tools.go:16 | docs/apis/nerdgraph/examples/nerdgraph-tagging-api-tutorial.md (24be6fc0bd7d) | read |
| `get_infrastructure_metrics` | partial | infrastructure | yes | actor, actor, newrelic/newrelic_tools.go:684 | none recorded | read |
| `get_synthetic_monitor` | implemented | synthetics | yes | actor, actor, newrelic/synthetics_tools.go:108 | docs/apis/nerdgraph/examples/synthetics-api/overview.md (a80531065e34), docs/apis/nerdgraph/examples/synthetics-api/ping-monitor.md (2c061927a1d0), docs/apis/nerdgraph/examples/synthetics-api/private-locations.md (f15683c99f0e) | read |
| `get_trace_details` | partial | traces | yes | newrelic/newrelic_tools.go:520, NRQL | none recorded | read |
| `get_transaction_traces` | partial | traces | yes | newrelic/newrelic_tools.go:444, NRQL | none recorded | read |
| `get_workflow` | implemented | workflows | yes | actor, actor, newrelic/workflows_tools.go:119 | docs/apis/nerdgraph/examples/nerdgraph-api-workflows.md (736de4bf8db5) | read |
| `get_workload` | implemented | workloads | yes | actor, actor, newrelic/workloads_tools.go:120 | docs/apis/nerdgraph/examples/nerdgraph-workloads-api-tutorials.md (1fe59ea6bf2a) | read |
| `list_alerts` | implemented | alerting | yes | actor, actor, newrelic/newrelic.go:485 | docs/apis/nerdgraph/examples/nerdgraph-api-alerts-policies.md (a6d00751d655) | read |
| `list_applications` | partial | apm | yes | actor, actor, newrelic/newrelic_tools.go:17 | none recorded | read |
| `list_cloud_providers` | implemented | cloud-integrations | yes | actor, actor, newrelic/cloud_tools.go:17, account, cloud, providers, id, name, slug | docs/apis/nerdgraph/examples/nerdgraph-cloud-integrations-api-tutorial.md (a8b4711ee332) | read |
| `list_dashboards` | implemented | dashboards | yes | actor, actor, newrelic/newrelic_tools.go:809 | docs/apis/nerdgraph/examples/nerdgraph-dashboards.md (81803e0cd2c4) | read |
| `list_destinations` | implemented | notifications | yes | actor, actor, newrelic/notifications_tools.go:106 | docs/apis/nerdgraph/examples/nerdgraph-api-workflows.md (736de4bf8db5) | read |
| `list_notification_channels` | implemented | notifications | yes | actor, actor, newrelic/notifications_tools.go:15 | docs/apis/nerdgraph/examples/nerdgraph-api-workflows.md (736de4bf8db5) | read |
| `list_nrql_alert_conditions` | implemented | alerting | yes | actor, actor, newrelic/alert_policy_tools.go:364 | docs/apis/nerdgraph/examples/nerdgraph-api-alerts-policies.md (a6d00751d655) | read |
| `list_private_locations` | implemented | synthetics | yes | actor, actor, newrelic/synthetics_tools.go:178 | docs/apis/nerdgraph/examples/synthetics-api/overview.md (a80531065e34), docs/apis/nerdgraph/examples/synthetics-api/ping-monitor.md (2c061927a1d0), docs/apis/nerdgraph/examples/synthetics-api/private-locations.md (f15683c99f0e) | read |
| `list_service_levels` | implemented | service-levels | yes | actor, actor, newrelic/service_levels_tools.go:15 | docs/apis/nerdgraph/examples/nerdgraph-slm.md (dc1b50ba9f58) | read |
| `list_synthetic_monitors` | implemented | synthetics | yes | actor, actor, newrelic/synthetics_tools.go:16 | docs/apis/nerdgraph/examples/synthetics-api/overview.md (a80531065e34), docs/apis/nerdgraph/examples/synthetics-api/ping-monitor.md (2c061927a1d0), docs/apis/nerdgraph/examples/synthetics-api/private-locations.md (f15683c99f0e) | read |
| `list_teams` | implemented | teams | yes | actor, actor, newrelic/teams_tools.go:16 | docs/apis/nerdgraph/examples/nerdgraph-teams-tutorial.md (206031d75504) | read |
| `list_workflows` | implemented | workflows | yes | actor, actor, newrelic/workflows_tools.go:16 | docs/apis/nerdgraph/examples/nerdgraph-api-workflows.md (736de4bf8db5) | read |
| `list_workloads` | partial | workloads | yes | actor, actor, newrelic/workloads_tools.go:15 | docs/apis/nerdgraph/examples/nerdgraph-workloads-api-tutorials.md (1fe59ea6bf2a) | read |
| `mute_alert_condition` | documented-but-missing | alerting | no | none recorded | docs/apis/nerdgraph/examples/nerdgraph-api-alerts-policies.md (a6d00751d655) | write |
| `nrql_async_query` | implemented | querying | yes | actor, actor, newrelic/async_nrql_tools.go:184 | docs/apis/nerdgraph/examples/async-queries-nrql-tutorial.md (3c1311420ba2), docs/apis/nerdgraph/get-started/introduction-new-relic-nerdgraph.md (753df898c9d4) | read |
| `nrql_query` | implemented | querying | yes | actor, actor, newrelic/newrelic.go:427 | docs/apis/nerdgraph/examples/async-queries-nrql-tutorial.md (3c1311420ba2), docs/apis/nerdgraph/get-started/introduction-new-relic-nerdgraph.md (753df898c9d4) | read |
| `nrql_query_progress` | implemented | querying | yes | actor, actor, newrelic/async_nrql_tools.go:223 | docs/apis/nerdgraph/examples/async-queries-nrql-tutorial.md (3c1311420ba2), docs/apis/nerdgraph/get-started/introduction-new-relic-nerdgraph.md (753df898c9d4) | read |
| `query_traces` | partial | traces | yes | actor, actor, newrelic/newrelic_tools.go:224 | none recorded | read |
| `remove_entity_tags` | implemented | tags | yes | taggingDeleteTagFromEntity, taggingDeleteTagFromEntity, newrelic/tags_tools.go:219 | docs/apis/nerdgraph/examples/nerdgraph-tagging-api-tutorial.md (24be6fc0bd7d) | write |
| `replace_entity_tags` | implemented | tags | yes | taggingReplaceTagsOnEntity, taggingReplaceTagsOnEntity, newrelic/tags_tools.go:321 | docs/apis/nerdgraph/examples/nerdgraph-tagging-api-tutorial.md (24be6fc0bd7d) | write |
| `search_entities` | implemented | entities | yes | actor, actor, newrelic/entity_ops_tools.go:16 | docs/apis/nerdgraph/examples/nerdgraph-entities-api-tutorial.md (c937011ace87) | read |
| `search_logs` | partial | logs | yes | actor, actor, newrelic/newrelic.go:644 | none recorded | read |
| `tail_logs` | partial | logs | yes | actor, actor, newrelic/newrelic_tools.go:591 | none recorded | read |
| `test_workflow` | documented-but-missing | workflows | no | none recorded | docs/apis/nerdgraph/examples/nerdgraph-api-workflows.md (736de4bf8db5) | write |
| `update_alert_condition` | documented-but-missing | alerting | no | none recorded | docs/apis/nerdgraph/examples/nerdgraph-api-alerts-policies.md (a6d00751d655) | write |
| `update_alert_policy` | implemented | alerting | yes | alertsPolicyUpdate, alertsPolicyUpdate, newrelic/alert_policy_tools.go:197 | docs/apis/nerdgraph/examples/nerdgraph-api-alerts-policies.md (a6d00751d655) | write |
| `update_dashboard` | implemented | dashboards | yes | dashboardUpdate, dashboardUpdate, newrelic/dashboard_crud_tools.go:301 | docs/apis/nerdgraph/examples/nerdgraph-dashboards.md (81803e0cd2c4) | write |
| `update_service_level` | implemented | service-levels | yes | serviceLevelUpdate, serviceLevelUpdate, newrelic/service_levels_tools.go:260 | docs/apis/nerdgraph/examples/nerdgraph-slm.md (dc1b50ba9f58) | write |
| `update_synthetic_monitor` | documented-but-missing | synthetics | no | none recorded | docs/apis/nerdgraph/examples/synthetics-api/overview.md (a80531065e34), docs/apis/nerdgraph/examples/synthetics-api/ping-monitor.md (2c061927a1d0), docs/apis/nerdgraph/examples/synthetics-api/private-locations.md (f15683c99f0e) | write |
| `update_workflow` | implemented | workflows | yes | aiWorkflowsUpdateWorkflow, aiWorkflowsUpdateWorkflow, newrelic/workflows_tools.go:358 | docs/apis/nerdgraph/examples/nerdgraph-api-workflows.md (736de4bf8db5) | write |

## Evidence and scope

- **Registered:** 58 unique tool names extracted from Go registration calls; the count is independent of README prose.
- **Status:** `implemented` requires schema and documentation evidence; `partial` identifies registered tools lacking one or more evidence dimensions; `documented-but-missing` identifies specification candidates without a registration.
- **Out of scope:** live API calls, credential validation, undocumented capabilities outside the pinned schema/docs snapshot, and tool implementation changes.
