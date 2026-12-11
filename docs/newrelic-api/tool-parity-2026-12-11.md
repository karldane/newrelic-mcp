# New Relic NerdGraph tool parity inventory (2026-12-11)

Baseline: `newrelic-api-2026-12-11` (`eu` schema). Registered tools measured from `newrelic/newrelic.go`: **54**.

The JSON file is the canonical deterministic record. Registration is established only from `Server.registerTools`; schema operation evidence is exact only when a README operation token appears in the pinned schema query or mutation root fields. Nested/type names are not labeled exact root operations. Documentation evidence is fail-closed against the checked-in topic map, selected baseline filesystem, manifest paths, source URLs, and checksums.

| Name | Status | Category | Registered | Schema/implementation evidence | Documentation | Safety |
|---|---|---|---:|---|---|---|
| `acknowledge_alert_violation` | implemented | alerting | yes | newrelic/newrelic_tools.go:1021, alertsViolationAcknowledge | docs/apis/nerdgraph/examples/nerdgraph-api-alerts-policies.md (a6d00751d655) | write |
| `add_dashboard_widget` | implemented | dashboards | yes | newrelic/newrelic_tools.go:1167, dashboardUpdate | docs/apis/nerdgraph/examples/nerdgraph-dashboards.md (81803e0cd2c4) | write |
| `add_entity_tags` | implemented | tags | yes | newrelic/tags_tools.go:110, taggingAddTagsToEntity | docs/apis/nerdgraph/examples/nerdgraph-tagging-api-tutorial.md (24be6fc0bd7d) | write |
| `create_alert_condition` | implemented | alerting | yes | newrelic/alert_policy_tools.go:501, alertsNrqlConditionCreate | docs/apis/nerdgraph/examples/nerdgraph-api-alerts-policies.md (a6d00751d655) | write |
| `create_alert_policy` | implemented | alerting | yes | newrelic/alert_policy_tools.go:107, alertsPolicyCreate | docs/apis/nerdgraph/examples/nerdgraph-api-alerts-policies.md (a6d00751d655) | write |
| `create_dashboard` | implemented | dashboards | yes | newrelic/dashboard_crud_tools.go:151, dashboardCreate | docs/apis/nerdgraph/examples/nerdgraph-dashboards.md (81803e0cd2c4) | write |
| `create_email_channel` | implemented | other | yes | newrelic/notifications_tools.go:316, aiNotificationsCreateChannel | none recorded | write |
| `create_ping_monitor` | implemented | synthetics | yes | newrelic/synthetics_tools.go:271, syntheticsCreateSimpleMonitor | docs/apis/nerdgraph/examples/synthetics-api/overview.md (a80531065e34), docs/apis/nerdgraph/examples/synthetics-api/ping-monitor.md (2c061927a1d0), docs/apis/nerdgraph/examples/synthetics-api/private-locations.md (f15683c99f0e) | write |
| `create_private_location` | documented-but-missing | synthetics | no | none recorded | docs/apis/nerdgraph/examples/synthetics-api/overview.md (a80531065e34), docs/apis/nerdgraph/examples/synthetics-api/ping-monitor.md (2c061927a1d0), docs/apis/nerdgraph/examples/synthetics-api/private-locations.md (f15683c99f0e) | write |
| `create_scripted_api_monitor` | documented-but-missing | synthetics | no | none recorded | docs/apis/nerdgraph/examples/synthetics-api/overview.md (a80531065e34), docs/apis/nerdgraph/examples/synthetics-api/ping-monitor.md (2c061927a1d0), docs/apis/nerdgraph/examples/synthetics-api/private-locations.md (f15683c99f0e) | write |
| `create_scripted_browser_monitor` | documented-but-missing | synthetics | no | none recorded | docs/apis/nerdgraph/examples/synthetics-api/overview.md (a80531065e34), docs/apis/nerdgraph/examples/synthetics-api/ping-monitor.md (2c061927a1d0), docs/apis/nerdgraph/examples/synthetics-api/private-locations.md (f15683c99f0e) | write |
| `create_service_level` | implemented | service-levels | yes | newrelic/service_levels_tools.go:120, serviceLevelCreate | docs/apis/nerdgraph/examples/nerdgraph-slm.md (dc1b50ba9f58) | write |
| `create_simple_browser_monitor` | documented-but-missing | synthetics | no | none recorded | docs/apis/nerdgraph/examples/synthetics-api/overview.md (a80531065e34), docs/apis/nerdgraph/examples/synthetics-api/ping-monitor.md (2c061927a1d0), docs/apis/nerdgraph/examples/synthetics-api/private-locations.md (f15683c99f0e) | write |
| `create_slack_channel` | implemented | other | yes | newrelic/notifications_tools.go:199, aiNotificationsCreateChannel | none recorded | write |
| `create_webhook_channel` | documented-but-missing | other | no | none recorded | none recorded | write |
| `create_workflow` | implemented | workflows | yes | newrelic/workflows_tools.go:210, aiWorkflowsCreateWorkflow | docs/apis/nerdgraph/examples/nerdgraph-api-workflows.md (736de4bf8db5) | write |
| `cross_account_nrql` | implemented | querying | yes | newrelic/cross_account_tools.go:16, actor | docs/apis/nerdgraph/get-started/introduction-new-relic-nerdgraph.md (753df898c9d4) | read |
| `delete_alert_condition` | documented-but-missing | alerting | no | none recorded | docs/apis/nerdgraph/examples/nerdgraph-api-alerts-policies.md (a6d00751d655) | write |
| `delete_alert_policy` | implemented | alerting | yes | newrelic/alert_policy_tools.go:292, alertsPolicyDelete | docs/apis/nerdgraph/examples/nerdgraph-api-alerts-policies.md (a6d00751d655) | write |
| `delete_dashboard` | implemented | dashboards | yes | newrelic/dashboard_crud_tools.go:423, dashboardDelete | docs/apis/nerdgraph/examples/nerdgraph-dashboards.md (81803e0cd2c4) | write |
| `delete_entity` | implemented | entities | yes | newrelic/entity_ops_tools.go:125, entityDelete | docs/apis/nerdgraph/examples/nerdgraph-entities-api-tutorial.md (c937011ace87) | write |
| `delete_notification_channel` | implemented | notifications | yes | newrelic/notifications_tools.go:428, aiNotificationsDeleteChannel | docs/apis/nerdgraph/examples/nerdgraph-api-workflows.md (736de4bf8db5) | write |
| `delete_synthetic_monitor` | implemented | synthetics | yes | newrelic/synthetics_tools.go:387, syntheticsDeleteMonitor | docs/apis/nerdgraph/examples/synthetics-api/overview.md (a80531065e34), docs/apis/nerdgraph/examples/synthetics-api/ping-monitor.md (2c061927a1d0), docs/apis/nerdgraph/examples/synthetics-api/private-locations.md (f15683c99f0e) | write |
| `delete_workflow` | implemented | workflows | yes | newrelic/workflows_tools.go:476, aiWorkflowsDeleteWorkflow | docs/apis/nerdgraph/examples/nerdgraph-api-workflows.md (736de4bf8db5) | write |
| `get_alert_conditions` | implemented | alerting | yes | newrelic/newrelic_tools.go:113, actor | docs/apis/nerdgraph/examples/nerdgraph-api-alerts-policies.md (a6d00751d655) | read |
| `get_alert_policy` | implemented | alerting | yes | newrelic/alert_policy_tools.go:16, actor | docs/apis/nerdgraph/examples/nerdgraph-api-alerts-policies.md (a6d00751d655) | read |
| `get_alert_violations` | implemented | alerting | yes | newrelic/newrelic_tools.go:375, actor | docs/apis/nerdgraph/examples/nerdgraph-api-alerts-policies.md (a6d00751d655) | read |
| `get_apm_metrics` | implemented | apm | yes | newrelic/newrelic.go:566, actor | none recorded | read |
| `get_application_metrics` | implemented | apm | yes | newrelic/newrelic_tools.go:306, actor | none recorded | read |
| `get_dashboard` | implemented | dashboards | yes | newrelic/dashboard_crud_tools.go:16, actor | docs/apis/nerdgraph/examples/nerdgraph-dashboards.md (81803e0cd2c4) | read |
| `get_dashboard_data` | implemented | dashboards | yes | newrelic/newrelic_tools.go:898, actor | docs/apis/nerdgraph/examples/nerdgraph-dashboards.md (81803e0cd2c4) | read |
| `get_entity_tags` | implemented | tags | yes | newrelic/tags_tools.go:16, actor | docs/apis/nerdgraph/examples/nerdgraph-tagging-api-tutorial.md (24be6fc0bd7d) | read |
| `get_infrastructure_metrics` | implemented | infrastructure | yes | newrelic/newrelic_tools.go:684, actor | none recorded | read |
| `get_synthetic_monitor` | implemented | synthetics | yes | newrelic/synthetics_tools.go:113, actor | docs/apis/nerdgraph/examples/synthetics-api/overview.md (a80531065e34), docs/apis/nerdgraph/examples/synthetics-api/ping-monitor.md (2c061927a1d0), docs/apis/nerdgraph/examples/synthetics-api/private-locations.md (f15683c99f0e) | read |
| `get_trace_details` | implemented | traces | yes | newrelic/newrelic_tools.go:520, NRQL | none recorded | read |
| `get_transaction_traces` | implemented | traces | yes | newrelic/newrelic_tools.go:444, NRQL | none recorded | read |
| `get_workflow` | implemented | workflows | yes | newrelic/workflows_tools.go:119, actor | docs/apis/nerdgraph/examples/nerdgraph-api-workflows.md (736de4bf8db5) | read |
| `get_workload` | implemented | workloads | yes | newrelic/workloads_tools.go:107, actor | docs/apis/nerdgraph/examples/nerdgraph-workloads-api-tutorials.md (1fe59ea6bf2a) | read |
| `list_alerts` | implemented | alerting | yes | newrelic/newrelic.go:476, actor | docs/apis/nerdgraph/examples/nerdgraph-api-alerts-policies.md (a6d00751d655) | read |
| `list_applications` | implemented | apm | yes | newrelic/newrelic_tools.go:17, actor | none recorded | read |
| `list_dashboards` | implemented | dashboards | yes | newrelic/newrelic_tools.go:809, actor | docs/apis/nerdgraph/examples/nerdgraph-dashboards.md (81803e0cd2c4) | read |
| `list_destinations` | implemented | notifications | yes | newrelic/notifications_tools.go:106, actor | docs/apis/nerdgraph/examples/nerdgraph-api-workflows.md (736de4bf8db5) | read |
| `list_notification_channels` | implemented | notifications | yes | newrelic/notifications_tools.go:15, actor | docs/apis/nerdgraph/examples/nerdgraph-api-workflows.md (736de4bf8db5) | read |
| `list_nrql_alert_conditions` | implemented | alerting | yes | newrelic/alert_policy_tools.go:364, actor | docs/apis/nerdgraph/examples/nerdgraph-api-alerts-policies.md (a6d00751d655) | read |
| `list_private_locations` | implemented | synthetics | yes | newrelic/synthetics_tools.go:183, actor | docs/apis/nerdgraph/examples/synthetics-api/overview.md (a80531065e34), docs/apis/nerdgraph/examples/synthetics-api/ping-monitor.md (2c061927a1d0), docs/apis/nerdgraph/examples/synthetics-api/private-locations.md (f15683c99f0e) | read |
| `list_service_levels` | implemented | service-levels | yes | newrelic/service_levels_tools.go:15, actor | docs/apis/nerdgraph/examples/nerdgraph-slm.md (dc1b50ba9f58) | read |
| `list_synthetic_monitors` | implemented | synthetics | yes | newrelic/synthetics_tools.go:16, actor | docs/apis/nerdgraph/examples/synthetics-api/overview.md (a80531065e34), docs/apis/nerdgraph/examples/synthetics-api/ping-monitor.md (2c061927a1d0), docs/apis/nerdgraph/examples/synthetics-api/private-locations.md (f15683c99f0e) | read |
| `list_workflows` | implemented | workflows | yes | newrelic/workflows_tools.go:16, actor | docs/apis/nerdgraph/examples/nerdgraph-api-workflows.md (736de4bf8db5) | read |
| `list_workloads` | implemented | workloads | yes | newrelic/workloads_tools.go:15, actor | docs/apis/nerdgraph/examples/nerdgraph-workloads-api-tutorials.md (1fe59ea6bf2a) | read |
| `mute_alert_condition` | documented-but-missing | alerting | no | none recorded | docs/apis/nerdgraph/examples/nerdgraph-api-alerts-policies.md (a6d00751d655) | write |
| `nrql_query` | implemented | querying | yes | newrelic/newrelic.go:418, actor | docs/apis/nerdgraph/get-started/introduction-new-relic-nerdgraph.md (753df898c9d4) | read |
| `query_traces` | implemented | traces | yes | newrelic/newrelic_tools.go:224, actor | none recorded | read |
| `remove_entity_tags` | implemented | tags | yes | newrelic/tags_tools.go:219, taggingDeleteTagFromEntity | docs/apis/nerdgraph/examples/nerdgraph-tagging-api-tutorial.md (24be6fc0bd7d) | write |
| `replace_entity_tags` | implemented | tags | yes | newrelic/tags_tools.go:321, taggingReplaceTagsOnEntity | docs/apis/nerdgraph/examples/nerdgraph-tagging-api-tutorial.md (24be6fc0bd7d) | write |
| `search_entities` | implemented | other | yes | newrelic/entity_ops_tools.go:16, actor | none recorded | read |
| `search_logs` | implemented | logs | yes | newrelic/newrelic.go:635, actor | none recorded | read |
| `tail_logs` | implemented | logs | yes | newrelic/newrelic_tools.go:591, actor | none recorded | read |
| `test_workflow` | documented-but-missing | workflows | no | none recorded | docs/apis/nerdgraph/examples/nerdgraph-api-workflows.md (736de4bf8db5) | write |
| `update_alert_condition` | documented-but-missing | alerting | no | none recorded | docs/apis/nerdgraph/examples/nerdgraph-api-alerts-policies.md (a6d00751d655) | write |
| `update_alert_policy` | implemented | alerting | yes | newrelic/alert_policy_tools.go:197, alertsPolicyUpdate | docs/apis/nerdgraph/examples/nerdgraph-api-alerts-policies.md (a6d00751d655) | write |
| `update_dashboard` | implemented | dashboards | yes | newrelic/dashboard_crud_tools.go:301, dashboardUpdate | docs/apis/nerdgraph/examples/nerdgraph-dashboards.md (81803e0cd2c4) | write |
| `update_service_level` | implemented | service-levels | yes | newrelic/service_levels_tools.go:260, serviceLevelUpdate | docs/apis/nerdgraph/examples/nerdgraph-slm.md (dc1b50ba9f58) | write |
| `update_synthetic_monitor` | documented-but-missing | synthetics | no | none recorded | docs/apis/nerdgraph/examples/synthetics-api/overview.md (a80531065e34), docs/apis/nerdgraph/examples/synthetics-api/ping-monitor.md (2c061927a1d0), docs/apis/nerdgraph/examples/synthetics-api/private-locations.md (f15683c99f0e) | write |
| `update_workflow` | implemented | workflows | yes | newrelic/workflows_tools.go:358, aiWorkflowsUpdateWorkflow | docs/apis/nerdgraph/examples/nerdgraph-api-workflows.md (736de4bf8db5) | write |

## Evidence and scope

- **Implemented:** 54 unique tool names extracted from Go registration calls; the count is independent of README prose.
- **Documented-but-missing:** 10 candidates remain in the historical 46-candidate specification without a registration call. They require separate implementation work and are not asserted to be absent from NerdGraph.
- **Out of scope:** live API calls, credential validation, undocumented capabilities outside the pinned schema/docs snapshot, and tool implementation changes.

See `docs/newrelic-api/tool-parity-topic-map.json` for the reviewed category-to-artifact map and `scripts/newrelic-tool-parity.sh` for validation/extraction.
