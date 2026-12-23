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
	"slices"
	"strings"

	"github.com/CiscoDevNet/terraform-provider-fmc/internal/provider/helpers"
	"github.com/google/uuid"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/netascode/go-fmc"
)

// End of section. //template:end imports

// Section below is generated&owned by "gen/generator.go". //template:begin model

// Ensure provider defined types fully satisfy framework interfaces
var (
	_ resource.Resource                = &DevicePolicyBasedRouteResource{}
	_ resource.ResourceWithImportState = &DevicePolicyBasedRouteResource{}
)

func NewDevicePolicyBasedRouteResource() resource.Resource {
	return &DevicePolicyBasedRouteResource{}
}

type DevicePolicyBasedRouteResource struct {
	client *fmc.Client
}

func (r *DevicePolicyBasedRouteResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_device_policy_based_route"
}

func (r *DevicePolicyBasedRouteResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		// This description is used by the documentation generator and the language server.
		MarkdownDescription: helpers.NewAttributeDescription("This resource manages a Policy Based Route (PBR) of a device.").String,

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
			"vrf_id": schema.StringAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Id of the parent VRF.").String,
				Optional:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"device_id": schema.StringAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Id of the parent device.").String,
				Required:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"type": schema.StringAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Type of the object; this value is always 'PolicyBasedRoutes'.").String,
				Computed:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"name": schema.StringAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Name of the Policy Based Route. The FMC does not require one.").String,
				Optional:            true,
			},
			"description": schema.StringAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Description of the Policy Based Route.").String,
				Optional:            true,
			},
			"ingress_interfaces": schema.SetNestedAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Interfaces (or security zones' member interfaces) on which the policy is applied.").String,
				Required:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Id of the interface.").String,
							Required:            true,
						},
						"type": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Type of the interface.").String,
							Optional:            true,
						},
						"name": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Name of the interface.").String,
							Optional:            true,
						},
					},
				},
			},
			"forwarding_actions": schema.ListNestedAttribute{
				MarkdownDescription: helpers.NewAttributeDescription("Ordered forwarding rules; the first matching extended ACL wins.").String,
				Required:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"match_criteria_id": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Id of the extended access list that selects the traffic.").String,
							Required:            true,
						},
						"forwarding_action_type": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("How the egress is chosen.").AddStringEnumDescription("SET_EGRESS_INTF_BY_PRIORITY", "SET_EGRESS_INTF_BY_ORDER", "SET_NEXT_HOP", "SET_EGRESS_INTF_BY_MOS", "SET_EGRESS_INTF_BY_JITTER", "SET_EGRESS_INTF_BY_RTT", "SET_EGRESS_INTF_BY_LOST_PKTS").String,
							Required:            true,
							Validators: []validator.String{
								stringvalidator.OneOf("SET_EGRESS_INTF_BY_PRIORITY", "SET_EGRESS_INTF_BY_ORDER", "SET_NEXT_HOP", "SET_EGRESS_INTF_BY_MOS", "SET_EGRESS_INTF_BY_JITTER", "SET_EGRESS_INTF_BY_RTT", "SET_EGRESS_INTF_BY_LOST_PKTS"),
							},
						},
						"egress_interfaces": schema.SetNestedAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Egress interfaces (by priority or order).").String,
							Optional:            true,
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"id": schema.StringAttribute{
										MarkdownDescription: helpers.NewAttributeDescription("Id of the interface.").String,
										Required:            true,
									},
									"type": schema.StringAttribute{
										MarkdownDescription: helpers.NewAttributeDescription("Type of the interface.").String,
										Optional:            true,
									},
								},
							},
						},
						"default_interface": schema.BoolAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Use the default interface for forwarding. The FMC only keeps this with `SET_NEXT_HOP`, for the egress interface types it is dropped and Terraform shows a permanent difference.").String,
							Optional:            true,
						},
						"fragment_for_ipv4": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Fragment handling for IPv4.").AddStringEnumDescription("None", "Yes", "No").String,
							Optional:            true,
							Validators: []validator.String{
								stringvalidator.OneOf("None", "Yes", "No"),
							},
						},
						"next_hop_ipv4_addresses": schema.ListAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("IPv4 next hops.").String,
							ElementType:         types.StringType,
							Optional:            true,
						},
						"next_hop_ipv4_default": schema.ListAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("IPv4 default next hops.").String,
							ElementType:         types.StringType,
							Optional:            true,
						},
						"next_hop_ipv4_recursive": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("IPv4 recursive next hop. The FMC requires at least one of the next hop addresses or a peer address in the same forwarding action.").String,
							Optional:            true,
						},
						"next_hop_ipv4_peer_address": schema.BoolAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Use the peer address as IPv4 next hop.").String,
							Optional:            true,
						},
						"next_hop_ipv6_addresses": schema.ListAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("IPv6 next hops.").String,
							ElementType:         types.StringType,
							Optional:            true,
						},
						"next_hop_ipv6_default": schema.ListAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("IPv6 default next hops.").String,
							ElementType:         types.StringType,
							Optional:            true,
						},
						"next_hop_ipv6_recursive": schema.StringAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("IPv6 recursive next hop.").String,
							Optional:            true,
						},
						"next_hop_ipv6_peer_address": schema.BoolAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Use the peer address as IPv6 next hop.").String,
							Optional:            true,
						},
						"ipv4_verify_availability": schema.ListNestedAttribute{
							MarkdownDescription: helpers.NewAttributeDescription("Next hop availability checks (sequence, IP, SLA track id).").String,
							Optional:            true,
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"sequence": schema.Int64Attribute{
										MarkdownDescription: helpers.NewAttributeDescription("Sequence number.").String,
										Required:            true,
									},
									"ip": schema.StringAttribute{
										MarkdownDescription: helpers.NewAttributeDescription("Next hop IPv4 address.").String,
										Required:            true,
									},
									"track": schema.Int64Attribute{
										MarkdownDescription: helpers.NewAttributeDescription("SLA track id.").String,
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

func (r *DevicePolicyBasedRouteResource) Configure(_ context.Context, req resource.ConfigureRequest, _ *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	r.client = req.ProviderData.(*FmcProviderData).Client
}

// End of section. //template:end model

// Section below is generated&owned by "gen/generator.go". //template:begin create

func (r *DevicePolicyBasedRouteResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan DevicePolicyBasedRoute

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

	// Create object
	body := plan.toBody(ctx, DevicePolicyBasedRoute{})
	res, err := r.client.Post(plan.getPath(), body, reqMods...)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Failed to configure object (POST/PUT), got error: %s, %s", err, res.String()))
		return
	}
	plan.Id = types.StringValue(res.Get("id").String())
	plan.fromBodyUnknowns(ctx, res)

	tflog.Debug(ctx, fmt.Sprintf("%s: Create finished successfully", plan.Id.ValueString()))

	diags = resp.State.Set(ctx, &plan)
	resp.Diagnostics.Append(diags...)

	helpers.SetFlagImporting(ctx, false, resp.Private, &resp.Diagnostics)
}

// End of section. //template:end create

// Section below is generated&owned by "gen/generator.go". //template:begin read

func (r *DevicePolicyBasedRouteResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state DevicePolicyBasedRoute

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
	res, err := r.client.Get(urlPath, reqMods...)

	if err != nil && strings.Contains(err.Error(), "StatusCode 404") {
		resp.State.RemoveResource(ctx)
		return
	} else if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Failed to retrieve object (GET), got error: %s, %s", err, res.String()))
		return
	}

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

// End of section. //template:end read

// Section below is generated&owned by "gen/generator.go". //template:begin update

func (r *DevicePolicyBasedRouteResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state DevicePolicyBasedRoute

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

	body := plan.toBody(ctx, state)
	res, err := r.client.Put(plan.getPath()+"/"+url.QueryEscape(plan.Id.ValueString()), body, reqMods...)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Failed to configure object (PUT), got error: %s, %s", err, res.String()))
		return
	}

	tflog.Debug(ctx, fmt.Sprintf("%s: Update finished successfully", plan.Id.ValueString()))

	diags = resp.State.Set(ctx, &plan)
	resp.Diagnostics.Append(diags...)
}

// End of section. //template:end update

// Section below is generated&owned by "gen/generator.go". //template:begin delete

func (r *DevicePolicyBasedRouteResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state DevicePolicyBasedRoute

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
func (r *DevicePolicyBasedRouteResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	errMsg := "Failed to parse import parameters.\nPlease provide import string in the following format: <domain>,<device_id>,<vrf_id>,<id>\n<domain> is optional. If not provided, `Global` is used implicitly and resource's `domain` attribute is not set.\n<vrf_id> is optional.\n" + fmt.Sprintf("Got: %q", req.ID)
	parts := strings.Split(req.ID, ",")
	if len(parts) < 2 || len(parts) > 4 {
		resp.Diagnostics.AddError("Import error", errMsg)
		return
	}

	if slices.Contains(parts, "") {
		resp.Diagnostics.AddError("Import error", errMsg)
		return
	}

	if len(parts) == 2 {
		resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("device_id"), parts[0])...)
		resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), parts[1])...)
	} else if len(parts) == 3 {
		if err := uuid.Validate(parts[0]); err == nil {
			// First part is UUID, so it's device_id
			resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("device_id"), parts[0])...)
			resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("vrf_id"), parts[1])...)
		} else {
			// First part is domain
			resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("domain"), parts[0])...)
			resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("device_id"), parts[1])...)
		}
		resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), parts[2])...)

	} else if len(parts) == 4 {
		resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("domain"), parts[0])...)
		resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("device_id"), parts[1])...)
		resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("vrf_id"), parts[2])...)
		resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), parts[3])...)
	}

	helpers.SetFlagImporting(ctx, true, resp.Private, &resp.Diagnostics)
}

// End of section. //template:end import

// Section below is generated&owned by "gen/generator.go". //template:begin createSubresources

// End of section. //template:end createSubresources

// Section below is generated&owned by "gen/generator.go". //template:begin deleteSubresources

// End of section. //template:end deleteSubresources

// Section below is generated&owned by "gen/generator.go". //template:begin updateSubresources

// End of section. //template:end updateSubresources
