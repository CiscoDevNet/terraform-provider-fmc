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
	"net/url"

	"github.com/CiscoDevNet/terraform-provider-fmc/internal/provider/helpers"
	"github.com/hashicorp/terraform-plugin-framework-validators/datasourcevalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/netascode/go-fmc"
	"github.com/tidwall/gjson"
)

// End of section. //template:end imports

// Section below is generated&owned by "gen/generator.go". //template:begin model

// Ensure the implementation satisfies the expected interfaces.
var (
	_ datasource.DataSource              = &DecryptionPolicyDataSource{}
	_ datasource.DataSourceWithConfigure = &DecryptionPolicyDataSource{}
)

func NewDecryptionPolicyDataSource() datasource.DataSource {
	return &DecryptionPolicyDataSource{}
}

type DecryptionPolicyDataSource struct {
	client *fmc.Client
}

func (d *DecryptionPolicyDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_decryption_policy"
}

func (d *DecryptionPolicyDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		// This description is used by the documentation generator and the language server.
		MarkdownDescription: helpers.NewAttributeDescription("This data source reads the Decryption Policy.").String,

		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				MarkdownDescription: "Id of the object",
				Optional:            true,
				Computed:            true,
			},
			"domain": schema.StringAttribute{
				MarkdownDescription: "Name of the FMC domain",
				Optional:            true,
			},
			"name": schema.StringAttribute{
				MarkdownDescription: "Name of the Decryption Policy.",
				Optional:            true,
				Computed:            true,
			},
			"type": schema.StringAttribute{
				MarkdownDescription: "Type of the object; this value is always 'DecryptionPolicy'.",
				Computed:            true,
			},
			"description": schema.StringAttribute{
				MarkdownDescription: "Description of the Decryption Policy.",
				Computed:            true,
			},
			"mode": schema.StringAttribute{
				MarkdownDescription: "Policy mode. Rules are only available in EXPERT mode.",
				Computed:            true,
			},
			"default_action": schema.StringAttribute{
				MarkdownDescription: "Default action for traffic that matches no rule.",
				Computed:            true,
			},
			"default_action_log": schema.StringAttribute{
				MarkdownDescription: "Logging of the default action.",
				Computed:            true,
			},
			"undecryptable_decryption_errors": schema.StringAttribute{
				MarkdownDescription: "Action for undecryptable traffic: decryption errors.",
				Computed:            true,
			},
			"undecryptable_ssl_v2_session": schema.StringAttribute{
				MarkdownDescription: "Action for undecryptable traffic: ssl v2 session.",
				Computed:            true,
			},
			"undecryptable_unknown_cipher_suite": schema.StringAttribute{
				MarkdownDescription: "Action for undecryptable traffic: unknown cipher suite.",
				Computed:            true,
			},
			"undecryptable_compressed_session": schema.StringAttribute{
				MarkdownDescription: "Action for undecryptable traffic: compressed session.",
				Computed:            true,
			},
			"undecryptable_handshake_errors": schema.StringAttribute{
				MarkdownDescription: "Action for undecryptable traffic: handshake errors.",
				Computed:            true,
			},
			"undecryptable_unsupported_cipher_suite": schema.StringAttribute{
				MarkdownDescription: "Action for undecryptable traffic: unsupported cipher suite.",
				Computed:            true,
			},
			"undecryptable_session_not_cached": schema.StringAttribute{
				MarkdownDescription: "Action for undecryptable traffic: session not cached.",
				Computed:            true,
			},
			"tls13_decryption": schema.BoolAttribute{
				MarkdownDescription: "Decrypt TLS 1.3 traffic.",
				Computed:            true,
			},
			"quic_decryption": schema.BoolAttribute{
				MarkdownDescription: "Decrypt QUIC traffic.",
				Computed:            true,
			},
			"strip_http3": schema.BoolAttribute{
				MarkdownDescription: "Strip HTTP/3 advertisements.",
				Computed:            true,
			},
			"adaptive_probe": schema.BoolAttribute{
				MarkdownDescription: "Use adaptive probing.",
				Computed:            true,
			},
			"disallow_untrusted_issuer_resign": schema.BoolAttribute{
				MarkdownDescription: "Do not re-sign certificates of untrusted issuers.",
				Computed:            true,
			},
			"block_extensions": schema.SetAttribute{
				MarkdownDescription: "TLS extension numbers to block.",
				ElementType:         types.Int64Type,
				Computed:            true,
			},
			"log_end": schema.BoolAttribute{
				MarkdownDescription: "Log connection end for policy level events.",
				Computed:            true,
			},
			"send_events": schema.BoolAttribute{
				MarkdownDescription: "Send events to the FMC.",
				Computed:            true,
			},
			"trusted_cas": schema.SetNestedAttribute{
				MarkdownDescription: "Trusted CA certificates (External CA objects) used by the policy.",
				Computed:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id": schema.StringAttribute{
							MarkdownDescription: "Id of the External CA certificate object.",
							Computed:            true,
						},
						"type": schema.StringAttribute{
							MarkdownDescription: "Type of the object.",
							Computed:            true,
						},
					},
				},
			},
			"rules": schema.ListNestedAttribute{
				MarkdownDescription: "Ordered list of Rules.",
				Computed:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id": schema.StringAttribute{
							MarkdownDescription: "Id of the Decryption Rule.",
							Computed:            true,
						},
						"name": schema.StringAttribute{
							MarkdownDescription: "Name of the Decryption Rule.",
							Computed:            true,
						},
						"enabled": schema.BoolAttribute{
							MarkdownDescription: "Enable rule.",
							Computed:            true,
						},
						"rule_action": schema.StringAttribute{
							MarkdownDescription: "Action of the rule.",
							Computed:            true,
						},
						"replace_public_key": schema.BoolAttribute{
							MarkdownDescription: "Only replace the public key of the certificate (DECRYPT_RESIGN).",
							Computed:            true,
						},
						"client_threat": schema.StringAttribute{
							MarkdownDescription: "Client threat level to match.",
							Computed:            true,
						},
						"log_end": schema.BoolAttribute{
							MarkdownDescription: "Log connection end.",
							Computed:            true,
						},
						"send_events": schema.BoolAttribute{
							MarkdownDescription: "Send events to the FMC.",
							Computed:            true,
						},
						"tls_sslv3": schema.BoolAttribute{
							MarkdownDescription: "Match SSLV3 traffic.",
							Computed:            true,
						},
						"tls_tls10": schema.BoolAttribute{
							MarkdownDescription: "Match TLS10 traffic.",
							Computed:            true,
						},
						"tls_tls11": schema.BoolAttribute{
							MarkdownDescription: "Match TLS11 traffic.",
							Computed:            true,
						},
						"tls_tls12": schema.BoolAttribute{
							MarkdownDescription: "Match TLS12 traffic.",
							Computed:            true,
						},
						"tls_tls13": schema.BoolAttribute{
							MarkdownDescription: "Match TLS13 traffic.",
							Computed:            true,
						},
						"certificate_status_valid": schema.StringAttribute{
							MarkdownDescription: "Match certificates by status: valid.",
							Computed:            true,
						},
						"certificate_status_server_mismatch": schema.StringAttribute{
							MarkdownDescription: "Match certificates by status: server mismatch.",
							Computed:            true,
						},
						"certificate_status_expired": schema.StringAttribute{
							MarkdownDescription: "Match certificates by status: expired.",
							Computed:            true,
						},
						"certificate_status_invalid_issuer": schema.StringAttribute{
							MarkdownDescription: "Match certificates by status: invalid issuer.",
							Computed:            true,
						},
						"certificate_status_invalid_crl": schema.StringAttribute{
							MarkdownDescription: "Match certificates by status: invalid crl.",
							Computed:            true,
						},
						"certificate_status_invalid_signature": schema.StringAttribute{
							MarkdownDescription: "Match certificates by status: invalid signature.",
							Computed:            true,
						},
						"certificate_status_self_signed": schema.StringAttribute{
							MarkdownDescription: "Match certificates by status: self signed.",
							Computed:            true,
						},
						"certificate_status_revoked": schema.StringAttribute{
							MarkdownDescription: "Match certificates by status: revoked.",
							Computed:            true,
						},
						"certificate_status_invalid_certificate": schema.StringAttribute{
							MarkdownDescription: "Match certificates by status: invalid certificate.",
							Computed:            true,
						},
						"certificate_status_not_yet_valid": schema.StringAttribute{
							MarkdownDescription: "Match certificates by status: not yet valid.",
							Computed:            true,
						},
						"source_zones": schema.SetNestedAttribute{
							MarkdownDescription: "Source zones or interface groups.",
							Computed:            true,
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"id": schema.StringAttribute{
										MarkdownDescription: "Id of the object.",
										Computed:            true,
									},
									"type": schema.StringAttribute{
										MarkdownDescription: "Type of the object.",
										Computed:            true,
									},
								},
							},
						},
						"destination_zones": schema.SetNestedAttribute{
							MarkdownDescription: "Destination zones or interface groups.",
							Computed:            true,
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"id": schema.StringAttribute{
										MarkdownDescription: "Id of the object.",
										Computed:            true,
									},
									"type": schema.StringAttribute{
										MarkdownDescription: "Type of the object.",
										Computed:            true,
									},
								},
							},
						},
						"source_network_objects": schema.SetNestedAttribute{
							MarkdownDescription: "Source network objects (Host, Network, Range, FQDN, Network Group, Country, Continent, Geolocation).",
							Computed:            true,
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"id": schema.StringAttribute{
										MarkdownDescription: "Id of the object.",
										Computed:            true,
									},
									"type": schema.StringAttribute{
										MarkdownDescription: "Type of the object.",
										Computed:            true,
									},
								},
							},
						},
						"destination_network_objects": schema.SetNestedAttribute{
							MarkdownDescription: "Destination network objects.",
							Computed:            true,
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"id": schema.StringAttribute{
										MarkdownDescription: "Id of the object.",
										Computed:            true,
									},
									"type": schema.StringAttribute{
										MarkdownDescription: "Type of the object.",
										Computed:            true,
									},
								},
							},
						},
						"source_network_literals": schema.SetNestedAttribute{
							MarkdownDescription: "Source networks (literally specified).",
							Computed:            true,
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"value": schema.StringAttribute{
										MarkdownDescription: "IP address or network in CIDR format.",
										Computed:            true,
									},
								},
							},
						},
						"destination_network_literals": schema.SetNestedAttribute{
							MarkdownDescription: "Destination networks (literally specified).",
							Computed:            true,
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"value": schema.StringAttribute{
										MarkdownDescription: "IP address or network in CIDR format.",
										Computed:            true,
									},
								},
							},
						},
						"source_port_objects": schema.SetNestedAttribute{
							MarkdownDescription: "Source port objects.",
							Computed:            true,
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"id": schema.StringAttribute{
										MarkdownDescription: "Id of the object.",
										Computed:            true,
									},
									"type": schema.StringAttribute{
										MarkdownDescription: "Type of the object.",
										Computed:            true,
									},
								},
							},
						},
						"destination_port_objects": schema.SetNestedAttribute{
							MarkdownDescription: "Destination port objects.",
							Computed:            true,
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"id": schema.StringAttribute{
										MarkdownDescription: "Id of the object.",
										Computed:            true,
									},
									"type": schema.StringAttribute{
										MarkdownDescription: "Type of the object.",
										Computed:            true,
									},
								},
							},
						},
						"source_port_literals": schema.SetNestedAttribute{
							MarkdownDescription: "Source ports (literally specified).",
							Computed:            true,
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"protocol": schema.StringAttribute{
										MarkdownDescription: "IANA protocol number.",
										Computed:            true,
									},
									"port": schema.StringAttribute{
										MarkdownDescription: "Port number.",
										Computed:            true,
									},
								},
							},
						},
						"destination_port_literals": schema.SetNestedAttribute{
							MarkdownDescription: "Destination ports (literally specified).",
							Computed:            true,
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"protocol": schema.StringAttribute{
										MarkdownDescription: "IANA protocol number.",
										Computed:            true,
									},
									"port": schema.StringAttribute{
										MarkdownDescription: "Port number.",
										Computed:            true,
									},
								},
							},
						},
						"vlan_tag_objects": schema.SetNestedAttribute{
							MarkdownDescription: "VLAN tag objects.",
							Computed:            true,
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"id": schema.StringAttribute{
										MarkdownDescription: "Id of the object.",
										Computed:            true,
									},
									"type": schema.StringAttribute{
										MarkdownDescription: "Type of the object.",
										Computed:            true,
									},
								},
							},
						},
						"vlan_tag_literals": schema.SetNestedAttribute{
							MarkdownDescription: "VLAN tags (literally specified).",
							Computed:            true,
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"start_tag": schema.StringAttribute{
										MarkdownDescription: "Start of the VLAN range.",
										Computed:            true,
									},
									"end_tag": schema.StringAttribute{
										MarkdownDescription: "End of the VLAN range.",
										Computed:            true,
									},
								},
							},
						},
						"url_objects": schema.SetNestedAttribute{
							MarkdownDescription: "URL objects and URL groups.",
							Computed:            true,
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"id": schema.StringAttribute{
										MarkdownDescription: "Id of the object.",
										Computed:            true,
									},
									"type": schema.StringAttribute{
										MarkdownDescription: "Type of the object.",
										Computed:            true,
									},
								},
							},
						},
						"url_literals": schema.SetNestedAttribute{
							MarkdownDescription: "URLs (literally specified).",
							Computed:            true,
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"url": schema.StringAttribute{
										MarkdownDescription: "URL such as https://www.example.com/app",
										Computed:            true,
									},
								},
							},
						},
						"url_categories": schema.SetNestedAttribute{
							MarkdownDescription: "URL categories with reputation.",
							Computed:            true,
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"id": schema.StringAttribute{
										MarkdownDescription: "Id of the URL category.",
										Computed:            true,
									},
									"reputation": schema.StringAttribute{
										MarkdownDescription: "Reputation applicable to the URL category.",
										Computed:            true,
									},
								},
							},
						},
						"applications": schema.SetNestedAttribute{
							MarkdownDescription: "Applications.",
							Computed:            true,
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"id": schema.StringAttribute{
										MarkdownDescription: "Id of the object.",
										Computed:            true,
									},
									"type": schema.StringAttribute{
										MarkdownDescription: "Type of the object.",
										Computed:            true,
									},
								},
							},
						},
						"application_filters": schema.SetNestedAttribute{
							MarkdownDescription: "Predefined application filter objects.",
							Computed:            true,
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"id": schema.StringAttribute{
										MarkdownDescription: "Id of the object.",
										Computed:            true,
									},
									"type": schema.StringAttribute{
										MarkdownDescription: "Type of the object.",
										Computed:            true,
									},
								},
							},
						},
						"external_certificates": schema.SetNestedAttribute{
							MarkdownDescription: "External certificate objects (server certificates to match).",
							Computed:            true,
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"id": schema.StringAttribute{
										MarkdownDescription: "Id of the object.",
										Computed:            true,
									},
									"type": schema.StringAttribute{
										MarkdownDescription: "Type of the object.",
										Computed:            true,
									},
								},
							},
						},
						"internal_cas": schema.SetNestedAttribute{
							MarkdownDescription: "Internal CA objects used to re-sign (DECRYPT_RESIGN).",
							Computed:            true,
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"id": schema.StringAttribute{
										MarkdownDescription: "Id of the object.",
										Computed:            true,
									},
									"type": schema.StringAttribute{
										MarkdownDescription: "Type of the object.",
										Computed:            true,
									},
								},
							},
						},
						"internal_certs": schema.SetNestedAttribute{
							MarkdownDescription: "Internal certificate objects (DECRYPT_KNOWN_KEY).",
							Computed:            true,
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"id": schema.StringAttribute{
										MarkdownDescription: "Id of the object.",
										Computed:            true,
									},
									"type": schema.StringAttribute{
										MarkdownDescription: "Type of the object.",
										Computed:            true,
									},
								},
							},
						},
						"cipher_suite_lists": schema.SetNestedAttribute{
							MarkdownDescription: "Cipher suite list objects.",
							Computed:            true,
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"id": schema.StringAttribute{
										MarkdownDescription: "Id of the object.",
										Computed:            true,
									},
									"type": schema.StringAttribute{
										MarkdownDescription: "Type of the object.",
										Computed:            true,
									},
								},
							},
						},
						"issuer_dn_objects": schema.SetNestedAttribute{
							MarkdownDescription: "Issuer distinguished name objects.",
							Computed:            true,
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"id": schema.StringAttribute{
										MarkdownDescription: "Id of the object.",
										Computed:            true,
									},
									"type": schema.StringAttribute{
										MarkdownDescription: "Type of the object.",
										Computed:            true,
									},
								},
							},
						},
						"subject_dn_objects": schema.SetNestedAttribute{
							MarkdownDescription: "Subject distinguished name objects.",
							Computed:            true,
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"id": schema.StringAttribute{
										MarkdownDescription: "Id of the object.",
										Computed:            true,
									},
									"type": schema.StringAttribute{
										MarkdownDescription: "Type of the object.",
										Computed:            true,
									},
								},
							},
						},
						"issuer_dn_literals": schema.SetNestedAttribute{
							MarkdownDescription: "Issuer distinguished names (literally specified).",
							Computed:            true,
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"value": schema.StringAttribute{
										MarkdownDescription: "Distinguished name such as CN=*.example.com.",
										Computed:            true,
									},
								},
							},
						},
						"subject_dn_literals": schema.SetNestedAttribute{
							MarkdownDescription: "Subject distinguished names (literally specified).",
							Computed:            true,
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"value": schema.StringAttribute{
										MarkdownDescription: "Distinguished name such as CN=*.example.com.",
										Computed:            true,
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
func (d *DecryptionPolicyDataSource) ConfigValidators(ctx context.Context) []datasource.ConfigValidator {
	return []datasource.ConfigValidator{
		datasourcevalidator.ExactlyOneOf(
			path.MatchRoot("id"),
			path.MatchRoot("name"),
		),
	}
}

func (d *DecryptionPolicyDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, _ *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	d.client = req.ProviderData.(*FmcProviderData).Client
}

// End of section. //template:end model

// Section below is generated&owned by "gen/generator.go". //template:begin read

func (d *DecryptionPolicyDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config DecryptionPolicy

	// Read config
	diags := req.Config.Get(ctx, &config)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Set request domain if provided
	reqMods := [](func(*fmc.Req)){}
	if !config.Domain.IsNull() && config.Domain.ValueString() != "" {
		reqMods = append(reqMods, fmc.DomainName(config.Domain.ValueString()))
	}

	tflog.Debug(ctx, fmt.Sprintf("%s: Beginning Read", config.Id.String()))
	if config.Id.IsNull() && !config.Name.IsNull() {
		offset := 0
		limit := 1000
		for page := 1; ; page++ {
			queryString := fmt.Sprintf("?limit=%d&offset=%d&expanded=true", limit, offset)
			res, err := d.client.Get(config.getPath()+queryString, reqMods...)
			if err != nil {
				resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Failed to retrieve objects, got error: %s", err))
				return
			}
			if value := res.Get("items"); len(value.Array()) > 0 {
				value.ForEach(func(k, v gjson.Result) bool {
					if config.Name.ValueString() == v.Get("name").String() {
						config.Id = types.StringValue(v.Get("id").String())
						tflog.Debug(ctx, fmt.Sprintf("%s: Found object with name '%v', id: %v", config.Id.ValueString(), config.Name.ValueString(), config.Id.ValueString()))
						return false
					}
					return true
				})
			}
			if !config.Id.IsNull() || !res.Get("paging.next.0").Exists() {
				break
			}
			offset += limit
		}

		if config.Id.IsNull() {
			resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Failed to find object with name: %v", config.Name.ValueString()))
			return
		}
	}
	urlPath := config.getPath() + "/" + url.QueryEscape(config.Id.ValueString())
	res, err := d.client.Get(urlPath, reqMods...)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Failed to retrieve object, got error: %s", err))
		return
	}

	config.fromBody(ctx, res)

	tflog.Debug(ctx, fmt.Sprintf("%s: Read finished successfully", config.Id.ValueString()))

	diags = resp.State.Set(ctx, &config)
	resp.Diagnostics.Append(diags...)
}

// End of section. //template:end read
