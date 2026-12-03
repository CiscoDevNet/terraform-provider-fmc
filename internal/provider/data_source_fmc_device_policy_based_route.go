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
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/netascode/go-fmc"
)

// End of section. //template:end imports

// Section below is generated&owned by "gen/generator.go". //template:begin model

// Ensure the implementation satisfies the expected interfaces.
var (
	_ datasource.DataSource              = &DevicePolicyBasedRouteDataSource{}
	_ datasource.DataSourceWithConfigure = &DevicePolicyBasedRouteDataSource{}
)

func NewDevicePolicyBasedRouteDataSource() datasource.DataSource {
	return &DevicePolicyBasedRouteDataSource{}
}

type DevicePolicyBasedRouteDataSource struct {
	client *fmc.Client
}

func (d *DevicePolicyBasedRouteDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_device_policy_based_route"
}

func (d *DevicePolicyBasedRouteDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		// This description is used by the documentation generator and the language server.
		MarkdownDescription: helpers.NewAttributeDescription("This data source reads the Device Policy Based Route.").String,

		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				MarkdownDescription: "Id of the object",
				Required:            true,
			},
			"domain": schema.StringAttribute{
				MarkdownDescription: "Name of the FMC domain",
				Optional:            true,
			},
			"vrf_id": schema.StringAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Id of the parent VRF.").String,
				Optional:            true,
			},
			"device_id": schema.StringAttribute{
				MarkdownDescription: "Id of the parent device.",
				Required:            true,
			},
			"type": schema.StringAttribute{
				MarkdownDescription: "Type of the object; this value is always 'PolicyBasedRoutes'.",
				Computed:            true,
			},
			"name": schema.StringAttribute{
				MarkdownDescription: "Name of the Policy Based Route. The FMC does not require one.",
				Computed:            true,
			},
			"description": schema.StringAttribute{
				MarkdownDescription: "Description of the Policy Based Route.",
				Computed:            true,
			},
			"ingress_interfaces": schema.SetNestedAttribute{
				MarkdownDescription: "Interfaces (or security zones' member interfaces) on which the policy is applied.",
				Computed:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id": schema.StringAttribute{
							MarkdownDescription: "Id of the interface.",
							Computed:            true,
						},
						"type": schema.StringAttribute{
							MarkdownDescription: "Type of the interface.",
							Computed:            true,
						},
						"name": schema.StringAttribute{
							MarkdownDescription: "Name of the interface.",
							Computed:            true,
						},
					},
				},
			},
			"forwarding_actions": schema.ListNestedAttribute{
				MarkdownDescription: "Ordered forwarding rules; the first matching extended ACL wins.",
				Computed:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"match_criteria_id": schema.StringAttribute{
							MarkdownDescription: "Id of the extended access list that selects the traffic.",
							Computed:            true,
						},
						"forwarding_action_type": schema.StringAttribute{
							MarkdownDescription: "How the egress is chosen.",
							Computed:            true,
						},
						"egress_interfaces": schema.SetNestedAttribute{
							MarkdownDescription: "Egress interfaces (by priority or order).",
							Computed:            true,
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"id": schema.StringAttribute{
										MarkdownDescription: "Id of the interface.",
										Computed:            true,
									},
									"type": schema.StringAttribute{
										MarkdownDescription: "Type of the interface.",
										Computed:            true,
									},
								},
							},
						},
						"default_interface": schema.BoolAttribute{
							MarkdownDescription: "Use the default interface for forwarding. The FMC only keeps this with `SET_NEXT_HOP`, for the egress interface types it is dropped and Terraform shows a permanent difference.",
							Computed:            true,
						},
						"fragment_for_ipv4": schema.StringAttribute{
							MarkdownDescription: "Fragment handling for IPv4.",
							Computed:            true,
						},
						"next_hop_ipv4_addresses": schema.ListAttribute{
							MarkdownDescription: "IPv4 next hops.",
							ElementType:         types.StringType,
							Computed:            true,
						},
						"next_hop_ipv4_default": schema.ListAttribute{
							MarkdownDescription: "IPv4 default next hops.",
							ElementType:         types.StringType,
							Computed:            true,
						},
						"next_hop_ipv4_recursive": schema.StringAttribute{
							MarkdownDescription: "IPv4 recursive next hop. The FMC requires at least one of the next hop addresses or a peer address in the same forwarding action.",
							Computed:            true,
						},
						"next_hop_ipv4_peer_address": schema.BoolAttribute{
							MarkdownDescription: "Use the peer address as IPv4 next hop.",
							Computed:            true,
						},
						"next_hop_ipv6_addresses": schema.ListAttribute{
							MarkdownDescription: "IPv6 next hops.",
							ElementType:         types.StringType,
							Computed:            true,
						},
						"next_hop_ipv6_default": schema.ListAttribute{
							MarkdownDescription: "IPv6 default next hops.",
							ElementType:         types.StringType,
							Computed:            true,
						},
						"next_hop_ipv6_recursive": schema.StringAttribute{
							MarkdownDescription: "IPv6 recursive next hop.",
							Computed:            true,
						},
						"next_hop_ipv6_peer_address": schema.BoolAttribute{
							MarkdownDescription: "Use the peer address as IPv6 next hop.",
							Computed:            true,
						},
						"ipv4_verify_availability": schema.ListNestedAttribute{
							MarkdownDescription: "Next hop availability checks (sequence, IP, SLA track id).",
							Computed:            true,
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"sequence": schema.Int64Attribute{
										MarkdownDescription: "Sequence number.",
										Computed:            true,
									},
									"ip": schema.StringAttribute{
										MarkdownDescription: "Next hop IPv4 address.",
										Computed:            true,
									},
									"track": schema.Int64Attribute{
										MarkdownDescription: "SLA track id.",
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

func (d *DevicePolicyBasedRouteDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, _ *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	d.client = req.ProviderData.(*FmcProviderData).Client
}

// End of section. //template:end model

// Section below is generated&owned by "gen/generator.go". //template:begin read

func (d *DevicePolicyBasedRouteDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config DevicePolicyBasedRoute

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
