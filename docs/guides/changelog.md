---
subcategory: "Guides"
page_title: "Changelog"
description: |-
    Changelog
---

# Changelog

## Unreleased

- (Enhancement) Add support for `fmc_qos_policy`
- (Enhancement) Add support for `fmc_device_policy_based_route`
- (Enhancement) Add support for `fmc_decryption_policy`
- (Enhancement) `fmc_access_control_policy`: Add `decryption_policy_id`
- (Enhancement) `fmc_access_control_policy_logging`: Add `send_to_splunk`
- (Enhancement) Add support for `fmc_access_control_policy_security_intelligence`
- (Fix) `fmc_group_policy`: `maximum_connection_time` accepts 0 (unlimited), the value the FMC returns when it is not set
- (Fix) `fmc_single_sign_on_server`: `request_timeout` accepts 0, the value the FMC returns when it is not set
- (Fix) `fmc_vpn_s2s_ipsec_settings`: `lifetime_size` accepts 0, the value the FMC returns when it is not set
- (Enhancement) `fmc_access_control_policy`, `fmc_access_rule`, `fmc_access_rules`, `fmc_qos_policy`: Add `search` to `application_filters`. Without it, search based application filters were read as empty and lost on the next update

## 2.8.0

- (Enhancement) Add support for `fmc_access_control_policy_logging`
- (Enhancement) Add support for `fmc_access_control_policy_advanced_logging`
- (Fix) `ftd_platform_settings_syslog_servers`: `port` now can be set to 514

## 2.7.0

- (Enhancement) Add support for `fmc_device_eigrp`
- (Enhancement) `fmc_chassis`: Add `deploy_on_destroy` attribute to trigger chassis deployment just before the chassis is removed from FMC
- (Fix) `fmc_host*`, `fmc_network_group*`: Normalize IPv6 addresses to avoid plan differences

## 2.6.1

- (Fix) `fmc_policy_assignment`: Do not re-assign targets that no longer exist

## 2.6.0

- (Enhancement) Improve performance when managing large FMC resources
- (Enhancement) Add support for `fmc_device_vlan_interface`
- (Enhancement) Add support for `fmc_device_redundant_interface`
- (Enhancement) Add support for `fmc_device_inline_set`
- (Enhancement) `fmc_device`: Add `access_control_policy_domain`, `nat_policy_domain` and `health_policy_domain` to support policies that exist in a different domain than the device
- (Enhancement) `fmc_device`: Add `deploy_on_destroy` attribute to trigger device deployment just before the device is removed from FMC
- (Enhancement) `fmc_policy_assignment`: Add `after_destroy_policy_domain` to specify the domain in which `after_destroy_policy_id` exists
- (Enhancement) `fmc_device_physical_interface`: Add switchport configuration attributes
- (Change) `fmc_device_physical_interface`: Increase the maximum MTU from `9000` to `9198`
- (Change) `fmc_device_etherchannel_interface`: Increase the maximum MTU from `9000` to `9198`
- (Change) `fmc_device_subinterface`: Increase the maximum MTU from `9000` to `9198`
- (Change) `fmc_device_physical_interface`, `fmc_device_etherchannel_interface`: `mode` is now optional and set to `NONE` if not configured
- (Fix) `fmc_device`: Fix incorrect `health_policy_id` assignment for HA pair and cluster configurations

## 2.5.0

- (Enhancement) Add support for `fmc_device_certificate`
- (Enhancement) Add support for `fmc_device_dhcp_server`, `fmc_device_dhcp_relay` and `fmc_device_ddns`
- (Enhancement) Add support for `fmc_url_category` and `fmc_url_categories`
- (Enhancement) Add support for `fmc_sinkhole` and `fmc_sinkholes`
- (Enhancement) Add support for `fmc_distinguished_name` and `fmc_distinguished_names`
- (Enhancement) Add support for `fmc_cipher_suite_list` and `fmc_cipher_suite_lists`
- (Enhancement) Add support for `fmc_mac_address_pool` and `fmc_mac_address_pools`
- (Fix) `fmc_chassis_physical_interface` is not cleared correctly on destroy
- (Fix) `fmc_device_ha_pair` may not detect unsuccessful split request

## 2.4.1

- (Fix) `fmc_dynamic_objects`: Complete the import fix

## 2.4.0

- (Enhancement) Add support for `fmc_device_ecmp_zone`
- (Enhancement) Add support for Intrusion Rule and Intrusion Rule Group
- (Enhancement) Add support for Intrusion Policy Group and Rules Overrides
- (Fix) `fmc_dynamic_objects`: Fixed type handling that affected import and some update operations

## 2.3.0

- (Enhancement) `fmc_device_vni_interface`: Add `proxy_type` attribute
- (Enhancement) Add support for `fmc_identity_policy` resource and data source
- (Enhancement) Add support for `fmc_realms`, `fmc_realm_users` and `fmc_realm_user_groups` data sources
- (Enhancement) `fmc_access_control_policy`, `fmc_access_rule`, `fmc_access_rules`: Add support for Identity Based Access Rules
- (Fix) `fmc_key_chain`: `key` attribute is now sensitive

## 2.2.0

- (Enhancement) Access Rule and Category: Add possibility to create at specific location
- (Enhancement) Device interface data sources now accept `logical_name` as search parameter
- (Enhancement) If `items` in a bulk data source is empty, all objects from FMC will be loaded
- (Enhancement) Add `fmc_system_information` data source
- (Enhancement) Add `fmc_access_control_policy_inheritance` resource and data source
- (Fix) Access Control Policies with inheritance enabled would report rules incorrectly

## 2.1.0

- (Enhancement) Auto and Manual NAT rules: add support for PAT pool options
- (Enhancement) Add support for `fmc_host_overrides`, `fmc_network_overrides`, `fmc_network_group_overrides`, `fmc_range_overrides`, and `fmc_fqdn_overrides`
- (Fix) `fmc_file_policy`: add a missing choice for `action`
- (Fix) Access Control and Prefilter Policies: Source port literals used incorrect attributes, that could generate incorrect configuration on FMC
- (Fix) Prefilter Policies: Added missing attributes to Destination port literals
- (Documentation) Access rules: update the Source and Destination Objects description to include geolocation object support

## 2.0.1

- (Fix) `fmc_ftd_platform_settings_syslog_logging_destination`: Resolve an issue where syslog logging destination configuration was not reflected in the web interface under certain conditions
- (Fix) `req_timeout`: Correctly apply the provider-level request timeout setting, which was previously ignored, resulting in an effectively unlimited timeout. The default value remains unlimited.
- (Fix) `fmc_domains`: Resolve a pagination issue that prevented retrieval of domains when more than 40 are configured on FMC

## 2.0.0

- Remove deprecated resources and data sources

## 2.0.0-rc.11

- BREAKING CHANGE: `fmc_vpn_ra_address_assignment_policy`: Rename attributes:
    - `ipv4_internal_address_pool` to `ipv4_use_internal_address_pool`
    - `ipv6_internal_address_pool` to `ipv6_use_internal_address_pool`
- BREAKING CHANGE: `fmc_radius_server_group`: Rename attributes:
    - `*_acl_*` to `*_access_list_*`
- BREAKING CHANGE: `fmc_vpn_ra_ldap_attribute_map`: Renamed attributes:
    - `cisco_value` to `cisco_attribute_value`
    - `ldap_value` to `ldap_attribute_value`
- BREAKING CHANGE: `fmc_vpn_load_balancing`: Rename attributes:
    - `udp_port_number` to `port`
- BREAKING CHANGE: `fmc_vpn_ra`: Rename attributes:
    - `dtls_port_number` to `dtls_port`
    - `web_access_port_number` to `web_access_port`
- BREAKING CHANGE: `fmc_group_policy`: Rename attributes:
    - `*_acl_*` to `*_access_list_*`
    - `*_dpd_*` to `*_dead_peer_detection_*`
    - `dhcp_network_scope_network_object_id` to `ipv4_dhcp_network_scope_network_object_id`
    - `split_dns_domain_list` to `dns_request_split_tunnel_domains`
- (Fix) Updated `required` flag for several attributes in multiple resources
- (Fix) `fmc_vpn_ra_ipsec_ike_parameters`: Added `ipsec_path_maximum_transmission_unit_aging` attribute

## 2.0.0-rc10

- BREAKING CHANGE: `fmc_*_prefix_list`: Rename attribute `ip_address` to `prefix`
- BREAKING CHANGE: `fmc_route_map`: Rename attributes:
    - `match_bgp_as_path_lists` to `match_bgp_as_paths`
    - `match_tag_values` to `match_tags`
    - `match_metric_route_values` to `match_route_metrics`
    - `set_bgp_*_next_hop_specific_ip` to `set_bgp_*_next_hop_specific_ips`
- BREAKING CHANGE: `fmc_ikev1_policies`: Rename attribute `encryption` to `encryption_algorithm`
- BREAKING CHANGE: `fmc_certificate_enrollment`: Rename attribute `crl_static_urls_list` to `crl_static_urls`
- BREAKING CHANGE: `fmc_device_vti_interface`: Rename attribute `ipv4_address/netmask` to `ipv4_static_address/netmask`
- BREAKING CHANGE: Rename `fmc_device_vti_interface` to `fmc_device_virtual_tunnel_interface`
- (Change) `fmc_ftd_platform_settings_syslog_settings_syslog_id`: Adjusted to versions with fix for CSCwr26361 (FMC API: FTD Platform Settings Syslog Settings Syslog ID 'enabled' field value gets inverted)
- (Fix) Updated `required` flag for several attributes in multiple resources
- (Fix) `fmc_chassis_logical_device`: Deletion would fail if registered device is under deployment
- (Enhancement) Add multiple bulk/non-bulk variants of already existing resources and data sources
- (Enhancement) `fmc_certificate_enrollment`: Add support for ACME
- (Enhancement) `fmc_vpn_s2s_advanced_settings`: Add missing attributes

## 2.0.0-rc9

- (Fix) Change type of `icmp_type` to string in multiple resources
- (Enhancement) Add support for `fmc_interface_groups` resource and data source
- (Enhancement) `fmc_device_bgp`: Add support for `vrf_id` and VRF specific attributes
- (Enhancement) `fmc_device_bfd`: Add support for `vrf_id`
- (Enhancement) Add support for `fmc_device_ospf`
- (Enhancement) Add support for `fmc_device_ospf_interface`
- (Enhancement) Add support for `fmc_key_chain` and `fmc_key_chains`

## 2.0.0-rc8

- BREAKING CHANGE: `fmc_device_ipv4_static_route` and `fmc_device_ipv6_static_route`: attribute `metric_value` renamed to `metric`.
- (Change): `fmc_device_vrf_ipv4_static_route` is deprecated. Please use `fmc_device_ipv4_static_route`, which now supports `vrf_id` attribute.
- (Change): `fmc_device_vrf_ipv6_static_route` is deprecated. Please use `fmc_device_ipv6_static_route`, which now supports `vrf_id` attribute.
- BREAKING CHANGE: `fmc_policy_list`: Update attribute name:
    - `as_path_lists` -> `as_paths`
- BREAKING CHANGE: `fmc_device_cluster`: Update attribute name `data_devices` to `data_nodes`.
- BREAKING CHANGE: Range of `fmc_device_*_interface`, objects: Update attribute names
    - `ipv4_dhcp_obtain_route` -> `ipv4_dhcp_obtain_default_route`
    - `ipv4_dhcp_route_metric` -> `ipv4_dhcp_default_route_metric`
    - Removed `enable` from several ipv6 related attributes
    - `ipv6_default_route_by_dhcp` -> `ipv6_dhcp_obtain_default_route`
    - `enable_sgt_propagate` -> `sgt_propagate`
    - `enable_anti_spoofing` -> `anti_spoofing`
- BREAKING CHANGE: `fmc_device`: Update attribute names
    - `license_capabilities` -> `licenses`
    - `access_policy_id` -> `access_control_policy_id`
    - `host_name` -> `host`
- BREAKING CHANGE: `fmc_chassis`: Update attribute names
    - `host_name` -> `host`
- BREAKING CHANGE: `fmc_chassis_logical_device` Update attribute definitions
    - `license_capabilities` -> `licenses`
    - `access_policy_id` -> `access_control_policy_id`
    - Add missing `licenses` options
- BREAKING CHANGE: `fmc_bfd_template`: Update attribute definitions
    - `interval_time` -> `interval_type`
    - `min_transmit` -> `minimum_transmit`
    - `tx_rx_multiplier` -> `multiplier`
- BREAKING CHANGE: `fmc_prefilter_policy`: Update attribute names
    - `*log_begin` -> `*log_connection_begin`
    - `*log_end` -> `*log_connection_end`
    - `*snmp_config*` -> `*snmp_alert*`
    - `*syslog_config*` -> `*syslog_alert*`
- BREAKING CHANGE: `fmc_access_control_policy`, `fmc_access_rule`, `fmc_access_rules`: Update attribute names
    - `*log_begin` -> `*log_connection_begin`
    - `*log_end` -> `*log_connection_end`
    - `*snmp_config*` -> `*snmp_alert*`
    - `*syslog_config*` -> `*syslog_alert*`
    - add `default_action_variable_set_id`
- BREAKING CHANGE: `fmc_ftd_nat_policy`: Update attribute names
    - Auto nat rules: `perform_route_lookup` -> `route_lookup`
- BREAKING CHANGE: `fmc_interface_group`: Update attribute names
    - Auto nat rules: `interface_mode` -> `interface_type`
- (Change): Rename `fmc_fqdn_object` to `fmc_fqdn`. `fmc_fqdn_object` will be removed in future releases
- (Change): Rename `fmc_fqdn_objects` to `fmc_fqdns`. `fmc_fqdn_objects` will be removed in future releases
- (Change): Rename `fmc_icmpv4_object` to `fmc_icmpv4`. `fmc_icmpv4_object` will be removed in future releases
- (Change): Rename `fmc_icmpv4_objects` to `fmc_icmpv4s`. `fmc_icmpv4_objects` will be removed in future releases
- (Change): Rename `fmc_icmpv6_object` to `fmc_icmpv6`. `fmc_icmpv6_object` will be removed in future releases
- (Change): Rename `fmc_icmpv6_objects` to `fmc_icmpv6s`. `fmc_icmpv6_objects` will be removed in future releases
- (Change): Rename `fmc_standard_acl` to `fmc_standard_access_list`. `fmc_standard_acl` will be removed in future releases
- (Change): Rename `fmc_extended_acl` to `fmc_extended_access_list`. `fmc_extended_acl` will be removed in future releases
- (Fix): `fmc_device`: Computed parameters are not refreshed on Update
- (Fix): `fmc_chassis_logical_devices`: Computed parameters are not refreshed on Update
- (Enhancement) Add support for `fmc_network_groups` data source and import
- (Enhancement) `domain` support for importing non-bulk resources

## 2.0.0-rc7

- (Fix) Prefilter policy is not assigned to Access Control Policy on creation
- (Fix) `fmc_policy_assignment` for Health Policies on FMC 7.6 and later does not work correctly
- (Fix) Attempt to stabilize VPN Remote Access resources
- (Change) Remove `ValidateConfig` for `fmc_vpn_ra_connection_profiles`
- (Change) Remove `fmc_device_ha_pair_physical_interface_mac_address` resource and data source
- (Change) `fmc_file_analysis`: `store_files` attribute allowed values update
- (Enhancement) Add support for `fmc_health_policy` resource and data source
- (Enhancement) Add support for `fmc_secure_client_posture_package` resource and data source
- (Enhancement) Add support for `fmc_dynamic_access_policy` resource and data source (no records support)
- (Enhancement) Add support for `fmc_ftd_platform_settings_*` resources and data sources
- (Enhancement) Add support for `fmc_dns_server_group` resource and data source

## 2.0.0-rc6

- (BREAKING CHANGE) `fmc_policy_assignment`: `name` is now mandatory attribute in `targets`
- (BREAKING CHANGE) `fmc_device_vrf`: `interface_` prefix is removed from attributes in `interfaces` set
- (Fix) Remove `ValidateConfig` for `fmc_access_control_policy` and `fmc_ftd_nat_policy`
- (Enhancement) Add support for Remote Access VPN - `fmc_vpn_ra_*` resources and data sources
- (Enhancement) Add support for `fmc_realm_local` resource and data source

## 2.0.0-rc5

- (Enhancement) `fmc_access_control_policy` has new attributes `manage_rules` and `manage_categories` that disable managing (resource) or reading (data source) rules and categories
- (Enhancement) Add support for `fmc_access_category` resource and data source
- (Enhancement) Add support for `fmc_access_rule` resource and data source
- (Enhancement) (Early access) Add support for `fmc_access_rules` resource and data source
- (Enhancement) `fmc_ftd_nat_policy` has new attribute `manage_rules` that disable managing (resource) or reading (data source) rules
- (Enhancement) Add support for `fmc_ftd_auto_nat_rule` and `fmc_ftd_manual_nat_rule` resource and data source
- (Enhancement) Add support for `fmc_internal_certificate`, `fmc_internal_certificate_authority`, `fmc_external_certificate`, `fmc_trusted_certificate_authority` resources and data sources
- (Enhancement) Add support for `fmc_certificate_enrollment` resource and data source
- (Enhancement) Add support for `fmc_realm_ad_ldap` resource and data source
- (Enhancement) Add support for `fmc_single_sign_on_server` resource and data source
- (Enhancement) Add support for `fmc_radius_server_group` resource and data source
- (Enhancement) Add support for `fmc_countries` and `fmc_continents` data sources
- (Enhancement) Add support for `fmc_geolocation` resource and data source
- (Enhancement) Add support for `fmc_service_access` resource and data source
- (Enhancement) Add support for `fmc_secure_client_*` resources and data sources
- (Enhancement) Add support for `fmc_group_policy` resource and data source

## 2.0.0-rc4

- (Fix) Corrected URL encoding for multiple resources
- (Fix) `fmc_device`: add missing FTDv100 performance tier
- (Fix) `fmc_vpn_s2s_endpoints`: import
- (Enhancement) Add support for Security Cloud Control (SCC) Firewall Management Base URI
- (Enhancement) Add support for `fmc_security_intelligence_*` DNS/URL/Network feeds and lists data sources and available resources
- (Enhancement) Add support for `fmc_sla_monitor` and `fmc_sla_monitors` resources and data sources
- (Enhancement) Add support for SLA Monitors under IPv4 static routes

## 2.0.0-rc3

- (Fix) Fixes to `fmc_network_groups`, including: support for more than 1000 items per resource and bulk delete for FMC 7.4 and newer

## 2.0.0-rc2

- (BREAKING CHANGE) Multiple fields renamed in `fmc_device_bgp` resource
- (Fix) Multiple fixes to `fmc_device_bgp` resource
- (Fix) `fmc_device_bridge_group_interface`: `logical_name` is no longer `required` field
- (Fix) `fmc_network_groups`: `id` attribute is set to random value

## 2.0.0-rc1

- (Change) Resource `fmc_device_ha_pair_physical_interface_mac_address` is deprecated and replaced with `fmc_device_ha_pair_failover_interface_mac_address`
- (Enhancement) Add support for `fmc_route_map` resources and data sources
- (Enhancement) Add support for `fmc_policy_list` resources and data sources
- (Enhancement) Add support for `fmc_extended_community_list` and `fmc_extended_community_lists` resources and data sources
- (Enhancement) Add support for `fmc_expanded_community_list` and `fmc_expanded_community_lists` resources and data sources
- (Enhancement) Add support for `fmc_standard_community_list` and `fmc_standard_community_lists` resources and data sources
- (Enhancement) Add support for `fmc_ipv6_prefix_list` and `fmc_ipv6_prefix_lists` resources and data sources
- (Enhancement) Add support for `fmc_ipv4_prefix_list` and `fmc_ipv4_prefix_lists` resources and data sources
- (Enhancement) Add support for `fmc_as_path` and `fmc_as_paths` resources and data sources

## 2.0.0-rc0

- (Enhancement) Add support for Resource Profile (`fmc_resource_profiles`) resource and data source
- (Enhancement) Add support for multi-instance (`fmc_chassis_*`) resources and data sources. Tune `fmc_device_subinterface` and `fmc_device_etherchannel_interface` to support multi-instance logical devices.
- (Enhancement) Add support for Bridge Group Interface (BVI)  (`fmc_device_bridge_group_interface`)
- (Enhancement) Add cdFMC (Cloud-Delivered FMC) and FMC 7.7 support
- (Fix) Add `ipv4_address_family_id` attribute to `fmc_device_bgp`

## 2.0.0-beta5

- (Fix) Add `type` attribute to `Device VNI Interface` and `Device VTEP Policy`

## 2.0.0-beta4

- (Enhancement) Add support for ipv4 and ipv6 address pools under subinterface and etherchannel
- (Enhancement) Add support for `fmc_icmpv6_objects`
- (Enhancement) Add support for `fmc_device_loopback_interface`
- (Enhancement) Add support for `fmc_device_vti_interface`
- (Enhancement) Add support for IKEv1 & IKEv2 IPSec Proposals & Policies
- (Enhancement) Add support for `fmc_certificate_map` and `fmc_certificate_maps`
- (Enhancement) Honor proxy settings (`HTTP_PROXY`, `HTTPS_PROXY`, `NO_PROXY` environment variables)
- (Enhancement) Add support for Site-to-Site VPNs (`fmc_vpn_s2s`, `fmc_vpn_s2s_ipsec_settings`, `fmc_vpn_s2s_ike_settings`, `fmc_vpn_s2s_advanced_settings`, `fmc_vpn_s2s_endpoints`)

## 2.0.0-beta3

- (Fix) Change value of `interface_type` within `fmc_security_zones` item should replace just this object, not entire bulk resource
- (Fix) Improved HA Pair and Clustering implementations
- (Enhancement) Add `fmc_device_ha_pair_physical_interface_mac_address` resource and data source
- (Enhancement) Add support for `fmc_ipv4_address_pool` and `fmc_ipv4_address_pools` resource and data source
- (Enhancement) Add support for `fmc_ipv6_address_pool` and `fmc_ipv6_address_pools` resource and data source
- (Enhancement) Add support for `fmc_device_cluster_health_monitor` resource and data source
- (Enhancement) Add support for `fmc_domains` data source
- (Enhancement) Add support for `fmc_endpoint_device_types` data source. It can now be used in Access Control Policy
- (Enhancement) Add support for `fmc_ise_sgts` data source
- (Enhancement) Add support for `destination_sgt_objects` in Access Control Policy Rules

## 2.0.0-beta2

- (Fix) Update minimum FMC version for `fmc_file_type` and `fmc_file_category` data sources
- (Fix) Align fields in ipv4/ipv6/vrf_ipv4/vrf_ipv6 static_route resources
- (Enhancement) Add `type` field to multiple resources
- (Enhancement) Add support for multiple `fmc_application_*` data sources and `fmc_application_filter` & `fmc_application_filters` resources
- (Enhancement) Add support for Applications in Access Rules

## 2.0.0-beta1

- Initial release

