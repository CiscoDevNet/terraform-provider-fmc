resource "fmc_access_control_policy" "example" {
  name                                = "my_access_control_policy"
  description                         = "My Access Control Policy"
  default_action                      = "BLOCK"
  default_action_log_connection_begin = true
  default_action_log_connection_end   = false
  default_action_send_events_to_fmc   = true
  default_action_send_syslog          = true
  default_action_syslog_alert_id      = "35e197ca-33a8-11ef-b2d1-d98ae17766e7"
  default_action_syslog_severity      = "DEBUG"
  default_action_snmp_alert_id        = "76d24097-41c4-4558-a4d0-a8c07ac08470"
  prefilter_policy_id                 = "35e197ca-33a8-11ef-b2d1-d98ae17766e7"
  decryption_policy_id                = "35e197ca-33a8-11ef-b2d1-d98ae17766e7"
  manage_categories                   = true
  categories = [
    {
      name = "category_1"
    }
  ]
  manage_rules = true
  rules = [
    {
      action = "ALLOW"
      name   = "rule_1"
      source_network_literals = [
        {
          value = "10.1.1.0/24"
        }
      ]
      destination_network_literals = [
        {
          value = "10.2.2.0/24"
        }
      ]
      vlan_tag_literals = [
        {
          start_tag = "11"
          end_tag   = "22"
        }
      ]
      vlan_tag_objects = [
        {
          id = "76d24097-41c4-4558-a4d0-a8c07ac08470"
        }
      ]
      source_network_objects = [
        {
          id   = "76d24097-41c4-4558-a4d0-a8c07ac08470"
          type = "Network"
        }
      ]
      destination_network_objects = [
        {
          id   = "76d24097-41c4-4558-a4d0-a8c07ac08470"
          type = "Network"
        }
      ]
      source_dynamic_objects = [
        {
          id = "76d24097-41c4-4558-a4d0-a8c07ac08470"
        }
      ]
      destination_dynamic_objects = [
        {
          id = "76d24097-41c4-4558-a4d0-a8c07ac08470"
        }
      ]
      source_port_literals = [
        {
          protocol = "6"
          port     = "80"
        }
      ]
      source_port_objects = [
        {
          id = "76d24097-41c4-4558-a4d0-a8c07ac08470"
        }
      ]
      destination_port_literals = [
        {
          type     = "PortLiteral"
          port     = "80"
          protocol = "6"
        }
      ]
      destination_port_objects = [
        {
          id = "76d24097-41c4-4558-a4d0-a8c07ac08470"
        }
      ]
      source_sgt_objects = [
        {
          name = "my_source_ise_sgt"
          id   = "76d24097-41c4-4558-a4d0-a8c07ac08470"
          type = "ISESecurityGroupTag"
        }
      ]
      endpoint_device_types = [
        {
          name = "my_endpoint_device_types"
          id   = "76d24097-41c4-4558-a4d0-a8c07ac08470"
          type = "EndPointDeviceType"
        }
      ]
      destination_sgt_objects = [
        {
          name = "my_destination_ise_sgt"
          id   = "76d24097-41c4-4558-a4d0-a8c07ac08470"
          type = "ISESecurityGroupTag"
        }
      ]
      source_zones = [
        {
          id = "76d24097-41c4-4558-a4d0-a8c07ac08470"
        }
      ]
      destination_zones = [
        {
          id = "76d24097-41c4-4558-a4d0-a8c07ac08470"
        }
      ]
      url_literals = [
        {
          url = "https://www.example.com/app"
        }
      ]
      url_objects = [
        {
          id = "76d24097-41c4-4558-a4d0-a8c07ac08470"
        }
      ]
      url_categories = [
        {
          id         = "76d24097-41c4-4558-a4d0-a8c07ac08470"
          reputation = "QUESTIONABLE_AND_UNKNOWN"
        }
      ]
      log_connection_begin = true
      log_connection_end   = true
      send_events_to_fmc   = true
      send_syslog          = true
      syslog_alert_id      = "35e197ca-33a8-11ef-b2d1-d98ae17766e7"
      syslog_severity      = "DEBUG"
      snmp_alert_id        = "76d24097-41c4-4558-a4d0-a8c07ac08470"
      file_policy_id       = "76d24097-41c4-4558-a4d0-a8c07ac08470"
      intrusion_policy_id  = "76d24097-41c4-4558-a4d0-a8c07ac08470"
      time_range_id        = "0050568A-7F57-0ed3-0000-004294975576"
      variable_set_id      = "76d24097-41c4-4558-a4d0-a8c07ac08470"
      applications = [
        {
          id = "7967"
        }
      ]
      application_filter_objects = [
        {
          id = "bb18bf88-eddc-11ef-83d2-b4300fadd560"
        }
      ]
      application_filters = [
        {
          search = "Azure"
          types = [
            {
              id = "WEBAPP"
            }
          ]
          risks = [
            {
              id = "VERY_LOW"
            }
          ]
          business_relevances = [
            {
              id = "LOW"
            }
          ]
          categories = [
            {
              id = "118"
            }
          ]
          tags = [
            {
              id = "24"
            }
          ]
        }
      ]
      user_objects = [
        {
          id         = "76d24097-41c4-4558-a4d0-a8c07ac08470"
          type       = "RealmUser"
          name       = "MyRealmUser1"
          realm_id   = "76d24097-41c4-4558-a4d0-a8c07ac08470"
          realm_type = "Realm"
          realm_name = "MyRealm"
        }
      ]
    }
  ]
}
