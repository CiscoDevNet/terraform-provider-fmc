// Copyright © 2023 Cisco Systems, Inc. and its affiliates.
// All rights reserved.
//
// Licensed under the Mozilla Public License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     https://mozilla.org/MPL/2.0/
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.
//
// SPDX-License-Identifier: MPL-2.0

package provider

// Section below is generated&owned by "gen/generator.go". //template:begin imports
import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/CiscoDevNet/terraform-provider-fmc/internal/provider/helpers"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/tidwall/gjson"
	"github.com/tidwall/sjson"
)

// End of section. //template:end imports

// Section below is generated&owned by "gen/generator.go". //template:begin types

type DecryptionPolicy struct {
	Id                                  types.String                 `tfsdk:"id"`
	Domain                              types.String                 `tfsdk:"domain"`
	Name                                types.String                 `tfsdk:"name"`
	Type                                types.String                 `tfsdk:"type"`
	Description                         types.String                 `tfsdk:"description"`
	Mode                                types.String                 `tfsdk:"mode"`
	DefaultAction                       types.String                 `tfsdk:"default_action"`
	DefaultActionLog                    types.String                 `tfsdk:"default_action_log"`
	UndecryptableDecryptionErrors       types.String                 `tfsdk:"undecryptable_decryption_errors"`
	UndecryptableSslV2Session           types.String                 `tfsdk:"undecryptable_ssl_v2_session"`
	UndecryptableUnknownCipherSuite     types.String                 `tfsdk:"undecryptable_unknown_cipher_suite"`
	UndecryptableCompressedSession      types.String                 `tfsdk:"undecryptable_compressed_session"`
	UndecryptableHandshakeErrors        types.String                 `tfsdk:"undecryptable_handshake_errors"`
	UndecryptableUnsupportedCipherSuite types.String                 `tfsdk:"undecryptable_unsupported_cipher_suite"`
	UndecryptableSessionNotCached       types.String                 `tfsdk:"undecryptable_session_not_cached"`
	Tls13Decryption                     types.Bool                   `tfsdk:"tls13_decryption"`
	QuicDecryption                      types.Bool                   `tfsdk:"quic_decryption"`
	StripHttp3                          types.Bool                   `tfsdk:"strip_http3"`
	AdaptiveProbe                       types.Bool                   `tfsdk:"adaptive_probe"`
	DisallowUntrustedIssuerResign       types.Bool                   `tfsdk:"disallow_untrusted_issuer_resign"`
	BlockExtensions                     types.Set                    `tfsdk:"block_extensions"`
	LogEnd                              types.Bool                   `tfsdk:"log_end"`
	SendEvents                          types.Bool                   `tfsdk:"send_events"`
	TrustedCas                          []DecryptionPolicyTrustedCas `tfsdk:"trusted_cas"`
	Rules                               []DecryptionPolicyRules      `tfsdk:"rules"`
}

type DecryptionPolicyTrustedCas struct {
	Id   types.String `tfsdk:"id"`
	Type types.String `tfsdk:"type"`
}

type DecryptionPolicyRules struct {
	Id                                  types.String                                      `tfsdk:"id"`
	Name                                types.String                                      `tfsdk:"name"`
	Enabled                             types.Bool                                        `tfsdk:"enabled"`
	RuleAction                          types.String                                      `tfsdk:"rule_action"`
	ReplacePublicKey                    types.Bool                                        `tfsdk:"replace_public_key"`
	ClientThreat                        types.String                                      `tfsdk:"client_threat"`
	LogEnd                              types.Bool                                        `tfsdk:"log_end"`
	SendEvents                          types.Bool                                        `tfsdk:"send_events"`
	TlsSslv3                            types.Bool                                        `tfsdk:"tls_sslv3"`
	TlsTls10                            types.Bool                                        `tfsdk:"tls_tls10"`
	TlsTls11                            types.Bool                                        `tfsdk:"tls_tls11"`
	TlsTls12                            types.Bool                                        `tfsdk:"tls_tls12"`
	TlsTls13                            types.Bool                                        `tfsdk:"tls_tls13"`
	CertificateStatusValid              types.String                                      `tfsdk:"certificate_status_valid"`
	CertificateStatusServerMismatch     types.String                                      `tfsdk:"certificate_status_server_mismatch"`
	CertificateStatusExpired            types.String                                      `tfsdk:"certificate_status_expired"`
	CertificateStatusInvalidIssuer      types.String                                      `tfsdk:"certificate_status_invalid_issuer"`
	CertificateStatusInvalidCrl         types.String                                      `tfsdk:"certificate_status_invalid_crl"`
	CertificateStatusInvalidSignature   types.String                                      `tfsdk:"certificate_status_invalid_signature"`
	CertificateStatusSelfSigned         types.String                                      `tfsdk:"certificate_status_self_signed"`
	CertificateStatusRevoked            types.String                                      `tfsdk:"certificate_status_revoked"`
	CertificateStatusInvalidCertificate types.String                                      `tfsdk:"certificate_status_invalid_certificate"`
	CertificateStatusNotYetValid        types.String                                      `tfsdk:"certificate_status_not_yet_valid"`
	SourceZones                         []DecryptionPolicyRulesSourceZones                `tfsdk:"source_zones"`
	DestinationZones                    []DecryptionPolicyRulesDestinationZones           `tfsdk:"destination_zones"`
	SourceNetworkObjects                []DecryptionPolicyRulesSourceNetworkObjects       `tfsdk:"source_network_objects"`
	DestinationNetworkObjects           []DecryptionPolicyRulesDestinationNetworkObjects  `tfsdk:"destination_network_objects"`
	SourceNetworkLiterals               []DecryptionPolicyRulesSourceNetworkLiterals      `tfsdk:"source_network_literals"`
	DestinationNetworkLiterals          []DecryptionPolicyRulesDestinationNetworkLiterals `tfsdk:"destination_network_literals"`
	SourcePortObjects                   []DecryptionPolicyRulesSourcePortObjects          `tfsdk:"source_port_objects"`
	DestinationPortObjects              []DecryptionPolicyRulesDestinationPortObjects     `tfsdk:"destination_port_objects"`
	SourcePortLiterals                  []DecryptionPolicyRulesSourcePortLiterals         `tfsdk:"source_port_literals"`
	DestinationPortLiterals             []DecryptionPolicyRulesDestinationPortLiterals    `tfsdk:"destination_port_literals"`
	VlanTagObjects                      []DecryptionPolicyRulesVlanTagObjects             `tfsdk:"vlan_tag_objects"`
	VlanTagLiterals                     []DecryptionPolicyRulesVlanTagLiterals            `tfsdk:"vlan_tag_literals"`
	UrlObjects                          []DecryptionPolicyRulesUrlObjects                 `tfsdk:"url_objects"`
	UrlLiterals                         []DecryptionPolicyRulesUrlLiterals                `tfsdk:"url_literals"`
	UrlCategories                       []DecryptionPolicyRulesUrlCategories              `tfsdk:"url_categories"`
	Applications                        []DecryptionPolicyRulesApplications               `tfsdk:"applications"`
	ApplicationFilters                  []DecryptionPolicyRulesApplicationFilters         `tfsdk:"application_filters"`
	ExternalCertificates                []DecryptionPolicyRulesExternalCertificates       `tfsdk:"external_certificates"`
	InternalCas                         []DecryptionPolicyRulesInternalCas                `tfsdk:"internal_cas"`
	InternalCerts                       []DecryptionPolicyRulesInternalCerts              `tfsdk:"internal_certs"`
	CipherSuiteLists                    []DecryptionPolicyRulesCipherSuiteLists           `tfsdk:"cipher_suite_lists"`
	IssuerDnObjects                     []DecryptionPolicyRulesIssuerDnObjects            `tfsdk:"issuer_dn_objects"`
	SubjectDnObjects                    []DecryptionPolicyRulesSubjectDnObjects           `tfsdk:"subject_dn_objects"`
	IssuerDnLiterals                    []DecryptionPolicyRulesIssuerDnLiterals           `tfsdk:"issuer_dn_literals"`
	SubjectDnLiterals                   []DecryptionPolicyRulesSubjectDnLiterals          `tfsdk:"subject_dn_literals"`
}

type DecryptionPolicyRulesSourceZones struct {
	Id   types.String `tfsdk:"id"`
	Type types.String `tfsdk:"type"`
}
type DecryptionPolicyRulesDestinationZones struct {
	Id   types.String `tfsdk:"id"`
	Type types.String `tfsdk:"type"`
}
type DecryptionPolicyRulesSourceNetworkObjects struct {
	Id   types.String `tfsdk:"id"`
	Type types.String `tfsdk:"type"`
}
type DecryptionPolicyRulesDestinationNetworkObjects struct {
	Id   types.String `tfsdk:"id"`
	Type types.String `tfsdk:"type"`
}
type DecryptionPolicyRulesSourceNetworkLiterals struct {
	Value types.String `tfsdk:"value"`
}
type DecryptionPolicyRulesDestinationNetworkLiterals struct {
	Value types.String `tfsdk:"value"`
}
type DecryptionPolicyRulesSourcePortObjects struct {
	Id   types.String `tfsdk:"id"`
	Type types.String `tfsdk:"type"`
}
type DecryptionPolicyRulesDestinationPortObjects struct {
	Id   types.String `tfsdk:"id"`
	Type types.String `tfsdk:"type"`
}
type DecryptionPolicyRulesSourcePortLiterals struct {
	Protocol types.String `tfsdk:"protocol"`
	Port     types.String `tfsdk:"port"`
}
type DecryptionPolicyRulesDestinationPortLiterals struct {
	Protocol types.String `tfsdk:"protocol"`
	Port     types.String `tfsdk:"port"`
}
type DecryptionPolicyRulesVlanTagObjects struct {
	Id   types.String `tfsdk:"id"`
	Type types.String `tfsdk:"type"`
}
type DecryptionPolicyRulesVlanTagLiterals struct {
	StartTag types.String `tfsdk:"start_tag"`
	EndTag   types.String `tfsdk:"end_tag"`
}
type DecryptionPolicyRulesUrlObjects struct {
	Id   types.String `tfsdk:"id"`
	Type types.String `tfsdk:"type"`
}
type DecryptionPolicyRulesUrlLiterals struct {
	Url types.String `tfsdk:"url"`
}
type DecryptionPolicyRulesUrlCategories struct {
	Id         types.String `tfsdk:"id"`
	Reputation types.String `tfsdk:"reputation"`
}
type DecryptionPolicyRulesApplications struct {
	Id   types.String `tfsdk:"id"`
	Type types.String `tfsdk:"type"`
}
type DecryptionPolicyRulesApplicationFilters struct {
	Id   types.String `tfsdk:"id"`
	Type types.String `tfsdk:"type"`
}
type DecryptionPolicyRulesExternalCertificates struct {
	Id   types.String `tfsdk:"id"`
	Type types.String `tfsdk:"type"`
}
type DecryptionPolicyRulesInternalCas struct {
	Id   types.String `tfsdk:"id"`
	Type types.String `tfsdk:"type"`
}
type DecryptionPolicyRulesInternalCerts struct {
	Id   types.String `tfsdk:"id"`
	Type types.String `tfsdk:"type"`
}
type DecryptionPolicyRulesCipherSuiteLists struct {
	Id   types.String `tfsdk:"id"`
	Type types.String `tfsdk:"type"`
}
type DecryptionPolicyRulesIssuerDnObjects struct {
	Id   types.String `tfsdk:"id"`
	Type types.String `tfsdk:"type"`
}
type DecryptionPolicyRulesSubjectDnObjects struct {
	Id   types.String `tfsdk:"id"`
	Type types.String `tfsdk:"type"`
}
type DecryptionPolicyRulesIssuerDnLiterals struct {
	Value types.String `tfsdk:"value"`
}
type DecryptionPolicyRulesSubjectDnLiterals struct {
	Value types.String `tfsdk:"value"`
}

// End of section. //template:end types

// Section below is generated&owned by "gen/generator.go". //template:begin minimumVersions

// End of section. //template:end minimumVersions

// Section below is generated&owned by "gen/generator.go". //template:begin getPath

func (data DecryptionPolicy) getPath() string {
	return "/api/fmc_config/v1/domain/{DOMAIN_UUID}/policy/decryptionpolicies"
}

// End of section. //template:end getPath

// Section below is generated&owned by "gen/generator.go". //template:begin toBody

func (data DecryptionPolicy) toBody(ctx context.Context, state DecryptionPolicy) string {
	body := ""
	if data.Id.ValueString() != "" {
		body, _ = sjson.Set(body, "id", data.Id.ValueString())
	}
	if !data.Name.IsNull() {
		body, _ = sjson.Set(body, "name", data.Name.ValueString())
	}
	body, _ = sjson.Set(body, "type", "DecryptionPolicy")
	if !data.Description.IsNull() {
		body, _ = sjson.Set(body, "description", data.Description.ValueString())
	}
	if !data.Mode.IsNull() {
		body, _ = sjson.Set(body, "mode", data.Mode.ValueString())
	}
	if !data.DefaultAction.IsNull() {
		body, _ = sjson.Set(body, "defaultAction.policyAction", data.DefaultAction.ValueString())
	}
	if !data.DefaultActionLog.IsNull() {
		body, _ = sjson.Set(body, "defaultAction.eventLogAction", data.DefaultActionLog.ValueString())
	}
	if !data.UndecryptableDecryptionErrors.IsNull() {
		body, _ = sjson.Set(body, "undecryptableActions.decryptionErrors", data.UndecryptableDecryptionErrors.ValueString())
	}
	if !data.UndecryptableSslV2Session.IsNull() {
		body, _ = sjson.Set(body, "undecryptableActions.sslV2Session", data.UndecryptableSslV2Session.ValueString())
	}
	if !data.UndecryptableUnknownCipherSuite.IsNull() {
		body, _ = sjson.Set(body, "undecryptableActions.unknownCipherSuite", data.UndecryptableUnknownCipherSuite.ValueString())
	}
	if !data.UndecryptableCompressedSession.IsNull() {
		body, _ = sjson.Set(body, "undecryptableActions.compressedSession", data.UndecryptableCompressedSession.ValueString())
	}
	if !data.UndecryptableHandshakeErrors.IsNull() {
		body, _ = sjson.Set(body, "undecryptableActions.handshakeErrors", data.UndecryptableHandshakeErrors.ValueString())
	}
	if !data.UndecryptableUnsupportedCipherSuite.IsNull() {
		body, _ = sjson.Set(body, "undecryptableActions.unsupportedCipherSuite", data.UndecryptableUnsupportedCipherSuite.ValueString())
	}
	if !data.UndecryptableSessionNotCached.IsNull() {
		body, _ = sjson.Set(body, "undecryptableActions.sessionNotCached", data.UndecryptableSessionNotCached.ValueString())
	}
	if !data.Tls13Decryption.IsNull() {
		body, _ = sjson.Set(body, "advancedOptions.tls13Decryption", data.Tls13Decryption.ValueBool())
	}
	if !data.QuicDecryption.IsNull() {
		body, _ = sjson.Set(body, "advancedOptions.quicDecryption", data.QuicDecryption.ValueBool())
	}
	if !data.StripHttp3.IsNull() {
		body, _ = sjson.Set(body, "advancedOptions.stripHTTP3", data.StripHttp3.ValueBool())
	}
	if !data.AdaptiveProbe.IsNull() {
		body, _ = sjson.Set(body, "advancedOptions.adaptiveProbe", data.AdaptiveProbe.ValueBool())
	}
	if !data.DisallowUntrustedIssuerResign.IsNull() {
		body, _ = sjson.Set(body, "advancedOptions.disallowUntrustedIssuerResign", data.DisallowUntrustedIssuerResign.ValueBool())
	}
	if !data.BlockExtensions.IsNull() {
		var values []int64
		data.BlockExtensions.ElementsAs(ctx, &values, false)
		body, _ = sjson.Set(body, "advancedOptions.blockExtensions", values)
	}
	if !data.LogEnd.IsNull() {
		body, _ = sjson.Set(body, "logging.logEnd", data.LogEnd.ValueBool())
	}
	if !data.SendEvents.IsNull() {
		body, _ = sjson.Set(body, "logging.sendEvents", data.SendEvents.ValueBool())
	}
	if len(data.TrustedCas) > 0 {
		var trustedCasBody strings.Builder
		trustedCasBody.WriteString("[")
		for _, item := range data.TrustedCas {
			itemBody := ""
			if !item.Id.IsNull() {
				itemBody, _ = sjson.Set(itemBody, "id", item.Id.ValueString())
			}
			if !item.Type.IsNull() {
				itemBody, _ = sjson.Set(itemBody, "type", item.Type.ValueString())
			}
			if itemBody != "" {
				if trustedCasBody.Len() > 1 {
					trustedCasBody.WriteString(",")
				}
				trustedCasBody.WriteString(itemBody)
			}
		}
		trustedCasBody.WriteString("]")
		body, _ = sjson.SetRaw(body, "trustedCAs.objects", trustedCasBody.String())
	}
	if len(data.Rules) > 0 {
		var rulesBody strings.Builder
		rulesBody.WriteString("[")
		for _, item := range data.Rules {
			itemBody := ""
			if !item.Id.IsNull() && !item.Id.IsUnknown() {
				itemBody, _ = sjson.Set(itemBody, "id", item.Id.ValueString())
			}
			itemBody, _ = sjson.Set(itemBody, "type", "DecryptionPolicyRule")
			if !item.Name.IsNull() {
				itemBody, _ = sjson.Set(itemBody, "name", item.Name.ValueString())
			}
			if !item.Enabled.IsNull() {
				itemBody, _ = sjson.Set(itemBody, "enabled", item.Enabled.ValueBool())
			}
			if !item.RuleAction.IsNull() {
				itemBody, _ = sjson.Set(itemBody, "ruleAction", item.RuleAction.ValueString())
			}
			if !item.ReplacePublicKey.IsNull() {
				itemBody, _ = sjson.Set(itemBody, "replacePublicKey", item.ReplacePublicKey.ValueBool())
			}
			if !item.ClientThreat.IsNull() {
				itemBody, _ = sjson.Set(itemBody, "clientThreat", item.ClientThreat.ValueString())
			}
			if !item.LogEnd.IsNull() {
				itemBody, _ = sjson.Set(itemBody, "logging.logEnd", item.LogEnd.ValueBool())
			}
			if !item.SendEvents.IsNull() {
				itemBody, _ = sjson.Set(itemBody, "logging.sendEvents", item.SendEvents.ValueBool())
			}
			if !item.TlsSslv3.IsNull() {
				itemBody, _ = sjson.Set(itemBody, "tlsVersions.sslv3", item.TlsSslv3.ValueBool())
			}
			if !item.TlsTls10.IsNull() {
				itemBody, _ = sjson.Set(itemBody, "tlsVersions.tls10", item.TlsTls10.ValueBool())
			}
			if !item.TlsTls11.IsNull() {
				itemBody, _ = sjson.Set(itemBody, "tlsVersions.tls11", item.TlsTls11.ValueBool())
			}
			if !item.TlsTls12.IsNull() {
				itemBody, _ = sjson.Set(itemBody, "tlsVersions.tls12", item.TlsTls12.ValueBool())
			}
			if !item.TlsTls13.IsNull() {
				itemBody, _ = sjson.Set(itemBody, "tlsVersions.tls13", item.TlsTls13.ValueBool())
			}
			if !item.CertificateStatusValid.IsNull() {
				itemBody, _ = sjson.Set(itemBody, "certificateStatuses.valid", item.CertificateStatusValid.ValueString())
			}
			if !item.CertificateStatusServerMismatch.IsNull() {
				itemBody, _ = sjson.Set(itemBody, "certificateStatuses.serverMismatch", item.CertificateStatusServerMismatch.ValueString())
			}
			if !item.CertificateStatusExpired.IsNull() {
				itemBody, _ = sjson.Set(itemBody, "certificateStatuses.expired", item.CertificateStatusExpired.ValueString())
			}
			if !item.CertificateStatusInvalidIssuer.IsNull() {
				itemBody, _ = sjson.Set(itemBody, "certificateStatuses.invalidIssuer", item.CertificateStatusInvalidIssuer.ValueString())
			}
			if !item.CertificateStatusInvalidCrl.IsNull() {
				itemBody, _ = sjson.Set(itemBody, "certificateStatuses.invalidCrl", item.CertificateStatusInvalidCrl.ValueString())
			}
			if !item.CertificateStatusInvalidSignature.IsNull() {
				itemBody, _ = sjson.Set(itemBody, "certificateStatuses.invalidSignature", item.CertificateStatusInvalidSignature.ValueString())
			}
			if !item.CertificateStatusSelfSigned.IsNull() {
				itemBody, _ = sjson.Set(itemBody, "certificateStatuses.selfSigned", item.CertificateStatusSelfSigned.ValueString())
			}
			if !item.CertificateStatusRevoked.IsNull() {
				itemBody, _ = sjson.Set(itemBody, "certificateStatuses.revoked", item.CertificateStatusRevoked.ValueString())
			}
			if !item.CertificateStatusInvalidCertificate.IsNull() {
				itemBody, _ = sjson.Set(itemBody, "certificateStatuses.invalidCertificate", item.CertificateStatusInvalidCertificate.ValueString())
			}
			if !item.CertificateStatusNotYetValid.IsNull() {
				itemBody, _ = sjson.Set(itemBody, "certificateStatuses.notYetValid", item.CertificateStatusNotYetValid.ValueString())
			}
			if len(item.SourceZones) > 0 {
				var sourceZonesChildBody strings.Builder
				sourceZonesChildBody.WriteString("[")
				for _, childItem := range item.SourceZones {
					itemChildBody := ""
					if !childItem.Id.IsNull() {
						itemChildBody, _ = sjson.Set(itemChildBody, "id", childItem.Id.ValueString())
					}
					if !childItem.Type.IsNull() {
						itemChildBody, _ = sjson.Set(itemChildBody, "type", childItem.Type.ValueString())
					}
					if itemChildBody != "" {
						if sourceZonesChildBody.Len() > 1 {
							sourceZonesChildBody.WriteString(",")
						}
						sourceZonesChildBody.WriteString(itemChildBody)
					}
				}
				sourceZonesChildBody.WriteString("]")
				itemBody, _ = sjson.SetRaw(itemBody, "sourceZones.objects", sourceZonesChildBody.String())
			}
			if len(item.DestinationZones) > 0 {
				var destinationZonesChildBody strings.Builder
				destinationZonesChildBody.WriteString("[")
				for _, childItem := range item.DestinationZones {
					itemChildBody := ""
					if !childItem.Id.IsNull() {
						itemChildBody, _ = sjson.Set(itemChildBody, "id", childItem.Id.ValueString())
					}
					if !childItem.Type.IsNull() {
						itemChildBody, _ = sjson.Set(itemChildBody, "type", childItem.Type.ValueString())
					}
					if itemChildBody != "" {
						if destinationZonesChildBody.Len() > 1 {
							destinationZonesChildBody.WriteString(",")
						}
						destinationZonesChildBody.WriteString(itemChildBody)
					}
				}
				destinationZonesChildBody.WriteString("]")
				itemBody, _ = sjson.SetRaw(itemBody, "destinationZones.objects", destinationZonesChildBody.String())
			}
			if len(item.SourceNetworkObjects) > 0 {
				var sourceNetworkObjectsChildBody strings.Builder
				sourceNetworkObjectsChildBody.WriteString("[")
				for _, childItem := range item.SourceNetworkObjects {
					itemChildBody := ""
					if !childItem.Id.IsNull() {
						itemChildBody, _ = sjson.Set(itemChildBody, "id", childItem.Id.ValueString())
					}
					if !childItem.Type.IsNull() {
						itemChildBody, _ = sjson.Set(itemChildBody, "type", childItem.Type.ValueString())
					}
					if itemChildBody != "" {
						if sourceNetworkObjectsChildBody.Len() > 1 {
							sourceNetworkObjectsChildBody.WriteString(",")
						}
						sourceNetworkObjectsChildBody.WriteString(itemChildBody)
					}
				}
				sourceNetworkObjectsChildBody.WriteString("]")
				itemBody, _ = sjson.SetRaw(itemBody, "sourceNetworks.objects", sourceNetworkObjectsChildBody.String())
			}
			if len(item.DestinationNetworkObjects) > 0 {
				var destinationNetworkObjectsChildBody strings.Builder
				destinationNetworkObjectsChildBody.WriteString("[")
				for _, childItem := range item.DestinationNetworkObjects {
					itemChildBody := ""
					if !childItem.Id.IsNull() {
						itemChildBody, _ = sjson.Set(itemChildBody, "id", childItem.Id.ValueString())
					}
					if !childItem.Type.IsNull() {
						itemChildBody, _ = sjson.Set(itemChildBody, "type", childItem.Type.ValueString())
					}
					if itemChildBody != "" {
						if destinationNetworkObjectsChildBody.Len() > 1 {
							destinationNetworkObjectsChildBody.WriteString(",")
						}
						destinationNetworkObjectsChildBody.WriteString(itemChildBody)
					}
				}
				destinationNetworkObjectsChildBody.WriteString("]")
				itemBody, _ = sjson.SetRaw(itemBody, "destinationNetworks.objects", destinationNetworkObjectsChildBody.String())
			}
			if len(item.SourceNetworkLiterals) > 0 {
				var sourceNetworkLiteralsChildBody strings.Builder
				sourceNetworkLiteralsChildBody.WriteString("[")
				for _, childItem := range item.SourceNetworkLiterals {
					itemChildBody := ""
					itemChildBody, _ = sjson.Set(itemChildBody, "type", "AnyNonEmptyString")
					if !childItem.Value.IsNull() {
						itemChildBody, _ = sjson.Set(itemChildBody, "value", childItem.Value.ValueString())
					}
					if itemChildBody != "" {
						if sourceNetworkLiteralsChildBody.Len() > 1 {
							sourceNetworkLiteralsChildBody.WriteString(",")
						}
						sourceNetworkLiteralsChildBody.WriteString(itemChildBody)
					}
				}
				sourceNetworkLiteralsChildBody.WriteString("]")
				itemBody, _ = sjson.SetRaw(itemBody, "sourceNetworks.literals", sourceNetworkLiteralsChildBody.String())
			}
			if len(item.DestinationNetworkLiterals) > 0 {
				var destinationNetworkLiteralsChildBody strings.Builder
				destinationNetworkLiteralsChildBody.WriteString("[")
				for _, childItem := range item.DestinationNetworkLiterals {
					itemChildBody := ""
					itemChildBody, _ = sjson.Set(itemChildBody, "type", "AnyNonEmptyString")
					if !childItem.Value.IsNull() {
						itemChildBody, _ = sjson.Set(itemChildBody, "value", childItem.Value.ValueString())
					}
					if itemChildBody != "" {
						if destinationNetworkLiteralsChildBody.Len() > 1 {
							destinationNetworkLiteralsChildBody.WriteString(",")
						}
						destinationNetworkLiteralsChildBody.WriteString(itemChildBody)
					}
				}
				destinationNetworkLiteralsChildBody.WriteString("]")
				itemBody, _ = sjson.SetRaw(itemBody, "destinationNetworks.literals", destinationNetworkLiteralsChildBody.String())
			}
			if len(item.SourcePortObjects) > 0 {
				var sourcePortObjectsChildBody strings.Builder
				sourcePortObjectsChildBody.WriteString("[")
				for _, childItem := range item.SourcePortObjects {
					itemChildBody := ""
					if !childItem.Id.IsNull() {
						itemChildBody, _ = sjson.Set(itemChildBody, "id", childItem.Id.ValueString())
					}
					if !childItem.Type.IsNull() {
						itemChildBody, _ = sjson.Set(itemChildBody, "type", childItem.Type.ValueString())
					}
					if itemChildBody != "" {
						if sourcePortObjectsChildBody.Len() > 1 {
							sourcePortObjectsChildBody.WriteString(",")
						}
						sourcePortObjectsChildBody.WriteString(itemChildBody)
					}
				}
				sourcePortObjectsChildBody.WriteString("]")
				itemBody, _ = sjson.SetRaw(itemBody, "sourcePorts.objects", sourcePortObjectsChildBody.String())
			}
			if len(item.DestinationPortObjects) > 0 {
				var destinationPortObjectsChildBody strings.Builder
				destinationPortObjectsChildBody.WriteString("[")
				for _, childItem := range item.DestinationPortObjects {
					itemChildBody := ""
					if !childItem.Id.IsNull() {
						itemChildBody, _ = sjson.Set(itemChildBody, "id", childItem.Id.ValueString())
					}
					if !childItem.Type.IsNull() {
						itemChildBody, _ = sjson.Set(itemChildBody, "type", childItem.Type.ValueString())
					}
					if itemChildBody != "" {
						if destinationPortObjectsChildBody.Len() > 1 {
							destinationPortObjectsChildBody.WriteString(",")
						}
						destinationPortObjectsChildBody.WriteString(itemChildBody)
					}
				}
				destinationPortObjectsChildBody.WriteString("]")
				itemBody, _ = sjson.SetRaw(itemBody, "destinationPorts.objects", destinationPortObjectsChildBody.String())
			}
			if len(item.SourcePortLiterals) > 0 {
				var sourcePortLiteralsChildBody strings.Builder
				sourcePortLiteralsChildBody.WriteString("[")
				for _, childItem := range item.SourcePortLiterals {
					itemChildBody := ""
					itemChildBody, _ = sjson.Set(itemChildBody, "type", "PortLiteral")
					if !childItem.Protocol.IsNull() {
						itemChildBody, _ = sjson.Set(itemChildBody, "protocol", childItem.Protocol.ValueString())
					}
					if !childItem.Port.IsNull() {
						itemChildBody, _ = sjson.Set(itemChildBody, "port", childItem.Port.ValueString())
					}
					if itemChildBody != "" {
						if sourcePortLiteralsChildBody.Len() > 1 {
							sourcePortLiteralsChildBody.WriteString(",")
						}
						sourcePortLiteralsChildBody.WriteString(itemChildBody)
					}
				}
				sourcePortLiteralsChildBody.WriteString("]")
				itemBody, _ = sjson.SetRaw(itemBody, "sourcePorts.literals", sourcePortLiteralsChildBody.String())
			}
			if len(item.DestinationPortLiterals) > 0 {
				var destinationPortLiteralsChildBody strings.Builder
				destinationPortLiteralsChildBody.WriteString("[")
				for _, childItem := range item.DestinationPortLiterals {
					itemChildBody := ""
					itemChildBody, _ = sjson.Set(itemChildBody, "type", "PortLiteral")
					if !childItem.Protocol.IsNull() {
						itemChildBody, _ = sjson.Set(itemChildBody, "protocol", childItem.Protocol.ValueString())
					}
					if !childItem.Port.IsNull() {
						itemChildBody, _ = sjson.Set(itemChildBody, "port", childItem.Port.ValueString())
					}
					if itemChildBody != "" {
						if destinationPortLiteralsChildBody.Len() > 1 {
							destinationPortLiteralsChildBody.WriteString(",")
						}
						destinationPortLiteralsChildBody.WriteString(itemChildBody)
					}
				}
				destinationPortLiteralsChildBody.WriteString("]")
				itemBody, _ = sjson.SetRaw(itemBody, "destinationPorts.literals", destinationPortLiteralsChildBody.String())
			}
			if len(item.VlanTagObjects) > 0 {
				var vlanTagObjectsChildBody strings.Builder
				vlanTagObjectsChildBody.WriteString("[")
				for _, childItem := range item.VlanTagObjects {
					itemChildBody := ""
					if !childItem.Id.IsNull() {
						itemChildBody, _ = sjson.Set(itemChildBody, "id", childItem.Id.ValueString())
					}
					if !childItem.Type.IsNull() {
						itemChildBody, _ = sjson.Set(itemChildBody, "type", childItem.Type.ValueString())
					}
					if itemChildBody != "" {
						if vlanTagObjectsChildBody.Len() > 1 {
							vlanTagObjectsChildBody.WriteString(",")
						}
						vlanTagObjectsChildBody.WriteString(itemChildBody)
					}
				}
				vlanTagObjectsChildBody.WriteString("]")
				itemBody, _ = sjson.SetRaw(itemBody, "vlanTags.objects", vlanTagObjectsChildBody.String())
			}
			if len(item.VlanTagLiterals) > 0 {
				var vlanTagLiteralsChildBody strings.Builder
				vlanTagLiteralsChildBody.WriteString("[")
				for _, childItem := range item.VlanTagLiterals {
					itemChildBody := ""
					itemChildBody, _ = sjson.Set(itemChildBody, "type", "VlanTagLiteral")
					if !childItem.StartTag.IsNull() {
						itemChildBody, _ = sjson.Set(itemChildBody, "startTag", childItem.StartTag.ValueString())
					}
					if !childItem.EndTag.IsNull() {
						itemChildBody, _ = sjson.Set(itemChildBody, "endTag", childItem.EndTag.ValueString())
					}
					if itemChildBody != "" {
						if vlanTagLiteralsChildBody.Len() > 1 {
							vlanTagLiteralsChildBody.WriteString(",")
						}
						vlanTagLiteralsChildBody.WriteString(itemChildBody)
					}
				}
				vlanTagLiteralsChildBody.WriteString("]")
				itemBody, _ = sjson.SetRaw(itemBody, "vlanTags.literals", vlanTagLiteralsChildBody.String())
			}
			if len(item.UrlObjects) > 0 {
				var urlObjectsChildBody strings.Builder
				urlObjectsChildBody.WriteString("[")
				for _, childItem := range item.UrlObjects {
					itemChildBody := ""
					if !childItem.Id.IsNull() {
						itemChildBody, _ = sjson.Set(itemChildBody, "id", childItem.Id.ValueString())
					}
					if !childItem.Type.IsNull() {
						itemChildBody, _ = sjson.Set(itemChildBody, "type", childItem.Type.ValueString())
					}
					if itemChildBody != "" {
						if urlObjectsChildBody.Len() > 1 {
							urlObjectsChildBody.WriteString(",")
						}
						urlObjectsChildBody.WriteString(itemChildBody)
					}
				}
				urlObjectsChildBody.WriteString("]")
				itemBody, _ = sjson.SetRaw(itemBody, "urls.objects", urlObjectsChildBody.String())
			}
			if len(item.UrlLiterals) > 0 {
				var urlLiteralsChildBody strings.Builder
				urlLiteralsChildBody.WriteString("[")
				for _, childItem := range item.UrlLiterals {
					itemChildBody := ""
					if !childItem.Url.IsNull() {
						itemChildBody, _ = sjson.Set(itemChildBody, "url", childItem.Url.ValueString())
					}
					if itemChildBody != "" {
						if urlLiteralsChildBody.Len() > 1 {
							urlLiteralsChildBody.WriteString(",")
						}
						urlLiteralsChildBody.WriteString(itemChildBody)
					}
				}
				urlLiteralsChildBody.WriteString("]")
				itemBody, _ = sjson.SetRaw(itemBody, "urls.literals", urlLiteralsChildBody.String())
			}
			if len(item.UrlCategories) > 0 {
				var urlCategoriesChildBody strings.Builder
				urlCategoriesChildBody.WriteString("[")
				for _, childItem := range item.UrlCategories {
					itemChildBody := ""
					if !childItem.Id.IsNull() {
						itemChildBody, _ = sjson.Set(itemChildBody, "category.id", childItem.Id.ValueString())
					}
					itemChildBody, _ = sjson.Set(itemChildBody, "category.type", "URLCategory")
					if !childItem.Reputation.IsNull() {
						itemChildBody, _ = sjson.Set(itemChildBody, "reputation", childItem.Reputation.ValueString())
					}
					if itemChildBody != "" {
						if urlCategoriesChildBody.Len() > 1 {
							urlCategoriesChildBody.WriteString(",")
						}
						urlCategoriesChildBody.WriteString(itemChildBody)
					}
				}
				urlCategoriesChildBody.WriteString("]")
				itemBody, _ = sjson.SetRaw(itemBody, "urls.urlCategoriesWithReputation", urlCategoriesChildBody.String())
			}
			if len(item.Applications) > 0 {
				var applicationsChildBody strings.Builder
				applicationsChildBody.WriteString("[")
				for _, childItem := range item.Applications {
					itemChildBody := ""
					if !childItem.Id.IsNull() {
						itemChildBody, _ = sjson.Set(itemChildBody, "id", childItem.Id.ValueString())
					}
					if !childItem.Type.IsNull() {
						itemChildBody, _ = sjson.Set(itemChildBody, "type", childItem.Type.ValueString())
					}
					if itemChildBody != "" {
						if applicationsChildBody.Len() > 1 {
							applicationsChildBody.WriteString(",")
						}
						applicationsChildBody.WriteString(itemChildBody)
					}
				}
				applicationsChildBody.WriteString("]")
				itemBody, _ = sjson.SetRaw(itemBody, "applications.applications", applicationsChildBody.String())
			}
			if len(item.ApplicationFilters) > 0 {
				var applicationFiltersChildBody strings.Builder
				applicationFiltersChildBody.WriteString("[")
				for _, childItem := range item.ApplicationFilters {
					itemChildBody := ""
					if !childItem.Id.IsNull() {
						itemChildBody, _ = sjson.Set(itemChildBody, "id", childItem.Id.ValueString())
					}
					if !childItem.Type.IsNull() {
						itemChildBody, _ = sjson.Set(itemChildBody, "type", childItem.Type.ValueString())
					}
					if itemChildBody != "" {
						if applicationFiltersChildBody.Len() > 1 {
							applicationFiltersChildBody.WriteString(",")
						}
						applicationFiltersChildBody.WriteString(itemChildBody)
					}
				}
				applicationFiltersChildBody.WriteString("]")
				itemBody, _ = sjson.SetRaw(itemBody, "applications.applicationFilters", applicationFiltersChildBody.String())
			}
			if len(item.ExternalCertificates) > 0 {
				var externalCertificatesChildBody strings.Builder
				externalCertificatesChildBody.WriteString("[")
				for _, childItem := range item.ExternalCertificates {
					itemChildBody := ""
					if !childItem.Id.IsNull() {
						itemChildBody, _ = sjson.Set(itemChildBody, "id", childItem.Id.ValueString())
					}
					if !childItem.Type.IsNull() {
						itemChildBody, _ = sjson.Set(itemChildBody, "type", childItem.Type.ValueString())
					}
					if itemChildBody != "" {
						if externalCertificatesChildBody.Len() > 1 {
							externalCertificatesChildBody.WriteString(",")
						}
						externalCertificatesChildBody.WriteString(itemChildBody)
					}
				}
				externalCertificatesChildBody.WriteString("]")
				itemBody, _ = sjson.SetRaw(itemBody, "externalCertificates.objects", externalCertificatesChildBody.String())
			}
			if len(item.InternalCas) > 0 {
				var internalCasChildBody strings.Builder
				internalCasChildBody.WriteString("[")
				for _, childItem := range item.InternalCas {
					itemChildBody := ""
					if !childItem.Id.IsNull() {
						itemChildBody, _ = sjson.Set(itemChildBody, "id", childItem.Id.ValueString())
					}
					if !childItem.Type.IsNull() {
						itemChildBody, _ = sjson.Set(itemChildBody, "type", childItem.Type.ValueString())
					}
					if itemChildBody != "" {
						if internalCasChildBody.Len() > 1 {
							internalCasChildBody.WriteString(",")
						}
						internalCasChildBody.WriteString(itemChildBody)
					}
				}
				internalCasChildBody.WriteString("]")
				itemBody, _ = sjson.SetRaw(itemBody, "decryptionCerts.objects", internalCasChildBody.String())
			}
			if len(item.InternalCerts) > 0 {
				var internalCertsChildBody strings.Builder
				internalCertsChildBody.WriteString("[")
				for _, childItem := range item.InternalCerts {
					itemChildBody := ""
					if !childItem.Id.IsNull() {
						itemChildBody, _ = sjson.Set(itemChildBody, "id", childItem.Id.ValueString())
					}
					if !childItem.Type.IsNull() {
						itemChildBody, _ = sjson.Set(itemChildBody, "type", childItem.Type.ValueString())
					}
					if itemChildBody != "" {
						if internalCertsChildBody.Len() > 1 {
							internalCertsChildBody.WriteString(",")
						}
						internalCertsChildBody.WriteString(itemChildBody)
					}
				}
				internalCertsChildBody.WriteString("]")
				itemBody, _ = sjson.SetRaw(itemBody, "internalCerts.objects", internalCertsChildBody.String())
			}
			if len(item.CipherSuiteLists) > 0 {
				var cipherSuiteListsChildBody strings.Builder
				cipherSuiteListsChildBody.WriteString("[")
				for _, childItem := range item.CipherSuiteLists {
					itemChildBody := ""
					if !childItem.Id.IsNull() {
						itemChildBody, _ = sjson.Set(itemChildBody, "id", childItem.Id.ValueString())
					}
					if !childItem.Type.IsNull() {
						itemChildBody, _ = sjson.Set(itemChildBody, "type", childItem.Type.ValueString())
					}
					if itemChildBody != "" {
						if cipherSuiteListsChildBody.Len() > 1 {
							cipherSuiteListsChildBody.WriteString(",")
						}
						cipherSuiteListsChildBody.WriteString(itemChildBody)
					}
				}
				cipherSuiteListsChildBody.WriteString("]")
				itemBody, _ = sjson.SetRaw(itemBody, "cipherSuiteLists.objects", cipherSuiteListsChildBody.String())
			}
			if len(item.IssuerDnObjects) > 0 {
				var issuerDnObjectsChildBody strings.Builder
				issuerDnObjectsChildBody.WriteString("[")
				for _, childItem := range item.IssuerDnObjects {
					itemChildBody := ""
					if !childItem.Id.IsNull() {
						itemChildBody, _ = sjson.Set(itemChildBody, "id", childItem.Id.ValueString())
					}
					if !childItem.Type.IsNull() {
						itemChildBody, _ = sjson.Set(itemChildBody, "type", childItem.Type.ValueString())
					}
					if itemChildBody != "" {
						if issuerDnObjectsChildBody.Len() > 1 {
							issuerDnObjectsChildBody.WriteString(",")
						}
						issuerDnObjectsChildBody.WriteString(itemChildBody)
					}
				}
				issuerDnObjectsChildBody.WriteString("]")
				itemBody, _ = sjson.SetRaw(itemBody, "issuerDNs.objects", issuerDnObjectsChildBody.String())
			}
			if len(item.SubjectDnObjects) > 0 {
				var subjectDnObjectsChildBody strings.Builder
				subjectDnObjectsChildBody.WriteString("[")
				for _, childItem := range item.SubjectDnObjects {
					itemChildBody := ""
					if !childItem.Id.IsNull() {
						itemChildBody, _ = sjson.Set(itemChildBody, "id", childItem.Id.ValueString())
					}
					if !childItem.Type.IsNull() {
						itemChildBody, _ = sjson.Set(itemChildBody, "type", childItem.Type.ValueString())
					}
					if itemChildBody != "" {
						if subjectDnObjectsChildBody.Len() > 1 {
							subjectDnObjectsChildBody.WriteString(",")
						}
						subjectDnObjectsChildBody.WriteString(itemChildBody)
					}
				}
				subjectDnObjectsChildBody.WriteString("]")
				itemBody, _ = sjson.SetRaw(itemBody, "subjectDNs.objects", subjectDnObjectsChildBody.String())
			}
			if len(item.IssuerDnLiterals) > 0 {
				var issuerDnLiteralsChildBody strings.Builder
				issuerDnLiteralsChildBody.WriteString("[")
				for _, childItem := range item.IssuerDnLiterals {
					itemChildBody := ""
					itemChildBody, _ = sjson.Set(itemChildBody, "type", "DistinguishedNameLiteral")
					if !childItem.Value.IsNull() {
						itemChildBody, _ = sjson.Set(itemChildBody, "value", childItem.Value.ValueString())
					}
					if itemChildBody != "" {
						if issuerDnLiteralsChildBody.Len() > 1 {
							issuerDnLiteralsChildBody.WriteString(",")
						}
						issuerDnLiteralsChildBody.WriteString(itemChildBody)
					}
				}
				issuerDnLiteralsChildBody.WriteString("]")
				itemBody, _ = sjson.SetRaw(itemBody, "issuerDNs.literals", issuerDnLiteralsChildBody.String())
			}
			if len(item.SubjectDnLiterals) > 0 {
				var subjectDnLiteralsChildBody strings.Builder
				subjectDnLiteralsChildBody.WriteString("[")
				for _, childItem := range item.SubjectDnLiterals {
					itemChildBody := ""
					itemChildBody, _ = sjson.Set(itemChildBody, "type", "DistinguishedNameLiteral")
					if !childItem.Value.IsNull() {
						itemChildBody, _ = sjson.Set(itemChildBody, "value", childItem.Value.ValueString())
					}
					if itemChildBody != "" {
						if subjectDnLiteralsChildBody.Len() > 1 {
							subjectDnLiteralsChildBody.WriteString(",")
						}
						subjectDnLiteralsChildBody.WriteString(itemChildBody)
					}
				}
				subjectDnLiteralsChildBody.WriteString("]")
				itemBody, _ = sjson.SetRaw(itemBody, "subjectDNs.literals", subjectDnLiteralsChildBody.String())
			}
			if itemBody != "" {
				if rulesBody.Len() > 1 {
					rulesBody.WriteString(",")
				}
				rulesBody.WriteString(itemBody)
			}
		}
		rulesBody.WriteString("]")
		body, _ = sjson.SetRaw(body, "dummy_rules", rulesBody.String())
	}
	return body
}

// End of section. //template:end toBody

// Section below is generated&owned by "gen/generator.go". //template:begin fromBody

func (data *DecryptionPolicy) fromBody(ctx context.Context, res gjson.Result) {
	if value := res.Get("name"); value.Exists() {
		data.Name = types.StringValue(value.String())
	} else {
		data.Name = types.StringNull()
	}
	if value := res.Get("type"); value.Exists() {
		data.Type = types.StringValue(value.String())
	} else {
		data.Type = types.StringNull()
	}
	if value := res.Get("description"); value.Exists() {
		data.Description = types.StringValue(value.String())
	} else {
		data.Description = types.StringNull()
	}
	if value := res.Get("mode"); value.Exists() {
		data.Mode = types.StringValue(value.String())
	} else {
		data.Mode = types.StringValue("EXPERT")
	}
	if value := res.Get("defaultAction.policyAction"); value.Exists() {
		data.DefaultAction = types.StringValue(value.String())
	} else {
		data.DefaultAction = types.StringNull()
	}
	if value := res.Get("defaultAction.eventLogAction"); value.Exists() {
		data.DefaultActionLog = types.StringValue(value.String())
	} else {
		data.DefaultActionLog = types.StringNull()
	}
	if value := res.Get("undecryptableActions.decryptionErrors"); value.Exists() {
		data.UndecryptableDecryptionErrors = types.StringValue(value.String())
	} else {
		data.UndecryptableDecryptionErrors = types.StringNull()
	}
	if value := res.Get("undecryptableActions.sslV2Session"); value.Exists() {
		data.UndecryptableSslV2Session = types.StringValue(value.String())
	} else {
		data.UndecryptableSslV2Session = types.StringNull()
	}
	if value := res.Get("undecryptableActions.unknownCipherSuite"); value.Exists() {
		data.UndecryptableUnknownCipherSuite = types.StringValue(value.String())
	} else {
		data.UndecryptableUnknownCipherSuite = types.StringNull()
	}
	if value := res.Get("undecryptableActions.compressedSession"); value.Exists() {
		data.UndecryptableCompressedSession = types.StringValue(value.String())
	} else {
		data.UndecryptableCompressedSession = types.StringNull()
	}
	if value := res.Get("undecryptableActions.handshakeErrors"); value.Exists() {
		data.UndecryptableHandshakeErrors = types.StringValue(value.String())
	} else {
		data.UndecryptableHandshakeErrors = types.StringNull()
	}
	if value := res.Get("undecryptableActions.unsupportedCipherSuite"); value.Exists() {
		data.UndecryptableUnsupportedCipherSuite = types.StringValue(value.String())
	} else {
		data.UndecryptableUnsupportedCipherSuite = types.StringNull()
	}
	if value := res.Get("undecryptableActions.sessionNotCached"); value.Exists() {
		data.UndecryptableSessionNotCached = types.StringValue(value.String())
	} else {
		data.UndecryptableSessionNotCached = types.StringNull()
	}
	if value := res.Get("advancedOptions.tls13Decryption"); value.Exists() {
		data.Tls13Decryption = types.BoolValue(value.Bool())
	} else {
		data.Tls13Decryption = types.BoolNull()
	}
	if value := res.Get("advancedOptions.quicDecryption"); value.Exists() {
		data.QuicDecryption = types.BoolValue(value.Bool())
	} else {
		data.QuicDecryption = types.BoolNull()
	}
	if value := res.Get("advancedOptions.stripHTTP3"); value.Exists() {
		data.StripHttp3 = types.BoolValue(value.Bool())
	} else {
		data.StripHttp3 = types.BoolNull()
	}
	if value := res.Get("advancedOptions.adaptiveProbe"); value.Exists() {
		data.AdaptiveProbe = types.BoolValue(value.Bool())
	} else {
		data.AdaptiveProbe = types.BoolNull()
	}
	if value := res.Get("advancedOptions.disallowUntrustedIssuerResign"); value.Exists() {
		data.DisallowUntrustedIssuerResign = types.BoolValue(value.Bool())
	} else {
		data.DisallowUntrustedIssuerResign = types.BoolNull()
	}
	if value := res.Get("advancedOptions.blockExtensions"); value.Exists() {
		data.BlockExtensions = helpers.GetInt64Set(value.Array())
	} else {
		data.BlockExtensions = types.SetNull(types.Int64Type)
	}
	if value := res.Get("logging.logEnd"); value.Exists() {
		data.LogEnd = types.BoolValue(value.Bool())
	} else {
		data.LogEnd = types.BoolNull()
	}
	if value := res.Get("logging.sendEvents"); value.Exists() {
		data.SendEvents = types.BoolValue(value.Bool())
	} else {
		data.SendEvents = types.BoolNull()
	}
	if value := res.Get("trustedCAs.objects"); value.Exists() {
		data.TrustedCas = make([]DecryptionPolicyTrustedCas, 0, int(value.Get("#").Int()))
		value.ForEach(func(k, res gjson.Result) bool {
			parent := &data
			data := DecryptionPolicyTrustedCas{}
			if value := res.Get("id"); value.Exists() {
				data.Id = types.StringValue(value.String())
			} else {
				data.Id = types.StringNull()
			}
			if value := res.Get("type"); value.Exists() {
				data.Type = types.StringValue(value.String())
			} else {
				data.Type = types.StringNull()
			}
			(*parent).TrustedCas = append((*parent).TrustedCas, data)
			return true
		})
	}
	if value := res.Get("dummy_rules"); value.Exists() {
		data.Rules = make([]DecryptionPolicyRules, 0, int(value.Get("#").Int()))
		value.ForEach(func(k, res gjson.Result) bool {
			parent := &data
			data := DecryptionPolicyRules{}
			if value := res.Get("id"); value.Exists() {
				data.Id = types.StringValue(value.String())
			} else {
				data.Id = types.StringNull()
			}
			if value := res.Get("name"); value.Exists() {
				data.Name = types.StringValue(value.String())
			} else {
				data.Name = types.StringNull()
			}
			if value := res.Get("enabled"); value.Exists() {
				data.Enabled = types.BoolValue(value.Bool())
			} else {
				data.Enabled = types.BoolValue(true)
			}
			if value := res.Get("ruleAction"); value.Exists() {
				data.RuleAction = types.StringValue(value.String())
			} else {
				data.RuleAction = types.StringNull()
			}
			if value := res.Get("replacePublicKey"); value.Exists() {
				data.ReplacePublicKey = types.BoolValue(value.Bool())
			} else {
				data.ReplacePublicKey = types.BoolValue(false)
			}
			if value := res.Get("clientThreat"); value.Exists() {
				data.ClientThreat = types.StringValue(value.String())
			} else {
				data.ClientThreat = types.StringNull()
			}
			if value := res.Get("logging.logEnd"); value.Exists() {
				data.LogEnd = types.BoolValue(value.Bool())
			} else {
				data.LogEnd = types.BoolValue(false)
			}
			if value := res.Get("logging.sendEvents"); value.Exists() {
				data.SendEvents = types.BoolValue(value.Bool())
			} else {
				data.SendEvents = types.BoolValue(false)
			}
			if value := res.Get("tlsVersions.sslv3"); value.Exists() {
				data.TlsSslv3 = types.BoolValue(value.Bool())
			} else {
				data.TlsSslv3 = types.BoolNull()
			}
			if value := res.Get("tlsVersions.tls10"); value.Exists() {
				data.TlsTls10 = types.BoolValue(value.Bool())
			} else {
				data.TlsTls10 = types.BoolNull()
			}
			if value := res.Get("tlsVersions.tls11"); value.Exists() {
				data.TlsTls11 = types.BoolValue(value.Bool())
			} else {
				data.TlsTls11 = types.BoolNull()
			}
			if value := res.Get("tlsVersions.tls12"); value.Exists() {
				data.TlsTls12 = types.BoolValue(value.Bool())
			} else {
				data.TlsTls12 = types.BoolNull()
			}
			if value := res.Get("tlsVersions.tls13"); value.Exists() {
				data.TlsTls13 = types.BoolValue(value.Bool())
			} else {
				data.TlsTls13 = types.BoolNull()
			}
			if value := res.Get("certificateStatuses.valid"); value.Exists() {
				data.CertificateStatusValid = types.StringValue(value.String())
			} else {
				data.CertificateStatusValid = types.StringNull()
			}
			if value := res.Get("certificateStatuses.serverMismatch"); value.Exists() {
				data.CertificateStatusServerMismatch = types.StringValue(value.String())
			} else {
				data.CertificateStatusServerMismatch = types.StringNull()
			}
			if value := res.Get("certificateStatuses.expired"); value.Exists() {
				data.CertificateStatusExpired = types.StringValue(value.String())
			} else {
				data.CertificateStatusExpired = types.StringNull()
			}
			if value := res.Get("certificateStatuses.invalidIssuer"); value.Exists() {
				data.CertificateStatusInvalidIssuer = types.StringValue(value.String())
			} else {
				data.CertificateStatusInvalidIssuer = types.StringNull()
			}
			if value := res.Get("certificateStatuses.invalidCrl"); value.Exists() {
				data.CertificateStatusInvalidCrl = types.StringValue(value.String())
			} else {
				data.CertificateStatusInvalidCrl = types.StringNull()
			}
			if value := res.Get("certificateStatuses.invalidSignature"); value.Exists() {
				data.CertificateStatusInvalidSignature = types.StringValue(value.String())
			} else {
				data.CertificateStatusInvalidSignature = types.StringNull()
			}
			if value := res.Get("certificateStatuses.selfSigned"); value.Exists() {
				data.CertificateStatusSelfSigned = types.StringValue(value.String())
			} else {
				data.CertificateStatusSelfSigned = types.StringNull()
			}
			if value := res.Get("certificateStatuses.revoked"); value.Exists() {
				data.CertificateStatusRevoked = types.StringValue(value.String())
			} else {
				data.CertificateStatusRevoked = types.StringNull()
			}
			if value := res.Get("certificateStatuses.invalidCertificate"); value.Exists() {
				data.CertificateStatusInvalidCertificate = types.StringValue(value.String())
			} else {
				data.CertificateStatusInvalidCertificate = types.StringNull()
			}
			if value := res.Get("certificateStatuses.notYetValid"); value.Exists() {
				data.CertificateStatusNotYetValid = types.StringValue(value.String())
			} else {
				data.CertificateStatusNotYetValid = types.StringNull()
			}
			if value := res.Get("sourceZones.objects"); value.Exists() {
				data.SourceZones = make([]DecryptionPolicyRulesSourceZones, 0, int(value.Get("#").Int()))
				value.ForEach(func(k, res gjson.Result) bool {
					parent := &data
					data := DecryptionPolicyRulesSourceZones{}
					if value := res.Get("id"); value.Exists() {
						data.Id = types.StringValue(value.String())
					} else {
						data.Id = types.StringNull()
					}
					if value := res.Get("type"); value.Exists() {
						data.Type = types.StringValue(value.String())
					} else {
						data.Type = types.StringNull()
					}
					(*parent).SourceZones = append((*parent).SourceZones, data)
					return true
				})
			}
			if value := res.Get("destinationZones.objects"); value.Exists() {
				data.DestinationZones = make([]DecryptionPolicyRulesDestinationZones, 0, int(value.Get("#").Int()))
				value.ForEach(func(k, res gjson.Result) bool {
					parent := &data
					data := DecryptionPolicyRulesDestinationZones{}
					if value := res.Get("id"); value.Exists() {
						data.Id = types.StringValue(value.String())
					} else {
						data.Id = types.StringNull()
					}
					if value := res.Get("type"); value.Exists() {
						data.Type = types.StringValue(value.String())
					} else {
						data.Type = types.StringNull()
					}
					(*parent).DestinationZones = append((*parent).DestinationZones, data)
					return true
				})
			}
			if value := res.Get("sourceNetworks.objects"); value.Exists() {
				data.SourceNetworkObjects = make([]DecryptionPolicyRulesSourceNetworkObjects, 0, int(value.Get("#").Int()))
				value.ForEach(func(k, res gjson.Result) bool {
					parent := &data
					data := DecryptionPolicyRulesSourceNetworkObjects{}
					if value := res.Get("id"); value.Exists() {
						data.Id = types.StringValue(value.String())
					} else {
						data.Id = types.StringNull()
					}
					if value := res.Get("type"); value.Exists() {
						data.Type = types.StringValue(value.String())
					} else {
						data.Type = types.StringNull()
					}
					(*parent).SourceNetworkObjects = append((*parent).SourceNetworkObjects, data)
					return true
				})
			}
			if value := res.Get("destinationNetworks.objects"); value.Exists() {
				data.DestinationNetworkObjects = make([]DecryptionPolicyRulesDestinationNetworkObjects, 0, int(value.Get("#").Int()))
				value.ForEach(func(k, res gjson.Result) bool {
					parent := &data
					data := DecryptionPolicyRulesDestinationNetworkObjects{}
					if value := res.Get("id"); value.Exists() {
						data.Id = types.StringValue(value.String())
					} else {
						data.Id = types.StringNull()
					}
					if value := res.Get("type"); value.Exists() {
						data.Type = types.StringValue(value.String())
					} else {
						data.Type = types.StringNull()
					}
					(*parent).DestinationNetworkObjects = append((*parent).DestinationNetworkObjects, data)
					return true
				})
			}
			if value := res.Get("sourceNetworks.literals"); value.Exists() {
				data.SourceNetworkLiterals = make([]DecryptionPolicyRulesSourceNetworkLiterals, 0, int(value.Get("#").Int()))
				value.ForEach(func(k, res gjson.Result) bool {
					parent := &data
					data := DecryptionPolicyRulesSourceNetworkLiterals{}
					if value := res.Get("value"); value.Exists() {
						data.Value = types.StringValue(value.String())
					} else {
						data.Value = types.StringNull()
					}
					(*parent).SourceNetworkLiterals = append((*parent).SourceNetworkLiterals, data)
					return true
				})
			}
			if value := res.Get("destinationNetworks.literals"); value.Exists() {
				data.DestinationNetworkLiterals = make([]DecryptionPolicyRulesDestinationNetworkLiterals, 0, int(value.Get("#").Int()))
				value.ForEach(func(k, res gjson.Result) bool {
					parent := &data
					data := DecryptionPolicyRulesDestinationNetworkLiterals{}
					if value := res.Get("value"); value.Exists() {
						data.Value = types.StringValue(value.String())
					} else {
						data.Value = types.StringNull()
					}
					(*parent).DestinationNetworkLiterals = append((*parent).DestinationNetworkLiterals, data)
					return true
				})
			}
			if value := res.Get("sourcePorts.objects"); value.Exists() {
				data.SourcePortObjects = make([]DecryptionPolicyRulesSourcePortObjects, 0, int(value.Get("#").Int()))
				value.ForEach(func(k, res gjson.Result) bool {
					parent := &data
					data := DecryptionPolicyRulesSourcePortObjects{}
					if value := res.Get("id"); value.Exists() {
						data.Id = types.StringValue(value.String())
					} else {
						data.Id = types.StringNull()
					}
					if value := res.Get("type"); value.Exists() {
						data.Type = types.StringValue(value.String())
					} else {
						data.Type = types.StringNull()
					}
					(*parent).SourcePortObjects = append((*parent).SourcePortObjects, data)
					return true
				})
			}
			if value := res.Get("destinationPorts.objects"); value.Exists() {
				data.DestinationPortObjects = make([]DecryptionPolicyRulesDestinationPortObjects, 0, int(value.Get("#").Int()))
				value.ForEach(func(k, res gjson.Result) bool {
					parent := &data
					data := DecryptionPolicyRulesDestinationPortObjects{}
					if value := res.Get("id"); value.Exists() {
						data.Id = types.StringValue(value.String())
					} else {
						data.Id = types.StringNull()
					}
					if value := res.Get("type"); value.Exists() {
						data.Type = types.StringValue(value.String())
					} else {
						data.Type = types.StringNull()
					}
					(*parent).DestinationPortObjects = append((*parent).DestinationPortObjects, data)
					return true
				})
			}
			if value := res.Get("sourcePorts.literals"); value.Exists() {
				data.SourcePortLiterals = make([]DecryptionPolicyRulesSourcePortLiterals, 0, int(value.Get("#").Int()))
				value.ForEach(func(k, res gjson.Result) bool {
					parent := &data
					data := DecryptionPolicyRulesSourcePortLiterals{}
					if value := res.Get("protocol"); value.Exists() {
						data.Protocol = types.StringValue(value.String())
					} else {
						data.Protocol = types.StringNull()
					}
					if value := res.Get("port"); value.Exists() {
						data.Port = types.StringValue(value.String())
					} else {
						data.Port = types.StringNull()
					}
					(*parent).SourcePortLiterals = append((*parent).SourcePortLiterals, data)
					return true
				})
			}
			if value := res.Get("destinationPorts.literals"); value.Exists() {
				data.DestinationPortLiterals = make([]DecryptionPolicyRulesDestinationPortLiterals, 0, int(value.Get("#").Int()))
				value.ForEach(func(k, res gjson.Result) bool {
					parent := &data
					data := DecryptionPolicyRulesDestinationPortLiterals{}
					if value := res.Get("protocol"); value.Exists() {
						data.Protocol = types.StringValue(value.String())
					} else {
						data.Protocol = types.StringNull()
					}
					if value := res.Get("port"); value.Exists() {
						data.Port = types.StringValue(value.String())
					} else {
						data.Port = types.StringNull()
					}
					(*parent).DestinationPortLiterals = append((*parent).DestinationPortLiterals, data)
					return true
				})
			}
			if value := res.Get("vlanTags.objects"); value.Exists() {
				data.VlanTagObjects = make([]DecryptionPolicyRulesVlanTagObjects, 0, int(value.Get("#").Int()))
				value.ForEach(func(k, res gjson.Result) bool {
					parent := &data
					data := DecryptionPolicyRulesVlanTagObjects{}
					if value := res.Get("id"); value.Exists() {
						data.Id = types.StringValue(value.String())
					} else {
						data.Id = types.StringNull()
					}
					if value := res.Get("type"); value.Exists() {
						data.Type = types.StringValue(value.String())
					} else {
						data.Type = types.StringNull()
					}
					(*parent).VlanTagObjects = append((*parent).VlanTagObjects, data)
					return true
				})
			}
			if value := res.Get("vlanTags.literals"); value.Exists() {
				data.VlanTagLiterals = make([]DecryptionPolicyRulesVlanTagLiterals, 0, int(value.Get("#").Int()))
				value.ForEach(func(k, res gjson.Result) bool {
					parent := &data
					data := DecryptionPolicyRulesVlanTagLiterals{}
					if value := res.Get("startTag"); value.Exists() {
						data.StartTag = types.StringValue(value.String())
					} else {
						data.StartTag = types.StringNull()
					}
					if value := res.Get("endTag"); value.Exists() {
						data.EndTag = types.StringValue(value.String())
					} else {
						data.EndTag = types.StringNull()
					}
					(*parent).VlanTagLiterals = append((*parent).VlanTagLiterals, data)
					return true
				})
			}
			if value := res.Get("urls.objects"); value.Exists() {
				data.UrlObjects = make([]DecryptionPolicyRulesUrlObjects, 0, int(value.Get("#").Int()))
				value.ForEach(func(k, res gjson.Result) bool {
					parent := &data
					data := DecryptionPolicyRulesUrlObjects{}
					if value := res.Get("id"); value.Exists() {
						data.Id = types.StringValue(value.String())
					} else {
						data.Id = types.StringNull()
					}
					if value := res.Get("type"); value.Exists() {
						data.Type = types.StringValue(value.String())
					} else {
						data.Type = types.StringNull()
					}
					(*parent).UrlObjects = append((*parent).UrlObjects, data)
					return true
				})
			}
			if value := res.Get("urls.literals"); value.Exists() {
				data.UrlLiterals = make([]DecryptionPolicyRulesUrlLiterals, 0, int(value.Get("#").Int()))
				value.ForEach(func(k, res gjson.Result) bool {
					parent := &data
					data := DecryptionPolicyRulesUrlLiterals{}
					if value := res.Get("url"); value.Exists() {
						data.Url = types.StringValue(value.String())
					} else {
						data.Url = types.StringNull()
					}
					(*parent).UrlLiterals = append((*parent).UrlLiterals, data)
					return true
				})
			}
			if value := res.Get("urls.urlCategoriesWithReputation"); value.Exists() {
				data.UrlCategories = make([]DecryptionPolicyRulesUrlCategories, 0, int(value.Get("#").Int()))
				value.ForEach(func(k, res gjson.Result) bool {
					parent := &data
					data := DecryptionPolicyRulesUrlCategories{}
					if value := res.Get("category.id"); value.Exists() {
						data.Id = types.StringValue(value.String())
					} else {
						data.Id = types.StringNull()
					}
					if value := res.Get("reputation"); value.Exists() {
						data.Reputation = types.StringValue(value.String())
					} else {
						data.Reputation = types.StringNull()
					}
					(*parent).UrlCategories = append((*parent).UrlCategories, data)
					return true
				})
			}
			if value := res.Get("applications.applications"); value.Exists() {
				data.Applications = make([]DecryptionPolicyRulesApplications, 0, int(value.Get("#").Int()))
				value.ForEach(func(k, res gjson.Result) bool {
					parent := &data
					data := DecryptionPolicyRulesApplications{}
					if value := res.Get("id"); value.Exists() {
						data.Id = types.StringValue(value.String())
					} else {
						data.Id = types.StringNull()
					}
					if value := res.Get("type"); value.Exists() {
						data.Type = types.StringValue(value.String())
					} else {
						data.Type = types.StringNull()
					}
					(*parent).Applications = append((*parent).Applications, data)
					return true
				})
			}
			if value := res.Get("applications.applicationFilters"); value.Exists() {
				data.ApplicationFilters = make([]DecryptionPolicyRulesApplicationFilters, 0, int(value.Get("#").Int()))
				value.ForEach(func(k, res gjson.Result) bool {
					parent := &data
					data := DecryptionPolicyRulesApplicationFilters{}
					if value := res.Get("id"); value.Exists() {
						data.Id = types.StringValue(value.String())
					} else {
						data.Id = types.StringNull()
					}
					if value := res.Get("type"); value.Exists() {
						data.Type = types.StringValue(value.String())
					} else {
						data.Type = types.StringNull()
					}
					(*parent).ApplicationFilters = append((*parent).ApplicationFilters, data)
					return true
				})
			}
			if value := res.Get("externalCertificates.objects"); value.Exists() {
				data.ExternalCertificates = make([]DecryptionPolicyRulesExternalCertificates, 0, int(value.Get("#").Int()))
				value.ForEach(func(k, res gjson.Result) bool {
					parent := &data
					data := DecryptionPolicyRulesExternalCertificates{}
					if value := res.Get("id"); value.Exists() {
						data.Id = types.StringValue(value.String())
					} else {
						data.Id = types.StringNull()
					}
					if value := res.Get("type"); value.Exists() {
						data.Type = types.StringValue(value.String())
					} else {
						data.Type = types.StringNull()
					}
					(*parent).ExternalCertificates = append((*parent).ExternalCertificates, data)
					return true
				})
			}
			if value := res.Get("decryptionCerts.objects"); value.Exists() {
				data.InternalCas = make([]DecryptionPolicyRulesInternalCas, 0, int(value.Get("#").Int()))
				value.ForEach(func(k, res gjson.Result) bool {
					parent := &data
					data := DecryptionPolicyRulesInternalCas{}
					if value := res.Get("id"); value.Exists() {
						data.Id = types.StringValue(value.String())
					} else {
						data.Id = types.StringNull()
					}
					if value := res.Get("type"); value.Exists() {
						data.Type = types.StringValue(value.String())
					} else {
						data.Type = types.StringNull()
					}
					(*parent).InternalCas = append((*parent).InternalCas, data)
					return true
				})
			}
			if value := res.Get("internalCerts.objects"); value.Exists() {
				data.InternalCerts = make([]DecryptionPolicyRulesInternalCerts, 0, int(value.Get("#").Int()))
				value.ForEach(func(k, res gjson.Result) bool {
					parent := &data
					data := DecryptionPolicyRulesInternalCerts{}
					if value := res.Get("id"); value.Exists() {
						data.Id = types.StringValue(value.String())
					} else {
						data.Id = types.StringNull()
					}
					if value := res.Get("type"); value.Exists() {
						data.Type = types.StringValue(value.String())
					} else {
						data.Type = types.StringNull()
					}
					(*parent).InternalCerts = append((*parent).InternalCerts, data)
					return true
				})
			}
			if value := res.Get("cipherSuiteLists.objects"); value.Exists() {
				data.CipherSuiteLists = make([]DecryptionPolicyRulesCipherSuiteLists, 0, int(value.Get("#").Int()))
				value.ForEach(func(k, res gjson.Result) bool {
					parent := &data
					data := DecryptionPolicyRulesCipherSuiteLists{}
					if value := res.Get("id"); value.Exists() {
						data.Id = types.StringValue(value.String())
					} else {
						data.Id = types.StringNull()
					}
					if value := res.Get("type"); value.Exists() {
						data.Type = types.StringValue(value.String())
					} else {
						data.Type = types.StringNull()
					}
					(*parent).CipherSuiteLists = append((*parent).CipherSuiteLists, data)
					return true
				})
			}
			if value := res.Get("issuerDNs.objects"); value.Exists() {
				data.IssuerDnObjects = make([]DecryptionPolicyRulesIssuerDnObjects, 0, int(value.Get("#").Int()))
				value.ForEach(func(k, res gjson.Result) bool {
					parent := &data
					data := DecryptionPolicyRulesIssuerDnObjects{}
					if value := res.Get("id"); value.Exists() {
						data.Id = types.StringValue(value.String())
					} else {
						data.Id = types.StringNull()
					}
					if value := res.Get("type"); value.Exists() {
						data.Type = types.StringValue(value.String())
					} else {
						data.Type = types.StringNull()
					}
					(*parent).IssuerDnObjects = append((*parent).IssuerDnObjects, data)
					return true
				})
			}
			if value := res.Get("subjectDNs.objects"); value.Exists() {
				data.SubjectDnObjects = make([]DecryptionPolicyRulesSubjectDnObjects, 0, int(value.Get("#").Int()))
				value.ForEach(func(k, res gjson.Result) bool {
					parent := &data
					data := DecryptionPolicyRulesSubjectDnObjects{}
					if value := res.Get("id"); value.Exists() {
						data.Id = types.StringValue(value.String())
					} else {
						data.Id = types.StringNull()
					}
					if value := res.Get("type"); value.Exists() {
						data.Type = types.StringValue(value.String())
					} else {
						data.Type = types.StringNull()
					}
					(*parent).SubjectDnObjects = append((*parent).SubjectDnObjects, data)
					return true
				})
			}
			if value := res.Get("issuerDNs.literals"); value.Exists() {
				data.IssuerDnLiterals = make([]DecryptionPolicyRulesIssuerDnLiterals, 0, int(value.Get("#").Int()))
				value.ForEach(func(k, res gjson.Result) bool {
					parent := &data
					data := DecryptionPolicyRulesIssuerDnLiterals{}
					if value := res.Get("value"); value.Exists() {
						data.Value = types.StringValue(value.String())
					} else {
						data.Value = types.StringNull()
					}
					(*parent).IssuerDnLiterals = append((*parent).IssuerDnLiterals, data)
					return true
				})
			}
			if value := res.Get("subjectDNs.literals"); value.Exists() {
				data.SubjectDnLiterals = make([]DecryptionPolicyRulesSubjectDnLiterals, 0, int(value.Get("#").Int()))
				value.ForEach(func(k, res gjson.Result) bool {
					parent := &data
					data := DecryptionPolicyRulesSubjectDnLiterals{}
					if value := res.Get("value"); value.Exists() {
						data.Value = types.StringValue(value.String())
					} else {
						data.Value = types.StringNull()
					}
					(*parent).SubjectDnLiterals = append((*parent).SubjectDnLiterals, data)
					return true
				})
			}
			(*parent).Rules = append((*parent).Rules, data)
			return true
		})
	}
}

// End of section. //template:end fromBody

// Section below is generated&owned by "gen/generator.go". //template:begin fromBodyPartial

// fromBodyPartial reads values from a gjson.Result into a tfstate model. It ignores null attributes in order to
// uncouple the provider from the exact values that the backend API might summon to replace nulls. (Such behavior might
// easily change across versions of the backend API.) For List/Set/Map attributes, the func only updates the
// "managed" elements, instead of all elements.
func (data *DecryptionPolicy) fromBodyPartial(ctx context.Context, res gjson.Result) {
	if value := res.Get("name"); value.Exists() && !data.Name.IsNull() {
		data.Name = types.StringValue(value.String())
	} else {
		data.Name = types.StringNull()
	}
	if value := res.Get("type"); value.Exists() && !data.Type.IsNull() {
		data.Type = types.StringValue(value.String())
	} else {
		data.Type = types.StringNull()
	}
	if value := res.Get("description"); value.Exists() && !data.Description.IsNull() {
		data.Description = types.StringValue(value.String())
	} else {
		data.Description = types.StringNull()
	}
	if value := res.Get("mode"); value.Exists() && !data.Mode.IsNull() {
		data.Mode = types.StringValue(value.String())
	} else if data.Mode.ValueString() != "EXPERT" {
		data.Mode = types.StringNull()
	}
	if value := res.Get("defaultAction.policyAction"); value.Exists() && !data.DefaultAction.IsNull() {
		data.DefaultAction = types.StringValue(value.String())
	} else {
		data.DefaultAction = types.StringNull()
	}
	if value := res.Get("defaultAction.eventLogAction"); value.Exists() && !data.DefaultActionLog.IsNull() {
		data.DefaultActionLog = types.StringValue(value.String())
	} else {
		data.DefaultActionLog = types.StringNull()
	}
	if value := res.Get("undecryptableActions.decryptionErrors"); value.Exists() && !data.UndecryptableDecryptionErrors.IsNull() {
		data.UndecryptableDecryptionErrors = types.StringValue(value.String())
	} else {
		data.UndecryptableDecryptionErrors = types.StringNull()
	}
	if value := res.Get("undecryptableActions.sslV2Session"); value.Exists() && !data.UndecryptableSslV2Session.IsNull() {
		data.UndecryptableSslV2Session = types.StringValue(value.String())
	} else {
		data.UndecryptableSslV2Session = types.StringNull()
	}
	if value := res.Get("undecryptableActions.unknownCipherSuite"); value.Exists() && !data.UndecryptableUnknownCipherSuite.IsNull() {
		data.UndecryptableUnknownCipherSuite = types.StringValue(value.String())
	} else {
		data.UndecryptableUnknownCipherSuite = types.StringNull()
	}
	if value := res.Get("undecryptableActions.compressedSession"); value.Exists() && !data.UndecryptableCompressedSession.IsNull() {
		data.UndecryptableCompressedSession = types.StringValue(value.String())
	} else {
		data.UndecryptableCompressedSession = types.StringNull()
	}
	if value := res.Get("undecryptableActions.handshakeErrors"); value.Exists() && !data.UndecryptableHandshakeErrors.IsNull() {
		data.UndecryptableHandshakeErrors = types.StringValue(value.String())
	} else {
		data.UndecryptableHandshakeErrors = types.StringNull()
	}
	if value := res.Get("undecryptableActions.unsupportedCipherSuite"); value.Exists() && !data.UndecryptableUnsupportedCipherSuite.IsNull() {
		data.UndecryptableUnsupportedCipherSuite = types.StringValue(value.String())
	} else {
		data.UndecryptableUnsupportedCipherSuite = types.StringNull()
	}
	if value := res.Get("undecryptableActions.sessionNotCached"); value.Exists() && !data.UndecryptableSessionNotCached.IsNull() {
		data.UndecryptableSessionNotCached = types.StringValue(value.String())
	} else {
		data.UndecryptableSessionNotCached = types.StringNull()
	}
	if value := res.Get("advancedOptions.tls13Decryption"); value.Exists() && !data.Tls13Decryption.IsNull() {
		data.Tls13Decryption = types.BoolValue(value.Bool())
	} else {
		data.Tls13Decryption = types.BoolNull()
	}
	if value := res.Get("advancedOptions.quicDecryption"); value.Exists() && !data.QuicDecryption.IsNull() {
		data.QuicDecryption = types.BoolValue(value.Bool())
	} else {
		data.QuicDecryption = types.BoolNull()
	}
	if value := res.Get("advancedOptions.stripHTTP3"); value.Exists() && !data.StripHttp3.IsNull() {
		data.StripHttp3 = types.BoolValue(value.Bool())
	} else {
		data.StripHttp3 = types.BoolNull()
	}
	if value := res.Get("advancedOptions.adaptiveProbe"); value.Exists() && !data.AdaptiveProbe.IsNull() {
		data.AdaptiveProbe = types.BoolValue(value.Bool())
	} else {
		data.AdaptiveProbe = types.BoolNull()
	}
	if value := res.Get("advancedOptions.disallowUntrustedIssuerResign"); value.Exists() && !data.DisallowUntrustedIssuerResign.IsNull() {
		data.DisallowUntrustedIssuerResign = types.BoolValue(value.Bool())
	} else {
		data.DisallowUntrustedIssuerResign = types.BoolNull()
	}
	if value := res.Get("advancedOptions.blockExtensions"); value.Exists() && !data.BlockExtensions.IsNull() {
		data.BlockExtensions = helpers.GetInt64Set(value.Array())
	} else {
		data.BlockExtensions = types.SetNull(types.Int64Type)
	}
	if value := res.Get("logging.logEnd"); value.Exists() && !data.LogEnd.IsNull() {
		data.LogEnd = types.BoolValue(value.Bool())
	} else {
		data.LogEnd = types.BoolNull()
	}
	if value := res.Get("logging.sendEvents"); value.Exists() && !data.SendEvents.IsNull() {
		data.SendEvents = types.BoolValue(value.Bool())
	} else {
		data.SendEvents = types.BoolNull()
	}
	trustedCasArray := res.Get("trustedCAs.objects")
	for i := 0; i < len(data.TrustedCas); i++ {
		keys := [...]string{"id"}
		keyValues := [...]string{data.TrustedCas[i].Id.ValueString()}

		parent := &data
		data := (*parent).TrustedCas[i]
		var res gjson.Result

		trustedCasArray.ForEach(
			func(_, v gjson.Result) bool {
				found := false
				for ik := range keys {
					if v.Get(keys[ik]).String() != keyValues[ik] {
						found = false
						break
					}
					found = true
				}
				if found {
					res = v
					return false
				}
				return true
			},
		)
		if !res.Exists() {
			tflog.Debug(ctx, fmt.Sprintf("removing TrustedCas[%d] = %+v",
				i,
				(*parent).TrustedCas[i],
			))
			(*parent).TrustedCas = slices.Delete((*parent).TrustedCas, i, i+1)
			i--

			continue
		}
		if value := res.Get("id"); value.Exists() && !data.Id.IsNull() {
			data.Id = types.StringValue(value.String())
		} else {
			data.Id = types.StringNull()
		}
		if value := res.Get("type"); value.Exists() && !data.Type.IsNull() {
			data.Type = types.StringValue(value.String())
		} else {
			data.Type = types.StringNull()
		}
		(*parent).TrustedCas[i] = data
	}
	rulesArray := res.Get("dummy_rules").Array()
	{
		l := len(rulesArray)
		tflog.Debug(ctx, fmt.Sprintf("dummy_rules array resizing from %d to %d", len(data.Rules), l))
		for i := len(data.Rules); i < l; i++ {
			data.Rules = append(data.Rules, DecryptionPolicyRules{})
		}
		if len(data.Rules) > l {
			data.Rules = data.Rules[:l]
		}
	}
	for i := range data.Rules {
		parent := &data
		data := (*parent).Rules[i]
		res := rulesArray[i]
		if value := res.Get("id"); value.Exists() {
			data.Id = types.StringValue(value.String())
		} else {
			data.Id = types.StringNull()
		}
		if value := res.Get("name"); value.Exists() && !data.Name.IsNull() {
			data.Name = types.StringValue(value.String())
		} else {
			data.Name = types.StringNull()
		}
		if value := res.Get("enabled"); value.Exists() && !data.Enabled.IsNull() {
			data.Enabled = types.BoolValue(value.Bool())
		} else if data.Enabled.ValueBool() != true {
			data.Enabled = types.BoolNull()
		}
		if value := res.Get("ruleAction"); value.Exists() && !data.RuleAction.IsNull() {
			data.RuleAction = types.StringValue(value.String())
		} else {
			data.RuleAction = types.StringNull()
		}
		if value := res.Get("replacePublicKey"); value.Exists() && !data.ReplacePublicKey.IsNull() {
			data.ReplacePublicKey = types.BoolValue(value.Bool())
		} else if data.ReplacePublicKey.ValueBool() != false {
			data.ReplacePublicKey = types.BoolNull()
		}
		if value := res.Get("clientThreat"); value.Exists() && !data.ClientThreat.IsNull() {
			data.ClientThreat = types.StringValue(value.String())
		} else {
			data.ClientThreat = types.StringNull()
		}
		if value := res.Get("logging.logEnd"); value.Exists() && !data.LogEnd.IsNull() {
			data.LogEnd = types.BoolValue(value.Bool())
		} else if data.LogEnd.ValueBool() != false {
			data.LogEnd = types.BoolNull()
		}
		if value := res.Get("logging.sendEvents"); value.Exists() && !data.SendEvents.IsNull() {
			data.SendEvents = types.BoolValue(value.Bool())
		} else if data.SendEvents.ValueBool() != false {
			data.SendEvents = types.BoolNull()
		}
		if value := res.Get("tlsVersions.sslv3"); value.Exists() && !data.TlsSslv3.IsNull() {
			data.TlsSslv3 = types.BoolValue(value.Bool())
		} else {
			data.TlsSslv3 = types.BoolNull()
		}
		if value := res.Get("tlsVersions.tls10"); value.Exists() && !data.TlsTls10.IsNull() {
			data.TlsTls10 = types.BoolValue(value.Bool())
		} else {
			data.TlsTls10 = types.BoolNull()
		}
		if value := res.Get("tlsVersions.tls11"); value.Exists() && !data.TlsTls11.IsNull() {
			data.TlsTls11 = types.BoolValue(value.Bool())
		} else {
			data.TlsTls11 = types.BoolNull()
		}
		if value := res.Get("tlsVersions.tls12"); value.Exists() && !data.TlsTls12.IsNull() {
			data.TlsTls12 = types.BoolValue(value.Bool())
		} else {
			data.TlsTls12 = types.BoolNull()
		}
		if value := res.Get("tlsVersions.tls13"); value.Exists() && !data.TlsTls13.IsNull() {
			data.TlsTls13 = types.BoolValue(value.Bool())
		} else {
			data.TlsTls13 = types.BoolNull()
		}
		if value := res.Get("certificateStatuses.valid"); value.Exists() && !data.CertificateStatusValid.IsNull() {
			data.CertificateStatusValid = types.StringValue(value.String())
		} else {
			data.CertificateStatusValid = types.StringNull()
		}
		if value := res.Get("certificateStatuses.serverMismatch"); value.Exists() && !data.CertificateStatusServerMismatch.IsNull() {
			data.CertificateStatusServerMismatch = types.StringValue(value.String())
		} else {
			data.CertificateStatusServerMismatch = types.StringNull()
		}
		if value := res.Get("certificateStatuses.expired"); value.Exists() && !data.CertificateStatusExpired.IsNull() {
			data.CertificateStatusExpired = types.StringValue(value.String())
		} else {
			data.CertificateStatusExpired = types.StringNull()
		}
		if value := res.Get("certificateStatuses.invalidIssuer"); value.Exists() && !data.CertificateStatusInvalidIssuer.IsNull() {
			data.CertificateStatusInvalidIssuer = types.StringValue(value.String())
		} else {
			data.CertificateStatusInvalidIssuer = types.StringNull()
		}
		if value := res.Get("certificateStatuses.invalidCrl"); value.Exists() && !data.CertificateStatusInvalidCrl.IsNull() {
			data.CertificateStatusInvalidCrl = types.StringValue(value.String())
		} else {
			data.CertificateStatusInvalidCrl = types.StringNull()
		}
		if value := res.Get("certificateStatuses.invalidSignature"); value.Exists() && !data.CertificateStatusInvalidSignature.IsNull() {
			data.CertificateStatusInvalidSignature = types.StringValue(value.String())
		} else {
			data.CertificateStatusInvalidSignature = types.StringNull()
		}
		if value := res.Get("certificateStatuses.selfSigned"); value.Exists() && !data.CertificateStatusSelfSigned.IsNull() {
			data.CertificateStatusSelfSigned = types.StringValue(value.String())
		} else {
			data.CertificateStatusSelfSigned = types.StringNull()
		}
		if value := res.Get("certificateStatuses.revoked"); value.Exists() && !data.CertificateStatusRevoked.IsNull() {
			data.CertificateStatusRevoked = types.StringValue(value.String())
		} else {
			data.CertificateStatusRevoked = types.StringNull()
		}
		if value := res.Get("certificateStatuses.invalidCertificate"); value.Exists() && !data.CertificateStatusInvalidCertificate.IsNull() {
			data.CertificateStatusInvalidCertificate = types.StringValue(value.String())
		} else {
			data.CertificateStatusInvalidCertificate = types.StringNull()
		}
		if value := res.Get("certificateStatuses.notYetValid"); value.Exists() && !data.CertificateStatusNotYetValid.IsNull() {
			data.CertificateStatusNotYetValid = types.StringValue(value.String())
		} else {
			data.CertificateStatusNotYetValid = types.StringNull()
		}
		sourceZonesArray := res.Get("sourceZones.objects")
		for i := 0; i < len(data.SourceZones); i++ {
			keys := [...]string{"id"}
			keyValues := [...]string{data.SourceZones[i].Id.ValueString()}

			parent := &data
			data := (*parent).SourceZones[i]
			var res gjson.Result

			sourceZonesArray.ForEach(
				func(_, v gjson.Result) bool {
					found := false
					for ik := range keys {
						if v.Get(keys[ik]).String() != keyValues[ik] {
							found = false
							break
						}
						found = true
					}
					if found {
						res = v
						return false
					}
					return true
				},
			)
			if !res.Exists() {
				tflog.Debug(ctx, fmt.Sprintf("removing SourceZones[%d] = %+v",
					i,
					(*parent).SourceZones[i],
				))
				(*parent).SourceZones = slices.Delete((*parent).SourceZones, i, i+1)
				i--

				continue
			}
			if value := res.Get("id"); value.Exists() && !data.Id.IsNull() {
				data.Id = types.StringValue(value.String())
			} else {
				data.Id = types.StringNull()
			}
			if value := res.Get("type"); value.Exists() && !data.Type.IsNull() {
				data.Type = types.StringValue(value.String())
			} else {
				data.Type = types.StringNull()
			}
			(*parent).SourceZones[i] = data
		}
		destinationZonesArray := res.Get("destinationZones.objects")
		for i := 0; i < len(data.DestinationZones); i++ {
			keys := [...]string{"id"}
			keyValues := [...]string{data.DestinationZones[i].Id.ValueString()}

			parent := &data
			data := (*parent).DestinationZones[i]
			var res gjson.Result

			destinationZonesArray.ForEach(
				func(_, v gjson.Result) bool {
					found := false
					for ik := range keys {
						if v.Get(keys[ik]).String() != keyValues[ik] {
							found = false
							break
						}
						found = true
					}
					if found {
						res = v
						return false
					}
					return true
				},
			)
			if !res.Exists() {
				tflog.Debug(ctx, fmt.Sprintf("removing DestinationZones[%d] = %+v",
					i,
					(*parent).DestinationZones[i],
				))
				(*parent).DestinationZones = slices.Delete((*parent).DestinationZones, i, i+1)
				i--

				continue
			}
			if value := res.Get("id"); value.Exists() && !data.Id.IsNull() {
				data.Id = types.StringValue(value.String())
			} else {
				data.Id = types.StringNull()
			}
			if value := res.Get("type"); value.Exists() && !data.Type.IsNull() {
				data.Type = types.StringValue(value.String())
			} else {
				data.Type = types.StringNull()
			}
			(*parent).DestinationZones[i] = data
		}
		sourceNetworkObjectsArray := res.Get("sourceNetworks.objects")
		for i := 0; i < len(data.SourceNetworkObjects); i++ {
			keys := [...]string{"id"}
			keyValues := [...]string{data.SourceNetworkObjects[i].Id.ValueString()}

			parent := &data
			data := (*parent).SourceNetworkObjects[i]
			var res gjson.Result

			sourceNetworkObjectsArray.ForEach(
				func(_, v gjson.Result) bool {
					found := false
					for ik := range keys {
						if v.Get(keys[ik]).String() != keyValues[ik] {
							found = false
							break
						}
						found = true
					}
					if found {
						res = v
						return false
					}
					return true
				},
			)
			if !res.Exists() {
				tflog.Debug(ctx, fmt.Sprintf("removing SourceNetworkObjects[%d] = %+v",
					i,
					(*parent).SourceNetworkObjects[i],
				))
				(*parent).SourceNetworkObjects = slices.Delete((*parent).SourceNetworkObjects, i, i+1)
				i--

				continue
			}
			if value := res.Get("id"); value.Exists() && !data.Id.IsNull() {
				data.Id = types.StringValue(value.String())
			} else {
				data.Id = types.StringNull()
			}
			if value := res.Get("type"); value.Exists() && !data.Type.IsNull() {
				data.Type = types.StringValue(value.String())
			} else {
				data.Type = types.StringNull()
			}
			(*parent).SourceNetworkObjects[i] = data
		}
		destinationNetworkObjectsArray := res.Get("destinationNetworks.objects")
		for i := 0; i < len(data.DestinationNetworkObjects); i++ {
			keys := [...]string{"id"}
			keyValues := [...]string{data.DestinationNetworkObjects[i].Id.ValueString()}

			parent := &data
			data := (*parent).DestinationNetworkObjects[i]
			var res gjson.Result

			destinationNetworkObjectsArray.ForEach(
				func(_, v gjson.Result) bool {
					found := false
					for ik := range keys {
						if v.Get(keys[ik]).String() != keyValues[ik] {
							found = false
							break
						}
						found = true
					}
					if found {
						res = v
						return false
					}
					return true
				},
			)
			if !res.Exists() {
				tflog.Debug(ctx, fmt.Sprintf("removing DestinationNetworkObjects[%d] = %+v",
					i,
					(*parent).DestinationNetworkObjects[i],
				))
				(*parent).DestinationNetworkObjects = slices.Delete((*parent).DestinationNetworkObjects, i, i+1)
				i--

				continue
			}
			if value := res.Get("id"); value.Exists() && !data.Id.IsNull() {
				data.Id = types.StringValue(value.String())
			} else {
				data.Id = types.StringNull()
			}
			if value := res.Get("type"); value.Exists() && !data.Type.IsNull() {
				data.Type = types.StringValue(value.String())
			} else {
				data.Type = types.StringNull()
			}
			(*parent).DestinationNetworkObjects[i] = data
		}
		sourceNetworkLiteralsArray := res.Get("sourceNetworks.literals")
		for i := 0; i < len(data.SourceNetworkLiterals); i++ {
			keys := [...]string{"value"}
			keyValues := [...]string{data.SourceNetworkLiterals[i].Value.ValueString()}

			parent := &data
			data := (*parent).SourceNetworkLiterals[i]
			var res gjson.Result

			sourceNetworkLiteralsArray.ForEach(
				func(_, v gjson.Result) bool {
					found := false
					for ik := range keys {
						if v.Get(keys[ik]).String() != keyValues[ik] {
							found = false
							break
						}
						found = true
					}
					if found {
						res = v
						return false
					}
					return true
				},
			)
			if !res.Exists() {
				tflog.Debug(ctx, fmt.Sprintf("removing SourceNetworkLiterals[%d] = %+v",
					i,
					(*parent).SourceNetworkLiterals[i],
				))
				(*parent).SourceNetworkLiterals = slices.Delete((*parent).SourceNetworkLiterals, i, i+1)
				i--

				continue
			}
			if value := res.Get("value"); value.Exists() && !data.Value.IsNull() {
				data.Value = types.StringValue(value.String())
			} else {
				data.Value = types.StringNull()
			}
			(*parent).SourceNetworkLiterals[i] = data
		}
		destinationNetworkLiteralsArray := res.Get("destinationNetworks.literals")
		for i := 0; i < len(data.DestinationNetworkLiterals); i++ {
			keys := [...]string{"value"}
			keyValues := [...]string{data.DestinationNetworkLiterals[i].Value.ValueString()}

			parent := &data
			data := (*parent).DestinationNetworkLiterals[i]
			var res gjson.Result

			destinationNetworkLiteralsArray.ForEach(
				func(_, v gjson.Result) bool {
					found := false
					for ik := range keys {
						if v.Get(keys[ik]).String() != keyValues[ik] {
							found = false
							break
						}
						found = true
					}
					if found {
						res = v
						return false
					}
					return true
				},
			)
			if !res.Exists() {
				tflog.Debug(ctx, fmt.Sprintf("removing DestinationNetworkLiterals[%d] = %+v",
					i,
					(*parent).DestinationNetworkLiterals[i],
				))
				(*parent).DestinationNetworkLiterals = slices.Delete((*parent).DestinationNetworkLiterals, i, i+1)
				i--

				continue
			}
			if value := res.Get("value"); value.Exists() && !data.Value.IsNull() {
				data.Value = types.StringValue(value.String())
			} else {
				data.Value = types.StringNull()
			}
			(*parent).DestinationNetworkLiterals[i] = data
		}
		sourcePortObjectsArray := res.Get("sourcePorts.objects")
		for i := 0; i < len(data.SourcePortObjects); i++ {
			keys := [...]string{"id"}
			keyValues := [...]string{data.SourcePortObjects[i].Id.ValueString()}

			parent := &data
			data := (*parent).SourcePortObjects[i]
			var res gjson.Result

			sourcePortObjectsArray.ForEach(
				func(_, v gjson.Result) bool {
					found := false
					for ik := range keys {
						if v.Get(keys[ik]).String() != keyValues[ik] {
							found = false
							break
						}
						found = true
					}
					if found {
						res = v
						return false
					}
					return true
				},
			)
			if !res.Exists() {
				tflog.Debug(ctx, fmt.Sprintf("removing SourcePortObjects[%d] = %+v",
					i,
					(*parent).SourcePortObjects[i],
				))
				(*parent).SourcePortObjects = slices.Delete((*parent).SourcePortObjects, i, i+1)
				i--

				continue
			}
			if value := res.Get("id"); value.Exists() && !data.Id.IsNull() {
				data.Id = types.StringValue(value.String())
			} else {
				data.Id = types.StringNull()
			}
			if value := res.Get("type"); value.Exists() && !data.Type.IsNull() {
				data.Type = types.StringValue(value.String())
			} else {
				data.Type = types.StringNull()
			}
			(*parent).SourcePortObjects[i] = data
		}
		destinationPortObjectsArray := res.Get("destinationPorts.objects")
		for i := 0; i < len(data.DestinationPortObjects); i++ {
			keys := [...]string{"id"}
			keyValues := [...]string{data.DestinationPortObjects[i].Id.ValueString()}

			parent := &data
			data := (*parent).DestinationPortObjects[i]
			var res gjson.Result

			destinationPortObjectsArray.ForEach(
				func(_, v gjson.Result) bool {
					found := false
					for ik := range keys {
						if v.Get(keys[ik]).String() != keyValues[ik] {
							found = false
							break
						}
						found = true
					}
					if found {
						res = v
						return false
					}
					return true
				},
			)
			if !res.Exists() {
				tflog.Debug(ctx, fmt.Sprintf("removing DestinationPortObjects[%d] = %+v",
					i,
					(*parent).DestinationPortObjects[i],
				))
				(*parent).DestinationPortObjects = slices.Delete((*parent).DestinationPortObjects, i, i+1)
				i--

				continue
			}
			if value := res.Get("id"); value.Exists() && !data.Id.IsNull() {
				data.Id = types.StringValue(value.String())
			} else {
				data.Id = types.StringNull()
			}
			if value := res.Get("type"); value.Exists() && !data.Type.IsNull() {
				data.Type = types.StringValue(value.String())
			} else {
				data.Type = types.StringNull()
			}
			(*parent).DestinationPortObjects[i] = data
		}
		sourcePortLiteralsArray := res.Get("sourcePorts.literals")
		for i := 0; i < len(data.SourcePortLiterals); i++ {
			keys := [...]string{"protocol", "port"}
			keyValues := [...]string{data.SourcePortLiterals[i].Protocol.ValueString(), data.SourcePortLiterals[i].Port.ValueString()}

			parent := &data
			data := (*parent).SourcePortLiterals[i]
			var res gjson.Result

			sourcePortLiteralsArray.ForEach(
				func(_, v gjson.Result) bool {
					found := false
					for ik := range keys {
						if v.Get(keys[ik]).String() != keyValues[ik] {
							found = false
							break
						}
						found = true
					}
					if found {
						res = v
						return false
					}
					return true
				},
			)
			if !res.Exists() {
				tflog.Debug(ctx, fmt.Sprintf("removing SourcePortLiterals[%d] = %+v",
					i,
					(*parent).SourcePortLiterals[i],
				))
				(*parent).SourcePortLiterals = slices.Delete((*parent).SourcePortLiterals, i, i+1)
				i--

				continue
			}
			if value := res.Get("protocol"); value.Exists() && !data.Protocol.IsNull() {
				data.Protocol = types.StringValue(value.String())
			} else {
				data.Protocol = types.StringNull()
			}
			if value := res.Get("port"); value.Exists() && !data.Port.IsNull() {
				data.Port = types.StringValue(value.String())
			} else {
				data.Port = types.StringNull()
			}
			(*parent).SourcePortLiterals[i] = data
		}
		destinationPortLiteralsArray := res.Get("destinationPorts.literals")
		for i := 0; i < len(data.DestinationPortLiterals); i++ {
			keys := [...]string{"protocol", "port"}
			keyValues := [...]string{data.DestinationPortLiterals[i].Protocol.ValueString(), data.DestinationPortLiterals[i].Port.ValueString()}

			parent := &data
			data := (*parent).DestinationPortLiterals[i]
			var res gjson.Result

			destinationPortLiteralsArray.ForEach(
				func(_, v gjson.Result) bool {
					found := false
					for ik := range keys {
						if v.Get(keys[ik]).String() != keyValues[ik] {
							found = false
							break
						}
						found = true
					}
					if found {
						res = v
						return false
					}
					return true
				},
			)
			if !res.Exists() {
				tflog.Debug(ctx, fmt.Sprintf("removing DestinationPortLiterals[%d] = %+v",
					i,
					(*parent).DestinationPortLiterals[i],
				))
				(*parent).DestinationPortLiterals = slices.Delete((*parent).DestinationPortLiterals, i, i+1)
				i--

				continue
			}
			if value := res.Get("protocol"); value.Exists() && !data.Protocol.IsNull() {
				data.Protocol = types.StringValue(value.String())
			} else {
				data.Protocol = types.StringNull()
			}
			if value := res.Get("port"); value.Exists() && !data.Port.IsNull() {
				data.Port = types.StringValue(value.String())
			} else {
				data.Port = types.StringNull()
			}
			(*parent).DestinationPortLiterals[i] = data
		}
		vlanTagObjectsArray := res.Get("vlanTags.objects")
		for i := 0; i < len(data.VlanTagObjects); i++ {
			keys := [...]string{"id"}
			keyValues := [...]string{data.VlanTagObjects[i].Id.ValueString()}

			parent := &data
			data := (*parent).VlanTagObjects[i]
			var res gjson.Result

			vlanTagObjectsArray.ForEach(
				func(_, v gjson.Result) bool {
					found := false
					for ik := range keys {
						if v.Get(keys[ik]).String() != keyValues[ik] {
							found = false
							break
						}
						found = true
					}
					if found {
						res = v
						return false
					}
					return true
				},
			)
			if !res.Exists() {
				tflog.Debug(ctx, fmt.Sprintf("removing VlanTagObjects[%d] = %+v",
					i,
					(*parent).VlanTagObjects[i],
				))
				(*parent).VlanTagObjects = slices.Delete((*parent).VlanTagObjects, i, i+1)
				i--

				continue
			}
			if value := res.Get("id"); value.Exists() && !data.Id.IsNull() {
				data.Id = types.StringValue(value.String())
			} else {
				data.Id = types.StringNull()
			}
			if value := res.Get("type"); value.Exists() && !data.Type.IsNull() {
				data.Type = types.StringValue(value.String())
			} else {
				data.Type = types.StringNull()
			}
			(*parent).VlanTagObjects[i] = data
		}
		vlanTagLiteralsArray := res.Get("vlanTags.literals")
		for i := 0; i < len(data.VlanTagLiterals); i++ {
			keys := [...]string{"startTag"}
			keyValues := [...]string{data.VlanTagLiterals[i].StartTag.ValueString()}

			parent := &data
			data := (*parent).VlanTagLiterals[i]
			var res gjson.Result

			vlanTagLiteralsArray.ForEach(
				func(_, v gjson.Result) bool {
					found := false
					for ik := range keys {
						if v.Get(keys[ik]).String() != keyValues[ik] {
							found = false
							break
						}
						found = true
					}
					if found {
						res = v
						return false
					}
					return true
				},
			)
			if !res.Exists() {
				tflog.Debug(ctx, fmt.Sprintf("removing VlanTagLiterals[%d] = %+v",
					i,
					(*parent).VlanTagLiterals[i],
				))
				(*parent).VlanTagLiterals = slices.Delete((*parent).VlanTagLiterals, i, i+1)
				i--

				continue
			}
			if value := res.Get("startTag"); value.Exists() && !data.StartTag.IsNull() {
				data.StartTag = types.StringValue(value.String())
			} else {
				data.StartTag = types.StringNull()
			}
			if value := res.Get("endTag"); value.Exists() && !data.EndTag.IsNull() {
				data.EndTag = types.StringValue(value.String())
			} else {
				data.EndTag = types.StringNull()
			}
			(*parent).VlanTagLiterals[i] = data
		}
		urlObjectsArray := res.Get("urls.objects")
		for i := 0; i < len(data.UrlObjects); i++ {
			keys := [...]string{"id"}
			keyValues := [...]string{data.UrlObjects[i].Id.ValueString()}

			parent := &data
			data := (*parent).UrlObjects[i]
			var res gjson.Result

			urlObjectsArray.ForEach(
				func(_, v gjson.Result) bool {
					found := false
					for ik := range keys {
						if v.Get(keys[ik]).String() != keyValues[ik] {
							found = false
							break
						}
						found = true
					}
					if found {
						res = v
						return false
					}
					return true
				},
			)
			if !res.Exists() {
				tflog.Debug(ctx, fmt.Sprintf("removing UrlObjects[%d] = %+v",
					i,
					(*parent).UrlObjects[i],
				))
				(*parent).UrlObjects = slices.Delete((*parent).UrlObjects, i, i+1)
				i--

				continue
			}
			if value := res.Get("id"); value.Exists() && !data.Id.IsNull() {
				data.Id = types.StringValue(value.String())
			} else {
				data.Id = types.StringNull()
			}
			if value := res.Get("type"); value.Exists() && !data.Type.IsNull() {
				data.Type = types.StringValue(value.String())
			} else {
				data.Type = types.StringNull()
			}
			(*parent).UrlObjects[i] = data
		}
		urlLiteralsArray := res.Get("urls.literals")
		for i := 0; i < len(data.UrlLiterals); i++ {
			keys := [...]string{"url"}
			keyValues := [...]string{data.UrlLiterals[i].Url.ValueString()}

			parent := &data
			data := (*parent).UrlLiterals[i]
			var res gjson.Result

			urlLiteralsArray.ForEach(
				func(_, v gjson.Result) bool {
					found := false
					for ik := range keys {
						if v.Get(keys[ik]).String() != keyValues[ik] {
							found = false
							break
						}
						found = true
					}
					if found {
						res = v
						return false
					}
					return true
				},
			)
			if !res.Exists() {
				tflog.Debug(ctx, fmt.Sprintf("removing UrlLiterals[%d] = %+v",
					i,
					(*parent).UrlLiterals[i],
				))
				(*parent).UrlLiterals = slices.Delete((*parent).UrlLiterals, i, i+1)
				i--

				continue
			}
			if value := res.Get("url"); value.Exists() && !data.Url.IsNull() {
				data.Url = types.StringValue(value.String())
			} else {
				data.Url = types.StringNull()
			}
			(*parent).UrlLiterals[i] = data
		}
		urlCategoriesArray := res.Get("urls.urlCategoriesWithReputation")
		for i := 0; i < len(data.UrlCategories); i++ {
			keys := [...]string{"category.id"}
			keyValues := [...]string{data.UrlCategories[i].Id.ValueString()}

			parent := &data
			data := (*parent).UrlCategories[i]
			var res gjson.Result

			urlCategoriesArray.ForEach(
				func(_, v gjson.Result) bool {
					found := false
					for ik := range keys {
						if v.Get(keys[ik]).String() != keyValues[ik] {
							found = false
							break
						}
						found = true
					}
					if found {
						res = v
						return false
					}
					return true
				},
			)
			if !res.Exists() {
				tflog.Debug(ctx, fmt.Sprintf("removing UrlCategories[%d] = %+v",
					i,
					(*parent).UrlCategories[i],
				))
				(*parent).UrlCategories = slices.Delete((*parent).UrlCategories, i, i+1)
				i--

				continue
			}
			if value := res.Get("category.id"); value.Exists() && !data.Id.IsNull() {
				data.Id = types.StringValue(value.String())
			} else {
				data.Id = types.StringNull()
			}
			if value := res.Get("reputation"); value.Exists() && !data.Reputation.IsNull() {
				data.Reputation = types.StringValue(value.String())
			} else {
				data.Reputation = types.StringNull()
			}
			(*parent).UrlCategories[i] = data
		}
		applicationsArray := res.Get("applications.applications")
		for i := 0; i < len(data.Applications); i++ {
			keys := [...]string{"id"}
			keyValues := [...]string{data.Applications[i].Id.ValueString()}

			parent := &data
			data := (*parent).Applications[i]
			var res gjson.Result

			applicationsArray.ForEach(
				func(_, v gjson.Result) bool {
					found := false
					for ik := range keys {
						if v.Get(keys[ik]).String() != keyValues[ik] {
							found = false
							break
						}
						found = true
					}
					if found {
						res = v
						return false
					}
					return true
				},
			)
			if !res.Exists() {
				tflog.Debug(ctx, fmt.Sprintf("removing Applications[%d] = %+v",
					i,
					(*parent).Applications[i],
				))
				(*parent).Applications = slices.Delete((*parent).Applications, i, i+1)
				i--

				continue
			}
			if value := res.Get("id"); value.Exists() && !data.Id.IsNull() {
				data.Id = types.StringValue(value.String())
			} else {
				data.Id = types.StringNull()
			}
			if value := res.Get("type"); value.Exists() && !data.Type.IsNull() {
				data.Type = types.StringValue(value.String())
			} else {
				data.Type = types.StringNull()
			}
			(*parent).Applications[i] = data
		}
		applicationFiltersArray := res.Get("applications.applicationFilters")
		for i := 0; i < len(data.ApplicationFilters); i++ {
			keys := [...]string{"id"}
			keyValues := [...]string{data.ApplicationFilters[i].Id.ValueString()}

			parent := &data
			data := (*parent).ApplicationFilters[i]
			var res gjson.Result

			applicationFiltersArray.ForEach(
				func(_, v gjson.Result) bool {
					found := false
					for ik := range keys {
						if v.Get(keys[ik]).String() != keyValues[ik] {
							found = false
							break
						}
						found = true
					}
					if found {
						res = v
						return false
					}
					return true
				},
			)
			if !res.Exists() {
				tflog.Debug(ctx, fmt.Sprintf("removing ApplicationFilters[%d] = %+v",
					i,
					(*parent).ApplicationFilters[i],
				))
				(*parent).ApplicationFilters = slices.Delete((*parent).ApplicationFilters, i, i+1)
				i--

				continue
			}
			if value := res.Get("id"); value.Exists() && !data.Id.IsNull() {
				data.Id = types.StringValue(value.String())
			} else {
				data.Id = types.StringNull()
			}
			if value := res.Get("type"); value.Exists() && !data.Type.IsNull() {
				data.Type = types.StringValue(value.String())
			} else {
				data.Type = types.StringNull()
			}
			(*parent).ApplicationFilters[i] = data
		}
		externalCertificatesArray := res.Get("externalCertificates.objects")
		for i := 0; i < len(data.ExternalCertificates); i++ {
			keys := [...]string{"id"}
			keyValues := [...]string{data.ExternalCertificates[i].Id.ValueString()}

			parent := &data
			data := (*parent).ExternalCertificates[i]
			var res gjson.Result

			externalCertificatesArray.ForEach(
				func(_, v gjson.Result) bool {
					found := false
					for ik := range keys {
						if v.Get(keys[ik]).String() != keyValues[ik] {
							found = false
							break
						}
						found = true
					}
					if found {
						res = v
						return false
					}
					return true
				},
			)
			if !res.Exists() {
				tflog.Debug(ctx, fmt.Sprintf("removing ExternalCertificates[%d] = %+v",
					i,
					(*parent).ExternalCertificates[i],
				))
				(*parent).ExternalCertificates = slices.Delete((*parent).ExternalCertificates, i, i+1)
				i--

				continue
			}
			if value := res.Get("id"); value.Exists() && !data.Id.IsNull() {
				data.Id = types.StringValue(value.String())
			} else {
				data.Id = types.StringNull()
			}
			if value := res.Get("type"); value.Exists() && !data.Type.IsNull() {
				data.Type = types.StringValue(value.String())
			} else {
				data.Type = types.StringNull()
			}
			(*parent).ExternalCertificates[i] = data
		}
		internalCasArray := res.Get("decryptionCerts.objects")
		for i := 0; i < len(data.InternalCas); i++ {
			keys := [...]string{"id"}
			keyValues := [...]string{data.InternalCas[i].Id.ValueString()}

			parent := &data
			data := (*parent).InternalCas[i]
			var res gjson.Result

			internalCasArray.ForEach(
				func(_, v gjson.Result) bool {
					found := false
					for ik := range keys {
						if v.Get(keys[ik]).String() != keyValues[ik] {
							found = false
							break
						}
						found = true
					}
					if found {
						res = v
						return false
					}
					return true
				},
			)
			if !res.Exists() {
				tflog.Debug(ctx, fmt.Sprintf("removing InternalCas[%d] = %+v",
					i,
					(*parent).InternalCas[i],
				))
				(*parent).InternalCas = slices.Delete((*parent).InternalCas, i, i+1)
				i--

				continue
			}
			if value := res.Get("id"); value.Exists() && !data.Id.IsNull() {
				data.Id = types.StringValue(value.String())
			} else {
				data.Id = types.StringNull()
			}
			if value := res.Get("type"); value.Exists() && !data.Type.IsNull() {
				data.Type = types.StringValue(value.String())
			} else {
				data.Type = types.StringNull()
			}
			(*parent).InternalCas[i] = data
		}
		internalCertsArray := res.Get("internalCerts.objects")
		for i := 0; i < len(data.InternalCerts); i++ {
			keys := [...]string{"id"}
			keyValues := [...]string{data.InternalCerts[i].Id.ValueString()}

			parent := &data
			data := (*parent).InternalCerts[i]
			var res gjson.Result

			internalCertsArray.ForEach(
				func(_, v gjson.Result) bool {
					found := false
					for ik := range keys {
						if v.Get(keys[ik]).String() != keyValues[ik] {
							found = false
							break
						}
						found = true
					}
					if found {
						res = v
						return false
					}
					return true
				},
			)
			if !res.Exists() {
				tflog.Debug(ctx, fmt.Sprintf("removing InternalCerts[%d] = %+v",
					i,
					(*parent).InternalCerts[i],
				))
				(*parent).InternalCerts = slices.Delete((*parent).InternalCerts, i, i+1)
				i--

				continue
			}
			if value := res.Get("id"); value.Exists() && !data.Id.IsNull() {
				data.Id = types.StringValue(value.String())
			} else {
				data.Id = types.StringNull()
			}
			if value := res.Get("type"); value.Exists() && !data.Type.IsNull() {
				data.Type = types.StringValue(value.String())
			} else {
				data.Type = types.StringNull()
			}
			(*parent).InternalCerts[i] = data
		}
		cipherSuiteListsArray := res.Get("cipherSuiteLists.objects")
		for i := 0; i < len(data.CipherSuiteLists); i++ {
			keys := [...]string{"id"}
			keyValues := [...]string{data.CipherSuiteLists[i].Id.ValueString()}

			parent := &data
			data := (*parent).CipherSuiteLists[i]
			var res gjson.Result

			cipherSuiteListsArray.ForEach(
				func(_, v gjson.Result) bool {
					found := false
					for ik := range keys {
						if v.Get(keys[ik]).String() != keyValues[ik] {
							found = false
							break
						}
						found = true
					}
					if found {
						res = v
						return false
					}
					return true
				},
			)
			if !res.Exists() {
				tflog.Debug(ctx, fmt.Sprintf("removing CipherSuiteLists[%d] = %+v",
					i,
					(*parent).CipherSuiteLists[i],
				))
				(*parent).CipherSuiteLists = slices.Delete((*parent).CipherSuiteLists, i, i+1)
				i--

				continue
			}
			if value := res.Get("id"); value.Exists() && !data.Id.IsNull() {
				data.Id = types.StringValue(value.String())
			} else {
				data.Id = types.StringNull()
			}
			if value := res.Get("type"); value.Exists() && !data.Type.IsNull() {
				data.Type = types.StringValue(value.String())
			} else {
				data.Type = types.StringNull()
			}
			(*parent).CipherSuiteLists[i] = data
		}
		issuerDnObjectsArray := res.Get("issuerDNs.objects")
		for i := 0; i < len(data.IssuerDnObjects); i++ {
			keys := [...]string{"id"}
			keyValues := [...]string{data.IssuerDnObjects[i].Id.ValueString()}

			parent := &data
			data := (*parent).IssuerDnObjects[i]
			var res gjson.Result

			issuerDnObjectsArray.ForEach(
				func(_, v gjson.Result) bool {
					found := false
					for ik := range keys {
						if v.Get(keys[ik]).String() != keyValues[ik] {
							found = false
							break
						}
						found = true
					}
					if found {
						res = v
						return false
					}
					return true
				},
			)
			if !res.Exists() {
				tflog.Debug(ctx, fmt.Sprintf("removing IssuerDnObjects[%d] = %+v",
					i,
					(*parent).IssuerDnObjects[i],
				))
				(*parent).IssuerDnObjects = slices.Delete((*parent).IssuerDnObjects, i, i+1)
				i--

				continue
			}
			if value := res.Get("id"); value.Exists() && !data.Id.IsNull() {
				data.Id = types.StringValue(value.String())
			} else {
				data.Id = types.StringNull()
			}
			if value := res.Get("type"); value.Exists() && !data.Type.IsNull() {
				data.Type = types.StringValue(value.String())
			} else {
				data.Type = types.StringNull()
			}
			(*parent).IssuerDnObjects[i] = data
		}
		subjectDnObjectsArray := res.Get("subjectDNs.objects")
		for i := 0; i < len(data.SubjectDnObjects); i++ {
			keys := [...]string{"id"}
			keyValues := [...]string{data.SubjectDnObjects[i].Id.ValueString()}

			parent := &data
			data := (*parent).SubjectDnObjects[i]
			var res gjson.Result

			subjectDnObjectsArray.ForEach(
				func(_, v gjson.Result) bool {
					found := false
					for ik := range keys {
						if v.Get(keys[ik]).String() != keyValues[ik] {
							found = false
							break
						}
						found = true
					}
					if found {
						res = v
						return false
					}
					return true
				},
			)
			if !res.Exists() {
				tflog.Debug(ctx, fmt.Sprintf("removing SubjectDnObjects[%d] = %+v",
					i,
					(*parent).SubjectDnObjects[i],
				))
				(*parent).SubjectDnObjects = slices.Delete((*parent).SubjectDnObjects, i, i+1)
				i--

				continue
			}
			if value := res.Get("id"); value.Exists() && !data.Id.IsNull() {
				data.Id = types.StringValue(value.String())
			} else {
				data.Id = types.StringNull()
			}
			if value := res.Get("type"); value.Exists() && !data.Type.IsNull() {
				data.Type = types.StringValue(value.String())
			} else {
				data.Type = types.StringNull()
			}
			(*parent).SubjectDnObjects[i] = data
		}
		issuerDnLiteralsArray := res.Get("issuerDNs.literals")
		for i := 0; i < len(data.IssuerDnLiterals); i++ {
			keys := [...]string{"value"}
			keyValues := [...]string{data.IssuerDnLiterals[i].Value.ValueString()}

			parent := &data
			data := (*parent).IssuerDnLiterals[i]
			var res gjson.Result

			issuerDnLiteralsArray.ForEach(
				func(_, v gjson.Result) bool {
					found := false
					for ik := range keys {
						if v.Get(keys[ik]).String() != keyValues[ik] {
							found = false
							break
						}
						found = true
					}
					if found {
						res = v
						return false
					}
					return true
				},
			)
			if !res.Exists() {
				tflog.Debug(ctx, fmt.Sprintf("removing IssuerDnLiterals[%d] = %+v",
					i,
					(*parent).IssuerDnLiterals[i],
				))
				(*parent).IssuerDnLiterals = slices.Delete((*parent).IssuerDnLiterals, i, i+1)
				i--

				continue
			}
			if value := res.Get("value"); value.Exists() && !data.Value.IsNull() {
				data.Value = types.StringValue(value.String())
			} else {
				data.Value = types.StringNull()
			}
			(*parent).IssuerDnLiterals[i] = data
		}
		subjectDnLiteralsArray := res.Get("subjectDNs.literals")
		for i := 0; i < len(data.SubjectDnLiterals); i++ {
			keys := [...]string{"value"}
			keyValues := [...]string{data.SubjectDnLiterals[i].Value.ValueString()}

			parent := &data
			data := (*parent).SubjectDnLiterals[i]
			var res gjson.Result

			subjectDnLiteralsArray.ForEach(
				func(_, v gjson.Result) bool {
					found := false
					for ik := range keys {
						if v.Get(keys[ik]).String() != keyValues[ik] {
							found = false
							break
						}
						found = true
					}
					if found {
						res = v
						return false
					}
					return true
				},
			)
			if !res.Exists() {
				tflog.Debug(ctx, fmt.Sprintf("removing SubjectDnLiterals[%d] = %+v",
					i,
					(*parent).SubjectDnLiterals[i],
				))
				(*parent).SubjectDnLiterals = slices.Delete((*parent).SubjectDnLiterals, i, i+1)
				i--

				continue
			}
			if value := res.Get("value"); value.Exists() && !data.Value.IsNull() {
				data.Value = types.StringValue(value.String())
			} else {
				data.Value = types.StringNull()
			}
			(*parent).SubjectDnLiterals[i] = data
		}
		(*parent).Rules[i] = data
	}
}

// End of section. //template:end fromBodyPartial

// Section below is generated&owned by "gen/generator.go". //template:begin fromBodyUnknowns

// fromBodyUnknowns updates the Unknown Computed tfstate values from a JSON.
// Known values are not changed (usual for Computed attributes with UseStateForUnknown or with Default).
func (data *DecryptionPolicy) fromBodyUnknowns(ctx context.Context, res gjson.Result) {
	if data.Type.IsUnknown() {
		if value := res.Get("type"); value.Exists() {
			data.Type = types.StringValue(value.String())
		} else {
			data.Type = types.StringNull()
		}
	}
	rulesArray := res.Get("dummy_rules").Array()
	for i := range data.Rules {
		var r gjson.Result
		if i < len(rulesArray) {
			r = rulesArray[i]
		}
		if v := data.Rules[i]; v.Id.IsUnknown() {
			if value := r.Get("id"); value.Exists() {
				v.Id = types.StringValue(value.String())
			} else {
				v.Id = types.StringNull()
			}
			data.Rules[i] = v
		}
	}
}

// End of section. //template:end fromBodyUnknowns

// Section below is generated&owned by "gen/generator.go". //template:begin Clone

// End of section. //template:end Clone

// Section below is generated&owned by "gen/generator.go". //template:begin toBodyNonBulk

// End of section. //template:end toBodyNonBulk

// Section below is generated&owned by "gen/generator.go". //template:begin findObjectsToBeReplaced

// End of section. //template:end findObjectsToBeReplaced

// Section below is generated&owned by "gen/generator.go". //template:begin clearItemIds

// End of section. //template:end clearItemIds

// Section below is generated&owned by "gen/generator.go". //template:begin toBodyPutDelete

// End of section. //template:end toBodyPutDelete

// Section below is generated&owned by "gen/generator.go". //template:begin adjustBody

// End of section. //template:end adjustBody

// Section below is generated&owned by "gen/generator.go". //template:begin adjustBodyBulk

// End of section. //template:end adjustBodyBulk

// Section below is generated&owned by "gen/generator.go". //template:begin toBodyOverrides

// End of section. //template:end toBodyOverrides

// Section below is generated&owned by "gen/generator.go". //template:begin synthesizeOverrides

// End of section. //template:end synthesizeOverrides
