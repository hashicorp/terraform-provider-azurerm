## 5.16.0 (December 3, 2026)

FEATURES:

* **New Data Source**: `azurerm_machine_learning_registry` ([#32613](https://github.com/hashicorp/terraform-provider-azurerm/issues/32613))
* **New List Resource**: `azurerm_machine_learning_registry` ([#32613](https://github.com/hashicorp/terraform-provider-azurerm/issues/32613))
* **New Resource**: `azurerm_machine_learning_registry` ([#32613](https://github.com/hashicorp/terraform-provider-azurerm/issues/32613))

ENHANCEMENTS:

* dependencies: `go-azure-sdk` - update to `v0.20261120.1084759` ([#33927](https://github.com/hashicorp/terraform-provider-azurerm/issues/33927))
* dependencies: `hashicorp/go-azure-helpers` - update to `v0.83.0` ([#33936](https://github.com/hashicorp/terraform-provider-azurerm/issues/33936))
* dependencies: `hashicorp/terraform-plugin-sdk/v2` - update to `v2.41.1` ([#33936](https://github.com/hashicorp/terraform-provider-azurerm/issues/33936))
* Data Source: `azurerm_data_factory` - export the `github_configuration.last_commit_id` property ([#33950](https://github.com/hashicorp/terraform-provider-azurerm/issues/33950))
* `azurerm_data_factory` - add support for the `github_configuration.last_commit_id` property ([#33950](https://github.com/hashicorp/terraform-provider-azurerm/issues/33950))
* `azurerm_public_ip_prefix` - add support for the `edge_zone` property ([#33272](https://github.com/hashicorp/terraform-provider-azurerm/issues/33272))
* `azurerm_log_analytics_saved_search` - add support for updating the resource without recreating it ([#33981](https://github.com/hashicorp/terraform-provider-azurerm/issues/33981))
* `azurerm_postgresql_flexible_server` - support the Dsv5, Dasv5, Dsv6, Dasv6, Esv5, Easv5, Esv6 and Easv6 SKUs, `E20ads_v5` and the isolated `E104is_v5`, `E112ias_v5`, `E192is_v6` and `E192ids_v6` SKUs for the `sku_name` property ([#33979](https://github.com/hashicorp/terraform-provider-azurerm/issues/33979))
* `clients` - decouple collected clients from individual resources - build-time improvement only ([#34019](https://github.com/hashicorp/terraform-provider-azurerm/issues/34019))

BUG FIXES:

* Data Source: `azurerm_kubernetes_automatic_cluster` - fix parsing error when the API returns `private_cluster.private_dns_zone_id` as lowercase `system` or `none` ([#33907](https://github.com/hashicorp/terraform-provider-azurerm/issues/33907))
* `azurerm_kubernetes_automatic_cluster` - fix parsing error when the API returns `private_cluster.private_dns_zone_id` as lowercase `system` or `none` ([#33907](https://github.com/hashicorp/terraform-provider-azurerm/issues/33907))

## 5.15.0 (November 23, 2026)

FEATURES:

* **New List Resource**: `azurerm_cdn_frontdoor_edge_action` ([#33825](https://github.com/hashicorp/terraform-provider-azurerm/issues/33825))
* **New List Resource**: `azurerm_data_protection_backup_vault_resource_guard_association` ([#32416](https://github.com/hashicorp/terraform-provider-azurerm/issues/32416))
* **New List Resource**: `azurerm_horizondb_cluster` ([#33865](https://github.com/hashicorp/terraform-provider-azurerm/issues/33865))
* **New List Resource**: `azurerm_horizondb_firewall_rule` ([#33865](https://github.com/hashicorp/terraform-provider-azurerm/issues/33865))
* **New Resource**: `azurerm_cdn_frontdoor_edge_action` ([#33825](https://github.com/hashicorp/terraform-provider-azurerm/issues/33825))
* **New Resource**: `azurerm_data_protection_backup_vault_resource_guard_association` ([#32416](https://github.com/hashicorp/terraform-provider-azurerm/issues/32416))
* **New Resource**: `azurerm_horizondb_cluster` ([#33865](https://github.com/hashicorp/terraform-provider-azurerm/issues/33865))
* **New Resource**: `azurerm_horizondb_firewall_rule` ([#33865](https://github.com/hashicorp/terraform-provider-azurerm/issues/33865))
* **New Resource**: `azurerm_search_service_datasource_blob` ([#32083](https://github.com/hashicorp/terraform-provider-azurerm/issues/32083))

ENHANCEMENTS:

* dependencies: `go-azure-sdk` - update to `v0.20261116.1144656` ([#33864](https://github.com/hashicorp/terraform-provider-azurerm/issues/33864))
* dependencies: `postgresql` - update API version to `2026-10-01` ([#33869](https://github.com/hashicorp/terraform-provider-azurerm/issues/33869))
* `azurerm_web_application_firewall_policy` - add support for the `managed_rules.exception` property ([#33581](https://github.com/hashicorp/terraform-provider-azurerm/issues/33581))
* `azurerm_fabric_capacity` - support `F0`, `F4096` and `F8192` for the `sku.name` property ([#33930](https://github.com/hashicorp/terraform-provider-azurerm/issues/33930))
* `azurerm_linux_function_app_slot` - support `11.0` for the `site_config.application_stack.dotnet_version` property ([#33870](https://github.com/hashicorp/terraform-provider-azurerm/issues/33870))
* `azurerm_linux_function_app` - support `11.0` for the `site_config.application_stack.dotnet_version` property ([#33870](https://github.com/hashicorp/terraform-provider-azurerm/issues/33870))
* `azurerm_linux_web_app_slot` - support `11.0` for the `site_config.application_stack.dotnet_version` property ([#33870](https://github.com/hashicorp/terraform-provider-azurerm/issues/33870))
* `azurerm_linux_web_app` - support `11.0` for the `site_config.application_stack.dotnet_version` property ([#33870](https://github.com/hashicorp/terraform-provider-azurerm/issues/33870))
* `azurerm_postgresql_flexible_server` - support the Burstable v2 SKUs (`B2ats_v2`, `B2afs_v2`, `B2als_v2`, `B2as_v2`, `B4as_v2`, `B8as_v2`, `B16as_v2` and `B32as_v2`) for the `sku_name` property ([#33889](https://github.com/hashicorp/terraform-provider-azurerm/issues/33889))
* `azurerm_windows_function_app_slot` - support `v11.0` for the `site_config.application_stack.dotnet_version` property ([#33870](https://github.com/hashicorp/terraform-provider-azurerm/issues/33870))
* `azurerm_windows_function_app` - support `v11.0` for the `site_config.application_stack.dotnet_version` property ([#33870](https://github.com/hashicorp/terraform-provider-azurerm/issues/33870))
* `azurerm_windows_web_app_slot` - support `v11.0` for the `site_config.application_stack.dotnet_version` property ([#33870](https://github.com/hashicorp/terraform-provider-azurerm/issues/33870))
* `azurerm_windows_web_app` - support `v11.0` for the `site_config.application_stack.dotnet_version` property ([#33870](https://github.com/hashicorp/terraform-provider-azurerm/issues/33870))

## 5.14.0 (November 13, 2026)

FEATURES:

* **New List Resource**: `azurerm_cognitive_account_project_connection_entra_id` ([#32628](https://github.com/hashicorp/terraform-provider-azurerm/issues/32628))
* **New Resource**: `azurerm_cognitive_account_project_connection_entra_id` ([#32628](https://github.com/hashicorp/terraform-provider-azurerm/issues/32628))

ENHANCEMENTS:

* dependencies: `cdn` - update API version to `2026-10-01` ([#33752](https://github.com/hashicorp/terraform-provider-azurerm/issues/33752))
* dependencies: `go-azure-sdk` - update to `v0.20261106.1110203` ([#33810](https://github.com/hashicorp/terraform-provider-azurerm/issues/33810))
* dependencies: `go` - update to `1.26.11` ([#33843](https://github.com/hashicorp/terraform-provider-azurerm/issues/33843))
* dependencies: `terraform-exec` - update to `v0.26.0` ([#33806](https://github.com/hashicorp/terraform-provider-azurerm/issues/33806))
* Data Source: `azurerm_virtual_network` - export the `advertised_gateway_prefixes` property ([#33543](https://github.com/hashicorp/terraform-provider-azurerm/issues/33543))
* `azurerm_data_protection_backup_vault` - add support for the `alerts_for_all_job_failures_enabled` property ([#31943](https://github.com/hashicorp/terraform-provider-azurerm/issues/31943))
* `azurerm_kubernetes_cluster_node_pool` - add support for the `security` block ([#33837](https://github.com/hashicorp/terraform-provider-azurerm/issues/33837))
* `azurerm_kubernetes_cluster` - add support for the `default_node_pool.security` block ([#33837](https://github.com/hashicorp/terraform-provider-azurerm/issues/33837))
* `azurerm_oracle_autonomous_database` - add support for the `maintenance_patch_level` property ([#33196](https://github.com/hashicorp/terraform-provider-azurerm/issues/33196))
* `azurerm_private_endpoint` - add support for the `action_required`, `description`, and `status` properties ([#30809](https://github.com/hashicorp/terraform-provider-azurerm/issues/30809))
* `azurerm_private_endpoint` - add support for the `ip_version_type` property ([#33107](https://github.com/hashicorp/terraform-provider-azurerm/issues/33107))
* `azurerm_virtual_network` - add support for the `advertised_gateway_prefixes` property ([#33543](https://github.com/hashicorp/terraform-provider-azurerm/issues/33543))
* Data Source: `azurerm_key_vault_secret` - migrate to `go-azure-sdk` ([#32257](https://github.com/hashicorp/terraform-provider-azurerm/issues/32257))
* Data Source: `azurerm_key_vault_secrets` - migrate to `go-azure-sdk` ([#32257](https://github.com/hashicorp/terraform-provider-azurerm/issues/32257))
* Ephemeral Resource: `azurerm_key_vault_secret` - migrate to `go-azure-sdk` ([#32257](https://github.com/hashicorp/terraform-provider-azurerm/issues/32257))
* `azurerm_database_migration_service` - export the `network_interface_id` attribute ([#33763](https://github.com/hashicorp/terraform-provider-azurerm/issues/33763))
* `azurerm_eventgrid_partner_configuration` - the `partner_name` and `partner_registration_id` properties are now optional, requiring at least one in each `partner_authorization` block ([#33770](https://github.com/hashicorp/terraform-provider-azurerm/issues/33770))
* `azurerm_key_vault_secret` - migrate to `go-azure-sdk` ([#32257](https://github.com/hashicorp/terraform-provider-azurerm/issues/32257))
* `azurerm_linux_virtual_machine_scale_set` - support in-place association of `capacity_reservation_group_id` for uniform zonal VMSS ([#33199](https://github.com/hashicorp/terraform-provider-azurerm/issues/33199))
* `azurerm_mongo_cluster` - the `storage_size_in_gb` property is now optional and computed, preserves the source cluster's inherited storage size for geo replicas and point-in-time restores when omitted ([#33361](https://github.com/hashicorp/terraform-provider-azurerm/issues/33361))
* `azurerm_mongo_cluster` - the `storage_type` property is now optional and computed, so the value Azure chooses is kept when it is not set ([#33361](https://github.com/hashicorp/terraform-provider-azurerm/issues/33361))
* `azurerm_role_assignment` - use deterministic generation for the `name` property to align with ARM, Bicep, and Azure CLI ([#32446](https://github.com/hashicorp/terraform-provider-azurerm/issues/32446))
* `azurerm_web_application_firewall_policy` - validate that exactly one primary managed rule set is configured ([#33696](https://github.com/hashicorp/terraform-provider-azurerm/issues/33696))
* `azurerm_windows_virtual_machine_scale_set` - support in-place association of `capacity_reservation_group_id` for uniform zonal VMSS ([#33199](https://github.com/hashicorp/terraform-provider-azurerm/issues/33199))

BUG FIXES:

* `azurerm_container_app_environment` - fix GPU consumption workload profiles sending unsupported `minimum_count`/`maximum_count` ([#32242](https://github.com/hashicorp/terraform-provider-azurerm/issues/32242))
* `azurerm_cost_management_scheduled_action` - Mark `email_address_sender` as (conditionally) O+C ([#32151](https://github.com/hashicorp/terraform-provider-azurerm/issues/32151))

## 5.13.0 (November 5, 2026)

FEATURES:

* **New List Resource**: `azurerm_automation_runtime_environment_package` ([#33742](https://github.com/hashicorp/terraform-provider-azurerm/issues/33742))
* **New List Resource**: `azurerm_data_protection_backup_instance_cosmosdb_account` ([#33535](https://github.com/hashicorp/terraform-provider-azurerm/issues/33535))
* **New Resource**: `azurerm_data_protection_backup_instance_cosmosdb_account` ([#33535](https://github.com/hashicorp/terraform-provider-azurerm/issues/33535))

ENHANCEMENTS:

* dependencies: `containerservice` - update API version to `2026-07-01` ([#33729](https://github.com/hashicorp/terraform-provider-azurerm/issues/33729))
* Data Source: `azurerm_storage_account` - export the `smb_oauth_enabled` property ([#32457](https://github.com/hashicorp/terraform-provider-azurerm/issues/32457))
* `azurerm_container_app` - add support for the `session_affinity_enabled` property ([#29414](https://github.com/hashicorp/terraform-provider-azurerm/issues/29414))
* `azurerm_kubernetes_cluster` - add support for the `key_management_service.key_vault_id` property ([#33761](https://github.com/hashicorp/terraform-provider-azurerm/issues/33761))
* `azurerm_linux_virtual_machine_scale_set` - add support for the `automatic_zone_rebalancing_enabled` property ([#32564](https://github.com/hashicorp/terraform-provider-azurerm/issues/32564))
* `azurerm_netapp_account` - add support for the `active_directory.administrator_users`, `active_directory.backup_users`, `active_directory.domain_controller_connection_encryption_enabled`, `active_directory.ldap_client_preferred_servers`, `active_directory.ldap_search_scope`, and `active_directory.security_users` properties ([#33735](https://github.com/hashicorp/terraform-provider-azurerm/issues/33735))
* `azurerm_orchestrated_virtual_machine_scale_set` - add support for the `automatic_zone_rebalancing_enabled`, `resilient_virtual_machine_creation_enabled`, and `resilient_virtual_machine_deletion_enabled` property ([#32564](https://github.com/hashicorp/terraform-provider-azurerm/issues/32564))
* `azurerm_storage_account` - add support for the `smb_oauth_enabled` property ([#32457](https://github.com/hashicorp/terraform-provider-azurerm/issues/32457))
* `azurerm_windows_virtual_machine_scale_set` - add support for the `automatic_zone_rebalancing_enabled` property ([#32564](https://github.com/hashicorp/terraform-provider-azurerm/issues/32564))
* `azurerm_automation_runtime_environment_package` - add Resource Identity support ([#33742](https://github.com/hashicorp/terraform-provider-azurerm/issues/33742))
* `azurerm_container_app_job` - add `temporal` as a valid value for the `event_trigger_config.scale.rules.custom_rule_type` property ([#33748](https://github.com/hashicorp/terraform-provider-azurerm/issues/33748))
* `azurerm_container_app` - add `temporal` as a valid value for the `template.custom_scale_rule.custom_rule_type` property ([#33748](https://github.com/hashicorp/terraform-provider-azurerm/issues/33748))
* `azurerm_kubernetes_cluster` - add support for versionless key IDs in the `key_management_service.key_vault_key_id` property ([#33761](https://github.com/hashicorp/terraform-provider-azurerm/issues/33761))
* `azurerm_kubernetes_cluster` - tag-only updates now use the `UpdateTags` API (`PATCH`) instead of `CreateOrUpdate` (`PUT`), avoiding an unnecessary cluster reconcile ([#33611](https://github.com/hashicorp/terraform-provider-azurerm/issues/33611))
* `azurerm_linux_virtual_machine` - support in-place association of `capacity_reservation_group_id` for zonal VMs ([#33172](https://github.com/hashicorp/terraform-provider-azurerm/issues/33172))
* `azurerm_linux_web_app_slot` - add support for `26` to `node_version` ([#33775](https://github.com/hashicorp/terraform-provider-azurerm/issues/33775))
* `azurerm_linux_web_app` - add support for `26` to `node_version` ([#33775](https://github.com/hashicorp/terraform-provider-azurerm/issues/33775))
* `azurerm_palo_alto_local_rulestack_rule` - support port ranges in the `protocol` and `protocol_ports` properties and `any` in the `protocol` property ([#32758](https://github.com/hashicorp/terraform-provider-azurerm/issues/32758))
* `azurerm_private_dns_resolver_forwarding_rule` - improve validation for the `name` property ([#33750](https://github.com/hashicorp/terraform-provider-azurerm/issues/33750))
* `azurerm_windows_virtual_machine` - support in-place association of `capacity_reservation_group_id` for zonal VMs ([#33172](https://github.com/hashicorp/terraform-provider-azurerm/issues/33172))

BUG FIXES:

* `azurerm_kusto_cluster` - fix perpetual diff from list order on `trusted_external_tenants` ([#32794](https://github.com/hashicorp/terraform-provider-azurerm/issues/32794))
* `azurerm_mssql_managed_instance` - fix an edge case that caused `storage_iops` restriction errors to trigger incorrectly ([#33778](https://github.com/hashicorp/terraform-provider-azurerm/issues/33778))
* `azurerm_netapp_volume` - remove the default for `unix_permissions` as this prevented provisioning SMB or dual protocol volumes with NTFS security style ([#33766](https://github.com/hashicorp/terraform-provider-azurerm/issues/33766))
* `azurerm_postgresql_flexible_server_configuration` - fix the deletion logic for scaling-related configuration items when targeting a replica ([#33794](https://github.com/hashicorp/terraform-provider-azurerm/issues/33794))
* `azurerm_storage_account` - expand compatibility check for `customer_managed_key` to support `FileStorage` on `Standard` tier when using the `V2` billing model ([#33767](https://github.com/hashicorp/terraform-provider-azurerm/issues/33767))

## 5.12.0 (October 29, 2026)

FEATURES:

* **New Data Source**: `azurerm_relay_namespace` ([#33656](https://github.com/hashicorp/terraform-provider-azurerm/issues/33656))

ENHANCEMENTS:

* dependencies: `datadog` - update API version to `2025-06-11` ([#33098](https://github.com/hashicorp/terraform-provider-azurerm/issues/33098))
* dependencies: `go-azure-sdk` - update to `v0.20261027.1151402` ([#33734](https://github.com/hashicorp/terraform-provider-azurerm/issues/33734))
* dependencies: `golang.org/x/crypto` - update to `0.58.0` ([#33743](https://github.com/hashicorp/terraform-provider-azurerm/issues/33743))
* dependencies: `golang.org/x/net` - update to `0.62.0` ([#33743](https://github.com/hashicorp/terraform-provider-azurerm/issues/33743))
* dependencies: `golang.org/x/sync` - update to `0.24.0` ([#33743](https://github.com/hashicorp/terraform-provider-azurerm/issues/33743))
* dependencies: `golang.org/x/sys` - update to `0.49.0` ([#33743](https://github.com/hashicorp/terraform-provider-azurerm/issues/33743))
* dependencies: `golang.org/x/text` - update to `0.43.0` ([#33743](https://github.com/hashicorp/terraform-provider-azurerm/issues/33743))
* dependencies: `golang.org/x/tools` - update to `0.51.0` ([#33743](https://github.com/hashicorp/terraform-provider-azurerm/issues/33743))
* `azurerm_application_insights_standard_web_test` - add support for the `ignore_status_code` property ([#29357](https://github.com/hashicorp/terraform-provider-azurerm/issues/29357))
* `azurerm_container_app_job` - add `azure-durabletask-scheduler` as a valid value for the `event_trigger_config.scale.rules.custom_rule_type` property ([#33722](https://github.com/hashicorp/terraform-provider-azurerm/issues/33722))
* `azurerm_container_app` - add `azure-durabletask-scheduler` as a valid value for the `template.custom_scale_rule.custom_rule_type` property ([#33722](https://github.com/hashicorp/terraform-provider-azurerm/issues/33722))
* `azurerm_mssql_managed_database` - add support for cross-region / recovery restore via `recover_database_id` ([#33713](https://github.com/hashicorp/terraform-provider-azurerm/issues/33713))
* `azurerm_postgresql_flexible_server` - add support for the `ads_v6` SKUs and the missing `ds_v6` sizes in `sku_name` ([#33706](https://github.com/hashicorp/terraform-provider-azurerm/issues/33706))

BUG FIXES:

* List Resource: `azurerm_ip_group` - fix listing when Azure returns resource IDs with inconsistent casing ([#33716](https://github.com/hashicorp/terraform-provider-azurerm/issues/33716))
* `azurerm_api_management_diagnostic` - correctly send `sampling_percentage` when set to `0` ([#33718](https://github.com/hashicorp/terraform-provider-azurerm/issues/33718))
* `azurerm_lb_backend_address_pool_address` - handle a missing parent backend address pool during refresh ([#33719](https://github.com/hashicorp/terraform-provider-azurerm/issues/33719))
* `azurerm_logic_app_standard` - correctly remove all deleted `app_settings` in a single apply ([#33698](https://github.com/hashicorp/terraform-provider-azurerm/issues/33698))

## 5.11.0 (October 23, 2026)

FEATURES:

* **New Data Source**: `azurerm_storage_account_static_website` ([#33626](https://github.com/hashicorp/terraform-provider-azurerm/issues/33626))
* **New List Resource**: `azurerm_data_protection_backup_policy_cosmosdb_account` ([#33505](https://github.com/hashicorp/terraform-provider-azurerm/issues/33505))
* **New List Resource**: `azurerm_servicebus_queue` ([#33519](https://github.com/hashicorp/terraform-provider-azurerm/issues/33519))
* **New Resource**: `azurerm_data_protection_backup_policy_cosmosdb_account` ([#33505](https://github.com/hashicorp/terraform-provider-azurerm/issues/33505))

ENHANCEMENTS:

* dependencies: `Go` - update to `1.26.10` ([#33703](https://github.com/hashicorp/terraform-provider-azurerm/issues/33703))
* `azurerm_api_management_api_diagnostic` - add support for the `metrics_enabled` property ([#28499](https://github.com/hashicorp/terraform-provider-azurerm/issues/28499))
* `azurerm_api_management_diagnostic` - add support for the `metrics_enabled` property ([#28499](https://github.com/hashicorp/terraform-provider-azurerm/issues/28499))
* `azurerm_automation_schedule` - add support for the `Minute` value for the `frequency` property ([#33680](https://github.com/hashicorp/terraform-provider-azurerm/issues/33680))

BUG FIXES:

* `azurerm_dev_test_global_vm_shutdown_schedule` - fix `virtual_machine_id` parsing ([#33606](https://github.com/hashicorp/terraform-provider-azurerm/issues/33606))

## 5.10.0 (October 15, 2026)

FEATURES:

* **New List Resource**: `azurerm_capacity_reservation` ([#33255](https://github.com/hashicorp/terraform-provider-azurerm/issues/33255))
* **New List Resource**: `azurerm_lb_backend_address_pool` ([#33328](https://github.com/hashicorp/terraform-provider-azurerm/issues/33328))
* **New List Resource**: `azurerm_network_watcher_flow_log` ([#33267](https://github.com/hashicorp/terraform-provider-azurerm/issues/33267))
* **New List Resource**: `azurerm_postgresql_flexible_server_configuration` ([#33382](https://github.com/hashicorp/terraform-provider-azurerm/issues/33382))

ENHANCEMENTS:

* dependencies: `Go` - update to `1.26.9` ([#33608](https://github.com/hashicorp/terraform-provider-azurerm/issues/33608))
* dependencies: `costmanagement` - update API version to `2025-03-01` ([#33601](https://github.com/hashicorp/terraform-provider-azurerm/issues/33601))
* dependencies: `golang.org/x/net` - update to `0.60.0` ([#33608](https://github.com/hashicorp/terraform-provider-azurerm/issues/33608))
* `azurerm_netapp_volume` - add support for the `unix_permissions` property ([#31113](https://github.com/hashicorp/terraform-provider-azurerm/issues/31113))
* `azurerm_backup_policy_file_share` - add support for values `1` and `2` for hourly interval ([#33620](https://github.com/hashicorp/terraform-provider-azurerm/issues/33620))
* `azurerm_cognitive_deployment` - add support for `spillover_deployment_name` property ([#32876](https://github.com/hashicorp/terraform-provider-azurerm/issues/32876))
* `azurerm_eventgrid_domain` - support for `minimum_tls_version` and `data_residency` ([#30708](https://github.com/hashicorp/terraform-provider-azurerm/issues/30708))
* `azurerm_eventgrid_topic` - support for `minimum_tls_version` and `data_residency` ([#30708](https://github.com/hashicorp/terraform-provider-azurerm/issues/30708))
* `azurerm_key_vault_secret` - the `version` and `resource_id` properties are now marked as `(known after apply)` when the `value` or `value_wo_version` property changes ([#33437](https://github.com/hashicorp/terraform-provider-azurerm/issues/33437))
* `azurerm_kubernetes_cluster_cluster_node_pool` - suppress a perpetual diff that occurred when configuring a `{major}.{minor}` alias for the`orchestrator_version` property ([#32625](https://github.com/hashicorp/terraform-provider-azurerm/issues/32625))
* `azurerm_kubernetes_cluster` - suppress a perpetual diff that occurred when configuring a `{major}.{minor}` alias for the `kubernetes_version` and `default_node_pool.orchestrator_version` properties ([#32625](https://github.com/hashicorp/terraform-provider-azurerm/issues/32625))
* `azurerm_shared_image_version` - support for the `uefi` block ([#28076](https://github.com/hashicorp/terraform-provider-azurerm/issues/28076))

BUG FIXES:

* `azurerm_chaos_studio_experiment` - remove a problematic custom poller in favour of the `go-azure-sdk` built-in poller ([#32703](https://github.com/hashicorp/terraform-provider-azurerm/issues/32703))
* `azurerm_data_protection_backup_policy_blob_storage` - fix an error when creating a backup policy with both operational and vaulted retention configured ([#33485](https://github.com/hashicorp/terraform-provider-azurerm/issues/33485))
* `azurerm_eventhub` - fix a panic when values in the `capture_description` block are unknown at plan time ([#33609](https://github.com/hashicorp/terraform-provider-azurerm/issues/33609))
* `azurerm_logic_app_standard` - correctly update `public_network_access` in the site configuration ([#33618](https://github.com/hashicorp/terraform-provider-azurerm/issues/33618))
* `azurerm_network_interface_application_gateway_backend_address_pool_association` - change resource update lock to `ByID()` to align with locks in other nic resources ([#33625](https://github.com/hashicorp/terraform-provider-azurerm/issues/33625))
* `azurerm_network_interface_application_security_group_association` - change resource update lock to `ByID()` to align with locks in other nic resources ([#33625](https://github.com/hashicorp/terraform-provider-azurerm/issues/33625))
* `azurerm_network_interface_backend_address_pool_association` - change resource update lock to `ByID()` to align with locks in other nic resources ([#33625](https://github.com/hashicorp/terraform-provider-azurerm/issues/33625))
* `azurerm_network_interface_nat_rule_association` - change resource update lock to `ByID()` to align with locks in other nic resources ([#33625](https://github.com/hashicorp/terraform-provider-azurerm/issues/33625))
* `azurerm_network_interface` - change resource update lock to `ByID()` to align with locks in other nic resources ([#33625](https://github.com/hashicorp/terraform-provider-azurerm/issues/33625))
* `azurerm_subnet` - fix plan difference on `service_endpoint` when list order is only difference ([#33613](https://github.com/hashicorp/terraform-provider-azurerm/issues/33613))
* `azurerm_virtual_desktop_application` - fix `name` property `ValidateFunc` ([#33634](https://github.com/hashicorp/terraform-provider-azurerm/issues/33634))

## 5.9.0 (October 8, 2026)

FEATURES:

* **New List Resource**: `azurerm_app_service_custom_hostname_binding` ([#33423](https://github.com/hashicorp/terraform-provider-azurerm/issues/33423))
* **New List Resource**: `azurerm_eventhub` ([#33376](https://github.com/hashicorp/terraform-provider-azurerm/issues/33376))
* **New List Resource**: `azurerm_kubernetes_cluster_node_pool` ([#33399](https://github.com/hashicorp/terraform-provider-azurerm/issues/33399))
* **New List Resource**: `azurerm_kubernetes_cluster_node_pool` ([#33399](https://github.com/hashicorp/terraform-provider-azurerm/issues/33399))

ENHANCEMENTS:

* dependencies: `github.com/Azure/go-autorest/autorest/to` - update to `v0.4.1` ([#33548](https://github.com/hashicorp/terraform-provider-azurerm/issues/33548))
* dependencies: `github.com/Azure/go-autorest/autorest/validation` - update to `v0.3.2` ([#33548](https://github.com/hashicorp/terraform-provider-azurerm/issues/33548))
* dependencies: `github.com/hashicorp/go-uuid` - update to `v1.0.4` ([#33548](https://github.com/hashicorp/terraform-provider-azurerm/issues/33548))
* dependencies: `github.com/hashicorp/terraform-json` - update to `v0.28.0` ([#33548](https://github.com/hashicorp/terraform-provider-azurerm/issues/33548))
* dependencies: `github.com/hashicorp/terraform-plugin-framework-timeouts` - update to `v0.7.0` ([#33548](https://github.com/hashicorp/terraform-provider-azurerm/issues/33548))
* dependencies: `go-azure-sdk` - update to `v0.20261005.1221110` ([#33574](https://github.com/hashicorp/terraform-provider-azurerm/issues/33574))
* dependencies: `golang.org/x/crypto` - update to `v0.57.0` ([#33548](https://github.com/hashicorp/terraform-provider-azurerm/issues/33548))
* dependencies: `golang.org/x/mod` - update to `v0.41.0` ([#33548](https://github.com/hashicorp/terraform-provider-azurerm/issues/33548))
* dependencies: `golang.org/x/net` - update to `v0.59.0` ([#33548](https://github.com/hashicorp/terraform-provider-azurerm/issues/33548))
* dependencies: `golang.org/x/sync` - update to `v0.23.0` ([#33548](https://github.com/hashicorp/terraform-provider-azurerm/issues/33548))
* dependencies: `golang.org/x/sys` - update to `v0.48.0` ([#33548](https://github.com/hashicorp/terraform-provider-azurerm/issues/33548))
* dependencies: `golang.org/x/text` - update to `v0.42.0` ([#33548](https://github.com/hashicorp/terraform-provider-azurerm/issues/33548))
* dependencies: `golang.org/x/tools` - update to `v0.50.0` ([#33548](https://github.com/hashicorp/terraform-provider-azurerm/issues/33548))
* dependencies: `mssqlmanagedinstance` - update API version to `2025-01-01` ([#33559](https://github.com/hashicorp/terraform-provider-azurerm/issues/33559))
* Data Source: `azurerm_application_gateway` - export the `ssl_profile.client_authentication_mode` property ([#33536](https://github.com/hashicorp/terraform-provider-azurerm/issues/33536))
* `azurerm_application_gateway` - add support for the `ssl_profile.client_authentication_mode` property ([#33536](https://github.com/hashicorp/terraform-provider-azurerm/issues/33536))
* `azurerm_monitor_data_collection_rule` - add support for the `logs_ingestion_endpoint` and `metrics_ingestion_endpoint` properties ([#31317](https://github.com/hashicorp/terraform-provider-azurerm/issues/31317))
* `azurerm_storage_blob_inventory_policy` - add support for the `filter.created_within_days` property ([#30675](https://github.com/hashicorp/terraform-provider-azurerm/issues/30675))
* `azurerm_data_protection_backup_policy_kubernetes_cluster` - add support for `VaultStore` to the `default_retention_rule.life_cycle.data_store_type` property ([#32356](https://github.com/hashicorp/terraform-provider-azurerm/issues/32356))
* `azurerm_data_protection_backup_policy_kubernetes_cluster` - add support for `VaultStore` to the `retention_rule.life_cycle.data_store_type` property ([#32356](https://github.com/hashicorp/terraform-provider-azurerm/issues/32356))
* `azurerm_machine_learning_workspace_network_outbound_rule_private_endpoint` - add support for `account` to the `sub_resource_target` property ([#28568](https://github.com/hashicorp/terraform-provider-azurerm/issues/28568))
* `azurerm_monitor_data_collection_rule` - add support for the `Direct` kind ([#31317](https://github.com/hashicorp/terraform-provider-azurerm/issues/31317))
* `azurerm_network_watcher_flow_log` - support the value `5` for the `version` property ([#33589](https://github.com/hashicorp/terraform-provider-azurerm/issues/33589))
* `azurerm_orchestrated_virtual_machine_scale_set` - `os_disk.0.diff_disk_settings.0.placement` supports `NvmeDisk` ([#33578](https://github.com/hashicorp/terraform-provider-azurerm/issues/33578))
* `azurerm_virtual_desktop_application` - expand validation for the `name` property to allow spaces, periods, underscores, and `@` ([#33522](https://github.com/hashicorp/terraform-provider-azurerm/issues/33522))
* `azurerm_virtual_desktop_host_pool` - add support for `MultiplePersistent` to the  `load_balancer_type` property ([#32744](https://github.com/hashicorp/terraform-provider-azurerm/issues/32744))
* `azurerm_virtual_network_gateway_connection` - skip unnecessary update request when only `shared_key` has changed ([#33392](https://github.com/hashicorp/terraform-provider-azurerm/issues/33392))

BUG FIXES:

* `azurerm_app_configuration_feature` - fix a serialization issue for the `timewindow_filter.start` and `timewindow_filter.end` properties which caused a broken config in Azure ([#32969](https://github.com/hashicorp/terraform-provider-azurerm/issues/32969))
* `azurerm_dashboard_grafana` - fix an issue that prevented updates when `smtp` was set but not changed ([#32720](https://github.com/hashicorp/terraform-provider-azurerm/issues/32720))
* `azurerm_kubernetes_cluster_node_pool` - add additional locking on the pod and node virtual network IDs to prevent conflicts when creating multiple node pools on the same virtual network ([#32682](https://github.com/hashicorp/terraform-provider-azurerm/issues/32682))
* `azurerm_vpn_server_configuration` - fix a persistent diff on the `radius` property ([#33212](https://github.com/hashicorp/terraform-provider-azurerm/issues/33212))

## 5.8.0 (October 1, 2026)

FEATURES:

* **New Action**: `azurerm_data_protection_resource_guard_unlock_delete` ([#28306](https://github.com/hashicorp/terraform-provider-azurerm/issues/28306))
* **New Data Source**: `azurerm_oracle_autonomous_database_cross_region_disaster_recovery` ([#30167](https://github.com/hashicorp/terraform-provider-azurerm/issues/30167))
* **New List Resource**: `azurerm_dns_a_record` ([#33263](https://github.com/hashicorp/terraform-provider-azurerm/issues/33263))
* **New List Resource**: `azurerm_dns_cname_record` ([#33264](https://github.com/hashicorp/terraform-provider-azurerm/issues/33264))
* **New List Resource**: `azurerm_dns_txt_record` ([#33269](https://github.com/hashicorp/terraform-provider-azurerm/issues/33269))
* **New List Resource**: `azurerm_lb_probe` ([#33459](https://github.com/hashicorp/terraform-provider-azurerm/issues/33459))
* **New List Resource**: `azurerm_monitor_workspace` ([#33375](https://github.com/hashicorp/terraform-provider-azurerm/issues/33375))
* **New List Resource**: `azurerm_postgresql_flexible_server_firewall_rule` ([#33377](https://github.com/hashicorp/terraform-provider-azurerm/issues/33377))
* **New List Resource**: `azurerm_storage_account_network_rules` ([#33447](https://github.com/hashicorp/terraform-provider-azurerm/issues/33447))
* **New List Resource**: `azurerm_storage_container` ([#33523](https://github.com/hashicorp/terraform-provider-azurerm/issues/33523))
* **New Resource**: `azurerm_oracle_autonomous_database_cross_region_disaster_recovery` ([#30167](https://github.com/hashicorp/terraform-provider-azurerm/issues/30167))

ENHANCEMENTS:

* dependencies: `communication` - update API version to `2026-03-18` ([#32802](https://github.com/hashicorp/terraform-provider-azurerm/issues/32802))
* dependencies: `go-azure-sdk` - update to `v0.20260928.1201942` ([#33524](https://github.com/hashicorp/terraform-provider-azurerm/issues/33524))
* `azurerm_linux_function_app_slot` - add support for `7.6` to the `site_config.application_stack.powershell_core_version` property ([#33520](https://github.com/hashicorp/terraform-provider-azurerm/issues/33520))
* `azurerm_linux_function_app` - add support for `7.6` to the `site_config.application_stack.powershell_core_version` property ([#33520](https://github.com/hashicorp/terraform-provider-azurerm/issues/33520))
* `azurerm_mysql_flexible_database` - suppress persistent diffs on `charset` and `collation` when using the `utf8` aliases as the API now returns `utf8mb3` prefixed values ([#33138](https://github.com/hashicorp/terraform-provider-azurerm/issues/33138))
* `azurerm_netapp_volume_group_oracle` - allow `volume.storage_quota_in_gb` minimum of 50 (previously 100) ([#33518](https://github.com/hashicorp/terraform-provider-azurerm/issues/33518))
* `azurerm_netapp_volume_group_sap_hana` - allow `volume.storage_quota_in_gb` minimum of 50 (previously 100) ([#33518](https://github.com/hashicorp/terraform-provider-azurerm/issues/33518))
* `azurerm_postgresql_flexible_server` - improve validation for `storage_mb` to allow increments of 1024 for `storage_type` of `PremiumV22_LRS` ([#33197](https://github.com/hashicorp/terraform-provider-azurerm/issues/33197))
* `azurerm_public_ip_prefix` - support updating `sku` in-place. ([#33480](https://github.com/hashicorp/terraform-provider-azurerm/issues/33480))
* `azurerm_storage_account` - prevent replacement of resource when `account_kind` changes from `StorageV2` to `Storage` as `Storage` is deprecated and can no longer be used to create accounts ([#33531](https://github.com/hashicorp/terraform-provider-azurerm/issues/33531))
* `azurerm_storage_container` - add Resource Identity support ([#33523](https://github.com/hashicorp/terraform-provider-azurerm/issues/33523))

BUG FIXES:

* `azurerm_container_app_job` - the `event_stream_endpoint` and `outbound_ip_addresses` properties are now set into state ([#33513](https://github.com/hashicorp/terraform-provider-azurerm/issues/33513))

## 5.7.0 (September 24, 2026)

FEATURES:

* **New List Resource**: `azurerm_private_dns_resolver_forwarding_rule` ([#33313](https://github.com/hashicorp/terraform-provider-azurerm/issues/33313))
* **New List Resource**: `azurerm_windows_virtual_machine` ([#33332](https://github.com/hashicorp/terraform-provider-azurerm/issues/33332))

ENHANCEMENTS:

* dependencies: `go-azure-sdk` - update to `v0.20260917.1142820` ([#33495](https://github.com/hashicorp/terraform-provider-azurerm/issues/33495))
* dependencies: `network` - update API version to `2025-07-01` ([#33441](https://github.com/hashicorp/terraform-provider-azurerm/issues/33441))
* Data Source: `azurerm_linux_web_app` - export the `virtual_network_image_pull_enabled` property ([#33316](https://github.com/hashicorp/terraform-provider-azurerm/issues/33316))
* Data Source: `azurerm_network_interface` - export the `auxiliary_mode`, `auxiliary_sku`, `edge_zone`, and `internal_domain_name_suffix` properties ([#33204](https://github.com/hashicorp/terraform-provider-azurerm/issues/33204))
* Data Source: `azurerm_public_ip` - export the `domain_name_label_scope`, `edge_zone`, `public_ip_prefix_id`, and `sku_tier` properties ([#33193](https://github.com/hashicorp/terraform-provider-azurerm/issues/33193))
* Data Source: `azurerm_service_plan` - export the `premium_plan_auto_scale_enabled` property ([#33300](https://github.com/hashicorp/terraform-provider-azurerm/issues/33300))
* Data Source: `azurerm_storage_blob` - export the `cache_control` and `source_uri` properties ([#33318](https://github.com/hashicorp/terraform-provider-azurerm/issues/33318))
* Data Source: `azurerm_traffic_manager_profile` - export the `maximum_return` property ([#33346](https://github.com/hashicorp/terraform-provider-azurerm/issues/33346))
* Data Source: `azurerm_web_pubsub` - export the `live_trace` and `identity` properties ([#33373](https://github.com/hashicorp/terraform-provider-azurerm/issues/33373))
* `azurerm_kubernetes_cluster_node_pool` - add `Windows2025` as a valid value for the `os_sku` property ([#33463](https://github.com/hashicorp/terraform-provider-azurerm/issues/33463))
* `azurerm_kubernetes_cluster` - add `Windows2025` as a valid value for the `os_sku` property ([#33463](https://github.com/hashicorp/terraform-provider-azurerm/issues/33463))

BUG FIXES:

* Data Source: `azurerm_kubernetes_cluster` - fix a panic caused by a nil pointer dereference while flattening `agent_pool_profile` ([#33488](https://github.com/hashicorp/terraform-provider-azurerm/issues/33488))
* `azurerm_postgresql_flexible_server` - fix `cluster` block read for replica `create_mode` ([#33082](https://github.com/hashicorp/terraform-provider-azurerm/issues/33082))

## 5.6.0 (September 17, 2026)

FEATURES:

* **New List Resource**: `azurerm_batch_account` ([#33252](https://github.com/hashicorp/terraform-provider-azurerm/issues/33252))
* **New List Resource**: `azurerm_cdn_frontdoor_origin_group` ([#33334](https://github.com/hashicorp/terraform-provider-azurerm/issues/33334))
* **New Resource**: `azurerm_storage_discovery_workspace` ([#31479](https://github.com/hashicorp/terraform-provider-azurerm/issues/31479))

ENHANCEMENTS:

* dependencies: `containers` - update API version to `2026-05-01` ([#32688](https://github.com/hashicorp/terraform-provider-azurerm/issues/32688))
* dependencies: `go-azure-sdk` - update to `v0.20260910.1141000` ([#33413](https://github.com/hashicorp/terraform-provider-azurerm/issues/33413))
* dependencies: `qumulo` - update API version to `2026-04-16` ([#33421](https://github.com/hashicorp/terraform-provider-azurerm/issues/33421))
* dependencies: `servicebus` - update to API version `2026-01-01` ([#33450](https://github.com/hashicorp/terraform-provider-azurerm/issues/33450))
* `azurerm_iothub_device_update_instance` - add support for the `connection_string_wo` and `connection_string_wo_version` properties ([#33448](https://github.com/hashicorp/terraform-provider-azurerm/issues/33448))
* `azurerm_linux_function_app` - add support for the `end_to_end_tls_encryption_enabled` property ([#31135](https://github.com/hashicorp/terraform-provider-azurerm/issues/31135))
* `azurerm_linux_function_app_slot` - add support for the `end_to_end_tls_encryption_enabled` property ([#31135](https://github.com/hashicorp/terraform-provider-azurerm/issues/31135))
* `azurerm_linux_web_app` - add support for the `end_to_end_tls_encryption_enabled` property ([#31135](https://github.com/hashicorp/terraform-provider-azurerm/issues/31135))
* `azurerm_linux_web_app_slot` - add support for the `end_to_end_tls_encryption_enabled` property ([#31135](https://github.com/hashicorp/terraform-provider-azurerm/issues/31135))
* `azurerm_mongo_cluster` - Support new property `network_bypass_mode` ([#33168](https://github.com/hashicorp/terraform-provider-azurerm/issues/33168))
* `azurerm_servicebus_namespace` - add support for the `1.3` value to the `minimum_tls_version` property ([#33457](https://github.com/hashicorp/terraform-provider-azurerm/issues/33457))
* `azurerm_windows_function_app` - add support for the `end_to_end_tls_encryption_enabled` property ([#31135](https://github.com/hashicorp/terraform-provider-azurerm/issues/31135))
* `azurerm_windows_function_app_slot` - add support for the `end_to_end_tls_encryption_enabled` property ([#31135](https://github.com/hashicorp/terraform-provider-azurerm/issues/31135))
* `azurerm_windows_web_app` - add support for the `end_to_end_tls_encryption_enabled` property ([#31135](https://github.com/hashicorp/terraform-provider-azurerm/issues/31135))
* `azurerm_windows_web_app_slot` - add support for the `end_to_end_tls_encryption_enabled` property ([#31135](https://github.com/hashicorp/terraform-provider-azurerm/issues/31135))

BUG FIXES:

* `azurerm_site_recovery_replicated_vm` - select `managed_disk` properties compared case insensitive ([#33424](https://github.com/hashicorp/terraform-provider-azurerm/issues/33424))

## 5.5.0 (September 10, 2026)

FEATURES:

* **New List Resource**: `azurerm_analysis_services_server` ([#33250](https://github.com/hashicorp/terraform-provider-azurerm/issues/33250))
* **New List Resource**: `azurerm_application_insights_workbook` ([#33244](https://github.com/hashicorp/terraform-provider-azurerm/issues/33244))
* **New List Resource**: `azurerm_attestation_provider` ([#33251](https://github.com/hashicorp/terraform-provider-azurerm/issues/33251))
* **New List Resource**: `azurerm_cdn_frontdoor_origin` ([#33307](https://github.com/hashicorp/terraform-provider-azurerm/issues/33307))
* **New List Resource**: `azurerm_eventhub_consumer_group` ([#33335](https://github.com/hashicorp/terraform-provider-azurerm/issues/33335))
* **New List Resource**: `azurerm_linux_virtual_machine` ([#33333](https://github.com/hashicorp/terraform-provider-azurerm/issues/33333))
* **New List Resource**: `azurerm_virtual_hub_connection` ([#33311](https://github.com/hashicorp/terraform-provider-azurerm/issues/33311))

ENHANCEMENTS:

* dependencies: `go-azure-sdk` - update to `v0.20260901.1173158` ([#33274](https://github.com/hashicorp/terraform-provider-azurerm/issues/33274))
* `azurerm_private_endpoint` - lock on private service connection resource ids ([#33298](https://github.com/hashicorp/terraform-provider-azurerm/issues/33298))
* `azurerm_storage_account` - add support for the `public_network_access` property ([#33292](https://github.com/hashicorp/terraform-provider-azurerm/issues/33292))

BUG FIXES:

* `azurerm_resource_group` - the `managed_by` property now forces recreation when changed as the API does not support changing this value ([#33339](https://github.com/hashicorp/terraform-provider-azurerm/issues/33339))
* `go-azure-sdk` - `Delete` operations now poll on asynchronous operation URLs if returned by the API instead of only checking for a `404` on the resource URL, ensuring deletion errors are reported to the user ([#33274](https://github.com/hashicorp/terraform-provider-azurerm/issues/33274))

## 5.4.0 (September 03, 2026)

FEATURES:

* **New List Resource**: `azurerm_application_insights_standard_web_test` ([#33243](https://github.com/hashicorp/terraform-provider-azurerm/issues/33243))
* **New List Resource**: `azurerm_application_insights_workbook_template` ([#33245](https://github.com/hashicorp/terraform-provider-azurerm/issues/33245))
* **New List Resource**: `azurerm_arc_kubernetes_provisioned_cluster` ([#33247](https://github.com/hashicorp/terraform-provider-azurerm/issues/33247))
* **New List Resource**: `azurerm_availability_set` ([#33241](https://github.com/hashicorp/terraform-provider-azurerm/issues/33241))
* **New List Resource**: `azurerm_batch_application` ([#33254](https://github.com/hashicorp/terraform-provider-azurerm/issues/33254))
* **New List Resource**: `azurerm_dedicated_host_group` ([#33257](https://github.com/hashicorp/terraform-provider-azurerm/issues/33257))
* **New List Resource**: `azurerm_log_analytics_workspace` ([#33259](https://github.com/hashicorp/terraform-provider-azurerm/issues/33259))

ENHANCEMENTS:

* dependencies: `azurerm_mongo_cluster` - update API version to `2026-06-01` ([#33195](https://github.com/hashicorp/terraform-provider-azurerm/issues/33195))
* dependencies: `azurerm_mongo_cluster_firewall_rule` - update API version to `2026-06-01` ([#33195](https://github.com/hashicorp/terraform-provider-azurerm/issues/33195))
* dependencies: `azurerm_mongo_cluster_user` - update API version to `2026-06-01` ([#33195](https://github.com/hashicorp/terraform-provider-azurerm/issues/33195))
* dependencies: `netapp` - update API version to `2026-05-01` ([#33215](https://github.com/hashicorp/terraform-provider-azurerm/issues/33215))
* Data Source: `azurerm_api_management_workspace` - export the `description` property ([#33205](https://github.com/hashicorp/terraform-provider-azurerm/issues/33205))
* Data Source: `azurerm_attestation_provider` - export the `sev_snp_policy_base64`, `open_enclave_policy_base64`, `sgx_enclave_policy_base64`, and `tpm_policy_base64` properties ([#33125](https://github.com/hashicorp/terraform-provider-azurerm/issues/33125))
* Data Source: `azurerm_automation_account` - export the `dsc_primary_access_key`, `dsc_server_endpoint`, `dsc_secondary_access_key`, `public_network_access_enabled`, `sku_name`, and `tags` properties ([#33135](https://github.com/hashicorp/terraform-provider-azurerm/issues/33135))
* Data Source: `azurerm_automation_account` - export the `encryption` block ([#33135](https://github.com/hashicorp/terraform-provider-azurerm/issues/33135))
* Data Source: `azurerm_ip_group` - export the `firewall_ids` and `firewall_policy_ids` properties ([#33190](https://github.com/hashicorp/terraform-provider-azurerm/issues/33190))
* Data Source: `azurerm_private_link_service` - export the `fqdns` and `destination_ip_address` properties ([#33191](https://github.com/hashicorp/terraform-provider-azurerm/issues/33191))
* `azurerm_key_vault_managed_hardware_security_module_key` - allow the `key_size` property to be set when `key_type` is `oct-HSM` ([#32690](https://github.com/hashicorp/terraform-provider-azurerm/issues/32690))
* `azurerm_lb_probe ` - add support for the `no_healthy_backends_behavior` property ([#32645](https://github.com/hashicorp/terraform-provider-azurerm/issues/32645))
* `azurerm_linux_virtual_machine_scale_set` - add support for the `NvmeDisk` value to the `os_disk.diff_disk_settings.placement` property ([#30328](https://github.com/hashicorp/terraform-provider-azurerm/issues/30328))
* `azurerm_linux_web_app` - add support for the `8.5` value in the  `site_config.application_stack.php_version` property ([#33308](https://github.com/hashicorp/terraform-provider-azurerm/issues/33308))
* `azurerm_linux_web_app_slot` - add support for the `8.5` value in the  `site_config.application_stack.php_version` property ([#33308](https://github.com/hashicorp/terraform-provider-azurerm/issues/33308))
* `azurerm_netapp_volume` - support for the `breakthrough_mode_enabled` property ([#33215](https://github.com/hashicorp/terraform-provider-azurerm/issues/33215))
* `azurerm_postgresql_flexible_server` - add support for the `storage_type`, `storage_iops`, and `storage_throughput` properties which allows choice of the new "Premium V2 LRS" storage type ([#32121](https://github.com/hashicorp/terraform-provider-azurerm/issues/32121))
* `azurerm_storage_account` - add support for an in-place migration of `account_replication_type` between matching non-zonal and zonal types instead of resource recreation ([#33236](https://github.com/hashicorp/terraform-provider-azurerm/issues/33236))
* `azurerm_storage_table` - add support for AAD authentication ([#32997](https://github.com/hashicorp/terraform-provider-azurerm/issues/32997))
* `azurerm_synapse_spark_pool` - migrate to `go-azure-sdk` ([#33258](https://github.com/hashicorp/terraform-provider-azurerm/issues/33258))
* `azurerm_windows_virtual_machine_scale_set` - add support for the `NvmeDisk` value to the `os_disk.diff_disk_settings.placement` property ([#30328](https://github.com/hashicorp/terraform-provider-azurerm/issues/30328))

BUG FIXES:

* `azurerm_synapse_spark_pool` - fix `lifecycle.ignore_changes` support ([#33258](https://github.com/hashicorp/terraform-provider-azurerm/issues/33258))

## 5.3.0 (August 27, 2026)

FEATURES:

* **New Data Source**: `azurerm_playwright_workspace` ([#31954](https://github.com/hashicorp/terraform-provider-azurerm/issues/31954))
* **New List Resource**: `azurerm_cognitive_deployment` ([#33149](https://github.com/hashicorp/terraform-provider-azurerm/issues/33149))
* **New List Resource**: `azurerm_playwright_workspace` ([#31954](https://github.com/hashicorp/terraform-provider-azurerm/issues/31954))
* **New Resource**: `azurerm_playwright_workspace` ([#31954](https://github.com/hashicorp/terraform-provider-azurerm/issues/31954))

ENHANCEMENTS:

* dependencies: `go-azure-helpers` - update version to `0.82.0` ([#33142](https://github.com/hashicorp/terraform-provider-azurerm/issues/33142))
* dependencies: `sql` - update API version to `2025-01-01` ([#33201](https://github.com/hashicorp/terraform-provider-azurerm/issues/33201))
* Data Source: `azurerm_role_definition` - export the `role_definition_resource_id` property ([#33126](https://github.com/hashicorp/terraform-provider-azurerm/issues/33126))
* `azurerm_cognitive_deployment` - add Resource Identity support ([#33149](https://github.com/hashicorp/terraform-provider-azurerm/issues/33149))
* `azurerm_federated_identity_credential` - add additional polling to account for Azure's eventual consistency ([#32935](https://github.com/hashicorp/terraform-provider-azurerm/issues/32935))
* `azurerm_kubernetes_cluster` - add support for the `oms_agent.retina_flow_logs_enabled` property ([#33222](https://github.com/hashicorp/terraform-provider-azurerm/issues/33222))
* `azurerm_managed_application` - add support for the `identity` block ([#30725](https://github.com/hashicorp/terraform-provider-azurerm/issues/30725))
* `azurerm_private_endpoint` - extend validation for the `private_service_connection.subresource_names` property to allow names containing spaces ([#32887](https://github.com/hashicorp/terraform-provider-azurerm/issues/32887))
* `azurerm_search_service` - allow in-place downgrades of the `sku` property between Basic and Standard tiers ([#33069](https://github.com/hashicorp/terraform-provider-azurerm/issues/33069))
* `azurerm_site_recovery_replicated_vm` - add update support to the `managed_disk` block without requiring resource recreation ([#33140](https://github.com/hashicorp/terraform-provider-azurerm/issues/33140))
* `azurerm_user_assigned_identity` - add additional polling to account for Azure's eventual consistency ([#33142](https://github.com/hashicorp/terraform-provider-azurerm/issues/33142))

BUG FIXES:

* Data Source: `azurerm_app_configuration_key` - now correctly sets `tags` into state ([#33182](https://github.com/hashicorp/terraform-provider-azurerm/issues/33182))
* `azurerm_eventhub_namespace` - prevent `network_rulesets.x.default_action` being set to `Deny` if `ip_rule` or `virtual_network_rule` is not specified ([#33216](https://github.com/hashicorp/terraform-provider-azurerm/issues/33216))

## 5.2.0 (August 20, 2026)

FEATURES:

* **New List Resource**: `azurerm_user_assigned_identity` ([#32667](https://github.com/hashicorp/terraform-provider-azurerm/issues/32667))

ENHANCEMENTS:

* `azurerm_mssql_virtual_machine` - add support for `use_storage_pool` to the `storage_settings` and `temp_db_settings` blocks ([#30846](https://github.com/hashicorp/terraform-provider-azurerm/issues/30846))
* dependencies: `go` - update to `1.26.6` ([#33141](https://github.com/hashicorp/terraform-provider-azurerm/issues/33141))
* dependencies: `go-azure-sdk` - update to `v0.20260811.1225050` ([#33079](https://github.com/hashicorp/terraform-provider-azurerm/issues/33079))
* `azurerm_cdn_frontdoor_batch_rule_set` - allow `/` as an input to `rule.conditions.request_path.values` ([#33023](https://github.com/hashicorp/terraform-provider-azurerm/issues/33023))
* `azurerm_databricks_workspace` - remove a redundant key vault existence check ([#33136](https://github.com/hashicorp/terraform-provider-azurerm/issues/33136))
* `azurerm_databricks_workspace_root_dbfs_customer_managed_key` - remove a redundant key vault existence check ([#33136](https://github.com/hashicorp/terraform-provider-azurerm/issues/33136))
* `azurerm_logic_app_standard` - add support for `v10.0` to `site_config.dotnet_framework_version` ([#33116](https://github.com/hashicorp/terraform-provider-azurerm/issues/33116))
* `azurerm_mongo_cluster` - `administrator_password` is no longer required when `create_mode` is `Default` to support Entra ID-only authentication ([#32092](https://github.com/hashicorp/terraform-provider-azurerm/issues/32092))
* `azurerm_redhat_openshift_cluster` - add support for the `network_profile.load_balancer_profile` block ([#32473](https://github.com/hashicorp/terraform-provider-azurerm/issues/32473))
* `azurerm_redhat_openshift_cluster` - add support for the `platform_workload_identity_profile` block ([#32473](https://github.com/hashicorp/terraform-provider-azurerm/issues/32473))
* `azurerm_role_assignment` - the `condition`, `condition_version`, and `description` properties can now be updated in-place ([#32714](https://github.com/hashicorp/terraform-provider-azurerm/issues/32714))
* `azurerm_snapshot` - `create_option` now supports `CopyStart` ([#32834](https://github.com/hashicorp/terraform-provider-azurerm/issues/32834))

BUG FIXES:

* `azurerm_cognitive_account_project` - added create/update/delete lock on parent AccountID to make sure operations on parent account are processed in serial (required by Cognitive service) ([#33151](https://github.com/hashicorp/terraform-provider-azurerm/issues/33151))
* `azurerm_databricks_workspace` - fix a persistent diff on removal of `managed_disk_cmk_key_vault_key_id` or `managed_services_cmk_key_vault_key_id` ([#33136](https://github.com/hashicorp/terraform-provider-azurerm/issues/33136))
* `azurerm_oracle_exadata_infrastructure` - fix an issue that prevented users from deploying with no `zones` set ([#33011](https://github.com/hashicorp/terraform-provider-azurerm/issues/33011))

## 5.1.0 (August 13, 2026)

ENHANCEMENTS:

* dependencies: `azurerm_linux_virtual_machine_scale_set` - update to API version `2025-04-01` ([#31586](https://github.com/hashicorp/terraform-provider-azurerm/issues/31586))
* dependencies: `azurerm_orchestrated_virtual_machine_scale_set` - update to API version `2025-04-01` ([#31586](https://github.com/hashicorp/terraform-provider-azurerm/issues/31586))
* dependencies: `azurerm_virtual_machine_scale_set` - update to API version `2025-04-01` ([#31586](https://github.com/hashicorp/terraform-provider-azurerm/issues/31586))
* dependencies: `azurerm_virtual_machine_scale_set_extension` - update to API version `2025-04-01` ([#31586](https://github.com/hashicorp/terraform-provider-azurerm/issues/31586))
* dependencies: `azurerm_windows_virtual_machine_scale_set` - update to API version `2025-04-01` ([#31586](https://github.com/hashicorp/terraform-provider-azurerm/issues/31586))
* dependencies: `codesigning` - update to API version `2025-10-13` ([#31714](https://github.com/hashicorp/terraform-provider-azurerm/issues/31714))
* `azurerm_linux_virtual_machine` - `encryption_at_host_enabled` can now be set to `true` when `os_disk.security_encryption_type` is set to `DiskWithVMGuestState` ([#32885](https://github.com/hashicorp/terraform-provider-azurerm/issues/32885))
* `azurerm_linux_virtual_machine_scale_set` - `encryption_at_host_enabled` can now be set to `true` when `os_disk.security_encryption_type` is set to `DiskWithVMGuestState` ([#32885](https://github.com/hashicorp/terraform-provider-azurerm/issues/32885))
* `azurerm_managed_devops_pool` - add support for the `CreatorOnly` value to `azure_devops_organization.permission.kind` property ([#32753](https://github.com/hashicorp/terraform-provider-azurerm/issues/32753))
* `azurerm_windows_virtual_machine` - `encryption_at_host_enabled` can now be set to `true` when `os_disk.security_encryption_type` is set to `DiskWithVMGuestState` ([#32885](https://github.com/hashicorp/terraform-provider-azurerm/issues/32885))
* `azurerm_windows_virtual_machine_scale_set` - `encryption_at_host_enabled` can now be set to `true` when `os_disk.security_encryption_type` is set to `DiskWithVMGuestState` ([#32885](https://github.com/hashicorp/terraform-provider-azurerm/issues/32885))

BUG FIXES:

* `azurerm_cdn_frontdoor_batch_ruleset` - parse `rule.actions.route_configuration_override.origin_group.cdn_frontdoor_origin_group_id` case-insensitively and normalize the resulting value to prevent diffs ([#32980](https://github.com/hashicorp/terraform-provider-azurerm/issues/32980))
* `azurerm_cdn_frontdoor_route` - parse `cdn_frontdoor_origin_group_id` case-insensitively and normalize the resulting value to prevent diffs ([#32980](https://github.com/hashicorp/terraform-provider-azurerm/issues/32980))
* `azurerm_cdn_frontdoor_secret` - fix an incorrect type assertion ([#32982](https://github.com/hashicorp/terraform-provider-azurerm/issues/32982))
* `azurerm_dev_center_project` - parse `dev_center_id` case-insensitively and normalize the resulting value to prevent diffs ([#32798](https://github.com/hashicorp/terraform-provider-azurerm/issues/32798))
* `azurerm_eventhub` - now prevents the `status` property from being set to `SendDisabled` on create  ([#33071](https://github.com/hashicorp/terraform-provider-azurerm/issues/33071))
* `azurerm_storage_container` - add a state migration for the `id` field, fixing the upgrade path from 4.x to 5.x ([#32978](https://github.com/hashicorp/terraform-provider-azurerm/issues/32978))
* `azurerm_storage_queue` - extend state migration to handle a malformed `resource_manager_id` ([#32979](https://github.com/hashicorp/terraform-provider-azurerm/issues/32979))
* `azurerm_storage_share` - add a state migration for the `id` field, fixing the upgrade path from 4.x to 5.x ([#33075](https://github.com/hashicorp/terraform-provider-azurerm/issues/33075))

## 5.0.1 (July 30, 2026)

NOTES:

In addition to the bug fixes below, a number of resource documentation pages and the 5.0-upgrade-guide have been updated.

BUG FIXES:

* `azurerm_cdn_frontdoor_origin` - fix a regression that prevented valid values as input to `private_link.private_link_target_id` ([#32912](https://github.com/hashicorp/terraform-provider-azurerm/issues/32912))
* `azurerm_storage_queue` - add a state migration for the `id` field, fixing the upgrade path from 4.x to 5.x ([#32914](https://github.com/hashicorp/terraform-provider-azurerm/issues/32914))
* `azurerm_storage_table_entity` - add a state migration for the `storage_table_id` field, fixing the upgrade path from 4.x to 5.x ([#32929](https://github.com/hashicorp/terraform-provider-azurerm/issues/32929))

## 5.0.0 (July 27, 2026)

NOTES:

* **Major Version**: Version 5.0 of the Azure Provider is a major version - some behaviours have changed and some deprecated fields/resources have been removed - please refer to [the 5.0 upgrade guide for more information](https://registry.terraform.io/providers/hashicorp/azurerm/latest/docs/guides/5.0-upgrade-guide).
* When upgrading to v5.0 of the AzureRM Provider, we recommend upgrading to the latest version of Terraform Core ([which can be found here](https://developer.hashicorp.com/terraform/install)).

FEATURES:

* **New Action**: `azurerm_web_app_set_slot_distribution` ([#32364](https://github.com/hashicorp/terraform-provider-azurerm/issues/32364))
* **New Datasource** adds `azurerm_kubernetes_automatic_cluster_datasource` ([#32881](https://github.com/hashicorp/terraform-provider-azurerm/issues/32881))

ENHANCEMENTS:

* dependencies: `grpc` update to `1.82.1` ([#32852](https://github.com/hashicorp/terraform-provider-azurerm/issues/32852))
* dependencies: `loadbalancers` - update to API version `2025-01-01` ([#32644](https://github.com/hashicorp/terraform-provider-azurerm/issues/32644))
* `azurerm_cognitive_account_rai_policy` - the `content_filter.severity_threshold` property is now optional ([#32100](https://github.com/hashicorp/terraform-provider-azurerm/issues/32100))
* `azurerm_container_registry` - the `trust_policy_enabled` property has been deprecated and removed from the provider ([#32752](https://github.com/hashicorp/terraform-provider-azurerm/issues/32752))
* `azurerm_dashboard_grafana` - the `11` value for the `grafana_major_version` property has been deprecated and the property now supports `13` ([#32777](https://github.com/hashicorp/terraform-provider-azurerm/issues/32777))
* `azurerm_log_analytics_workspace` - add support for the `internet_ingestion_access_type` and `internet_query_access_type` properties ([#32562](https://github.com/hashicorp/terraform-provider-azurerm/issues/32562))
* `azurerm_subnet` - add support for the `network_security_group_id_wo` and `network_security_group_id_wo_version` properties ([#32847](https://github.com/hashicorp/terraform-provider-azurerm/issues/32847))
* `azurerm_subnet` - add support for the `route_table_id_wo` and `route_table_id_wo_version` properties ([#32847](https://github.com/hashicorp/terraform-provider-azurerm/issues/32847))
* `azurerm_subnet` - export the `network_security_group_id` property ([#32847](https://github.com/hashicorp/terraform-provider-azurerm/issues/32847))
* `azurerm_subnet` - export the `route_table_id` property ([#32847](https://github.com/hashicorp/terraform-provider-azurerm/issues/32847))
* `azurerm_windows_web_app` - add support for `~24` to `site_config.application_stack.node_version` ([#32840](https://github.com/hashicorp/terraform-provider-azurerm/issues/32840))
* `azurerm_windows_web_app_slot` - add support for `~24` to `site_config.application_stack.node_version` ([#32840](https://github.com/hashicorp/terraform-provider-azurerm/issues/32840))
* `cdn` - migrate to `go-azure-sdk` ([#32849](https://github.com/hashicorp/terraform-provider-azurerm/issues/32849))
* `sentinel` - migrate to `go-azure-sdk` ([#32759](https://github.com/hashicorp/terraform-provider-azurerm/issues/32759))
