resource "fmc_device_policy_based_route" "example" {
  device_id   = "76d24097-41c4-4558-a4d0-a8c07ac08470"
  name        = "my_pbr"
  description = "My PBR"
  ingress_interfaces = [
    {
      id = "76d24097-41c4-4558-a4d0-a8c07ac08470"
    }
  ]
  forwarding_actions = [
    {
      match_criteria_id      = "76d24097-41c4-4558-a4d0-a8c07ac08470"
      forwarding_action_type = "SET_EGRESS_INTF_BY_PRIORITY"
      egress_interfaces = [
        {
          id = "76d24097-41c4-4558-a4d0-a8c07ac08470"
        }
      ]
    }
  ]
}
