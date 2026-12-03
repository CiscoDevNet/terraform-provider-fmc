resource "fmc_qos_policy" "example" {
  name        = "my_qos_policy"
  description = "My QoS Policy"
  rules = [
    {
      name                   = "rule_1"
      enabled                = true
      apply_on               = "SOURCE_INTERFACE"
      traffic_download_limit = "100"
      traffic_upload_limit   = "50"
      source_interfaces = [
        {
          id   = "76d24097-41c4-4558-a4d0-a8c07ac08470"
          type = "SecurityZone"
        }
      ]
      destination_interfaces = [
        {
          id   = "76d24097-41c4-4558-a4d0-a8c07ac08470"
          type = "SecurityZone"
        }
      ]
      source_network_literals = [
        {
          value = "10.1.1.0/24"
        }
      ]
      source_network_objects = [
        {
          id   = "76d24097-41c4-4558-a4d0-a8c07ac08470"
          type = "Network"
        }
      ]
      destination_network_literals = [
        {
          value = "10.2.2.0/24"
        }
      ]
      destination_network_objects = [
        {
          id   = "76d24097-41c4-4558-a4d0-a8c07ac08470"
          type = "Network"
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
      endpoint_device_types = [
        {
          name = "my_endpoint_device_types"
          id   = "76d24097-41c4-4558-a4d0-a8c07ac08470"
          type = "EndPointDeviceType"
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
  ]
}
