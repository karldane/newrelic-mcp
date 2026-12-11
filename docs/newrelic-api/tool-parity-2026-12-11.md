# New Relic NerdGraph tool parity inventory (2026-12-11)

Baseline: `newrelic-api-2026-12-11` (`eu` schema). Registered tools measured from `newrelic/newrelic.go`: **54**.

The JSON file is the canonical deterministic record. Registration is established only from `Server.registerTools`; schema evidence is limited to names found in the pinned `schema/introspection.json`; documentation evidence points to files in the pinned official New Relic snapshot. A documented-but-missing status means no local registration was found, not that New Relic lacks the capability.

| Name | Status | Category | Registered | Schema evidence | Documentation | Safety |
|---|---|---|---:|---|---|---|
| `acknowledge_alert_violation` | implemented | alerting | yes | none recorded | docs/apis/nerdgraph/examples/nerdgraph-api-alerts-policies.md | write |
| `add_dashboard_widget` | implemented | dashboards | yes | dashboardUpdate | docs/apis/nerdgraph/examples/nerdgraph-dashboards.md | write |
| `add_entity_tags` | implemented | tags | yes | taggingAddTagsToEntity | docs/apis/nerdgraph/examples/nerdgraph-tagging-api-tutorial.md | write |
| `create_alert_condition` | implemented | alerting | yes | none recorded | docs/apis/nerdgraph/examples/nerdgraph-api-alerts-policies.md | write |
| `create_alert_policy` | implemented | alerting | yes | alertsPolicyCreate | docs/apis/nerdgraph/examples/nerdgraph-api-alerts-policies.md | write |
| `create_dashboard` | implemented | dashboards | yes | dashboardCreate | docs/apis/nerdgraph/examples/nerdgraph-dashboards.md | write |
| `create_email_channel` | implemented | other | yes | EMAIL, aiNotificationsCreateChannel, type | none recorded | write |
| `create_ping_monitor` | implemented | synthetics | yes | syntheticsCreateSimpleMonitor | docs/apis/nerdgraph/examples/synthetics-api/overview.md, docs/apis/nerdgraph/examples/synthetics-api/ping-monitor.md, docs/apis/nerdgraph/examples/synthetics-api/private-locations.md | write |
| `create_private_location` | documented-but-missing | synthetics | no | none recorded | docs/apis/nerdgraph/examples/synthetics-api/overview.md, docs/apis/nerdgraph/examples/synthetics-api/ping-monitor.md, docs/apis/nerdgraph/examples/synthetics-api/private-locations.md | write |
| `create_scripted_api_monitor` | documented-but-missing | synthetics | no | none recorded | docs/apis/nerdgraph/examples/synthetics-api/overview.md, docs/apis/nerdgraph/examples/synthetics-api/ping-monitor.md, docs/apis/nerdgraph/examples/synthetics-api/private-locations.md | write |
| `create_scripted_browser_monitor` | documented-but-missing | synthetics | no | none recorded | docs/apis/nerdgraph/examples/synthetics-api/overview.md, docs/apis/nerdgraph/examples/synthetics-api/ping-monitor.md, docs/apis/nerdgraph/examples/synthetics-api/private-locations.md | write |
| `create_service_level` | implemented | service-levels | yes | serviceLevelCreate | docs/apis/nerdgraph/examples/nerdgraph-slm.md | write |
| `create_simple_browser_monitor` | documented-but-missing | synthetics | no | none recorded | docs/apis/nerdgraph/examples/synthetics-api/overview.md, docs/apis/nerdgraph/examples/synthetics-api/ping-monitor.md, docs/apis/nerdgraph/examples/synthetics-api/private-locations.md | write |
| `create_slack_channel` | implemented | other | yes | SLACK, aiNotificationsCreateChannel, type | none recorded | write |
| `create_webhook_channel` | documented-but-missing | other | no | none recorded | none recorded | write |
| `create_workflow` | implemented | workflows | yes | aiWorkflowsCreateWorkflow | docs/apis/nerdgraph/examples/nerdgraph-api-workflows.md | write |
| `cross_account_nrql` | implemented | querying | yes | account, actor, nrql | docs/apis/nerdgraph/get-started/introduction-new-relic-nerdgraph.md | read |
| `delete_alert_condition` | documented-but-missing | alerting | no | none recorded | docs/apis/nerdgraph/examples/nerdgraph-api-alerts-policies.md | write |
| `delete_alert_policy` | implemented | alerting | yes | alertsPolicyDelete | docs/apis/nerdgraph/examples/nerdgraph-api-alerts-policies.md | write |
| `delete_dashboard` | implemented | dashboards | yes | dashboardDelete | docs/apis/nerdgraph/examples/nerdgraph-dashboards.md | write |
| `delete_entity` | implemented | entities | yes | entityDelete | docs/apis/nerdgraph/examples/nerdgraph-entities-api-tutorial.md | write |
| `delete_notification_channel` | implemented | notifications | yes | aiNotificationsDeleteChannel | docs/apis/nerdgraph/examples/nerdgraph-api-workflows.md | write |
| `delete_synthetic_monitor` | implemented | synthetics | yes | syntheticsDeleteMonitor | docs/apis/nerdgraph/examples/synthetics-api/overview.md, docs/apis/nerdgraph/examples/synthetics-api/ping-monitor.md, docs/apis/nerdgraph/examples/synthetics-api/private-locations.md | write |
| `delete_workflow` | implemented | workflows | yes | aiWorkflowsDeleteWorkflow | docs/apis/nerdgraph/examples/nerdgraph-api-workflows.md | write |
| `get_alert_conditions` | implemented | alerting | yes | account, actor, alerts | docs/apis/nerdgraph/examples/nerdgraph-api-alerts-policies.md | read |
| `get_alert_policy` | implemented | alerting | yes | account, actor, alerts, policy | docs/apis/nerdgraph/examples/nerdgraph-api-alerts-policies.md | read |
| `get_alert_violations` | implemented | alerting | yes | NRQL, account, actor, nrql, query | docs/apis/nerdgraph/examples/nerdgraph-api-alerts-policies.md | read |
| `get_apm_metrics` | implemented | apm | yes | account, actor, nrql | none recorded | read |
| `get_application_metrics` | implemented | apm | yes | account, actor, nrql | none recorded | read |
| `get_dashboard` | implemented | dashboards | yes | DashboardEntity, actor, entity | docs/apis/nerdgraph/examples/nerdgraph-dashboards.md | read |
| `get_dashboard_data` | implemented | dashboards | yes | DashboardEntity, actor, entity | docs/apis/nerdgraph/examples/nerdgraph-dashboards.md | read |
| `get_entity_tags` | implemented | tags | yes | actor, entity, tags | docs/apis/nerdgraph/examples/nerdgraph-tagging-api-tutorial.md | read |
| `get_infrastructure_metrics` | implemented | infrastructure | yes | account, actor, nrql | none recorded | read |
| `get_synthetic_monitor` | implemented | synthetics | yes | SyntheticMonitorEntityOutline, actor, entity | docs/apis/nerdgraph/examples/synthetics-api/overview.md, docs/apis/nerdgraph/examples/synthetics-api/ping-monitor.md, docs/apis/nerdgraph/examples/synthetics-api/private-locations.md | read |
| `get_trace_details` | implemented | traces | yes | NRQL | none recorded | read |
| `get_transaction_traces` | implemented | traces | yes | NRQL | none recorded | read |
| `get_workflow` | implemented | workflows | yes | account, actor, aiWorkflows, filter, workflows | docs/apis/nerdgraph/examples/nerdgraph-api-workflows.md | read |
| `get_workload` | implemented | workloads | yes | WorkloadEntity, actor, entity | docs/apis/nerdgraph/examples/nerdgraph-workloads-api-tutorials.md | read |
| `list_alerts` | implemented | alerting | yes | account, actor, alerts, policiesSearch | docs/apis/nerdgraph/examples/nerdgraph-api-alerts-policies.md | read |
| `list_applications` | implemented | apm | yes | APM, APPLICATION, actor, domain, entitySearch, type | none recorded | read |
| `list_dashboards` | implemented | dashboards | yes | DASHBOARD, actor, domain, entitySearch, type | docs/apis/nerdgraph/examples/nerdgraph-dashboards.md | read |
| `list_destinations` | implemented | notifications | yes | account, actor, aiNotifications, destinations | docs/apis/nerdgraph/examples/nerdgraph-api-workflows.md | read |
| `list_notification_channels` | implemented | notifications | yes | account, actor, aiNotifications, channels | docs/apis/nerdgraph/examples/nerdgraph-api-workflows.md | read |
| `list_nrql_alert_conditions` | implemented | alerting | yes | account, actor, alerts, nrqlConditionsSearch | docs/apis/nerdgraph/examples/nerdgraph-api-alerts-policies.md | read |
| `list_private_locations` | implemented | synthetics | yes | SYNTH, actor, domain, entitySearch, type | docs/apis/nerdgraph/examples/synthetics-api/overview.md, docs/apis/nerdgraph/examples/synthetics-api/ping-monitor.md, docs/apis/nerdgraph/examples/synthetics-api/private-locations.md | read |
| `list_service_levels` | implemented | service-levels | yes | actor, entity | docs/apis/nerdgraph/examples/nerdgraph-slm.md | read |
| `list_synthetic_monitors` | implemented | synthetics | yes | MONITOR, SYNTH, actor, domain, entitySearch, type | docs/apis/nerdgraph/examples/synthetics-api/overview.md, docs/apis/nerdgraph/examples/synthetics-api/ping-monitor.md, docs/apis/nerdgraph/examples/synthetics-api/private-locations.md | read |
| `list_workflows` | implemented | workflows | yes | account, actor, aiWorkflows, workflows | docs/apis/nerdgraph/examples/nerdgraph-api-workflows.md | read |
| `list_workloads` | implemented | workloads | yes | account, actor, workload | docs/apis/nerdgraph/examples/nerdgraph-workloads-api-tutorials.md | read |
| `mute_alert_condition` | documented-but-missing | alerting | no | none recorded | docs/apis/nerdgraph/examples/nerdgraph-api-alerts-policies.md | write |
| `nrql_query` | implemented | querying | yes | account, actor, nrql | docs/apis/nerdgraph/get-started/introduction-new-relic-nerdgraph.md | read |
| `query_traces` | implemented | traces | yes | account, actor, nrql | none recorded | read |
| `remove_entity_tags` | implemented | tags | yes | taggingDeleteTagFromEntity | docs/apis/nerdgraph/examples/nerdgraph-tagging-api-tutorial.md | write |
| `replace_entity_tags` | implemented | tags | yes | taggingReplaceTagsOnEntity | docs/apis/nerdgraph/examples/nerdgraph-tagging-api-tutorial.md | write |
| `search_entities` | implemented | other | yes | actor, entitySearch, queryBuilder | none recorded | read |
| `search_logs` | implemented | logs | yes | account, actor, nrql | none recorded | read |
| `tail_logs` | implemented | logs | yes | account, actor, nrql | none recorded | read |
| `test_workflow` | documented-but-missing | workflows | no | none recorded | docs/apis/nerdgraph/examples/nerdgraph-api-workflows.md | write |
| `update_alert_condition` | documented-but-missing | alerting | no | none recorded | docs/apis/nerdgraph/examples/nerdgraph-api-alerts-policies.md | write |
| `update_alert_policy` | implemented | alerting | yes | alertsPolicyUpdate | docs/apis/nerdgraph/examples/nerdgraph-api-alerts-policies.md | write |
| `update_dashboard` | implemented | dashboards | yes | dashboardUpdate | docs/apis/nerdgraph/examples/nerdgraph-dashboards.md | write |
| `update_service_level` | implemented | service-levels | yes | serviceLevelUpdate | docs/apis/nerdgraph/examples/nerdgraph-slm.md | write |
| `update_synthetic_monitor` | documented-but-missing | synthetics | no | none recorded | docs/apis/nerdgraph/examples/synthetics-api/overview.md, docs/apis/nerdgraph/examples/synthetics-api/ping-monitor.md, docs/apis/nerdgraph/examples/synthetics-api/private-locations.md | write |
| `update_workflow` | implemented | workflows | yes | aiWorkflowsUpdateWorkflow | docs/apis/nerdgraph/examples/nerdgraph-api-workflows.md | write |

## Evidence and scope

- **Implemented:** 54 unique tool names extracted from Go registration calls; the count is independent of README prose.
- **Documented-but-missing:** 10 candidates remain in the historical 46-candidate specification without a registration call. They require separate implementation work and are not asserted to be absent from NerdGraph.
- **Out of scope:** live API calls, credential validation, undocumented capabilities outside the pinned schema/docs snapshot, and tool implementation changes.

See `scripts/newrelic-tool-parity.sh` for the deterministic extraction and `scripts/newrelic-tool-parity_test.sh` for duplicate, count, evidence, and repeatability checks.
