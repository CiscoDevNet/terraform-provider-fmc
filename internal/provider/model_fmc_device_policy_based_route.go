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
	"strconv"
	"strings"

	"github.com/CiscoDevNet/terraform-provider-fmc/internal/provider/helpers"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/tidwall/gjson"
	"github.com/tidwall/sjson"
)

// End of section. //template:end imports

// Section below is generated&owned by "gen/generator.go". //template:begin types

type DevicePolicyBasedRoute struct {
	Id                types.String                              `tfsdk:"id"`
	Domain            types.String                              `tfsdk:"domain"`
	VrfId             types.String                              `tfsdk:"vrf_id"`
	DeviceId          types.String                              `tfsdk:"device_id"`
	Type              types.String                              `tfsdk:"type"`
	Name              types.String                              `tfsdk:"name"`
	Description       types.String                              `tfsdk:"description"`
	IngressInterfaces []DevicePolicyBasedRouteIngressInterfaces `tfsdk:"ingress_interfaces"`
	ForwardingActions []DevicePolicyBasedRouteForwardingActions `tfsdk:"forwarding_actions"`
}

type DevicePolicyBasedRouteIngressInterfaces struct {
	Id   types.String `tfsdk:"id"`
	Type types.String `tfsdk:"type"`
	Name types.String `tfsdk:"name"`
}

type DevicePolicyBasedRouteForwardingActions struct {
	MatchCriteriaId        types.String                                                    `tfsdk:"match_criteria_id"`
	ForwardingActionType   types.String                                                    `tfsdk:"forwarding_action_type"`
	EgressInterfaces       []DevicePolicyBasedRouteForwardingActionsEgressInterfaces       `tfsdk:"egress_interfaces"`
	DefaultInterface       types.Bool                                                      `tfsdk:"default_interface"`
	FragmentForIpv4        types.String                                                    `tfsdk:"fragment_for_ipv4"`
	NextHopIpv4Addresses   types.List                                                      `tfsdk:"next_hop_ipv4_addresses"`
	NextHopIpv4Default     types.List                                                      `tfsdk:"next_hop_ipv4_default"`
	NextHopIpv4Recursive   types.String                                                    `tfsdk:"next_hop_ipv4_recursive"`
	NextHopIpv4PeerAddress types.Bool                                                      `tfsdk:"next_hop_ipv4_peer_address"`
	NextHopIpv6Addresses   types.List                                                      `tfsdk:"next_hop_ipv6_addresses"`
	NextHopIpv6Default     types.List                                                      `tfsdk:"next_hop_ipv6_default"`
	NextHopIpv6Recursive   types.String                                                    `tfsdk:"next_hop_ipv6_recursive"`
	NextHopIpv6PeerAddress types.Bool                                                      `tfsdk:"next_hop_ipv6_peer_address"`
	Ipv4VerifyAvailability []DevicePolicyBasedRouteForwardingActionsIpv4VerifyAvailability `tfsdk:"ipv4_verify_availability"`
}

type DevicePolicyBasedRouteForwardingActionsEgressInterfaces struct {
	Id   types.String `tfsdk:"id"`
	Type types.String `tfsdk:"type"`
}
type DevicePolicyBasedRouteForwardingActionsIpv4VerifyAvailability struct {
	Sequence types.Int64  `tfsdk:"sequence"`
	Ip       types.String `tfsdk:"ip"`
	Track    types.Int64  `tfsdk:"track"`
}

// End of section. //template:end types

// Section below is generated&owned by "gen/generator.go". //template:begin minimumVersions

// End of section. //template:end minimumVersions

// Section below is generated&owned by "gen/generator.go". //template:begin getPath

func (data DevicePolicyBasedRoute) getPath() string {
	if data.VrfId.ValueString() != "" {
		return fmt.Sprintf("/api/fmc_config/v1/domain/{DOMAIN_UUID}/devices/devicerecords/%v/routing/virtualrouters/%v/policybasedroutes", url.QueryEscape(data.DeviceId.ValueString()), url.QueryEscape(data.VrfId.ValueString()))
	} else {
		return fmt.Sprintf("/api/fmc_config/v1/domain/{DOMAIN_UUID}/devices/devicerecords/%v/routing/policybasedroutes", url.QueryEscape(data.DeviceId.ValueString()))
	}
}

// End of section. //template:end getPath

// Section below is generated&owned by "gen/generator.go". //template:begin toBody

func (data DevicePolicyBasedRoute) toBody(ctx context.Context, state DevicePolicyBasedRoute) string {
	body := ""
	if data.Id.ValueString() != "" {
		body, _ = sjson.Set(body, "id", data.Id.ValueString())
	}
	if !data.Name.IsNull() {
		body, _ = sjson.Set(body, "name", data.Name.ValueString())
	}
	if !data.Description.IsNull() {
		body, _ = sjson.Set(body, "description", data.Description.ValueString())
	}
	if len(data.IngressInterfaces) > 0 {
		var ingressInterfacesBody strings.Builder
		ingressInterfacesBody.WriteString("[")
		for _, item := range data.IngressInterfaces {
			itemBody := ""
			if !item.Id.IsNull() {
				itemBody, _ = sjson.Set(itemBody, "id", item.Id.ValueString())
			}
			if !item.Type.IsNull() {
				itemBody, _ = sjson.Set(itemBody, "type", item.Type.ValueString())
			}
			if !item.Name.IsNull() {
				itemBody, _ = sjson.Set(itemBody, "name", item.Name.ValueString())
			}
			if itemBody != "" {
				if ingressInterfacesBody.Len() > 1 {
					ingressInterfacesBody.WriteString(",")
				}
				ingressInterfacesBody.WriteString(itemBody)
			}
		}
		ingressInterfacesBody.WriteString("]")
		body, _ = sjson.SetRaw(body, "ingressInterfaces", ingressInterfacesBody.String())
	}
	if len(data.ForwardingActions) > 0 {
		var forwardingActionsBody strings.Builder
		forwardingActionsBody.WriteString("[")
		for _, item := range data.ForwardingActions {
			itemBody := ""
			if !item.MatchCriteriaId.IsNull() {
				itemBody, _ = sjson.Set(itemBody, "matchCriteria.id", item.MatchCriteriaId.ValueString())
			}
			if !item.ForwardingActionType.IsNull() {
				itemBody, _ = sjson.Set(itemBody, "forwardingActionType", item.ForwardingActionType.ValueString())
			}
			if len(item.EgressInterfaces) > 0 {
				var egressInterfacesChildBody strings.Builder
				egressInterfacesChildBody.WriteString("[")
				for _, childItem := range item.EgressInterfaces {
					itemChildBody := ""
					if !childItem.Id.IsNull() {
						itemChildBody, _ = sjson.Set(itemChildBody, "id", childItem.Id.ValueString())
					}
					if !childItem.Type.IsNull() {
						itemChildBody, _ = sjson.Set(itemChildBody, "type", childItem.Type.ValueString())
					}
					if itemChildBody != "" {
						if egressInterfacesChildBody.Len() > 1 {
							egressInterfacesChildBody.WriteString(",")
						}
						egressInterfacesChildBody.WriteString(itemChildBody)
					}
				}
				egressInterfacesChildBody.WriteString("]")
				itemBody, _ = sjson.SetRaw(itemBody, "egressInterfaces", egressInterfacesChildBody.String())
			}
			if !item.DefaultInterface.IsNull() {
				itemBody, _ = sjson.Set(itemBody, "defaultInterface", item.DefaultInterface.ValueBool())
			}
			if !item.FragmentForIpv4.IsNull() {
				itemBody, _ = sjson.Set(itemBody, "fragmentForIpv4", item.FragmentForIpv4.ValueString())
			}
			if !item.NextHopIpv4Addresses.IsNull() {
				var values []string
				item.NextHopIpv4Addresses.ElementsAs(ctx, &values, false)
				itemBody, _ = sjson.Set(itemBody, "nextHopIPv4Addresses", values)
			}
			if !item.NextHopIpv4Default.IsNull() {
				var values []string
				item.NextHopIpv4Default.ElementsAs(ctx, &values, false)
				itemBody, _ = sjson.Set(itemBody, "nextHopIPv4Default", values)
			}
			if !item.NextHopIpv4Recursive.IsNull() {
				itemBody, _ = sjson.Set(itemBody, "nextHopIPv4Recursive", item.NextHopIpv4Recursive.ValueString())
			}
			if !item.NextHopIpv4PeerAddress.IsNull() {
				itemBody, _ = sjson.Set(itemBody, "nextHopIPv4PeerAddress", item.NextHopIpv4PeerAddress.ValueBool())
			}
			if !item.NextHopIpv6Addresses.IsNull() {
				var values []string
				item.NextHopIpv6Addresses.ElementsAs(ctx, &values, false)
				itemBody, _ = sjson.Set(itemBody, "nextHopIPv6Addresses", values)
			}
			if !item.NextHopIpv6Default.IsNull() {
				var values []string
				item.NextHopIpv6Default.ElementsAs(ctx, &values, false)
				itemBody, _ = sjson.Set(itemBody, "nextHopIPv6Default", values)
			}
			if !item.NextHopIpv6Recursive.IsNull() {
				itemBody, _ = sjson.Set(itemBody, "nextHopIPv6Recursive", item.NextHopIpv6Recursive.ValueString())
			}
			if !item.NextHopIpv6PeerAddress.IsNull() {
				itemBody, _ = sjson.Set(itemBody, "nextHopIPv6PeerAddress", item.NextHopIpv6PeerAddress.ValueBool())
			}
			if len(item.Ipv4VerifyAvailability) > 0 {
				var ipv4VerifyAvailabilityChildBody strings.Builder
				ipv4VerifyAvailabilityChildBody.WriteString("[")
				for _, childItem := range item.Ipv4VerifyAvailability {
					itemChildBody := ""
					if !childItem.Sequence.IsNull() {
						itemChildBody, _ = sjson.Set(itemChildBody, "sequence", childItem.Sequence.ValueInt64())
					}
					if !childItem.Ip.IsNull() {
						itemChildBody, _ = sjson.Set(itemChildBody, "ip", childItem.Ip.ValueString())
					}
					if !childItem.Track.IsNull() {
						itemChildBody, _ = sjson.Set(itemChildBody, "track", childItem.Track.ValueInt64())
					}
					if itemChildBody != "" {
						if ipv4VerifyAvailabilityChildBody.Len() > 1 {
							ipv4VerifyAvailabilityChildBody.WriteString(",")
						}
						ipv4VerifyAvailabilityChildBody.WriteString(itemChildBody)
					}
				}
				ipv4VerifyAvailabilityChildBody.WriteString("]")
				itemBody, _ = sjson.SetRaw(itemBody, "ipv4VerifyAvailability", ipv4VerifyAvailabilityChildBody.String())
			}
			if itemBody != "" {
				if forwardingActionsBody.Len() > 1 {
					forwardingActionsBody.WriteString(",")
				}
				forwardingActionsBody.WriteString(itemBody)
			}
		}
		forwardingActionsBody.WriteString("]")
		body, _ = sjson.SetRaw(body, "forwardingActions", forwardingActionsBody.String())
	}
	return body
}

// End of section. //template:end toBody

// Section below is generated&owned by "gen/generator.go". //template:begin fromBody

func (data *DevicePolicyBasedRoute) fromBody(ctx context.Context, res gjson.Result) {
	if value := res.Get("type"); value.Exists() {
		data.Type = types.StringValue(value.String())
	} else {
		data.Type = types.StringNull()
	}
	if value := res.Get("name"); value.Exists() {
		data.Name = types.StringValue(value.String())
	} else {
		data.Name = types.StringNull()
	}
	if value := res.Get("description"); value.Exists() {
		data.Description = types.StringValue(value.String())
	} else {
		data.Description = types.StringNull()
	}
	if value := res.Get("ingressInterfaces"); value.Exists() {
		data.IngressInterfaces = make([]DevicePolicyBasedRouteIngressInterfaces, 0, int(value.Get("#").Int()))
		value.ForEach(func(k, res gjson.Result) bool {
			parent := &data
			data := DevicePolicyBasedRouteIngressInterfaces{}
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
			if value := res.Get("name"); value.Exists() {
				data.Name = types.StringValue(value.String())
			} else {
				data.Name = types.StringNull()
			}
			(*parent).IngressInterfaces = append((*parent).IngressInterfaces, data)
			return true
		})
	}
	if value := res.Get("forwardingActions"); value.Exists() {
		data.ForwardingActions = make([]DevicePolicyBasedRouteForwardingActions, 0, int(value.Get("#").Int()))
		value.ForEach(func(k, res gjson.Result) bool {
			parent := &data
			data := DevicePolicyBasedRouteForwardingActions{}
			if value := res.Get("matchCriteria.id"); value.Exists() {
				data.MatchCriteriaId = types.StringValue(value.String())
			} else {
				data.MatchCriteriaId = types.StringNull()
			}
			if value := res.Get("forwardingActionType"); value.Exists() {
				data.ForwardingActionType = types.StringValue(value.String())
			} else {
				data.ForwardingActionType = types.StringNull()
			}
			if value := res.Get("egressInterfaces"); value.Exists() {
				data.EgressInterfaces = make([]DevicePolicyBasedRouteForwardingActionsEgressInterfaces, 0, int(value.Get("#").Int()))
				value.ForEach(func(k, res gjson.Result) bool {
					parent := &data
					data := DevicePolicyBasedRouteForwardingActionsEgressInterfaces{}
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
					(*parent).EgressInterfaces = append((*parent).EgressInterfaces, data)
					return true
				})
			}
			if value := res.Get("defaultInterface"); value.Exists() {
				data.DefaultInterface = types.BoolValue(value.Bool())
			} else {
				data.DefaultInterface = types.BoolNull()
			}
			if value := res.Get("fragmentForIpv4"); value.Exists() {
				data.FragmentForIpv4 = types.StringValue(value.String())
			} else {
				data.FragmentForIpv4 = types.StringNull()
			}
			if value := res.Get("nextHopIPv4Addresses"); value.Exists() {
				data.NextHopIpv4Addresses = helpers.GetStringList(value.Array())
			} else {
				data.NextHopIpv4Addresses = types.ListNull(types.StringType)
			}
			if value := res.Get("nextHopIPv4Default"); value.Exists() {
				data.NextHopIpv4Default = helpers.GetStringList(value.Array())
			} else {
				data.NextHopIpv4Default = types.ListNull(types.StringType)
			}
			if value := res.Get("nextHopIPv4Recursive"); value.Exists() {
				data.NextHopIpv4Recursive = types.StringValue(value.String())
			} else {
				data.NextHopIpv4Recursive = types.StringNull()
			}
			if value := res.Get("nextHopIPv4PeerAddress"); value.Exists() {
				data.NextHopIpv4PeerAddress = types.BoolValue(value.Bool())
			} else {
				data.NextHopIpv4PeerAddress = types.BoolNull()
			}
			if value := res.Get("nextHopIPv6Addresses"); value.Exists() {
				data.NextHopIpv6Addresses = helpers.GetStringList(value.Array())
			} else {
				data.NextHopIpv6Addresses = types.ListNull(types.StringType)
			}
			if value := res.Get("nextHopIPv6Default"); value.Exists() {
				data.NextHopIpv6Default = helpers.GetStringList(value.Array())
			} else {
				data.NextHopIpv6Default = types.ListNull(types.StringType)
			}
			if value := res.Get("nextHopIPv6Recursive"); value.Exists() {
				data.NextHopIpv6Recursive = types.StringValue(value.String())
			} else {
				data.NextHopIpv6Recursive = types.StringNull()
			}
			if value := res.Get("nextHopIPv6PeerAddress"); value.Exists() {
				data.NextHopIpv6PeerAddress = types.BoolValue(value.Bool())
			} else {
				data.NextHopIpv6PeerAddress = types.BoolNull()
			}
			if value := res.Get("ipv4VerifyAvailability"); value.Exists() {
				data.Ipv4VerifyAvailability = make([]DevicePolicyBasedRouteForwardingActionsIpv4VerifyAvailability, 0, int(value.Get("#").Int()))
				value.ForEach(func(k, res gjson.Result) bool {
					parent := &data
					data := DevicePolicyBasedRouteForwardingActionsIpv4VerifyAvailability{}
					if value := res.Get("sequence"); value.Exists() {
						data.Sequence = types.Int64Value(value.Int())
					} else {
						data.Sequence = types.Int64Null()
					}
					if value := res.Get("ip"); value.Exists() {
						data.Ip = types.StringValue(value.String())
					} else {
						data.Ip = types.StringNull()
					}
					if value := res.Get("track"); value.Exists() {
						data.Track = types.Int64Value(value.Int())
					} else {
						data.Track = types.Int64Null()
					}
					(*parent).Ipv4VerifyAvailability = append((*parent).Ipv4VerifyAvailability, data)
					return true
				})
			}
			(*parent).ForwardingActions = append((*parent).ForwardingActions, data)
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
func (data *DevicePolicyBasedRoute) fromBodyPartial(ctx context.Context, res gjson.Result) {
	if value := res.Get("type"); value.Exists() && !data.Type.IsNull() {
		data.Type = types.StringValue(value.String())
	} else {
		data.Type = types.StringNull()
	}
	if value := res.Get("name"); value.Exists() && !data.Name.IsNull() {
		data.Name = types.StringValue(value.String())
	} else {
		data.Name = types.StringNull()
	}
	if value := res.Get("description"); value.Exists() && !data.Description.IsNull() {
		data.Description = types.StringValue(value.String())
	} else {
		data.Description = types.StringNull()
	}
	ingressInterfacesArray := res.Get("ingressInterfaces")
	for i := 0; i < len(data.IngressInterfaces); i++ {
		keys := [...]string{"id"}
		keyValues := [...]string{data.IngressInterfaces[i].Id.ValueString()}

		parent := &data
		data := (*parent).IngressInterfaces[i]
		var res gjson.Result

		ingressInterfacesArray.ForEach(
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
			tflog.Debug(ctx, fmt.Sprintf("removing IngressInterfaces[%d] = %+v",
				i,
				(*parent).IngressInterfaces[i],
			))
			(*parent).IngressInterfaces = slices.Delete((*parent).IngressInterfaces, i, i+1)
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
		if value := res.Get("name"); value.Exists() && !data.Name.IsNull() {
			data.Name = types.StringValue(value.String())
		} else {
			data.Name = types.StringNull()
		}
		(*parent).IngressInterfaces[i] = data
	}
	forwardingActionsArray := res.Get("forwardingActions")
	for i := 0; i < len(data.ForwardingActions); i++ {
		keys := [...]string{"matchCriteria.id"}
		keyValues := [...]string{data.ForwardingActions[i].MatchCriteriaId.ValueString()}

		parent := &data
		data := (*parent).ForwardingActions[i]
		var res gjson.Result

		forwardingActionsArray.ForEach(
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
			tflog.Debug(ctx, fmt.Sprintf("removing ForwardingActions[%d] = %+v",
				i,
				(*parent).ForwardingActions[i],
			))
			(*parent).ForwardingActions = slices.Delete((*parent).ForwardingActions, i, i+1)
			i--

			continue
		}
		if value := res.Get("matchCriteria.id"); value.Exists() && !data.MatchCriteriaId.IsNull() {
			data.MatchCriteriaId = types.StringValue(value.String())
		} else {
			data.MatchCriteriaId = types.StringNull()
		}
		if value := res.Get("forwardingActionType"); value.Exists() && !data.ForwardingActionType.IsNull() {
			data.ForwardingActionType = types.StringValue(value.String())
		} else {
			data.ForwardingActionType = types.StringNull()
		}
		egressInterfacesArray := res.Get("egressInterfaces")
		for i := 0; i < len(data.EgressInterfaces); i++ {
			keys := [...]string{"id"}
			keyValues := [...]string{data.EgressInterfaces[i].Id.ValueString()}

			parent := &data
			data := (*parent).EgressInterfaces[i]
			var res gjson.Result

			egressInterfacesArray.ForEach(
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
				tflog.Debug(ctx, fmt.Sprintf("removing EgressInterfaces[%d] = %+v",
					i,
					(*parent).EgressInterfaces[i],
				))
				(*parent).EgressInterfaces = slices.Delete((*parent).EgressInterfaces, i, i+1)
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
			(*parent).EgressInterfaces[i] = data
		}
		if value := res.Get("defaultInterface"); value.Exists() && !data.DefaultInterface.IsNull() {
			data.DefaultInterface = types.BoolValue(value.Bool())
		} else {
			data.DefaultInterface = types.BoolNull()
		}
		if value := res.Get("fragmentForIpv4"); value.Exists() && !data.FragmentForIpv4.IsNull() {
			data.FragmentForIpv4 = types.StringValue(value.String())
		} else {
			data.FragmentForIpv4 = types.StringNull()
		}
		if value := res.Get("nextHopIPv4Addresses"); value.Exists() && !data.NextHopIpv4Addresses.IsNull() {
			data.NextHopIpv4Addresses = helpers.GetStringList(value.Array())
		} else {
			data.NextHopIpv4Addresses = types.ListNull(types.StringType)
		}
		if value := res.Get("nextHopIPv4Default"); value.Exists() && !data.NextHopIpv4Default.IsNull() {
			data.NextHopIpv4Default = helpers.GetStringList(value.Array())
		} else {
			data.NextHopIpv4Default = types.ListNull(types.StringType)
		}
		if value := res.Get("nextHopIPv4Recursive"); value.Exists() && !data.NextHopIpv4Recursive.IsNull() {
			data.NextHopIpv4Recursive = types.StringValue(value.String())
		} else {
			data.NextHopIpv4Recursive = types.StringNull()
		}
		if value := res.Get("nextHopIPv4PeerAddress"); value.Exists() && !data.NextHopIpv4PeerAddress.IsNull() {
			data.NextHopIpv4PeerAddress = types.BoolValue(value.Bool())
		} else {
			data.NextHopIpv4PeerAddress = types.BoolNull()
		}
		if value := res.Get("nextHopIPv6Addresses"); value.Exists() && !data.NextHopIpv6Addresses.IsNull() {
			data.NextHopIpv6Addresses = helpers.GetStringList(value.Array())
		} else {
			data.NextHopIpv6Addresses = types.ListNull(types.StringType)
		}
		if value := res.Get("nextHopIPv6Default"); value.Exists() && !data.NextHopIpv6Default.IsNull() {
			data.NextHopIpv6Default = helpers.GetStringList(value.Array())
		} else {
			data.NextHopIpv6Default = types.ListNull(types.StringType)
		}
		if value := res.Get("nextHopIPv6Recursive"); value.Exists() && !data.NextHopIpv6Recursive.IsNull() {
			data.NextHopIpv6Recursive = types.StringValue(value.String())
		} else {
			data.NextHopIpv6Recursive = types.StringNull()
		}
		if value := res.Get("nextHopIPv6PeerAddress"); value.Exists() && !data.NextHopIpv6PeerAddress.IsNull() {
			data.NextHopIpv6PeerAddress = types.BoolValue(value.Bool())
		} else {
			data.NextHopIpv6PeerAddress = types.BoolNull()
		}
		ipv4VerifyAvailabilityArray := res.Get("ipv4VerifyAvailability")
		for i := 0; i < len(data.Ipv4VerifyAvailability); i++ {
			keys := [...]string{"sequence", "ip", "track"}
			keyValues := [...]string{strconv.FormatInt(data.Ipv4VerifyAvailability[i].Sequence.ValueInt64(), 10), data.Ipv4VerifyAvailability[i].Ip.ValueString(), strconv.FormatInt(data.Ipv4VerifyAvailability[i].Track.ValueInt64(), 10)}

			parent := &data
			data := (*parent).Ipv4VerifyAvailability[i]
			var res gjson.Result

			ipv4VerifyAvailabilityArray.ForEach(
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
				tflog.Debug(ctx, fmt.Sprintf("removing Ipv4VerifyAvailability[%d] = %+v",
					i,
					(*parent).Ipv4VerifyAvailability[i],
				))
				(*parent).Ipv4VerifyAvailability = slices.Delete((*parent).Ipv4VerifyAvailability, i, i+1)
				i--

				continue
			}
			if value := res.Get("sequence"); value.Exists() && !data.Sequence.IsNull() {
				data.Sequence = types.Int64Value(value.Int())
			} else {
				data.Sequence = types.Int64Null()
			}
			if value := res.Get("ip"); value.Exists() && !data.Ip.IsNull() {
				data.Ip = types.StringValue(value.String())
			} else {
				data.Ip = types.StringNull()
			}
			if value := res.Get("track"); value.Exists() && !data.Track.IsNull() {
				data.Track = types.Int64Value(value.Int())
			} else {
				data.Track = types.Int64Null()
			}
			(*parent).Ipv4VerifyAvailability[i] = data
		}
		(*parent).ForwardingActions[i] = data
	}
}

// End of section. //template:end fromBodyPartial

// Section below is generated&owned by "gen/generator.go". //template:begin fromBodyUnknowns

// fromBodyUnknowns updates the Unknown Computed tfstate values from a JSON.
// Known values are not changed (usual for Computed attributes with UseStateForUnknown or with Default).
func (data *DevicePolicyBasedRoute) fromBodyUnknowns(ctx context.Context, res gjson.Result) {
	if data.Type.IsUnknown() {
		if value := res.Get("type"); value.Exists() {
			data.Type = types.StringValue(value.String())
		} else {
			data.Type = types.StringNull()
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
