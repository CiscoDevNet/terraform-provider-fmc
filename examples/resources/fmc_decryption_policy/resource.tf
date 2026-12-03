resource "fmc_decryption_policy" "example" {
  name                                   = "my_decryption_policy"
  description                            = "My Decryption Policy"
  mode                                   = "EXPERT"
  default_action                         = "DO_NOT_DECRYPT"
  default_action_log                     = "LOG_NONE"
  undecryptable_decryption_errors        = "BLOCK"
  undecryptable_ssl_v2_session           = "INHERIT_DEFAULT_ACTION"
  undecryptable_unknown_cipher_suite     = "INHERIT_DEFAULT_ACTION"
  undecryptable_compressed_session       = "INHERIT_DEFAULT_ACTION"
  undecryptable_handshake_errors         = "INHERIT_DEFAULT_ACTION"
  undecryptable_unsupported_cipher_suite = "INHERIT_DEFAULT_ACTION"
  undecryptable_session_not_cached       = "INHERIT_DEFAULT_ACTION"
  tls13_decryption                       = true
  quic_decryption                        = true
  strip_http3                            = true
  adaptive_probe                         = true
  disallow_untrusted_issuer_resign       = true
  block_extensions                       = [65486]
  log_end                                = false
  send_events                            = false
  trusted_cas = [
    {
      id   = "76d24097-41c4-4558-a4d0-a8c07ac08470"
      type = "ExternalCACertificate"
    }
  ]
  rules = [
    {
      name                                   = "rule_1"
      enabled                                = true
      rule_action                            = "DO_NOT_DECRYPT"
      replace_public_key                     = false
      client_threat                          = "ANY"
      log_end                                = false
      send_events                            = false
      tls_sslv3                              = true
      tls_tls10                              = true
      tls_tls11                              = true
      tls_tls12                              = true
      tls_tls13                              = true
      certificate_status_valid               = "ANY"
      certificate_status_server_mismatch     = "ANY"
      certificate_status_expired             = "ANY"
      certificate_status_invalid_issuer      = "ANY"
      certificate_status_invalid_crl         = "ANY"
      certificate_status_invalid_signature   = "ANY"
      certificate_status_self_signed         = "ANY"
      certificate_status_revoked             = "ANY"
      certificate_status_invalid_certificate = "ANY"
      certificate_status_not_yet_valid       = "ANY"
      source_zones = [
        {
          id   = "76d24097-41c4-4558-a4d0-a8c07ac08470"
          type = "SecurityZone"
        }
      ]
      destination_zones = [
        {
          id   = "76d24097-41c4-4558-a4d0-a8c07ac08470"
          type = "SecurityZone"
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
      source_port_objects = [
        {
          id   = "76d24097-41c4-4558-a4d0-a8c07ac08470"
          type = "ProtocolPortObject"
        }
      ]
      destination_port_objects = [
        {
          id   = "76d24097-41c4-4558-a4d0-a8c07ac08470"
          type = "ProtocolPortObject"
        }
      ]
      source_port_literals = [
        {
          protocol = "6"
          port     = "443"
        }
      ]
      destination_port_literals = [
        {
          protocol = "6"
          port     = "443"
        }
      ]
      vlan_tag_objects = [
        {
          id   = "76d24097-41c4-4558-a4d0-a8c07ac08470"
          type = "VlanTag"
        }
      ]
      vlan_tag_literals = [
        {
          start_tag = "11"
          end_tag   = "22"
        }
      ]
      url_objects = [
        {
          id   = "76d24097-41c4-4558-a4d0-a8c07ac08470"
          type = "Url"
        }
      ]
      url_literals = [
        {
          url = "https://www.example.com/app"
        }
      ]
      url_categories = [
        {
          id         = "76d24097-41c4-4558-a4d0-a8c07ac08470"
          reputation = "ANY_EXCEPT_UNKNOWN"
        }
      ]
      applications = [
        {
          id   = "1423"
          type = "Application"
        }
      ]
      application_filters = [
        {
          id   = "76d24097-41c4-4558-a4d0-a8c07ac08470"
          type = "ApplicationFilter"
        }
      ]
      external_certificates = [
        {
          id   = "76d24097-41c4-4558-a4d0-a8c07ac08470"
          type = "ExternalCertificate"
        }
      ]
      internal_cas = [
        {
          id   = "76d24097-41c4-4558-a4d0-a8c07ac08470"
          type = "InternalCA"
        }
      ]
      internal_certs = [
        {
          id   = "76d24097-41c4-4558-a4d0-a8c07ac08470"
          type = "InternalCertificate"
        }
      ]
      cipher_suite_lists = [
        {
          id   = "76d24097-41c4-4558-a4d0-a8c07ac08470"
          type = "CipherSuiteList"
        }
      ]
      issuer_dn_objects = [
        {
          id   = "76d24097-41c4-4558-a4d0-a8c07ac08470"
          type = "DistinguishedName"
        }
      ]
      subject_dn_objects = [
        {
          id   = "76d24097-41c4-4558-a4d0-a8c07ac08470"
          type = "DistinguishedName"
        }
      ]
      issuer_dn_literals = [
        {
          value = "CN=*.example.com"
        }
      ]
      subject_dn_literals = [
        {
          value = "CN=*.example.com"
        }
      ]
    }
  ]
}
