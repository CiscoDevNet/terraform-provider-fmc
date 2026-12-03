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

	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/tidwall/gjson"
	"github.com/tidwall/sjson"
)

// End of section. //template:end imports

// Section below is generated&owned by "gen/generator.go". //template:begin types

type QoSPolicy struct {
	Id          types.String     `tfsdk:"id"`
	Domain      types.String     `tfsdk:"domain"`
	Name        types.String     `tfsdk:"name"`
	Type        types.String     `tfsdk:"type"`
	Description types.String     `tfsdk:"description"`
	Rules       []QoSPolicyRules `tfsdk:"rules"`
}

type QoSPolicyRules struct {
	Id                         types.String                               `tfsdk:"id"`
	Name                       types.String                               `tfsdk:"name"`
	Enabled                    types.Bool                                 `tfsdk:"enabled"`
	ApplyOn                    types.String                               `tfsdk:"apply_on"`
	TrafficDownloadLimit       types.String                               `tfsdk:"traffic_download_limit"`
	TrafficUploadLimit         types.String                               `tfsdk:"traffic_upload_limit"`
	SourceInterfaces           []QoSPolicyRulesSourceInterfaces           `tfsdk:"source_interfaces"`
	DestinationInterfaces      []QoSPolicyRulesDestinationInterfaces      `tfsdk:"destination_interfaces"`
	SourceNetworkLiterals      []QoSPolicyRulesSourceNetworkLiterals      `tfsdk:"source_network_literals"`
	SourceNetworkObjects       []QoSPolicyRulesSourceNetworkObjects       `tfsdk:"source_network_objects"`
	DestinationNetworkLiterals []QoSPolicyRulesDestinationNetworkLiterals `tfsdk:"destination_network_literals"`
	DestinationNetworkObjects  []QoSPolicyRulesDestinationNetworkObjects  `tfsdk:"destination_network_objects"`
	SourcePortLiterals         []QoSPolicyRulesSourcePortLiterals         `tfsdk:"source_port_literals"`
	SourcePortObjects          []QoSPolicyRulesSourcePortObjects          `tfsdk:"source_port_objects"`
	DestinationPortLiterals    []QoSPolicyRulesDestinationPortLiterals    `tfsdk:"destination_port_literals"`
	DestinationPortObjects     []QoSPolicyRulesDestinationPortObjects     `tfsdk:"destination_port_objects"`
	EndpointDeviceTypes        []QoSPolicyRulesEndpointDeviceTypes        `tfsdk:"endpoint_device_types"`
	UrlLiterals                []QoSPolicyRulesUrlLiterals                `tfsdk:"url_literals"`
	UrlObjects                 []QoSPolicyRulesUrlObjects                 `tfsdk:"url_objects"`
	UrlCategories              []QoSPolicyRulesUrlCategories              `tfsdk:"url_categories"`
	Applications               []QoSPolicyRulesApplications               `tfsdk:"applications"`
	ApplicationFilterObjects   []QoSPolicyRulesApplicationFilterObjects   `tfsdk:"application_filter_objects"`
	ApplicationFilters         []QoSPolicyRulesApplicationFilters         `tfsdk:"application_filters"`
}

type QoSPolicyRulesSourceInterfaces struct {
	Id   types.String `tfsdk:"id"`
	Type types.String `tfsdk:"type"`
}
type QoSPolicyRulesDestinationInterfaces struct {
	Id   types.String `tfsdk:"id"`
	Type types.String `tfsdk:"type"`
}
type QoSPolicyRulesSourceNetworkLiterals struct {
	Value types.String `tfsdk:"value"`
}
type QoSPolicyRulesSourceNetworkObjects struct {
	Id   types.String `tfsdk:"id"`
	Type types.String `tfsdk:"type"`
}
type QoSPolicyRulesDestinationNetworkLiterals struct {
	Value types.String `tfsdk:"value"`
}
type QoSPolicyRulesDestinationNetworkObjects struct {
	Id   types.String `tfsdk:"id"`
	Type types.String `tfsdk:"type"`
}
type QoSPolicyRulesSourcePortLiterals struct {
	Protocol types.String `tfsdk:"protocol"`
	Port     types.String `tfsdk:"port"`
}
type QoSPolicyRulesSourcePortObjects struct {
	Id types.String `tfsdk:"id"`
}
type QoSPolicyRulesDestinationPortLiterals struct {
	Type     types.String `tfsdk:"type"`
	Port     types.String `tfsdk:"port"`
	Protocol types.String `tfsdk:"protocol"`
	IcmpType types.String `tfsdk:"icmp_type"`
	IcmpCode types.String `tfsdk:"icmp_code"`
}
type QoSPolicyRulesDestinationPortObjects struct {
	Id types.String `tfsdk:"id"`
}
type QoSPolicyRulesEndpointDeviceTypes struct {
	Name types.String `tfsdk:"name"`
	Id   types.String `tfsdk:"id"`
	Type types.String `tfsdk:"type"`
}
type QoSPolicyRulesUrlLiterals struct {
	Url types.String `tfsdk:"url"`
}
type QoSPolicyRulesUrlObjects struct {
	Id types.String `tfsdk:"id"`
}
type QoSPolicyRulesUrlCategories struct {
	Id         types.String `tfsdk:"id"`
	Reputation types.String `tfsdk:"reputation"`
}
type QoSPolicyRulesApplications struct {
	Id types.String `tfsdk:"id"`
}
type QoSPolicyRulesApplicationFilterObjects struct {
	Id types.String `tfsdk:"id"`
}
type QoSPolicyRulesApplicationFilters struct {
	Search             types.String                                         `tfsdk:"search"`
	Types              []QoSPolicyRulesApplicationFiltersTypes              `tfsdk:"types"`
	Risks              []QoSPolicyRulesApplicationFiltersRisks              `tfsdk:"risks"`
	BusinessRelevances []QoSPolicyRulesApplicationFiltersBusinessRelevances `tfsdk:"business_relevances"`
	Categories         []QoSPolicyRulesApplicationFiltersCategories         `tfsdk:"categories"`
	Tags               []QoSPolicyRulesApplicationFiltersTags               `tfsdk:"tags"`
	UserObjects        []QoSPolicyRulesApplicationFiltersUserObjects        `tfsdk:"user_objects"`
}

type QoSPolicyRulesApplicationFiltersTypes struct {
	Id types.String `tfsdk:"id"`
}
type QoSPolicyRulesApplicationFiltersRisks struct {
	Id types.String `tfsdk:"id"`
}
type QoSPolicyRulesApplicationFiltersBusinessRelevances struct {
	Id types.String `tfsdk:"id"`
}
type QoSPolicyRulesApplicationFiltersCategories struct {
	Id types.String `tfsdk:"id"`
}
type QoSPolicyRulesApplicationFiltersTags struct {
	Id types.String `tfsdk:"id"`
}
type QoSPolicyRulesApplicationFiltersUserObjects struct {
	Id        types.String `tfsdk:"id"`
	Type      types.String `tfsdk:"type"`
	Name      types.String `tfsdk:"name"`
	RealmId   types.String `tfsdk:"realm_id"`
	RealmType types.String `tfsdk:"realm_type"`
	RealmName types.String `tfsdk:"realm_name"`
}

// End of section. //template:end types

// Section below is generated&owned by "gen/generator.go". //template:begin minimumVersions

// End of section. //template:end minimumVersions

// Section below is generated&owned by "gen/generator.go". //template:begin getPath

func (data QoSPolicy) getPath() string {
	return "/api/fmc_config/v1/domain/{DOMAIN_UUID}/policy/qospolicies"
}

// End of section. //template:end getPath

// Section below is generated&owned by "gen/generator.go". //template:begin toBody

func (data QoSPolicy) toBody(ctx context.Context, state QoSPolicy) string {
	body := ""
	if data.Id.ValueString() != "" {
		body, _ = sjson.Set(body, "id", data.Id.ValueString())
	}
	if !data.Name.IsNull() {
		body, _ = sjson.Set(body, "name", data.Name.ValueString())
	}
	body, _ = sjson.Set(body, "type", "QosPolicy")
	if !data.Description.IsNull() {
		body, _ = sjson.Set(body, "description", data.Description.ValueString())
	}
	if len(data.Rules) > 0 {
		var rulesBody strings.Builder
		rulesBody.WriteString("[")
		for _, item := range data.Rules {
			itemBody := ""
			if !item.Id.IsNull() && !item.Id.IsUnknown() {
				itemBody, _ = sjson.Set(itemBody, "id", item.Id.ValueString())
			}
			itemBody, _ = sjson.Set(itemBody, "type", "QosRule")
			if !item.Name.IsNull() {
				itemBody, _ = sjson.Set(itemBody, "name", item.Name.ValueString())
			}
			if !item.Enabled.IsNull() {
				itemBody, _ = sjson.Set(itemBody, "enabled", item.Enabled.ValueBool())
			}
			if !item.ApplyOn.IsNull() {
				itemBody, _ = sjson.Set(itemBody, "applyOn", item.ApplyOn.ValueString())
			}
			if !item.TrafficDownloadLimit.IsNull() {
				itemBody, _ = sjson.Set(itemBody, "trafficDownloadLimit", item.TrafficDownloadLimit.ValueString())
			}
			if !item.TrafficUploadLimit.IsNull() {
				itemBody, _ = sjson.Set(itemBody, "trafficUploadLimit", item.TrafficUploadLimit.ValueString())
			}
			if len(item.SourceInterfaces) > 0 {
				var sourceInterfacesChildBody strings.Builder
				sourceInterfacesChildBody.WriteString("[")
				for _, childItem := range item.SourceInterfaces {
					itemChildBody := ""
					if !childItem.Id.IsNull() {
						itemChildBody, _ = sjson.Set(itemChildBody, "id", childItem.Id.ValueString())
					}
					if !childItem.Type.IsNull() {
						itemChildBody, _ = sjson.Set(itemChildBody, "type", childItem.Type.ValueString())
					}
					if itemChildBody != "" {
						if sourceInterfacesChildBody.Len() > 1 {
							sourceInterfacesChildBody.WriteString(",")
						}
						sourceInterfacesChildBody.WriteString(itemChildBody)
					}
				}
				sourceInterfacesChildBody.WriteString("]")
				itemBody, _ = sjson.SetRaw(itemBody, "sourceInterfaces", sourceInterfacesChildBody.String())
			}
			if len(item.DestinationInterfaces) > 0 {
				var destinationInterfacesChildBody strings.Builder
				destinationInterfacesChildBody.WriteString("[")
				for _, childItem := range item.DestinationInterfaces {
					itemChildBody := ""
					if !childItem.Id.IsNull() {
						itemChildBody, _ = sjson.Set(itemChildBody, "id", childItem.Id.ValueString())
					}
					if !childItem.Type.IsNull() {
						itemChildBody, _ = sjson.Set(itemChildBody, "type", childItem.Type.ValueString())
					}
					if itemChildBody != "" {
						if destinationInterfacesChildBody.Len() > 1 {
							destinationInterfacesChildBody.WriteString(",")
						}
						destinationInterfacesChildBody.WriteString(itemChildBody)
					}
				}
				destinationInterfacesChildBody.WriteString("]")
				itemBody, _ = sjson.SetRaw(itemBody, "destinationInterfaces", destinationInterfacesChildBody.String())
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
			if len(item.SourcePortObjects) > 0 {
				var sourcePortObjectsChildBody strings.Builder
				sourcePortObjectsChildBody.WriteString("[")
				for _, childItem := range item.SourcePortObjects {
					itemChildBody := ""
					if !childItem.Id.IsNull() {
						itemChildBody, _ = sjson.Set(itemChildBody, "id", childItem.Id.ValueString())
					}
					itemChildBody, _ = sjson.Set(itemChildBody, "type", "AnyNonEmptyString")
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
			if len(item.DestinationPortLiterals) > 0 {
				var destinationPortLiteralsChildBody strings.Builder
				destinationPortLiteralsChildBody.WriteString("[")
				for _, childItem := range item.DestinationPortLiterals {
					itemChildBody := ""
					if !childItem.Type.IsNull() {
						itemChildBody, _ = sjson.Set(itemChildBody, "type", childItem.Type.ValueString())
					}
					if !childItem.Port.IsNull() {
						itemChildBody, _ = sjson.Set(itemChildBody, "port", childItem.Port.ValueString())
					}
					if !childItem.Protocol.IsNull() {
						itemChildBody, _ = sjson.Set(itemChildBody, "protocol", childItem.Protocol.ValueString())
					}
					if !childItem.IcmpType.IsNull() {
						itemChildBody, _ = sjson.Set(itemChildBody, "icmpType", childItem.IcmpType.ValueString())
					}
					if !childItem.IcmpCode.IsNull() {
						itemChildBody, _ = sjson.Set(itemChildBody, "code", childItem.IcmpCode.ValueString())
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
			if len(item.DestinationPortObjects) > 0 {
				var destinationPortObjectsChildBody strings.Builder
				destinationPortObjectsChildBody.WriteString("[")
				for _, childItem := range item.DestinationPortObjects {
					itemChildBody := ""
					if !childItem.Id.IsNull() {
						itemChildBody, _ = sjson.Set(itemChildBody, "id", childItem.Id.ValueString())
					}
					itemChildBody, _ = sjson.Set(itemChildBody, "type", "AnyNonEmptyString")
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
			if len(item.EndpointDeviceTypes) > 0 {
				var endpointDeviceTypesChildBody strings.Builder
				endpointDeviceTypesChildBody.WriteString("[")
				for _, childItem := range item.EndpointDeviceTypes {
					itemChildBody := ""
					if !childItem.Name.IsNull() {
						itemChildBody, _ = sjson.Set(itemChildBody, "name", childItem.Name.ValueString())
					}
					if !childItem.Id.IsNull() {
						itemChildBody, _ = sjson.Set(itemChildBody, "id", childItem.Id.ValueString())
					}
					if !childItem.Type.IsNull() {
						itemChildBody, _ = sjson.Set(itemChildBody, "type", childItem.Type.ValueString())
					}
					if itemChildBody != "" {
						if endpointDeviceTypesChildBody.Len() > 1 {
							endpointDeviceTypesChildBody.WriteString(",")
						}
						endpointDeviceTypesChildBody.WriteString(itemChildBody)
					}
				}
				endpointDeviceTypesChildBody.WriteString("]")
				itemBody, _ = sjson.SetRaw(itemBody, "endPointDeviceTypes", endpointDeviceTypesChildBody.String())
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
			if len(item.UrlObjects) > 0 {
				var urlObjectsChildBody strings.Builder
				urlObjectsChildBody.WriteString("[")
				for _, childItem := range item.UrlObjects {
					itemChildBody := ""
					if !childItem.Id.IsNull() {
						itemChildBody, _ = sjson.Set(itemChildBody, "id", childItem.Id.ValueString())
					}
					itemChildBody, _ = sjson.Set(itemChildBody, "type", "AnyNonEmptyString")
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
			if len(item.UrlCategories) > 0 {
				var urlCategoriesChildBody strings.Builder
				urlCategoriesChildBody.WriteString("[")
				for _, childItem := range item.UrlCategories {
					itemChildBody := ""
					if !childItem.Id.IsNull() {
						itemChildBody, _ = sjson.Set(itemChildBody, "category.id", childItem.Id.ValueString())
					}
					itemChildBody, _ = sjson.Set(itemChildBody, "category.type", "AnyNonEmptyString")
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
			if len(item.ApplicationFilterObjects) > 0 {
				var applicationFilterObjectsChildBody strings.Builder
				applicationFilterObjectsChildBody.WriteString("[")
				for _, childItem := range item.ApplicationFilterObjects {
					itemChildBody := ""
					if !childItem.Id.IsNull() {
						itemChildBody, _ = sjson.Set(itemChildBody, "id", childItem.Id.ValueString())
					}
					if itemChildBody != "" {
						if applicationFilterObjectsChildBody.Len() > 1 {
							applicationFilterObjectsChildBody.WriteString(",")
						}
						applicationFilterObjectsChildBody.WriteString(itemChildBody)
					}
				}
				applicationFilterObjectsChildBody.WriteString("]")
				itemBody, _ = sjson.SetRaw(itemBody, "applications.applicationFilters", applicationFilterObjectsChildBody.String())
			}
			if len(item.ApplicationFilters) > 0 {
				var applicationFiltersChildBody strings.Builder
				applicationFiltersChildBody.WriteString("[")
				for _, childItem := range item.ApplicationFilters {
					itemChildBody := ""
					if !childItem.Search.IsNull() {
						itemChildBody, _ = sjson.Set(itemChildBody, "search", childItem.Search.ValueString())
					}
					if len(childItem.Types) > 0 {
						var typesChildChildBody strings.Builder
						typesChildChildBody.WriteString("[")
						for _, childChildItem := range childItem.Types {
							itemChildChildBody := ""
							if !childChildItem.Id.IsNull() {
								itemChildChildBody, _ = sjson.Set(itemChildChildBody, "id", childChildItem.Id.ValueString())
							}
							if itemChildChildBody != "" {
								if typesChildChildBody.Len() > 1 {
									typesChildChildBody.WriteString(",")
								}
								typesChildChildBody.WriteString(itemChildChildBody)
							}
						}
						typesChildChildBody.WriteString("]")
						itemChildBody, _ = sjson.SetRaw(itemChildBody, "applicationTypes", typesChildChildBody.String())
					}
					if len(childItem.Risks) > 0 {
						var risksChildChildBody strings.Builder
						risksChildChildBody.WriteString("[")
						for _, childChildItem := range childItem.Risks {
							itemChildChildBody := ""
							if !childChildItem.Id.IsNull() {
								itemChildChildBody, _ = sjson.Set(itemChildChildBody, "id", childChildItem.Id.ValueString())
							}
							if itemChildChildBody != "" {
								if risksChildChildBody.Len() > 1 {
									risksChildChildBody.WriteString(",")
								}
								risksChildChildBody.WriteString(itemChildChildBody)
							}
						}
						risksChildChildBody.WriteString("]")
						itemChildBody, _ = sjson.SetRaw(itemChildBody, "risks", risksChildChildBody.String())
					}
					if len(childItem.BusinessRelevances) > 0 {
						var businessRelevancesChildChildBody strings.Builder
						businessRelevancesChildChildBody.WriteString("[")
						for _, childChildItem := range childItem.BusinessRelevances {
							itemChildChildBody := ""
							if !childChildItem.Id.IsNull() {
								itemChildChildBody, _ = sjson.Set(itemChildChildBody, "id", childChildItem.Id.ValueString())
							}
							if itemChildChildBody != "" {
								if businessRelevancesChildChildBody.Len() > 1 {
									businessRelevancesChildChildBody.WriteString(",")
								}
								businessRelevancesChildChildBody.WriteString(itemChildChildBody)
							}
						}
						businessRelevancesChildChildBody.WriteString("]")
						itemChildBody, _ = sjson.SetRaw(itemChildBody, "productivities", businessRelevancesChildChildBody.String())
					}
					if len(childItem.Categories) > 0 {
						var categoriesChildChildBody strings.Builder
						categoriesChildChildBody.WriteString("[")
						for _, childChildItem := range childItem.Categories {
							itemChildChildBody := ""
							if !childChildItem.Id.IsNull() {
								itemChildChildBody, _ = sjson.Set(itemChildChildBody, "id", childChildItem.Id.ValueString())
							}
							if itemChildChildBody != "" {
								if categoriesChildChildBody.Len() > 1 {
									categoriesChildChildBody.WriteString(",")
								}
								categoriesChildChildBody.WriteString(itemChildChildBody)
							}
						}
						categoriesChildChildBody.WriteString("]")
						itemChildBody, _ = sjson.SetRaw(itemChildBody, "categories", categoriesChildChildBody.String())
					}
					if len(childItem.Tags) > 0 {
						var tagsChildChildBody strings.Builder
						tagsChildChildBody.WriteString("[")
						for _, childChildItem := range childItem.Tags {
							itemChildChildBody := ""
							if !childChildItem.Id.IsNull() {
								itemChildChildBody, _ = sjson.Set(itemChildChildBody, "id", childChildItem.Id.ValueString())
							}
							if itemChildChildBody != "" {
								if tagsChildChildBody.Len() > 1 {
									tagsChildChildBody.WriteString(",")
								}
								tagsChildChildBody.WriteString(itemChildChildBody)
							}
						}
						tagsChildChildBody.WriteString("]")
						itemChildBody, _ = sjson.SetRaw(itemChildBody, "tags", tagsChildChildBody.String())
					}
					if len(childItem.UserObjects) > 0 {
						var userObjectsChildChildBody strings.Builder
						userObjectsChildChildBody.WriteString("[")
						for _, childChildItem := range childItem.UserObjects {
							itemChildChildBody := ""
							if !childChildItem.Id.IsNull() {
								itemChildChildBody, _ = sjson.Set(itemChildChildBody, "id", childChildItem.Id.ValueString())
							}
							if !childChildItem.Type.IsNull() {
								itemChildChildBody, _ = sjson.Set(itemChildChildBody, "type", childChildItem.Type.ValueString())
							}
							if !childChildItem.Name.IsNull() {
								itemChildChildBody, _ = sjson.Set(itemChildChildBody, "name", childChildItem.Name.ValueString())
							}
							if !childChildItem.RealmId.IsNull() {
								itemChildChildBody, _ = sjson.Set(itemChildChildBody, "realm.id", childChildItem.RealmId.ValueString())
							}
							if !childChildItem.RealmType.IsNull() {
								itemChildChildBody, _ = sjson.Set(itemChildChildBody, "realm.type", childChildItem.RealmType.ValueString())
							}
							if !childChildItem.RealmName.IsNull() {
								itemChildChildBody, _ = sjson.Set(itemChildChildBody, "realm.name", childChildItem.RealmName.ValueString())
							}
							if itemChildChildBody != "" {
								if userObjectsChildChildBody.Len() > 1 {
									userObjectsChildChildBody.WriteString(",")
								}
								userObjectsChildChildBody.WriteString(itemChildChildBody)
							}
						}
						userObjectsChildChildBody.WriteString("]")
						itemChildBody, _ = sjson.SetRaw(itemChildBody, "users.objects", userObjectsChildChildBody.String())
					}
					if itemChildBody != "" {
						if applicationFiltersChildBody.Len() > 1 {
							applicationFiltersChildBody.WriteString(",")
						}
						applicationFiltersChildBody.WriteString(itemChildBody)
					}
				}
				applicationFiltersChildBody.WriteString("]")
				itemBody, _ = sjson.SetRaw(itemBody, "applications.inlineApplicationFilters", applicationFiltersChildBody.String())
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

func (data *QoSPolicy) fromBody(ctx context.Context, res gjson.Result) {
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
	if value := res.Get("dummy_rules"); value.Exists() {
		data.Rules = make([]QoSPolicyRules, 0, int(value.Get("#").Int()))
		value.ForEach(func(k, res gjson.Result) bool {
			parent := &data
			data := QoSPolicyRules{}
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
			if value := res.Get("applyOn"); value.Exists() {
				data.ApplyOn = types.StringValue(value.String())
			} else {
				data.ApplyOn = types.StringNull()
			}
			if value := res.Get("trafficDownloadLimit"); value.Exists() {
				data.TrafficDownloadLimit = types.StringValue(value.String())
			} else {
				data.TrafficDownloadLimit = types.StringNull()
			}
			if value := res.Get("trafficUploadLimit"); value.Exists() {
				data.TrafficUploadLimit = types.StringValue(value.String())
			} else {
				data.TrafficUploadLimit = types.StringNull()
			}
			if value := res.Get("sourceInterfaces"); value.Exists() {
				data.SourceInterfaces = make([]QoSPolicyRulesSourceInterfaces, 0, int(value.Get("#").Int()))
				value.ForEach(func(k, res gjson.Result) bool {
					parent := &data
					data := QoSPolicyRulesSourceInterfaces{}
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
					(*parent).SourceInterfaces = append((*parent).SourceInterfaces, data)
					return true
				})
			}
			if value := res.Get("destinationInterfaces"); value.Exists() {
				data.DestinationInterfaces = make([]QoSPolicyRulesDestinationInterfaces, 0, int(value.Get("#").Int()))
				value.ForEach(func(k, res gjson.Result) bool {
					parent := &data
					data := QoSPolicyRulesDestinationInterfaces{}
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
					(*parent).DestinationInterfaces = append((*parent).DestinationInterfaces, data)
					return true
				})
			}
			if value := res.Get("sourceNetworks.literals"); value.Exists() {
				data.SourceNetworkLiterals = make([]QoSPolicyRulesSourceNetworkLiterals, 0, int(value.Get("#").Int()))
				value.ForEach(func(k, res gjson.Result) bool {
					parent := &data
					data := QoSPolicyRulesSourceNetworkLiterals{}
					if value := res.Get("value"); value.Exists() {
						data.Value = types.StringValue(value.String())
					} else {
						data.Value = types.StringNull()
					}
					(*parent).SourceNetworkLiterals = append((*parent).SourceNetworkLiterals, data)
					return true
				})
			}
			if value := res.Get("sourceNetworks.objects"); value.Exists() {
				data.SourceNetworkObjects = make([]QoSPolicyRulesSourceNetworkObjects, 0, int(value.Get("#").Int()))
				value.ForEach(func(k, res gjson.Result) bool {
					parent := &data
					data := QoSPolicyRulesSourceNetworkObjects{}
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
			if value := res.Get("destinationNetworks.literals"); value.Exists() {
				data.DestinationNetworkLiterals = make([]QoSPolicyRulesDestinationNetworkLiterals, 0, int(value.Get("#").Int()))
				value.ForEach(func(k, res gjson.Result) bool {
					parent := &data
					data := QoSPolicyRulesDestinationNetworkLiterals{}
					if value := res.Get("value"); value.Exists() {
						data.Value = types.StringValue(value.String())
					} else {
						data.Value = types.StringNull()
					}
					(*parent).DestinationNetworkLiterals = append((*parent).DestinationNetworkLiterals, data)
					return true
				})
			}
			if value := res.Get("destinationNetworks.objects"); value.Exists() {
				data.DestinationNetworkObjects = make([]QoSPolicyRulesDestinationNetworkObjects, 0, int(value.Get("#").Int()))
				value.ForEach(func(k, res gjson.Result) bool {
					parent := &data
					data := QoSPolicyRulesDestinationNetworkObjects{}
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
			if value := res.Get("sourcePorts.literals"); value.Exists() {
				data.SourcePortLiterals = make([]QoSPolicyRulesSourcePortLiterals, 0, int(value.Get("#").Int()))
				value.ForEach(func(k, res gjson.Result) bool {
					parent := &data
					data := QoSPolicyRulesSourcePortLiterals{}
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
			if value := res.Get("sourcePorts.objects"); value.Exists() {
				data.SourcePortObjects = make([]QoSPolicyRulesSourcePortObjects, 0, int(value.Get("#").Int()))
				value.ForEach(func(k, res gjson.Result) bool {
					parent := &data
					data := QoSPolicyRulesSourcePortObjects{}
					if value := res.Get("id"); value.Exists() {
						data.Id = types.StringValue(value.String())
					} else {
						data.Id = types.StringNull()
					}
					(*parent).SourcePortObjects = append((*parent).SourcePortObjects, data)
					return true
				})
			}
			if value := res.Get("destinationPorts.literals"); value.Exists() {
				data.DestinationPortLiterals = make([]QoSPolicyRulesDestinationPortLiterals, 0, int(value.Get("#").Int()))
				value.ForEach(func(k, res gjson.Result) bool {
					parent := &data
					data := QoSPolicyRulesDestinationPortLiterals{}
					if value := res.Get("type"); value.Exists() {
						data.Type = types.StringValue(value.String())
					} else {
						data.Type = types.StringNull()
					}
					if value := res.Get("port"); value.Exists() {
						data.Port = types.StringValue(value.String())
					} else {
						data.Port = types.StringNull()
					}
					if value := res.Get("protocol"); value.Exists() {
						data.Protocol = types.StringValue(value.String())
					} else {
						data.Protocol = types.StringNull()
					}
					if value := res.Get("icmpType"); value.Exists() {
						data.IcmpType = types.StringValue(value.String())
					} else {
						data.IcmpType = types.StringNull()
					}
					if value := res.Get("code"); value.Exists() {
						data.IcmpCode = types.StringValue(value.String())
					} else {
						data.IcmpCode = types.StringNull()
					}
					(*parent).DestinationPortLiterals = append((*parent).DestinationPortLiterals, data)
					return true
				})
			}
			if value := res.Get("destinationPorts.objects"); value.Exists() {
				data.DestinationPortObjects = make([]QoSPolicyRulesDestinationPortObjects, 0, int(value.Get("#").Int()))
				value.ForEach(func(k, res gjson.Result) bool {
					parent := &data
					data := QoSPolicyRulesDestinationPortObjects{}
					if value := res.Get("id"); value.Exists() {
						data.Id = types.StringValue(value.String())
					} else {
						data.Id = types.StringNull()
					}
					(*parent).DestinationPortObjects = append((*parent).DestinationPortObjects, data)
					return true
				})
			}
			if value := res.Get("endPointDeviceTypes"); value.Exists() {
				data.EndpointDeviceTypes = make([]QoSPolicyRulesEndpointDeviceTypes, 0, int(value.Get("#").Int()))
				value.ForEach(func(k, res gjson.Result) bool {
					parent := &data
					data := QoSPolicyRulesEndpointDeviceTypes{}
					if value := res.Get("name"); value.Exists() {
						data.Name = types.StringValue(value.String())
					} else {
						data.Name = types.StringNull()
					}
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
					(*parent).EndpointDeviceTypes = append((*parent).EndpointDeviceTypes, data)
					return true
				})
			}
			if value := res.Get("urls.literals"); value.Exists() {
				data.UrlLiterals = make([]QoSPolicyRulesUrlLiterals, 0, int(value.Get("#").Int()))
				value.ForEach(func(k, res gjson.Result) bool {
					parent := &data
					data := QoSPolicyRulesUrlLiterals{}
					if value := res.Get("url"); value.Exists() {
						data.Url = types.StringValue(value.String())
					} else {
						data.Url = types.StringNull()
					}
					(*parent).UrlLiterals = append((*parent).UrlLiterals, data)
					return true
				})
			}
			if value := res.Get("urls.objects"); value.Exists() {
				data.UrlObjects = make([]QoSPolicyRulesUrlObjects, 0, int(value.Get("#").Int()))
				value.ForEach(func(k, res gjson.Result) bool {
					parent := &data
					data := QoSPolicyRulesUrlObjects{}
					if value := res.Get("id"); value.Exists() {
						data.Id = types.StringValue(value.String())
					} else {
						data.Id = types.StringNull()
					}
					(*parent).UrlObjects = append((*parent).UrlObjects, data)
					return true
				})
			}
			if value := res.Get("urls.urlCategoriesWithReputation"); value.Exists() {
				data.UrlCategories = make([]QoSPolicyRulesUrlCategories, 0, int(value.Get("#").Int()))
				value.ForEach(func(k, res gjson.Result) bool {
					parent := &data
					data := QoSPolicyRulesUrlCategories{}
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
				data.Applications = make([]QoSPolicyRulesApplications, 0, int(value.Get("#").Int()))
				value.ForEach(func(k, res gjson.Result) bool {
					parent := &data
					data := QoSPolicyRulesApplications{}
					if value := res.Get("id"); value.Exists() {
						data.Id = types.StringValue(value.String())
					} else {
						data.Id = types.StringNull()
					}
					(*parent).Applications = append((*parent).Applications, data)
					return true
				})
			}
			if value := res.Get("applications.applicationFilters"); value.Exists() {
				data.ApplicationFilterObjects = make([]QoSPolicyRulesApplicationFilterObjects, 0, int(value.Get("#").Int()))
				value.ForEach(func(k, res gjson.Result) bool {
					parent := &data
					data := QoSPolicyRulesApplicationFilterObjects{}
					if value := res.Get("id"); value.Exists() {
						data.Id = types.StringValue(value.String())
					} else {
						data.Id = types.StringNull()
					}
					(*parent).ApplicationFilterObjects = append((*parent).ApplicationFilterObjects, data)
					return true
				})
			}
			if value := res.Get("applications.inlineApplicationFilters"); value.Exists() {
				data.ApplicationFilters = make([]QoSPolicyRulesApplicationFilters, 0, int(value.Get("#").Int()))
				value.ForEach(func(k, res gjson.Result) bool {
					parent := &data
					data := QoSPolicyRulesApplicationFilters{}
					if value := res.Get("search"); value.Exists() {
						data.Search = types.StringValue(value.String())
					} else {
						data.Search = types.StringNull()
					}
					if value := res.Get("applicationTypes"); value.Exists() {
						data.Types = make([]QoSPolicyRulesApplicationFiltersTypes, 0, int(value.Get("#").Int()))
						value.ForEach(func(k, res gjson.Result) bool {
							parent := &data
							data := QoSPolicyRulesApplicationFiltersTypes{}
							if value := res.Get("id"); value.Exists() {
								data.Id = types.StringValue(value.String())
							} else {
								data.Id = types.StringNull()
							}
							(*parent).Types = append((*parent).Types, data)
							return true
						})
					}
					if value := res.Get("risks"); value.Exists() {
						data.Risks = make([]QoSPolicyRulesApplicationFiltersRisks, 0, int(value.Get("#").Int()))
						value.ForEach(func(k, res gjson.Result) bool {
							parent := &data
							data := QoSPolicyRulesApplicationFiltersRisks{}
							if value := res.Get("id"); value.Exists() {
								data.Id = types.StringValue(value.String())
							} else {
								data.Id = types.StringNull()
							}
							(*parent).Risks = append((*parent).Risks, data)
							return true
						})
					}
					if value := res.Get("productivities"); value.Exists() {
						data.BusinessRelevances = make([]QoSPolicyRulesApplicationFiltersBusinessRelevances, 0, int(value.Get("#").Int()))
						value.ForEach(func(k, res gjson.Result) bool {
							parent := &data
							data := QoSPolicyRulesApplicationFiltersBusinessRelevances{}
							if value := res.Get("id"); value.Exists() {
								data.Id = types.StringValue(value.String())
							} else {
								data.Id = types.StringNull()
							}
							(*parent).BusinessRelevances = append((*parent).BusinessRelevances, data)
							return true
						})
					}
					if value := res.Get("categories"); value.Exists() {
						data.Categories = make([]QoSPolicyRulesApplicationFiltersCategories, 0, int(value.Get("#").Int()))
						value.ForEach(func(k, res gjson.Result) bool {
							parent := &data
							data := QoSPolicyRulesApplicationFiltersCategories{}
							if value := res.Get("id"); value.Exists() {
								data.Id = types.StringValue(value.String())
							} else {
								data.Id = types.StringNull()
							}
							(*parent).Categories = append((*parent).Categories, data)
							return true
						})
					}
					if value := res.Get("tags"); value.Exists() {
						data.Tags = make([]QoSPolicyRulesApplicationFiltersTags, 0, int(value.Get("#").Int()))
						value.ForEach(func(k, res gjson.Result) bool {
							parent := &data
							data := QoSPolicyRulesApplicationFiltersTags{}
							if value := res.Get("id"); value.Exists() {
								data.Id = types.StringValue(value.String())
							} else {
								data.Id = types.StringNull()
							}
							(*parent).Tags = append((*parent).Tags, data)
							return true
						})
					}
					if value := res.Get("users.objects"); value.Exists() {
						data.UserObjects = make([]QoSPolicyRulesApplicationFiltersUserObjects, 0, int(value.Get("#").Int()))
						value.ForEach(func(k, res gjson.Result) bool {
							parent := &data
							data := QoSPolicyRulesApplicationFiltersUserObjects{}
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
							if value := res.Get("realm.id"); value.Exists() {
								data.RealmId = types.StringValue(value.String())
							} else {
								data.RealmId = types.StringNull()
							}
							if value := res.Get("realm.type"); value.Exists() {
								data.RealmType = types.StringValue(value.String())
							} else {
								data.RealmType = types.StringNull()
							}
							if value := res.Get("realm.name"); value.Exists() {
								data.RealmName = types.StringValue(value.String())
							} else {
								data.RealmName = types.StringNull()
							}
							(*parent).UserObjects = append((*parent).UserObjects, data)
							return true
						})
					}
					(*parent).ApplicationFilters = append((*parent).ApplicationFilters, data)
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
func (data *QoSPolicy) fromBodyPartial(ctx context.Context, res gjson.Result) {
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
	rulesArray := res.Get("dummy_rules").Array()
	{
		l := len(rulesArray)
		tflog.Debug(ctx, fmt.Sprintf("dummy_rules array resizing from %d to %d", len(data.Rules), l))
		for i := len(data.Rules); i < l; i++ {
			data.Rules = append(data.Rules, QoSPolicyRules{})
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
		if value := res.Get("applyOn"); value.Exists() && !data.ApplyOn.IsNull() {
			data.ApplyOn = types.StringValue(value.String())
		} else {
			data.ApplyOn = types.StringNull()
		}
		if value := res.Get("trafficDownloadLimit"); value.Exists() && !data.TrafficDownloadLimit.IsNull() {
			data.TrafficDownloadLimit = types.StringValue(value.String())
		} else {
			data.TrafficDownloadLimit = types.StringNull()
		}
		if value := res.Get("trafficUploadLimit"); value.Exists() && !data.TrafficUploadLimit.IsNull() {
			data.TrafficUploadLimit = types.StringValue(value.String())
		} else {
			data.TrafficUploadLimit = types.StringNull()
		}
		sourceInterfacesArray := res.Get("sourceInterfaces")
		for i := 0; i < len(data.SourceInterfaces); i++ {
			keys := [...]string{"id"}
			keyValues := [...]string{data.SourceInterfaces[i].Id.ValueString()}

			parent := &data
			data := (*parent).SourceInterfaces[i]
			var res gjson.Result

			sourceInterfacesArray.ForEach(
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
				tflog.Debug(ctx, fmt.Sprintf("removing SourceInterfaces[%d] = %+v",
					i,
					(*parent).SourceInterfaces[i],
				))
				(*parent).SourceInterfaces = slices.Delete((*parent).SourceInterfaces, i, i+1)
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
			(*parent).SourceInterfaces[i] = data
		}
		destinationInterfacesArray := res.Get("destinationInterfaces")
		for i := 0; i < len(data.DestinationInterfaces); i++ {
			keys := [...]string{"id"}
			keyValues := [...]string{data.DestinationInterfaces[i].Id.ValueString()}

			parent := &data
			data := (*parent).DestinationInterfaces[i]
			var res gjson.Result

			destinationInterfacesArray.ForEach(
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
				tflog.Debug(ctx, fmt.Sprintf("removing DestinationInterfaces[%d] = %+v",
					i,
					(*parent).DestinationInterfaces[i],
				))
				(*parent).DestinationInterfaces = slices.Delete((*parent).DestinationInterfaces, i, i+1)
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
			(*parent).DestinationInterfaces[i] = data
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
			(*parent).SourcePortObjects[i] = data
		}
		destinationPortLiteralsArray := res.Get("destinationPorts.literals")
		for i := 0; i < len(data.DestinationPortLiterals); i++ {
			keys := [...]string{"type", "port", "protocol", "icmpType", "code"}
			keyValues := [...]string{data.DestinationPortLiterals[i].Type.ValueString(), data.DestinationPortLiterals[i].Port.ValueString(), data.DestinationPortLiterals[i].Protocol.ValueString(), data.DestinationPortLiterals[i].IcmpType.ValueString(), data.DestinationPortLiterals[i].IcmpCode.ValueString()}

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
			if value := res.Get("type"); value.Exists() && !data.Type.IsNull() {
				data.Type = types.StringValue(value.String())
			} else {
				data.Type = types.StringNull()
			}
			if value := res.Get("port"); value.Exists() && !data.Port.IsNull() {
				data.Port = types.StringValue(value.String())
			} else {
				data.Port = types.StringNull()
			}
			if value := res.Get("protocol"); value.Exists() && !data.Protocol.IsNull() {
				data.Protocol = types.StringValue(value.String())
			} else {
				data.Protocol = types.StringNull()
			}
			if value := res.Get("icmpType"); value.Exists() && !data.IcmpType.IsNull() {
				data.IcmpType = types.StringValue(value.String())
			} else {
				data.IcmpType = types.StringNull()
			}
			if value := res.Get("code"); value.Exists() && !data.IcmpCode.IsNull() {
				data.IcmpCode = types.StringValue(value.String())
			} else {
				data.IcmpCode = types.StringNull()
			}
			(*parent).DestinationPortLiterals[i] = data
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
			(*parent).DestinationPortObjects[i] = data
		}
		endpointDeviceTypesArray := res.Get("endPointDeviceTypes")
		for i := 0; i < len(data.EndpointDeviceTypes); i++ {
			keys := [...]string{"id"}
			keyValues := [...]string{data.EndpointDeviceTypes[i].Id.ValueString()}

			parent := &data
			data := (*parent).EndpointDeviceTypes[i]
			var res gjson.Result

			endpointDeviceTypesArray.ForEach(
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
				tflog.Debug(ctx, fmt.Sprintf("removing EndpointDeviceTypes[%d] = %+v",
					i,
					(*parent).EndpointDeviceTypes[i],
				))
				(*parent).EndpointDeviceTypes = slices.Delete((*parent).EndpointDeviceTypes, i, i+1)
				i--

				continue
			}
			if value := res.Get("name"); value.Exists() && !data.Name.IsNull() {
				data.Name = types.StringValue(value.String())
			} else {
				data.Name = types.StringNull()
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
			(*parent).EndpointDeviceTypes[i] = data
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
			(*parent).UrlObjects[i] = data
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
			(*parent).Applications[i] = data
		}
		applicationFilterObjectsArray := res.Get("applications.applicationFilters")
		for i := 0; i < len(data.ApplicationFilterObjects); i++ {
			keys := [...]string{"id"}
			keyValues := [...]string{data.ApplicationFilterObjects[i].Id.ValueString()}

			parent := &data
			data := (*parent).ApplicationFilterObjects[i]
			var res gjson.Result

			applicationFilterObjectsArray.ForEach(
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
				tflog.Debug(ctx, fmt.Sprintf("removing ApplicationFilterObjects[%d] = %+v",
					i,
					(*parent).ApplicationFilterObjects[i],
				))
				(*parent).ApplicationFilterObjects = slices.Delete((*parent).ApplicationFilterObjects, i, i+1)
				i--

				continue
			}
			if value := res.Get("id"); value.Exists() && !data.Id.IsNull() {
				data.Id = types.StringValue(value.String())
			} else {
				data.Id = types.StringNull()
			}
			(*parent).ApplicationFilterObjects[i] = data
		}
		applicationFiltersArray := res.Get("applications.inlineApplicationFilters").Array()
		{
			l := len(applicationFiltersArray)
			tflog.Debug(ctx, fmt.Sprintf("applications.inlineApplicationFilters array resizing from %d to %d", len(data.ApplicationFilters), l))
			for i := len(data.ApplicationFilters); i < l; i++ {
				data.ApplicationFilters = append(data.ApplicationFilters, QoSPolicyRulesApplicationFilters{})
			}
			if len(data.ApplicationFilters) > l {
				data.ApplicationFilters = data.ApplicationFilters[:l]
			}
		}
		for i := range data.ApplicationFilters {
			parent := &data
			data := (*parent).ApplicationFilters[i]
			res := applicationFiltersArray[i]
			if value := res.Get("search"); value.Exists() && !data.Search.IsNull() {
				data.Search = types.StringValue(value.String())
			} else {
				data.Search = types.StringNull()
			}
			typesArray := res.Get("applicationTypes")
			for i := 0; i < len(data.Types); i++ {
				keys := [...]string{"id"}
				keyValues := [...]string{data.Types[i].Id.ValueString()}

				parent := &data
				data := (*parent).Types[i]
				var res gjson.Result

				typesArray.ForEach(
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
					tflog.Debug(ctx, fmt.Sprintf("removing Types[%d] = %+v",
						i,
						(*parent).Types[i],
					))
					(*parent).Types = slices.Delete((*parent).Types, i, i+1)
					i--

					continue
				}
				if value := res.Get("id"); value.Exists() && !data.Id.IsNull() {
					data.Id = types.StringValue(value.String())
				} else {
					data.Id = types.StringNull()
				}
				(*parent).Types[i] = data
			}
			risksArray := res.Get("risks")
			for i := 0; i < len(data.Risks); i++ {
				keys := [...]string{"id"}
				keyValues := [...]string{data.Risks[i].Id.ValueString()}

				parent := &data
				data := (*parent).Risks[i]
				var res gjson.Result

				risksArray.ForEach(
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
					tflog.Debug(ctx, fmt.Sprintf("removing Risks[%d] = %+v",
						i,
						(*parent).Risks[i],
					))
					(*parent).Risks = slices.Delete((*parent).Risks, i, i+1)
					i--

					continue
				}
				if value := res.Get("id"); value.Exists() && !data.Id.IsNull() {
					data.Id = types.StringValue(value.String())
				} else {
					data.Id = types.StringNull()
				}
				(*parent).Risks[i] = data
			}
			businessRelevancesArray := res.Get("productivities")
			for i := 0; i < len(data.BusinessRelevances); i++ {
				keys := [...]string{"id"}
				keyValues := [...]string{data.BusinessRelevances[i].Id.ValueString()}

				parent := &data
				data := (*parent).BusinessRelevances[i]
				var res gjson.Result

				businessRelevancesArray.ForEach(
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
					tflog.Debug(ctx, fmt.Sprintf("removing BusinessRelevances[%d] = %+v",
						i,
						(*parent).BusinessRelevances[i],
					))
					(*parent).BusinessRelevances = slices.Delete((*parent).BusinessRelevances, i, i+1)
					i--

					continue
				}
				if value := res.Get("id"); value.Exists() && !data.Id.IsNull() {
					data.Id = types.StringValue(value.String())
				} else {
					data.Id = types.StringNull()
				}
				(*parent).BusinessRelevances[i] = data
			}
			categoriesArray := res.Get("categories")
			for i := 0; i < len(data.Categories); i++ {
				keys := [...]string{"id"}
				keyValues := [...]string{data.Categories[i].Id.ValueString()}

				parent := &data
				data := (*parent).Categories[i]
				var res gjson.Result

				categoriesArray.ForEach(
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
					tflog.Debug(ctx, fmt.Sprintf("removing Categories[%d] = %+v",
						i,
						(*parent).Categories[i],
					))
					(*parent).Categories = slices.Delete((*parent).Categories, i, i+1)
					i--

					continue
				}
				if value := res.Get("id"); value.Exists() && !data.Id.IsNull() {
					data.Id = types.StringValue(value.String())
				} else {
					data.Id = types.StringNull()
				}
				(*parent).Categories[i] = data
			}
			tagsArray := res.Get("tags")
			for i := 0; i < len(data.Tags); i++ {
				keys := [...]string{"id"}
				keyValues := [...]string{data.Tags[i].Id.ValueString()}

				parent := &data
				data := (*parent).Tags[i]
				var res gjson.Result

				tagsArray.ForEach(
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
					tflog.Debug(ctx, fmt.Sprintf("removing Tags[%d] = %+v",
						i,
						(*parent).Tags[i],
					))
					(*parent).Tags = slices.Delete((*parent).Tags, i, i+1)
					i--

					continue
				}
				if value := res.Get("id"); value.Exists() && !data.Id.IsNull() {
					data.Id = types.StringValue(value.String())
				} else {
					data.Id = types.StringNull()
				}
				(*parent).Tags[i] = data
			}
			userObjectsArray := res.Get("users.objects")
			for i := 0; i < len(data.UserObjects); i++ {
				keys := [...]string{"id", "realm.id"}
				keyValues := [...]string{data.UserObjects[i].Id.ValueString(), data.UserObjects[i].RealmId.ValueString()}

				parent := &data
				data := (*parent).UserObjects[i]
				var res gjson.Result

				userObjectsArray.ForEach(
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
					tflog.Debug(ctx, fmt.Sprintf("removing UserObjects[%d] = %+v",
						i,
						(*parent).UserObjects[i],
					))
					(*parent).UserObjects = slices.Delete((*parent).UserObjects, i, i+1)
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
				if value := res.Get("realm.id"); value.Exists() && !data.RealmId.IsNull() {
					data.RealmId = types.StringValue(value.String())
				} else {
					data.RealmId = types.StringNull()
				}
				if value := res.Get("realm.type"); value.Exists() && !data.RealmType.IsNull() {
					data.RealmType = types.StringValue(value.String())
				} else {
					data.RealmType = types.StringNull()
				}
				if value := res.Get("realm.name"); value.Exists() && !data.RealmName.IsNull() {
					data.RealmName = types.StringValue(value.String())
				} else {
					data.RealmName = types.StringNull()
				}
				(*parent).UserObjects[i] = data
			}
			(*parent).ApplicationFilters[i] = data
		}
		(*parent).Rules[i] = data
	}
}

// End of section. //template:end fromBodyPartial

// Section below is generated&owned by "gen/generator.go". //template:begin fromBodyUnknowns

// fromBodyUnknowns updates the Unknown Computed tfstate values from a JSON.
// Known values are not changed (usual for Computed attributes with UseStateForUnknown or with Default).
func (data *QoSPolicy) fromBodyUnknowns(ctx context.Context, res gjson.Result) {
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
