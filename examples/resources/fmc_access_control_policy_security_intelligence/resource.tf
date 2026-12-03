resource "fmc_access_control_policy_security_intelligence" "example" {
  access_control_policy_id = "76d24097-41c4-4558-a4d0-a8c07ac08470"
  networks_allowlist = [
    {
      id   = "d8eea83e-6167-11e1-a154-589de99bfdf1"
      type = "SINetworkList"
    }
  ]
  networks_blocklist = [
    {
      id   = "12345678-1234-1234-1234-123456789012"
      type = "SINetworkList"
    }
  ]
  networks_blocklist_logging_enabled              = true
  networks_blocklist_logging_send_to_event_viewer = true
  networks_blocklist_logging_send_to_syslog       = true
  networks_blocklist_logging_syslog_severity      = "ALERT"
  networks_blocklist_logging_syslog_alert_id      = "76d24097-41c4-4558-a4d0-a8c07ac08470"
  networks_blocklist_logging_snmp_alert_id        = "76d24097-41c4-4558-a4d0-a8c07ac08470"
  urls_allowlist = [
    {
      id   = "5915d129-0d33-4e9c-969a-eab3cde32156"
      type = "SIURLList"
    }
  ]
  urls_blocklist = [
    {
      id   = "12345678-1234-1234-1234-123456789012"
      type = "SIURLList"
    }
  ]
  urls_blocklist_logging_enabled              = true
  urls_blocklist_logging_send_to_event_viewer = true
  urls_blocklist_logging_send_to_syslog       = true
  urls_blocklist_logging_syslog_severity      = "ALERT"
  urls_blocklist_logging_syslog_alert_id      = "76d24097-41c4-4558-a4d0-a8c07ac08470"
  urls_blocklist_logging_snmp_alert_id        = "76d24097-41c4-4558-a4d0-a8c07ac08470"
  dns_policy_id                               = "76d24097-41c4-4558-a4d0-a8c07ac08470"
  dns_blocklist_logging_enabled               = true
  dns_blocklist_logging_send_to_event_viewer  = true
  dns_blocklist_logging_send_to_syslog        = true
  dns_blocklist_logging_syslog_severity       = "ALERT"
  dns_blocklist_logging_syslog_alert_id       = "76d24097-41c4-4558-a4d0-a8c07ac08470"
  dns_blocklist_logging_snmp_alert_id         = "76d24097-41c4-4558-a4d0-a8c07ac08470"
  umbrella_dns_policy_id                      = "76d24097-41c4-4558-a4d0-a8c07ac08470"
}
