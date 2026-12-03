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

import (
	"context"
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"sync"

	"github.com/CiscoDevNet/terraform-provider-fmc/internal/provider/helpers"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/netascode/go-fmc"
	"github.com/tidwall/gjson"
	"github.com/tidwall/sjson"
)

// Section below is generated&owned by "gen/generator.go". //template:begin model

// Ensure provider defined types fully satisfy framework interfaces
var (
	_ resource.Resource                = &DecryptionPolicyResource{}
	_ resource.ResourceWithImportState = &DecryptionPolicyResource{}
)

func NewDecryptionPolicyResource() resource.Resource {
	return &DecryptionPolicyResource{}
}

type DecryptionPolicyResource struct {
	client *fmc.Client
}

func (r *DecryptionPolicyResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_decryption_policy"
}

func (r *DecryptionPolicyResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		// This description is used by the documentation generator and the language server.
		MarkdownDescription: helpers.NewAttributeDescription("This resource manages a Decryption Policy (expert mode) with its Rules.").String,

		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				MarkdownDescription: "Id of the object",
				Computed:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"domain": schema.StringAttribute{
				MarkdownDescription: "Name of the FMC domain",
				Optional:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"name": schema.StringAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Name of the Decryption Policy.").String,
				Required:            true,
			},
			"type": schema.StringAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Type of the object; this value is always 'DecryptionPolicy'.").String,
				Computed:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"description": schema.StringAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Description of the Decryption Policy.").String,
				Optional:            true,
			},
			"mode": schema.StringAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Policy mode. Rules are only available in EXPERT mode.").AddStringEnumDescription("EXPERT", "STANDARD").AddDefaultValueDescription("EXPERT").String,
				Optional:            true,
				Computed:            true,
				Validators: []validator.String{
					stringvalidator.OneOf("EXPERT", "STANDARD"),
				},
				Default: stringdefault.StaticString("EXPERT"),
			},
			"default_action": schema.StringAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Default action for traffic that matches no rule.").AddStringEnumDescription("DO_NOT_DECRYPT", "BLOCK", "BLOCK_WITH_RESET").String,
				Optional:            true,
				Validators: []validator.String{
					stringvalidator.OneOf("DO_NOT_DECRYPT", "BLOCK", "BLOCK_WITH_RESET"),
				},
			},
			"default_action_log": schema.StringAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Logging of the default action.").AddStringEnumDescription("LOG_FLOW_END", "LOG_NONE").String,
				Optional:            true,
				Validators: []validator.String{
					stringvalidator.OneOf("LOG_FLOW_END", "LOG_NONE"),
				},
			},
			"undecryptable_decryption_errors": schema.StringAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Action for undecryptable traffic: decryption errors.").AddStringEnumDescription("BLOCK", "BLOCK_WITH_RESET").String,
				Optional:            true,
				Validators: []validator.String{
					stringvalidator.OneOf("BLOCK", "BLOCK_WITH_RESET"),
				},
			},
			"undecryptable_ssl_v2_session": schema.StringAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Action for undecryptable traffic: ssl v2 session.").AddStringEnumDescription("INHERIT_DEFAULT_ACTION", "DO_NOT_DECRYPT", "BLOCK", "BLOCK_WITH_RESET").String,
				Optional:            true,
				Validators: []validator.String{
					stringvalidator.OneOf("INHERIT_DEFAULT_ACTION", "DO_NOT_DECRYPT", "BLOCK", "BLOCK_WITH_RESET"),
				},
			},
			"undecryptable_unknown_cipher_suite": schema.StringAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Action for undecryptable traffic: unknown cipher suite.").AddStringEnumDescription("INHERIT_DEFAULT_ACTION", "DO_NOT_DECRYPT", "BLOCK", "BLOCK_WITH_RESET").String,
				Optional:            true,
				Validators: []validator.String{
					stringvalidator.OneOf("INHERIT_DEFAULT_ACTION", "DO_NOT_DECRYPT", "BLOCK", "BLOCK_WITH_RESET"),
				},
			},
			"undecryptable_compressed_session": schema.StringAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Action for undecryptable traffic: compressed session.").AddStringEnumDescription("INHERIT_DEFAULT_ACTION", "DO_NOT_DECRYPT", "BLOCK", "BLOCK_WITH_RESET").String,
				Optional:            true,
				Validators: []validator.String{
					stringvalidator.OneOf("INHERIT_DEFAULT_ACTION", "DO_NOT_DECRYPT", "BLOCK", "BLOCK_WITH_RESET"),
				},
			},
			"undecryptable_handshake_errors": schema.StringAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Action for undecryptable traffic: handshake errors.").AddStringEnumDescription("INHERIT_DEFAULT_ACTION", "DO_NOT_DECRYPT", "BLOCK", "BLOCK_WITH_RESET").String,
				Optional:            true,
				Validators: []validator.String{
					stringvalidator.OneOf("INHERIT_DEFAULT_ACTION", "DO_NOT_DECRYPT", "BLOCK", "BLOCK_WITH_RESET"),
				},
			},
			"undecryptable_unsupported_cipher_suite": schema.StringAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Action for undecryptable traffic: unsupported cipher suite.").AddStringEnumDescription("INHERIT_DEFAULT_ACTION", "DO_NOT_DECRYPT", "BLOCK", "BLOCK_WITH_RESET").String,
				Optional:            true,
				Validators: []validator.String{
					stringvalidator.OneOf("INHERIT_DEFAULT_ACTION", "DO_NOT_DECRYPT", "BLOCK", "BLOCK_WITH_RESET"),
				},
			},
			"undecryptable_session_not_cached": schema.StringAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Action for undecryptable traffic: session not cached.").AddStringEnumDescription("INHERIT_DEFAULT_ACTION", "DO_NOT_DECRYPT", "BLOCK", "BLOCK_WITH_RESET").String,
				Optional:            true,
				Validators: []validator.String{
					stringvalidator.OneOf("INHERIT_DEFAULT_ACTION", "DO_NOT_DECRYPT", "BLOCK", "BLOCK_WITH_RESET"),
				},
			},
			"tls13_decryption": schema.BoolAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Decrypt TLS 1.3 traffic.").String,
				Optional:            true,
			},
			"quic_decryption": schema.BoolAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Decrypt QUIC traffic.").String,
				Optional:            true,
			},
			"strip_http3": schema.BoolAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Strip HTTP/3 advertisements.").String,
				Optional:            true,
			},
			"adaptive_probe": schema.BoolAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Use adaptive probing.").String,
				Optional:            true,
			},
			"disallow_untrusted_issuer_resign": schema.BoolAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Do not re-sign certificates of untrusted issuers.").String,
				Optional:            true,
			},
			"block_extensions": schema.SetAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("TLS extension numbers to block.").String,
				ElementType:         types.Int64Type,
				Optional:            true,
			},
			"log_end": schema.BoolAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Log connection end for policy level events.").String,
				Optional:            true,
			},
			"send_events": schema.BoolAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Send events to the FMC.").String,
				Optional:            true,
			},
			"trusted_cas": schema.SetNestedAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Trusted CA certificates (External CA objects) used by the policy.").String,
				Optional:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Id of the External CA certificate object.").String,
							Required:            true,
						},
						"type": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Type of the object.").String,
							Required:            true,
						},
					},
				},
			},
			"rules": schema.ListNestedAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Ordered list of Rules.").String,
				Optional:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Id of the Decryption Rule.").String,
							Computed:            true,
						},
						"name": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Name of the Decryption Rule.").String,
							Required:            true,
						},
						"enabled": schema.BoolAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Enable rule.").AddDefaultValueDescription("true").String,
							Optional:            true,
							Computed:            true,
							Default:             booldefault.StaticBool(true),
						},
						"rule_action": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Action of the rule.").AddStringEnumDescription("DECRYPT_RESIGN", "DECRYPT_KNOWN_KEY", "DECRYPT_REPLACE_CERT", "DO_NOT_DECRYPT", "BLOCK", "BLOCK_WITH_RESET", "MONITOR").String,
							Required:            true,
							Validators: []validator.String{
								stringvalidator.OneOf("DECRYPT_RESIGN", "DECRYPT_KNOWN_KEY", "DECRYPT_REPLACE_CERT", "DO_NOT_DECRYPT", "BLOCK", "BLOCK_WITH_RESET", "MONITOR"),
							},
						},
						"replace_public_key": schema.BoolAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Only replace the public key of the certificate (DECRYPT_RESIGN).").AddDefaultValueDescription("false").String,
							Optional:            true,
							Computed:            true,
							Default:             booldefault.StaticBool(false),
						},
						"client_threat": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Client threat level to match.").AddStringEnumDescription("ANY", "VERY_LOW", "LOW", "MEDIUM", "HIGH", "VERY_HIGH").String,
							Optional:            true,
							Validators: []validator.String{
								stringvalidator.OneOf("ANY", "VERY_LOW", "LOW", "MEDIUM", "HIGH", "VERY_HIGH"),
							},
						},
						"log_end": schema.BoolAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Log connection end.").AddDefaultValueDescription("false").String,
							Optional:            true,
							Computed:            true,
							Default:             booldefault.StaticBool(false),
						},
						"send_events": schema.BoolAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Send events to the FMC.").AddDefaultValueDescription("false").String,
							Optional:            true,
							Computed:            true,
							Default:             booldefault.StaticBool(false),
						},
						"tls_sslv3": schema.BoolAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Match SSLV3 traffic.").String,
							Optional:            true,
						},
						"tls_tls10": schema.BoolAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Match TLS10 traffic.").String,
							Optional:            true,
						},
						"tls_tls11": schema.BoolAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Match TLS11 traffic.").String,
							Optional:            true,
						},
						"tls_tls12": schema.BoolAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Match TLS12 traffic.").String,
							Optional:            true,
						},
						"tls_tls13": schema.BoolAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Match TLS13 traffic.").String,
							Optional:            true,
						},
						"certificate_status_valid": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Match certificates by status: valid.").AddStringEnumDescription("YES", "NO", "ANY").String,
							Optional:            true,
							Validators: []validator.String{
								stringvalidator.OneOf("YES", "NO", "ANY"),
							},
						},
						"certificate_status_server_mismatch": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Match certificates by status: server mismatch.").AddStringEnumDescription("YES", "NO", "ANY").String,
							Optional:            true,
							Validators: []validator.String{
								stringvalidator.OneOf("YES", "NO", "ANY"),
							},
						},
						"certificate_status_expired": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Match certificates by status: expired.").AddStringEnumDescription("YES", "NO", "ANY").String,
							Optional:            true,
							Validators: []validator.String{
								stringvalidator.OneOf("YES", "NO", "ANY"),
							},
						},
						"certificate_status_invalid_issuer": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Match certificates by status: invalid issuer.").AddStringEnumDescription("YES", "NO", "ANY").String,
							Optional:            true,
							Validators: []validator.String{
								stringvalidator.OneOf("YES", "NO", "ANY"),
							},
						},
						"certificate_status_invalid_crl": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Match certificates by status: invalid crl.").AddStringEnumDescription("YES", "NO", "ANY").String,
							Optional:            true,
							Validators: []validator.String{
								stringvalidator.OneOf("YES", "NO", "ANY"),
							},
						},
						"certificate_status_invalid_signature": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Match certificates by status: invalid signature.").AddStringEnumDescription("YES", "NO", "ANY").String,
							Optional:            true,
							Validators: []validator.String{
								stringvalidator.OneOf("YES", "NO", "ANY"),
							},
						},
						"certificate_status_self_signed": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Match certificates by status: self signed.").AddStringEnumDescription("YES", "NO", "ANY").String,
							Optional:            true,
							Validators: []validator.String{
								stringvalidator.OneOf("YES", "NO", "ANY"),
							},
						},
						"certificate_status_revoked": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Match certificates by status: revoked.").AddStringEnumDescription("YES", "NO", "ANY").String,
							Optional:            true,
							Validators: []validator.String{
								stringvalidator.OneOf("YES", "NO", "ANY"),
							},
						},
						"certificate_status_invalid_certificate": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Match certificates by status: invalid certificate.").AddStringEnumDescription("YES", "NO", "ANY").String,
							Optional:            true,
							Validators: []validator.String{
								stringvalidator.OneOf("YES", "NO", "ANY"),
							},
						},
						"certificate_status_not_yet_valid": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Match certificates by status: not yet valid.").AddStringEnumDescription("YES", "NO", "ANY").String,
							Optional:            true,
							Validators: []validator.String{
								stringvalidator.OneOf("YES", "NO", "ANY"),
							},
						},
						"source_zones": schema.SetNestedAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Source zones or interface groups.").String,
							Optional:            true,
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"id": schema.StringAttribute{
										MarkdownDescription: helpers.NewAttributeDescription("Id of the object.").String,
										Required:            true,
									},
									"type": schema.StringAttribute{
										MarkdownDescription: helpers.NewAttributeDescription("Type of the object.").String,
										Required:            true,
									},
								},
							},
						},
						"destination_zones": schema.SetNestedAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Destination zones or interface groups.").String,
							Optional:            true,
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"id": schema.StringAttribute{
										MarkdownDescription: helpers.NewAttributeDescription("Id of the object.").String,
										Required:            true,
									},
									"type": schema.StringAttribute{
										MarkdownDescription: helpers.NewAttributeDescription("Type of the object.").String,
										Required:            true,
									},
								},
							},
						},
						"source_network_objects": schema.SetNestedAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Source network objects (Host, Network, Range, FQDN, Network Group, Country, Continent, Geolocation).").String,
							Optional:            true,
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"id": schema.StringAttribute{
										MarkdownDescription: helpers.NewAttributeDescription("Id of the object.").String,
										Required:            true,
									},
									"type": schema.StringAttribute{
										MarkdownDescription: helpers.NewAttributeDescription("Type of the object.").String,
										Required:            true,
									},
								},
							},
						},
						"destination_network_objects": schema.SetNestedAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Destination network objects.").String,
							Optional:            true,
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"id": schema.StringAttribute{
										MarkdownDescription: helpers.NewAttributeDescription("Id of the object.").String,
										Required:            true,
									},
									"type": schema.StringAttribute{
										MarkdownDescription: helpers.NewAttributeDescription("Type of the object.").String,
										Required:            true,
									},
								},
							},
						},
						"source_network_literals": schema.SetNestedAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Source networks (literally specified).").String,
							Optional:            true,
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"value": schema.StringAttribute{
										MarkdownDescription: helpers.NewAttributeDescription("IP address or network in CIDR format.").String,
										Optional:            true,
									},
								},
							},
						},
						"destination_network_literals": schema.SetNestedAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Destination networks (literally specified).").String,
							Optional:            true,
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"value": schema.StringAttribute{
										MarkdownDescription: helpers.NewAttributeDescription("IP address or network in CIDR format.").String,
										Optional:            true,
									},
								},
							},
						},
						"source_port_objects": schema.SetNestedAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Source port objects.").String,
							Optional:            true,
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"id": schema.StringAttribute{
										MarkdownDescription: helpers.NewAttributeDescription("Id of the object.").String,
										Required:            true,
									},
									"type": schema.StringAttribute{
										MarkdownDescription: helpers.NewAttributeDescription("Type of the object.").String,
										Required:            true,
									},
								},
							},
						},
						"destination_port_objects": schema.SetNestedAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Destination port objects.").String,
							Optional:            true,
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"id": schema.StringAttribute{
										MarkdownDescription: helpers.NewAttributeDescription("Id of the object.").String,
										Required:            true,
									},
									"type": schema.StringAttribute{
										MarkdownDescription: helpers.NewAttributeDescription("Type of the object.").String,
										Required:            true,
									},
								},
							},
						},
						"source_port_literals": schema.SetNestedAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Source ports (literally specified).").String,
							Optional:            true,
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"protocol": schema.StringAttribute{
										MarkdownDescription: helpers.NewAttributeDescription("IANA protocol number.").String,
										Required:            true,
									},
									"port": schema.StringAttribute{
										MarkdownDescription: helpers.NewAttributeDescription("Port number.").String,
										Optional:            true,
									},
								},
							},
						},
						"destination_port_literals": schema.SetNestedAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Destination ports (literally specified).").String,
							Optional:            true,
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"protocol": schema.StringAttribute{
										MarkdownDescription: helpers.NewAttributeDescription("IANA protocol number.").String,
										Required:            true,
									},
									"port": schema.StringAttribute{
										MarkdownDescription: helpers.NewAttributeDescription("Port number.").String,
										Optional:            true,
									},
								},
							},
						},
						"vlan_tag_objects": schema.SetNestedAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("VLAN tag objects.").String,
							Optional:            true,
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"id": schema.StringAttribute{
										MarkdownDescription: helpers.NewAttributeDescription("Id of the object.").String,
										Required:            true,
									},
									"type": schema.StringAttribute{
										MarkdownDescription: helpers.NewAttributeDescription("Type of the object.").String,
										Required:            true,
									},
								},
							},
						},
						"vlan_tag_literals": schema.SetNestedAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("VLAN tags (literally specified).").String,
							Optional:            true,
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"start_tag": schema.StringAttribute{
										MarkdownDescription: helpers.NewAttributeDescription("Start of the VLAN range.").String,
										Optional:            true,
									},
									"end_tag": schema.StringAttribute{
										MarkdownDescription: helpers.NewAttributeDescription("End of the VLAN range.").String,
										Required:            true,
									},
								},
							},
						},
						"url_objects": schema.SetNestedAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("URL objects and URL groups.").String,
							Optional:            true,
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"id": schema.StringAttribute{
										MarkdownDescription: helpers.NewAttributeDescription("Id of the object.").String,
										Required:            true,
									},
									"type": schema.StringAttribute{
										MarkdownDescription: helpers.NewAttributeDescription("Type of the object.").String,
										Required:            true,
									},
								},
							},
						},
						"url_literals": schema.SetNestedAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("URLs (literally specified).").String,
							Optional:            true,
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"url": schema.StringAttribute{
										MarkdownDescription: helpers.NewAttributeDescription("URL such as https://www.example.com/app").String,
										Required:            true,
									},
								},
							},
						},
						"url_categories": schema.SetNestedAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("URL categories with reputation.").String,
							Optional:            true,
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"id": schema.StringAttribute{
										MarkdownDescription: helpers.NewAttributeDescription("Id of the URL category.").String,
										Required:            true,
									},
									"reputation": schema.StringAttribute{
										MarkdownDescription: helpers.NewAttributeDescription("Reputation applicable to the URL category.").AddStringEnumDescription("ANY_EXCEPT_UNKNOWN", "TRUSTED", "FAVORABLE", "NEUTRAL", "QUESTIONABLE", "UNTRUSTED", "ANY_AND_UNKNOWN", "TRUSTED_AND_UNKNOWN", "FAVORABLE_AND_UNKNOWN", "NEUTRAL_AND_UNKNOWN", "QUESTIONABLE_AND_UNKNOWN", "UNTRUSTED_AND_UNKNOWN").String,
										Optional:            true,
										Validators: []validator.String{
											stringvalidator.OneOf("ANY_EXCEPT_UNKNOWN", "TRUSTED", "FAVORABLE", "NEUTRAL", "QUESTIONABLE", "UNTRUSTED", "ANY_AND_UNKNOWN", "TRUSTED_AND_UNKNOWN", "FAVORABLE_AND_UNKNOWN", "NEUTRAL_AND_UNKNOWN", "QUESTIONABLE_AND_UNKNOWN", "UNTRUSTED_AND_UNKNOWN"),
										},
									},
								},
							},
						},
						"applications": schema.SetNestedAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Applications.").String,
							Optional:            true,
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"id": schema.StringAttribute{
										MarkdownDescription: helpers.NewAttributeDescription("Id of the object.").String,
										Required:            true,
									},
									"type": schema.StringAttribute{
										MarkdownDescription: helpers.NewAttributeDescription("Type of the object.").String,
										Required:            true,
									},
								},
							},
						},
						"application_filters": schema.SetNestedAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Predefined application filter objects.").String,
							Optional:            true,
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"id": schema.StringAttribute{
										MarkdownDescription: helpers.NewAttributeDescription("Id of the object.").String,
										Required:            true,
									},
									"type": schema.StringAttribute{
										MarkdownDescription: helpers.NewAttributeDescription("Type of the object.").String,
										Required:            true,
									},
								},
							},
						},
						"external_certificates": schema.SetNestedAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("External certificate objects (server certificates to match).").String,
							Optional:            true,
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"id": schema.StringAttribute{
										MarkdownDescription: helpers.NewAttributeDescription("Id of the object.").String,
										Required:            true,
									},
									"type": schema.StringAttribute{
										MarkdownDescription: helpers.NewAttributeDescription("Type of the object.").String,
										Required:            true,
									},
								},
							},
						},
						"internal_cas": schema.SetNestedAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Internal CA objects used to re-sign (DECRYPT_RESIGN).").String,
							Optional:            true,
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"id": schema.StringAttribute{
										MarkdownDescription: helpers.NewAttributeDescription("Id of the object.").String,
										Required:            true,
									},
									"type": schema.StringAttribute{
										MarkdownDescription: helpers.NewAttributeDescription("Type of the object.").String,
										Required:            true,
									},
								},
							},
						},
						"internal_certs": schema.SetNestedAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Internal certificate objects (DECRYPT_KNOWN_KEY).").String,
							Optional:            true,
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"id": schema.StringAttribute{
										MarkdownDescription: helpers.NewAttributeDescription("Id of the object.").String,
										Required:            true,
									},
									"type": schema.StringAttribute{
										MarkdownDescription: helpers.NewAttributeDescription("Type of the object.").String,
										Required:            true,
									},
								},
							},
						},
						"cipher_suite_lists": schema.SetNestedAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Cipher suite list objects.").String,
							Optional:            true,
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"id": schema.StringAttribute{
										MarkdownDescription: helpers.NewAttributeDescription("Id of the object.").String,
										Required:            true,
									},
									"type": schema.StringAttribute{
										MarkdownDescription: helpers.NewAttributeDescription("Type of the object.").String,
										Required:            true,
									},
								},
							},
						},
						"issuer_dn_objects": schema.SetNestedAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Issuer distinguished name objects.").String,
							Optional:            true,
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"id": schema.StringAttribute{
										MarkdownDescription: helpers.NewAttributeDescription("Id of the object.").String,
										Required:            true,
									},
									"type": schema.StringAttribute{
										MarkdownDescription: helpers.NewAttributeDescription("Type of the object.").String,
										Required:            true,
									},
								},
							},
						},
						"subject_dn_objects": schema.SetNestedAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Subject distinguished name objects.").String,
							Optional:            true,
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"id": schema.StringAttribute{
										MarkdownDescription: helpers.NewAttributeDescription("Id of the object.").String,
										Required:            true,
									},
									"type": schema.StringAttribute{
										MarkdownDescription: helpers.NewAttributeDescription("Type of the object.").String,
										Required:            true,
									},
								},
							},
						},
						"issuer_dn_literals": schema.SetNestedAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Issuer distinguished names (literally specified).").String,
							Optional:            true,
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"value": schema.StringAttribute{
										MarkdownDescription: helpers.NewAttributeDescription("Distinguished name such as CN=*.example.com.").String,
										Optional:            true,
									},
								},
							},
						},
						"subject_dn_literals": schema.SetNestedAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Subject distinguished names (literally specified).").String,
							Optional:            true,
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"value": schema.StringAttribute{
										MarkdownDescription: helpers.NewAttributeDescription("Distinguished name such as CN=*.example.com.").String,
										Optional:            true,
									},
								},
							},
						},
					},
				},
			},
		},
	}
}

func (r *DecryptionPolicyResource) Configure(_ context.Context, req resource.ConfigureRequest, _ *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	r.client = req.ProviderData.(*FmcProviderData).Client
}

// End of section. //template:end model

func (r *DecryptionPolicyResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan DecryptionPolicy

	// Read plan
	diags := req.Plan.Get(ctx, &plan)
	if resp.Diagnostics.Append(diags...); resp.Diagnostics.HasError() {
		return
	}

	// Set request domain if provided
	reqMods := [](func(*fmc.Req)){}
	if !plan.Domain.IsNull() && plan.Domain.ValueString() != "" {
		reqMods = append(reqMods, fmc.DomainName(plan.Domain.ValueString()))
	}

	tflog.Debug(ctx, fmt.Sprintf("%s: Beginning Create", plan.Id.ValueString()))

	planBody := plan.toBody(ctx, DecryptionPolicy{})

	// The policy is created without rules, the rules follow one by one to keep their order
	body := planBody
	body, _ = sjson.Delete(body, "dummy_rules")

	res, err := r.client.Post(plan.getPath(), body, reqMods...)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Failed to configure object (POST), got error: %s, %s", err, res.String()))
		return
	}
	plan.Id = types.StringValue(res.Get("id").String())
	plan.fromBodyUnknowns(ctx, res)

	state := plan
	state.Rules = nil

	state, diags = r.updateSubresources(ctx, req.Plan, plan, planBody, tfsdk.State{}, state)
	resp.Diagnostics.Append(diags...)

	// On error we do Set anyway. Terraform taints our resource, and the next run is responsible to call Delete() for us.
	diags = resp.State.Set(ctx, &state)
	resp.Diagnostics.Append(diags...)

	tflog.Debug(ctx, fmt.Sprintf("%s: Create finished", state.Id.ValueString()))

	helpers.SetFlagImporting(ctx, false, resp.Private, &resp.Diagnostics)
}

func (r *DecryptionPolicyResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state DecryptionPolicy

	// Read state
	diags := req.State.Get(ctx, &state)
	if resp.Diagnostics.Append(diags...); resp.Diagnostics.HasError() {
		return
	}

	// Set request domain if provided
	reqMods := [](func(*fmc.Req)){}
	if !state.Domain.IsNull() && state.Domain.ValueString() != "" {
		reqMods = append(reqMods, fmc.DomainName(state.Domain.ValueString()))
	}

	tflog.Debug(ctx, fmt.Sprintf("%s: Beginning Read", state.Id.String()))

	urlPath := state.getPath() + "/" + url.QueryEscape(state.Id.ValueString())
	resGet, err := r.client.Get(urlPath, reqMods...)

	if err != nil && strings.Contains(err.Error(), "StatusCode 404") {
		resp.State.RemoveResource(ctx)
		return
	} else if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Failed to retrieve object (GET), got error: %s, %s", err, resGet.String()))
		return
	}

	// The policy object only links its rules, they are read separately (the API returns them in policy order)
	// The FMC returns wrong data when decryption rules of several policies are requested at the same time,
	// so these reads are serialized.
	decryptionRulesReadMutex.Lock()
	resRules, err := r.client.Get(urlPath+"/decryptionpolicyrules?expanded=true", reqMods...)
	decryptionRulesReadMutex.Unlock()
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Failed to retrieve rules (GET), got error: %s, %s", err, resRules.String()))
		return
	}

	replaceRules := resRules.Get("items").Raw
	if replaceRules == "" {
		replaceRules = "[]"
	}
	s, _ := sjson.SetRaw(resGet.String(), "dummy_rules", replaceRules)
	res := gjson.Parse(s)

	imp, diags := helpers.IsFlagImporting(ctx, req)
	if resp.Diagnostics.Append(diags...); resp.Diagnostics.HasError() {
		return
	}

	// After `terraform import` we switch to a full read.
	if imp {
		state.fromBody(ctx, res)
	} else {
		state.fromBodyPartial(ctx, res)
	}

	tflog.Debug(ctx, fmt.Sprintf("%s: Read finished successfully", state.Id.ValueString()))

	diags = resp.State.Set(ctx, &state)
	resp.Diagnostics.Append(diags...)

	helpers.SetFlagImporting(ctx, false, resp.Private, &resp.Diagnostics)
}

func (r *DecryptionPolicyResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state DecryptionPolicy

	// Read plan
	diags := req.Plan.Get(ctx, &plan)
	if resp.Diagnostics.Append(diags...); resp.Diagnostics.HasError() {
		return
	}

	// Read state
	diags = req.State.Get(ctx, &state)
	if resp.Diagnostics.Append(diags...); resp.Diagnostics.HasError() {
		return
	}

	// Set request domain if provided
	reqMods := [](func(*fmc.Req)){}
	if !plan.Domain.IsNull() && plan.Domain.ValueString() != "" {
		reqMods = append(reqMods, fmc.DomainName(plan.Domain.ValueString()))
	}

	tflog.Debug(ctx, fmt.Sprintf("%s: Beginning Update", plan.Id.ValueString()))

	planBody := plan.toBody(ctx, state)
	body := planBody
	body, _ = sjson.Delete(body, "dummy_rules")

	res, err := r.client.Put(plan.getPath()+"/"+url.QueryEscape(plan.Id.ValueString()), body, reqMods...)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Failed to configure object (PUT), got error: %s, %s", err, res.String()))
		return
	}
	plan.fromBodyUnknowns(ctx, res)

	// Most attributes are set as planned, except the rules which are rebuilt below
	orig := state
	state = plan
	state.Rules = orig.Rules

	state, diags = r.updateSubresources(ctx, req.Plan, plan, planBody, req.State, state)
	resp.Diagnostics.Append(diags...)

	tflog.Debug(ctx, fmt.Sprintf("%s: Update finished successfully", plan.Id.ValueString()))

	diags = resp.State.Set(ctx, &state)
	resp.Diagnostics.Append(diags...)
}

// Section below is generated&owned by "gen/generator.go". //template:begin delete

func (r *DecryptionPolicyResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state DecryptionPolicy

	// Read state
	diags := req.State.Get(ctx, &state)
	if resp.Diagnostics.Append(diags...); resp.Diagnostics.HasError() {
		return
	}

	// Set request domain if provided
	reqMods := [](func(*fmc.Req)){}
	if !state.Domain.IsNull() && state.Domain.ValueString() != "" {
		reqMods = append(reqMods, fmc.DomainName(state.Domain.ValueString()))
	}

	tflog.Debug(ctx, fmt.Sprintf("%s: Beginning Delete", state.Id.ValueString()))
	res, err := r.client.Delete(state.getPath()+"/"+url.QueryEscape(state.Id.ValueString()), reqMods...)
	if err != nil && !strings.Contains(err.Error(), "StatusCode 404") {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Failed to delete object (DELETE), got error: %s, %s", err, res.String()))
		return
	}

	tflog.Debug(ctx, fmt.Sprintf("%s: Delete finished successfully", state.Id.ValueString()))

	resp.State.RemoveResource(ctx)
}

// End of section. //template:end delete

// Section below is generated&owned by "gen/generator.go". //template:begin import
func (r *DecryptionPolicyResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	// Parse import ID
	var inputPattern = regexp.MustCompile(`^(?:(?P<domain>[^\s,]+),)?(?P<id>[^\s,]+?)$`)
	match := inputPattern.FindStringSubmatch(req.ID)
	if match == nil {
		errMsg := "Failed to parse import parameters.\nPlease provide import string in the following format: <domain>,<id>\n<domain> is optional. If not provided, `Global` is used implicitly and resource's `domain` attribute is not set.\n" + fmt.Sprintf("Got: %q", req.ID)
		resp.Diagnostics.AddError("Import error", errMsg)
		return
	}

	// Set domain, if provided
	if tmpDomain := match[inputPattern.SubexpIndex("domain")]; tmpDomain != "" {
		resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("domain"), tmpDomain)...)
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), match[inputPattern.SubexpIndex("id")])...)

	helpers.SetFlagImporting(ctx, true, resp.Private, &resp.Diagnostics)
}

// End of section. //template:end import

// updateSubresources returns a coherent state whether it fails or succeeds. Caller should always set that state
// into the Response (UpdateResponse, CreateResponse, ...), otherwise the API's UUIDs may go out-of-sync with
// terraform.tfstate, which is always a big user-facing problem.
//
// All rules are deleted and created again in plan order: the API appends new rules at the end and offers no
// positioning for decryption rules.
func (r *DecryptionPolicyResource) updateSubresources(ctx context.Context, tfsdkPlan tfsdk.Plan, plan DecryptionPolicy, planBody string, tfsdkState tfsdk.State, state DecryptionPolicy) (DecryptionPolicy, diag.Diagnostics) {
	var diags diag.Diagnostics

	// Set request domain if provided
	reqMods := [](func(*fmc.Req)){}
	if !plan.Domain.IsNull() && plan.Domain.ValueString() != "" {
		reqMods = append(reqMods, fmc.DomainName(plan.Domain.ValueString()))
	}

	if err := r.truncateRulesAt(ctx, &state, 0, reqMods...); err != nil {
		diags.AddError("Client Error", err.Error())
		return state, diags
	}

	if len(plan.Rules) == 0 {
		state.Rules = plan.Rules
		return state, diags
	}

	bodyRules := gjson.Parse(planBody).Get("dummy_rules").Array()
	if err := r.createRulesAt(ctx, plan, bodyRules, 0, &state, reqMods...); err != nil {
		diags.AddError("Client Error", err.Error())
	}

	return state, diags
}

func (r *DecryptionPolicyResource) truncateRulesAt(ctx context.Context, state *DecryptionPolicy, kept int, reqMods ...func(*fmc.Req)) error {
	baseUrl := state.getPath() + "/" + url.QueryEscape(state.Id.ValueString()) + "/decryptionpolicyrules/"

	for i := len(state.Rules) - 1; i >= kept; i-- {
		res, err := r.client.Delete(baseUrl+url.QueryEscape(state.Rules[i].Id.ValueString()), reqMods...)
		if err != nil && !strings.Contains(err.Error(), "StatusCode 404") {
			return fmt.Errorf("Failed to delete rule, got error: %v, %s", err, res.String())
		}

		state.Rules[i] = DecryptionPolicyRules{}
		state.Rules = state.Rules[:i]
	}

	return nil
}

func (r *DecryptionPolicyResource) createRulesAt(ctx context.Context, plan DecryptionPolicy, body []gjson.Result, startIndex int, state *DecryptionPolicy, reqMods ...func(*fmc.Req)) error {
	baseUrl := plan.getPath() + "/" + url.QueryEscape(plan.Id.ValueString()) + "/decryptionpolicyrules"

	for i := startIndex; i < len(plan.Rules); i++ {
		rule := body[i].String()
		rule, _ = sjson.Delete(rule, "id")

		res, err := r.client.Post(baseUrl, rule, reqMods...)
		if err != nil {
			return fmt.Errorf("Failed to create a rule (POST), got error: %v, %s", err, res.String())
		}

		item := plan.Rules[i]
		item.Id = types.StringValue(res.Get("id").String())

		if len(state.Rules) <= i {
			state.Rules = append(state.Rules, item)
		} else {
			state.Rules[i] = item
		}
	}

	return nil
}

// decryptionRulesReadMutex serializes the reads of decryption rules (see Read).
var decryptionRulesReadMutex sync.Mutex
