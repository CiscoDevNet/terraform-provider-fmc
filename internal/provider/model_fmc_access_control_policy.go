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
	"math"
	"slices"
	"strings"

	"github.com/CiscoDevNet/terraform-provider-fmc/internal/provider/helpers"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/tidwall/gjson"
	"github.com/tidwall/sjson"
)

// End of section. //template:end imports

// Section below is generated&owned by "gen/generator.go". //template:begin types

type AccessControlPolicy struct {
	Id                              types.String                    `tfsdk:"id"`
	Domain                          types.String                    `tfsdk:"domain"`
	Name                            types.String                    `tfsdk:"name"`
	Type                            types.String                    `tfsdk:"type"`
	Description                     types.String                    `tfsdk:"description"`
	DefaultAction                   types.String                    `tfsdk:"default_action"`
	DefaultActionId                 types.String                    `tfsdk:"default_action_id"`
	DefaultActionLogConnectionBegin types.Bool                      `tfsdk:"default_action_log_connection_begin"`
	DefaultActionLogConnectionEnd   types.Bool                      `tfsdk:"default_action_log_connection_end"`
	DefaultActionSendEventsToFmc    types.Bool                      `tfsdk:"default_action_send_events_to_fmc"`
	DefaultActionSendSyslog         types.Bool                      `tfsdk:"default_action_send_syslog"`
	DefaultActionSyslogAlertId      types.String                    `tfsdk:"default_action_syslog_alert_id"`
	DefaultActionSyslogSeverity     types.String                    `tfsdk:"default_action_syslog_severity"`
	DefaultActionSnmpAlertId        types.String                    `tfsdk:"default_action_snmp_alert_id"`
	DefaultActionIntrusionPolicyId  types.String                    `tfsdk:"default_action_intrusion_policy_id"`
	DefaultActionVariableSetId      types.String                    `tfsdk:"default_action_variable_set_id"`
	PrefilterPolicyId               types.String                    `tfsdk:"prefilter_policy_id"`
	DecryptionPolicyId              types.String                    `tfsdk:"decryption_policy_id"`
	ManageCategories                types.Bool                      `tfsdk:"manage_categories"`
	Categories                      []AccessControlPolicyCategories `tfsdk:"categories"`
	ManageRules                     types.Bool                      `tfsdk:"manage_rules"`
	Rules                           []AccessControlPolicyRules      `tfsdk:"rules"`
}

type AccessControlPolicyCategories struct {
	Id      types.String `tfsdk:"id"`
	Name    types.String `tfsdk:"name"`
	Section types.String `tfsdk:"section"`
}

type AccessControlPolicyRules struct {
	Id                         types.String                                         `tfsdk:"id"`
	Action                     types.String                                         `tfsdk:"action"`
	Name                       types.String                                         `tfsdk:"name"`
	CategoryName               types.String                                         `tfsdk:"category_name"`
	Section                    types.String                                         `tfsdk:"section"`
	Enabled                    types.Bool                                           `tfsdk:"enabled"`
	SourceNetworkLiterals      []AccessControlPolicyRulesSourceNetworkLiterals      `tfsdk:"source_network_literals"`
	DestinationNetworkLiterals []AccessControlPolicyRulesDestinationNetworkLiterals `tfsdk:"destination_network_literals"`
	VlanTagLiterals            []AccessControlPolicyRulesVlanTagLiterals            `tfsdk:"vlan_tag_literals"`
	VlanTagObjects             []AccessControlPolicyRulesVlanTagObjects             `tfsdk:"vlan_tag_objects"`
	SourceNetworkObjects       []AccessControlPolicyRulesSourceNetworkObjects       `tfsdk:"source_network_objects"`
	DestinationNetworkObjects  []AccessControlPolicyRulesDestinationNetworkObjects  `tfsdk:"destination_network_objects"`
	SourceDynamicObjects       []AccessControlPolicyRulesSourceDynamicObjects       `tfsdk:"source_dynamic_objects"`
	DestinationDynamicObjects  []AccessControlPolicyRulesDestinationDynamicObjects  `tfsdk:"destination_dynamic_objects"`
	SourcePortLiterals         []AccessControlPolicyRulesSourcePortLiterals         `tfsdk:"source_port_literals"`
	SourcePortObjects          []AccessControlPolicyRulesSourcePortObjects          `tfsdk:"source_port_objects"`
	DestinationPortLiterals    []AccessControlPolicyRulesDestinationPortLiterals    `tfsdk:"destination_port_literals"`
	DestinationPortObjects     []AccessControlPolicyRulesDestinationPortObjects     `tfsdk:"destination_port_objects"`
	SourceSgtObjects           []AccessControlPolicyRulesSourceSgtObjects           `tfsdk:"source_sgt_objects"`
	EndpointDeviceTypes        []AccessControlPolicyRulesEndpointDeviceTypes        `tfsdk:"endpoint_device_types"`
	DestinationSgtObjects      []AccessControlPolicyRulesDestinationSgtObjects      `tfsdk:"destination_sgt_objects"`
	SourceZones                []AccessControlPolicyRulesSourceZones                `tfsdk:"source_zones"`
	DestinationZones           []AccessControlPolicyRulesDestinationZones           `tfsdk:"destination_zones"`
	UrlLiterals                []AccessControlPolicyRulesUrlLiterals                `tfsdk:"url_literals"`
	UrlObjects                 []AccessControlPolicyRulesUrlObjects                 `tfsdk:"url_objects"`
	UrlCategories              []AccessControlPolicyRulesUrlCategories              `tfsdk:"url_categories"`
	LogConnectionBegin         types.Bool                                           `tfsdk:"log_connection_begin"`
	LogConnectionEnd           types.Bool                                           `tfsdk:"log_connection_end"`
	LogFiles                   types.Bool                                           `tfsdk:"log_files"`
	SendEventsToFmc            types.Bool                                           `tfsdk:"send_events_to_fmc"`
	SendSyslog                 types.Bool                                           `tfsdk:"send_syslog"`
	SyslogAlertId              types.String                                         `tfsdk:"syslog_alert_id"`
	SyslogSeverity             types.String                                         `tfsdk:"syslog_severity"`
	SnmpAlertId                types.String                                         `tfsdk:"snmp_alert_id"`
	Description                types.String                                         `tfsdk:"description"`
	FilePolicyId               types.String                                         `tfsdk:"file_policy_id"`
	IntrusionPolicyId          types.String                                         `tfsdk:"intrusion_policy_id"`
	TimeRangeId                types.String                                         `tfsdk:"time_range_id"`
	VariableSetId              types.String                                         `tfsdk:"variable_set_id"`
	Applications               []AccessControlPolicyRulesApplications               `tfsdk:"applications"`
	ApplicationFilterObjects   []AccessControlPolicyRulesApplicationFilterObjects   `tfsdk:"application_filter_objects"`
	ApplicationFilters         []AccessControlPolicyRulesApplicationFilters         `tfsdk:"application_filters"`
	UserObjects                []AccessControlPolicyRulesUserObjects                `tfsdk:"user_objects"`
}

type AccessControlPolicyRulesSourceNetworkLiterals struct {
	Value types.String `tfsdk:"value"`
}
type AccessControlPolicyRulesDestinationNetworkLiterals struct {
	Value types.String `tfsdk:"value"`
}
type AccessControlPolicyRulesVlanTagLiterals struct {
	StartTag types.String `tfsdk:"start_tag"`
	EndTag   types.String `tfsdk:"end_tag"`
}
type AccessControlPolicyRulesVlanTagObjects struct {
	Id types.String `tfsdk:"id"`
}
type AccessControlPolicyRulesSourceNetworkObjects struct {
	Id   types.String `tfsdk:"id"`
	Type types.String `tfsdk:"type"`
}
type AccessControlPolicyRulesDestinationNetworkObjects struct {
	Id   types.String `tfsdk:"id"`
	Type types.String `tfsdk:"type"`
}
type AccessControlPolicyRulesSourceDynamicObjects struct {
	Id types.String `tfsdk:"id"`
}
type AccessControlPolicyRulesDestinationDynamicObjects struct {
	Id types.String `tfsdk:"id"`
}
type AccessControlPolicyRulesSourcePortLiterals struct {
	Protocol types.String `tfsdk:"protocol"`
	Port     types.String `tfsdk:"port"`
}
type AccessControlPolicyRulesSourcePortObjects struct {
	Id types.String `tfsdk:"id"`
}
type AccessControlPolicyRulesDestinationPortLiterals struct {
	Type     types.String `tfsdk:"type"`
	Port     types.String `tfsdk:"port"`
	Protocol types.String `tfsdk:"protocol"`
	IcmpType types.String `tfsdk:"icmp_type"`
	IcmpCode types.String `tfsdk:"icmp_code"`
}
type AccessControlPolicyRulesDestinationPortObjects struct {
	Id types.String `tfsdk:"id"`
}
type AccessControlPolicyRulesSourceSgtObjects struct {
	Name types.String `tfsdk:"name"`
	Id   types.String `tfsdk:"id"`
	Type types.String `tfsdk:"type"`
}
type AccessControlPolicyRulesEndpointDeviceTypes struct {
	Name types.String `tfsdk:"name"`
	Id   types.String `tfsdk:"id"`
	Type types.String `tfsdk:"type"`
}
type AccessControlPolicyRulesDestinationSgtObjects struct {
	Name types.String `tfsdk:"name"`
	Id   types.String `tfsdk:"id"`
	Type types.String `tfsdk:"type"`
}
type AccessControlPolicyRulesSourceZones struct {
	Id types.String `tfsdk:"id"`
}
type AccessControlPolicyRulesDestinationZones struct {
	Id types.String `tfsdk:"id"`
}
type AccessControlPolicyRulesUrlLiterals struct {
	Url types.String `tfsdk:"url"`
}
type AccessControlPolicyRulesUrlObjects struct {
	Id types.String `tfsdk:"id"`
}
type AccessControlPolicyRulesUrlCategories struct {
	Id         types.String `tfsdk:"id"`
	Reputation types.String `tfsdk:"reputation"`
}
type AccessControlPolicyRulesApplications struct {
	Id types.String `tfsdk:"id"`
}
type AccessControlPolicyRulesApplicationFilterObjects struct {
	Id types.String `tfsdk:"id"`
}
type AccessControlPolicyRulesApplicationFilters struct {
	Search             types.String                                                   `tfsdk:"search"`
	Types              []AccessControlPolicyRulesApplicationFiltersTypes              `tfsdk:"types"`
	Risks              []AccessControlPolicyRulesApplicationFiltersRisks              `tfsdk:"risks"`
	BusinessRelevances []AccessControlPolicyRulesApplicationFiltersBusinessRelevances `tfsdk:"business_relevances"`
	Categories         []AccessControlPolicyRulesApplicationFiltersCategories         `tfsdk:"categories"`
	Tags               []AccessControlPolicyRulesApplicationFiltersTags               `tfsdk:"tags"`
}
type AccessControlPolicyRulesUserObjects struct {
	Id        types.String `tfsdk:"id"`
	Type      types.String `tfsdk:"type"`
	Name      types.String `tfsdk:"name"`
	RealmId   types.String `tfsdk:"realm_id"`
	RealmType types.String `tfsdk:"realm_type"`
	RealmName types.String `tfsdk:"realm_name"`
}

type AccessControlPolicyRulesApplicationFiltersTypes struct {
	Id types.String `tfsdk:"id"`
}
type AccessControlPolicyRulesApplicationFiltersRisks struct {
	Id types.String `tfsdk:"id"`
}
type AccessControlPolicyRulesApplicationFiltersBusinessRelevances struct {
	Id types.String `tfsdk:"id"`
}
type AccessControlPolicyRulesApplicationFiltersCategories struct {
	Id types.String `tfsdk:"id"`
}
type AccessControlPolicyRulesApplicationFiltersTags struct {
	Id types.String `tfsdk:"id"`
}

// End of section. //template:end types

func (c AccessControlPolicyCategories) GetSection() string {
	if s := c.Section.ValueString(); s != "" {
		return s
	}

	if c.Section.IsUnknown() {
		panic(c.Section)
	}

	return "default"
}

func (r AccessControlPolicyRules) GetSection() string {
	if s := r.Section.ValueString(); s != "" {
		return s
	}

	if r.CategoryName.ValueString() != "" {
		return ""
	}

	if r.Section.IsUnknown() {
		panic(r.Section)
	}

	return "default"
}

// Section below is generated&owned by "gen/generator.go". //template:begin minimumVersions

// End of section. //template:end minimumVersions

// Section below is generated&owned by "gen/generator.go". //template:begin getPath

func (data AccessControlPolicy) getPath() string {
	return "/api/fmc_config/v1/domain/{DOMAIN_UUID}/policy/accesspolicies"
}

// End of section. //template:end getPath

// Section below is generated&owned by "gen/generator.go". //template:begin toBody

func (data AccessControlPolicy) toBody(ctx context.Context, state AccessControlPolicy) string {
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
	if !data.DefaultAction.IsNull() {
		body, _ = sjson.Set(body, "defaultAction.action", data.DefaultAction.ValueString())
	}
	if state.DefaultActionId.ValueString() != "" {
		body, _ = sjson.Set(body, "defaultAction.id", state.DefaultActionId.ValueString())
	}
	if !data.DefaultActionLogConnectionBegin.IsNull() {
		body, _ = sjson.Set(body, "defaultAction.logBegin", data.DefaultActionLogConnectionBegin.ValueBool())
	}
	if !data.DefaultActionLogConnectionEnd.IsNull() {
		body, _ = sjson.Set(body, "defaultAction.logEnd", data.DefaultActionLogConnectionEnd.ValueBool())
	}
	if !data.DefaultActionSendEventsToFmc.IsNull() {
		body, _ = sjson.Set(body, "defaultAction.sendEventsToFMC", data.DefaultActionSendEventsToFmc.ValueBool())
	}
	if !data.DefaultActionSendSyslog.IsNull() {
		body, _ = sjson.Set(body, "defaultAction.enableSyslog", data.DefaultActionSendSyslog.ValueBool())
	}
	if !data.DefaultActionSyslogAlertId.IsNull() {
		body, _ = sjson.Set(body, "defaultAction.syslogConfig.id", data.DefaultActionSyslogAlertId.ValueString())
	}
	if !data.DefaultActionSyslogSeverity.IsNull() {
		body, _ = sjson.Set(body, "defaultAction.syslogSeverity", data.DefaultActionSyslogSeverity.ValueString())
	}
	if !data.DefaultActionSnmpAlertId.IsNull() {
		body, _ = sjson.Set(body, "defaultAction.snmpConfig.id", data.DefaultActionSnmpAlertId.ValueString())
	}
	if !data.DefaultActionIntrusionPolicyId.IsNull() {
		body, _ = sjson.Set(body, "defaultAction.intrusionPolicy.id", data.DefaultActionIntrusionPolicyId.ValueString())
	}
	if !data.DefaultActionVariableSetId.IsNull() {
		body, _ = sjson.Set(body, "defaultAction.variableSet.id", data.DefaultActionVariableSetId.ValueString())
	}
	if !data.PrefilterPolicyId.IsNull() {
		body, _ = sjson.Set(body, "prefilterPolicySetting.id", data.PrefilterPolicyId.ValueString())
	}
	if !data.DecryptionPolicyId.IsNull() {
		body, _ = sjson.Set(body, "decryptionPolicySetting.id", data.DecryptionPolicyId.ValueString())
	}
	if len(data.Categories) > 0 {
		var categoriesBody strings.Builder
		categoriesBody.WriteString("[")
		for _, item := range data.Categories {
			itemBody := ""
			if !item.Id.IsNull() && !item.Id.IsUnknown() {
				itemBody, _ = sjson.Set(itemBody, "id", item.Id.ValueString())
			}
			if !item.Name.IsNull() {
				itemBody, _ = sjson.Set(itemBody, "name", item.Name.ValueString())
			}
			if !item.Section.IsNull() {
				itemBody, _ = sjson.Set(itemBody, "metadata.section", item.Section.ValueString())
			}
			if itemBody != "" {
				if categoriesBody.Len() > 1 {
					categoriesBody.WriteString(",")
				}
				categoriesBody.WriteString(itemBody)
			}
		}
		categoriesBody.WriteString("]")
		body, _ = sjson.SetRaw(body, "dummy_categories", categoriesBody.String())
	}
	if len(data.Rules) > 0 {
		var rulesBody strings.Builder
		rulesBody.WriteString("[")
		for _, item := range data.Rules {
			itemBody := ""
			if !item.Id.IsNull() && !item.Id.IsUnknown() {
				itemBody, _ = sjson.Set(itemBody, "id", item.Id.ValueString())
			}
			if !item.Action.IsNull() {
				itemBody, _ = sjson.Set(itemBody, "action", item.Action.ValueString())
			}
			if !item.Name.IsNull() {
				itemBody, _ = sjson.Set(itemBody, "name", item.Name.ValueString())
			}
			if !item.CategoryName.IsNull() {
				itemBody, _ = sjson.Set(itemBody, "metadata.category", item.CategoryName.ValueString())
			}
			if !item.Section.IsNull() {
				itemBody, _ = sjson.Set(itemBody, "metadata.section", item.Section.ValueString())
			}
			if !item.Enabled.IsNull() {
				itemBody, _ = sjson.Set(itemBody, "enabled", item.Enabled.ValueBool())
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
			if len(item.VlanTagLiterals) > 0 {
				var vlanTagLiteralsChildBody strings.Builder
				vlanTagLiteralsChildBody.WriteString("[")
				for _, childItem := range item.VlanTagLiterals {
					itemChildBody := ""
					itemChildBody, _ = sjson.Set(itemChildBody, "type", "AnyNonEmptyString")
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
			if len(item.VlanTagObjects) > 0 {
				var vlanTagObjectsChildBody strings.Builder
				vlanTagObjectsChildBody.WriteString("[")
				for _, childItem := range item.VlanTagObjects {
					itemChildBody := ""
					if !childItem.Id.IsNull() {
						itemChildBody, _ = sjson.Set(itemChildBody, "id", childItem.Id.ValueString())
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
			if len(item.SourceDynamicObjects) > 0 {
				var sourceDynamicObjectsChildBody strings.Builder
				sourceDynamicObjectsChildBody.WriteString("[")
				for _, childItem := range item.SourceDynamicObjects {
					itemChildBody := ""
					if !childItem.Id.IsNull() {
						itemChildBody, _ = sjson.Set(itemChildBody, "id", childItem.Id.ValueString())
					}
					itemChildBody, _ = sjson.Set(itemChildBody, "type", "DynamicObject")
					if itemChildBody != "" {
						if sourceDynamicObjectsChildBody.Len() > 1 {
							sourceDynamicObjectsChildBody.WriteString(",")
						}
						sourceDynamicObjectsChildBody.WriteString(itemChildBody)
					}
				}
				sourceDynamicObjectsChildBody.WriteString("]")
				itemBody, _ = sjson.SetRaw(itemBody, "sourceDynamicObjects.objects", sourceDynamicObjectsChildBody.String())
			}
			if len(item.DestinationDynamicObjects) > 0 {
				var destinationDynamicObjectsChildBody strings.Builder
				destinationDynamicObjectsChildBody.WriteString("[")
				for _, childItem := range item.DestinationDynamicObjects {
					itemChildBody := ""
					if !childItem.Id.IsNull() {
						itemChildBody, _ = sjson.Set(itemChildBody, "id", childItem.Id.ValueString())
					}
					itemChildBody, _ = sjson.Set(itemChildBody, "type", "DynamicObject")
					if itemChildBody != "" {
						if destinationDynamicObjectsChildBody.Len() > 1 {
							destinationDynamicObjectsChildBody.WriteString(",")
						}
						destinationDynamicObjectsChildBody.WriteString(itemChildBody)
					}
				}
				destinationDynamicObjectsChildBody.WriteString("]")
				itemBody, _ = sjson.SetRaw(itemBody, "destinationDynamicObjects.objects", destinationDynamicObjectsChildBody.String())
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
			if len(item.SourceSgtObjects) > 0 {
				var sourceSgtObjectsChildBody strings.Builder
				sourceSgtObjectsChildBody.WriteString("[")
				for _, childItem := range item.SourceSgtObjects {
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
						if sourceSgtObjectsChildBody.Len() > 1 {
							sourceSgtObjectsChildBody.WriteString(",")
						}
						sourceSgtObjectsChildBody.WriteString(itemChildBody)
					}
				}
				sourceSgtObjectsChildBody.WriteString("]")
				itemBody, _ = sjson.SetRaw(itemBody, "sourceSecurityGroupTags.objects", sourceSgtObjectsChildBody.String())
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
			if len(item.DestinationSgtObjects) > 0 {
				var destinationSgtObjectsChildBody strings.Builder
				destinationSgtObjectsChildBody.WriteString("[")
				for _, childItem := range item.DestinationSgtObjects {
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
						if destinationSgtObjectsChildBody.Len() > 1 {
							destinationSgtObjectsChildBody.WriteString(",")
						}
						destinationSgtObjectsChildBody.WriteString(itemChildBody)
					}
				}
				destinationSgtObjectsChildBody.WriteString("]")
				itemBody, _ = sjson.SetRaw(itemBody, "destinationSecurityGroupTags.objects", destinationSgtObjectsChildBody.String())
			}
			if len(item.SourceZones) > 0 {
				var sourceZonesChildBody strings.Builder
				sourceZonesChildBody.WriteString("[")
				for _, childItem := range item.SourceZones {
					itemChildBody := ""
					if !childItem.Id.IsNull() {
						itemChildBody, _ = sjson.Set(itemChildBody, "id", childItem.Id.ValueString())
					}
					itemChildBody, _ = sjson.Set(itemChildBody, "type", "SecurityZone")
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
					itemChildBody, _ = sjson.Set(itemChildBody, "type", "SecurityZone")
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
			if !item.LogConnectionBegin.IsNull() {
				itemBody, _ = sjson.Set(itemBody, "logBegin", item.LogConnectionBegin.ValueBool())
			}
			if !item.LogConnectionEnd.IsNull() {
				itemBody, _ = sjson.Set(itemBody, "logEnd", item.LogConnectionEnd.ValueBool())
			}
			if !item.LogFiles.IsNull() {
				itemBody, _ = sjson.Set(itemBody, "logFiles", item.LogFiles.ValueBool())
			}
			if !item.SendEventsToFmc.IsNull() {
				itemBody, _ = sjson.Set(itemBody, "sendEventsToFMC", item.SendEventsToFmc.ValueBool())
			}
			if !item.SendSyslog.IsNull() {
				itemBody, _ = sjson.Set(itemBody, "enableSyslog", item.SendSyslog.ValueBool())
			}
			if !item.SyslogAlertId.IsNull() {
				itemBody, _ = sjson.Set(itemBody, "syslogConfig.id", item.SyslogAlertId.ValueString())
			}
			if !item.SyslogSeverity.IsNull() {
				itemBody, _ = sjson.Set(itemBody, "syslogSeverity", item.SyslogSeverity.ValueString())
			}
			if !item.SnmpAlertId.IsNull() {
				itemBody, _ = sjson.Set(itemBody, "snmpConfig.id", item.SnmpAlertId.ValueString())
			}
			if !item.Description.IsNull() {
				itemBody, _ = sjson.Set(itemBody, "description", item.Description.ValueString())
			}
			if !item.FilePolicyId.IsNull() {
				itemBody, _ = sjson.Set(itemBody, "filePolicy.id", item.FilePolicyId.ValueString())
			}
			if !item.IntrusionPolicyId.IsNull() {
				itemBody, _ = sjson.Set(itemBody, "ipsPolicy.id", item.IntrusionPolicyId.ValueString())
			}
			if !item.TimeRangeId.IsNull() {
				itemBody, _ = sjson.Set(itemBody, "timeRangeObjects.0.id", item.TimeRangeId.ValueString())
			}
			if !item.VariableSetId.IsNull() {
				itemBody, _ = sjson.Set(itemBody, "variableSet.id", item.VariableSetId.ValueString())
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
			if len(item.UserObjects) > 0 {
				var userObjectsChildBody strings.Builder
				userObjectsChildBody.WriteString("[")
				for _, childItem := range item.UserObjects {
					itemChildBody := ""
					if !childItem.Id.IsNull() {
						itemChildBody, _ = sjson.Set(itemChildBody, "id", childItem.Id.ValueString())
					}
					if !childItem.Type.IsNull() {
						itemChildBody, _ = sjson.Set(itemChildBody, "type", childItem.Type.ValueString())
					}
					if !childItem.Name.IsNull() {
						itemChildBody, _ = sjson.Set(itemChildBody, "name", childItem.Name.ValueString())
					}
					if !childItem.RealmId.IsNull() {
						itemChildBody, _ = sjson.Set(itemChildBody, "realm.id", childItem.RealmId.ValueString())
					}
					if !childItem.RealmType.IsNull() {
						itemChildBody, _ = sjson.Set(itemChildBody, "realm.type", childItem.RealmType.ValueString())
					}
					if !childItem.RealmName.IsNull() {
						itemChildBody, _ = sjson.Set(itemChildBody, "realm.name", childItem.RealmName.ValueString())
					}
					if itemChildBody != "" {
						if userObjectsChildBody.Len() > 1 {
							userObjectsChildBody.WriteString(",")
						}
						userObjectsChildBody.WriteString(itemChildBody)
					}
				}
				userObjectsChildBody.WriteString("]")
				itemBody, _ = sjson.SetRaw(itemBody, "users.objects", userObjectsChildBody.String())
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

func (data *AccessControlPolicy) fromBody(ctx context.Context, res gjson.Result) {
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
	if value := res.Get("defaultAction.action"); value.Exists() {
		data.DefaultAction = types.StringValue(value.String())
	} else {
		data.DefaultAction = types.StringNull()
	}
	if value := res.Get("defaultAction.id"); value.Exists() {
		data.DefaultActionId = types.StringValue(value.String())
	} else {
		data.DefaultActionId = types.StringNull()
	}
	if value := res.Get("defaultAction.logBegin"); value.Exists() {
		data.DefaultActionLogConnectionBegin = types.BoolValue(value.Bool())
	} else {
		data.DefaultActionLogConnectionBegin = types.BoolValue(false)
	}
	if value := res.Get("defaultAction.logEnd"); value.Exists() {
		data.DefaultActionLogConnectionEnd = types.BoolValue(value.Bool())
	} else {
		data.DefaultActionLogConnectionEnd = types.BoolValue(false)
	}
	if value := res.Get("defaultAction.sendEventsToFMC"); value.Exists() {
		data.DefaultActionSendEventsToFmc = types.BoolValue(value.Bool())
	} else {
		data.DefaultActionSendEventsToFmc = types.BoolValue(false)
	}
	if value := res.Get("defaultAction.enableSyslog"); value.Exists() {
		data.DefaultActionSendSyslog = types.BoolValue(value.Bool())
	} else {
		data.DefaultActionSendSyslog = types.BoolNull()
	}
	if value := res.Get("defaultAction.syslogConfig.id"); value.Exists() {
		data.DefaultActionSyslogAlertId = types.StringValue(value.String())
	} else {
		data.DefaultActionSyslogAlertId = types.StringNull()
	}
	if value := res.Get("defaultAction.syslogSeverity"); value.Exists() {
		data.DefaultActionSyslogSeverity = types.StringValue(value.String())
	} else {
		data.DefaultActionSyslogSeverity = types.StringNull()
	}
	if value := res.Get("defaultAction.snmpConfig.id"); value.Exists() {
		data.DefaultActionSnmpAlertId = types.StringValue(value.String())
	} else {
		data.DefaultActionSnmpAlertId = types.StringNull()
	}
	if value := res.Get("defaultAction.intrusionPolicy.id"); value.Exists() {
		data.DefaultActionIntrusionPolicyId = types.StringValue(value.String())
	} else {
		data.DefaultActionIntrusionPolicyId = types.StringNull()
	}
	if value := res.Get("defaultAction.variableSet.id"); value.Exists() {
		data.DefaultActionVariableSetId = types.StringValue(value.String())
	} else {
		data.DefaultActionVariableSetId = types.StringNull()
	}
	if value := res.Get("prefilterPolicySetting.id"); value.Exists() {
		data.PrefilterPolicyId = types.StringValue(value.String())
	} else {
		data.PrefilterPolicyId = types.StringNull()
	}
	if value := res.Get("decryptionPolicySetting.id"); value.Exists() {
		data.DecryptionPolicyId = types.StringValue(value.String())
	} else {
		data.DecryptionPolicyId = types.StringNull()
	}
	data.ManageCategories = types.BoolValue(true)
	if value := res.Get("dummy_categories"); value.Exists() {
		data.Categories = make([]AccessControlPolicyCategories, 0, int(value.Get("#").Int()))
		value.ForEach(func(k, res gjson.Result) bool {
			parent := &data
			data := AccessControlPolicyCategories{}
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
			(*parent).Categories = append((*parent).Categories, data)
			return true
		})
	}
	data.ManageRules = types.BoolValue(true)
	if value := res.Get("dummy_rules"); value.Exists() {
		data.Rules = make([]AccessControlPolicyRules, 0, int(value.Get("#").Int()))
		value.ForEach(func(k, res gjson.Result) bool {
			parent := &data
			data := AccessControlPolicyRules{}
			if value := res.Get("id"); value.Exists() {
				data.Id = types.StringValue(value.String())
			} else {
				data.Id = types.StringNull()
			}
			if value := res.Get("action"); value.Exists() {
				data.Action = types.StringValue(value.String())
			} else {
				data.Action = types.StringNull()
			}
			if value := res.Get("name"); value.Exists() {
				data.Name = types.StringValue(value.String())
			} else {
				data.Name = types.StringNull()
			}
			if value := res.Get("metadata.category"); value.Exists() {
				data.CategoryName = types.StringValue(value.String())
			} else {
				data.CategoryName = types.StringNull()
			}
			if value := res.Get("metadata.section"); value.Exists() {
				data.Section = types.StringValue(value.String())
			} else {
				data.Section = types.StringNull()
			}
			if value := res.Get("enabled"); value.Exists() {
				data.Enabled = types.BoolValue(value.Bool())
			} else {
				data.Enabled = types.BoolValue(true)
			}
			if value := res.Get("sourceNetworks.literals"); value.Exists() {
				data.SourceNetworkLiterals = make([]AccessControlPolicyRulesSourceNetworkLiterals, 0, int(value.Get("#").Int()))
				value.ForEach(func(k, res gjson.Result) bool {
					parent := &data
					data := AccessControlPolicyRulesSourceNetworkLiterals{}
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
				data.DestinationNetworkLiterals = make([]AccessControlPolicyRulesDestinationNetworkLiterals, 0, int(value.Get("#").Int()))
				value.ForEach(func(k, res gjson.Result) bool {
					parent := &data
					data := AccessControlPolicyRulesDestinationNetworkLiterals{}
					if value := res.Get("value"); value.Exists() {
						data.Value = types.StringValue(value.String())
					} else {
						data.Value = types.StringNull()
					}
					(*parent).DestinationNetworkLiterals = append((*parent).DestinationNetworkLiterals, data)
					return true
				})
			}
			if value := res.Get("vlanTags.literals"); value.Exists() {
				data.VlanTagLiterals = make([]AccessControlPolicyRulesVlanTagLiterals, 0, int(value.Get("#").Int()))
				value.ForEach(func(k, res gjson.Result) bool {
					parent := &data
					data := AccessControlPolicyRulesVlanTagLiterals{}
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
			if value := res.Get("vlanTags.objects"); value.Exists() {
				data.VlanTagObjects = make([]AccessControlPolicyRulesVlanTagObjects, 0, int(value.Get("#").Int()))
				value.ForEach(func(k, res gjson.Result) bool {
					parent := &data
					data := AccessControlPolicyRulesVlanTagObjects{}
					if value := res.Get("id"); value.Exists() {
						data.Id = types.StringValue(value.String())
					} else {
						data.Id = types.StringNull()
					}
					(*parent).VlanTagObjects = append((*parent).VlanTagObjects, data)
					return true
				})
			}
			if value := res.Get("sourceNetworks.objects"); value.Exists() {
				data.SourceNetworkObjects = make([]AccessControlPolicyRulesSourceNetworkObjects, 0, int(value.Get("#").Int()))
				value.ForEach(func(k, res gjson.Result) bool {
					parent := &data
					data := AccessControlPolicyRulesSourceNetworkObjects{}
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
				data.DestinationNetworkObjects = make([]AccessControlPolicyRulesDestinationNetworkObjects, 0, int(value.Get("#").Int()))
				value.ForEach(func(k, res gjson.Result) bool {
					parent := &data
					data := AccessControlPolicyRulesDestinationNetworkObjects{}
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
			if value := res.Get("sourceDynamicObjects.objects"); value.Exists() {
				data.SourceDynamicObjects = make([]AccessControlPolicyRulesSourceDynamicObjects, 0, int(value.Get("#").Int()))
				value.ForEach(func(k, res gjson.Result) bool {
					parent := &data
					data := AccessControlPolicyRulesSourceDynamicObjects{}
					if value := res.Get("id"); value.Exists() {
						data.Id = types.StringValue(value.String())
					} else {
						data.Id = types.StringNull()
					}
					(*parent).SourceDynamicObjects = append((*parent).SourceDynamicObjects, data)
					return true
				})
			}
			if value := res.Get("destinationDynamicObjects.objects"); value.Exists() {
				data.DestinationDynamicObjects = make([]AccessControlPolicyRulesDestinationDynamicObjects, 0, int(value.Get("#").Int()))
				value.ForEach(func(k, res gjson.Result) bool {
					parent := &data
					data := AccessControlPolicyRulesDestinationDynamicObjects{}
					if value := res.Get("id"); value.Exists() {
						data.Id = types.StringValue(value.String())
					} else {
						data.Id = types.StringNull()
					}
					(*parent).DestinationDynamicObjects = append((*parent).DestinationDynamicObjects, data)
					return true
				})
			}
			if value := res.Get("sourcePorts.literals"); value.Exists() {
				data.SourcePortLiterals = make([]AccessControlPolicyRulesSourcePortLiterals, 0, int(value.Get("#").Int()))
				value.ForEach(func(k, res gjson.Result) bool {
					parent := &data
					data := AccessControlPolicyRulesSourcePortLiterals{}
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
				data.SourcePortObjects = make([]AccessControlPolicyRulesSourcePortObjects, 0, int(value.Get("#").Int()))
				value.ForEach(func(k, res gjson.Result) bool {
					parent := &data
					data := AccessControlPolicyRulesSourcePortObjects{}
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
				data.DestinationPortLiterals = make([]AccessControlPolicyRulesDestinationPortLiterals, 0, int(value.Get("#").Int()))
				value.ForEach(func(k, res gjson.Result) bool {
					parent := &data
					data := AccessControlPolicyRulesDestinationPortLiterals{}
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
				data.DestinationPortObjects = make([]AccessControlPolicyRulesDestinationPortObjects, 0, int(value.Get("#").Int()))
				value.ForEach(func(k, res gjson.Result) bool {
					parent := &data
					data := AccessControlPolicyRulesDestinationPortObjects{}
					if value := res.Get("id"); value.Exists() {
						data.Id = types.StringValue(value.String())
					} else {
						data.Id = types.StringNull()
					}
					(*parent).DestinationPortObjects = append((*parent).DestinationPortObjects, data)
					return true
				})
			}
			if value := res.Get("sourceSecurityGroupTags.objects"); value.Exists() {
				data.SourceSgtObjects = make([]AccessControlPolicyRulesSourceSgtObjects, 0, int(value.Get("#").Int()))
				value.ForEach(func(k, res gjson.Result) bool {
					parent := &data
					data := AccessControlPolicyRulesSourceSgtObjects{}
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
					(*parent).SourceSgtObjects = append((*parent).SourceSgtObjects, data)
					return true
				})
			}
			if value := res.Get("endPointDeviceTypes"); value.Exists() {
				data.EndpointDeviceTypes = make([]AccessControlPolicyRulesEndpointDeviceTypes, 0, int(value.Get("#").Int()))
				value.ForEach(func(k, res gjson.Result) bool {
					parent := &data
					data := AccessControlPolicyRulesEndpointDeviceTypes{}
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
			if value := res.Get("destinationSecurityGroupTags.objects"); value.Exists() {
				data.DestinationSgtObjects = make([]AccessControlPolicyRulesDestinationSgtObjects, 0, int(value.Get("#").Int()))
				value.ForEach(func(k, res gjson.Result) bool {
					parent := &data
					data := AccessControlPolicyRulesDestinationSgtObjects{}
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
					(*parent).DestinationSgtObjects = append((*parent).DestinationSgtObjects, data)
					return true
				})
			}
			if value := res.Get("sourceZones.objects"); value.Exists() {
				data.SourceZones = make([]AccessControlPolicyRulesSourceZones, 0, int(value.Get("#").Int()))
				value.ForEach(func(k, res gjson.Result) bool {
					parent := &data
					data := AccessControlPolicyRulesSourceZones{}
					if value := res.Get("id"); value.Exists() {
						data.Id = types.StringValue(value.String())
					} else {
						data.Id = types.StringNull()
					}
					(*parent).SourceZones = append((*parent).SourceZones, data)
					return true
				})
			}
			if value := res.Get("destinationZones.objects"); value.Exists() {
				data.DestinationZones = make([]AccessControlPolicyRulesDestinationZones, 0, int(value.Get("#").Int()))
				value.ForEach(func(k, res gjson.Result) bool {
					parent := &data
					data := AccessControlPolicyRulesDestinationZones{}
					if value := res.Get("id"); value.Exists() {
						data.Id = types.StringValue(value.String())
					} else {
						data.Id = types.StringNull()
					}
					(*parent).DestinationZones = append((*parent).DestinationZones, data)
					return true
				})
			}
			if value := res.Get("urls.literals"); value.Exists() {
				data.UrlLiterals = make([]AccessControlPolicyRulesUrlLiterals, 0, int(value.Get("#").Int()))
				value.ForEach(func(k, res gjson.Result) bool {
					parent := &data
					data := AccessControlPolicyRulesUrlLiterals{}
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
				data.UrlObjects = make([]AccessControlPolicyRulesUrlObjects, 0, int(value.Get("#").Int()))
				value.ForEach(func(k, res gjson.Result) bool {
					parent := &data
					data := AccessControlPolicyRulesUrlObjects{}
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
				data.UrlCategories = make([]AccessControlPolicyRulesUrlCategories, 0, int(value.Get("#").Int()))
				value.ForEach(func(k, res gjson.Result) bool {
					parent := &data
					data := AccessControlPolicyRulesUrlCategories{}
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
			if value := res.Get("logBegin"); value.Exists() {
				data.LogConnectionBegin = types.BoolValue(value.Bool())
			} else {
				data.LogConnectionBegin = types.BoolValue(false)
			}
			if value := res.Get("logEnd"); value.Exists() {
				data.LogConnectionEnd = types.BoolValue(value.Bool())
			} else {
				data.LogConnectionEnd = types.BoolValue(false)
			}
			if value := res.Get("logFiles"); value.Exists() {
				data.LogFiles = types.BoolValue(value.Bool())
			} else {
				data.LogFiles = types.BoolValue(false)
			}
			if value := res.Get("sendEventsToFMC"); value.Exists() {
				data.SendEventsToFmc = types.BoolValue(value.Bool())
			} else {
				data.SendEventsToFmc = types.BoolValue(false)
			}
			if value := res.Get("enableSyslog"); value.Exists() {
				data.SendSyslog = types.BoolValue(value.Bool())
			} else {
				data.SendSyslog = types.BoolValue(false)
			}
			if value := res.Get("syslogConfig.id"); value.Exists() {
				data.SyslogAlertId = types.StringValue(value.String())
			} else {
				data.SyslogAlertId = types.StringNull()
			}
			if value := res.Get("syslogSeverity"); value.Exists() {
				data.SyslogSeverity = types.StringValue(value.String())
			} else {
				data.SyslogSeverity = types.StringNull()
			}
			if value := res.Get("snmpConfig.id"); value.Exists() {
				data.SnmpAlertId = types.StringValue(value.String())
			} else {
				data.SnmpAlertId = types.StringNull()
			}
			if value := res.Get("filePolicy.id"); value.Exists() {
				data.FilePolicyId = types.StringValue(value.String())
			} else {
				data.FilePolicyId = types.StringNull()
			}
			if value := res.Get("ipsPolicy.id"); value.Exists() {
				data.IntrusionPolicyId = types.StringValue(value.String())
			} else {
				data.IntrusionPolicyId = types.StringNull()
			}
			if value := res.Get("timeRangeObjects.0.id"); value.Exists() {
				data.TimeRangeId = types.StringValue(value.String())
			} else {
				data.TimeRangeId = types.StringNull()
			}
			if value := res.Get("variableSet.id"); value.Exists() {
				data.VariableSetId = types.StringValue(value.String())
			} else {
				data.VariableSetId = types.StringNull()
			}
			if value := res.Get("applications.applications"); value.Exists() {
				data.Applications = make([]AccessControlPolicyRulesApplications, 0, int(value.Get("#").Int()))
				value.ForEach(func(k, res gjson.Result) bool {
					parent := &data
					data := AccessControlPolicyRulesApplications{}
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
				data.ApplicationFilterObjects = make([]AccessControlPolicyRulesApplicationFilterObjects, 0, int(value.Get("#").Int()))
				value.ForEach(func(k, res gjson.Result) bool {
					parent := &data
					data := AccessControlPolicyRulesApplicationFilterObjects{}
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
				data.ApplicationFilters = make([]AccessControlPolicyRulesApplicationFilters, 0, int(value.Get("#").Int()))
				value.ForEach(func(k, res gjson.Result) bool {
					parent := &data
					data := AccessControlPolicyRulesApplicationFilters{}
					if value := res.Get("search"); value.Exists() {
						data.Search = types.StringValue(value.String())
					} else {
						data.Search = types.StringNull()
					}
					if value := res.Get("applicationTypes"); value.Exists() {
						data.Types = make([]AccessControlPolicyRulesApplicationFiltersTypes, 0, int(value.Get("#").Int()))
						value.ForEach(func(k, res gjson.Result) bool {
							parent := &data
							data := AccessControlPolicyRulesApplicationFiltersTypes{}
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
						data.Risks = make([]AccessControlPolicyRulesApplicationFiltersRisks, 0, int(value.Get("#").Int()))
						value.ForEach(func(k, res gjson.Result) bool {
							parent := &data
							data := AccessControlPolicyRulesApplicationFiltersRisks{}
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
						data.BusinessRelevances = make([]AccessControlPolicyRulesApplicationFiltersBusinessRelevances, 0, int(value.Get("#").Int()))
						value.ForEach(func(k, res gjson.Result) bool {
							parent := &data
							data := AccessControlPolicyRulesApplicationFiltersBusinessRelevances{}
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
						data.Categories = make([]AccessControlPolicyRulesApplicationFiltersCategories, 0, int(value.Get("#").Int()))
						value.ForEach(func(k, res gjson.Result) bool {
							parent := &data
							data := AccessControlPolicyRulesApplicationFiltersCategories{}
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
						data.Tags = make([]AccessControlPolicyRulesApplicationFiltersTags, 0, int(value.Get("#").Int()))
						value.ForEach(func(k, res gjson.Result) bool {
							parent := &data
							data := AccessControlPolicyRulesApplicationFiltersTags{}
							if value := res.Get("id"); value.Exists() {
								data.Id = types.StringValue(value.String())
							} else {
								data.Id = types.StringNull()
							}
							(*parent).Tags = append((*parent).Tags, data)
							return true
						})
					}
					(*parent).ApplicationFilters = append((*parent).ApplicationFilters, data)
					return true
				})
			}
			if value := res.Get("users.objects"); value.Exists() {
				data.UserObjects = make([]AccessControlPolicyRulesUserObjects, 0, int(value.Get("#").Int()))
				value.ForEach(func(k, res gjson.Result) bool {
					parent := &data
					data := AccessControlPolicyRulesUserObjects{}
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
func (data *AccessControlPolicy) fromBodyPartial(ctx context.Context, res gjson.Result) {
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
	if value := res.Get("defaultAction.action"); value.Exists() && !data.DefaultAction.IsNull() {
		data.DefaultAction = types.StringValue(value.String())
	} else {
		data.DefaultAction = types.StringNull()
	}
	if value := res.Get("defaultAction.id"); value.Exists() {
		data.DefaultActionId = types.StringValue(value.String())
	} else {
		data.DefaultActionId = types.StringNull()
	}
	if value := res.Get("defaultAction.logBegin"); value.Exists() && !data.DefaultActionLogConnectionBegin.IsNull() {
		data.DefaultActionLogConnectionBegin = types.BoolValue(value.Bool())
	} else if data.DefaultActionLogConnectionBegin.ValueBool() != false {
		data.DefaultActionLogConnectionBegin = types.BoolNull()
	}
	if value := res.Get("defaultAction.logEnd"); value.Exists() && !data.DefaultActionLogConnectionEnd.IsNull() {
		data.DefaultActionLogConnectionEnd = types.BoolValue(value.Bool())
	} else if data.DefaultActionLogConnectionEnd.ValueBool() != false {
		data.DefaultActionLogConnectionEnd = types.BoolNull()
	}
	if value := res.Get("defaultAction.sendEventsToFMC"); value.Exists() && !data.DefaultActionSendEventsToFmc.IsNull() {
		data.DefaultActionSendEventsToFmc = types.BoolValue(value.Bool())
	} else if data.DefaultActionSendEventsToFmc.ValueBool() != false {
		data.DefaultActionSendEventsToFmc = types.BoolNull()
	}
	if value := res.Get("defaultAction.enableSyslog"); value.Exists() && !data.DefaultActionSendSyslog.IsNull() {
		data.DefaultActionSendSyslog = types.BoolValue(value.Bool())
	} else {
		data.DefaultActionSendSyslog = types.BoolNull()
	}
	if value := res.Get("defaultAction.syslogConfig.id"); value.Exists() && !data.DefaultActionSyslogAlertId.IsNull() {
		data.DefaultActionSyslogAlertId = types.StringValue(value.String())
	} else {
		data.DefaultActionSyslogAlertId = types.StringNull()
	}
	if value := res.Get("defaultAction.syslogSeverity"); value.Exists() && !data.DefaultActionSyslogSeverity.IsNull() {
		data.DefaultActionSyslogSeverity = types.StringValue(value.String())
	} else {
		data.DefaultActionSyslogSeverity = types.StringNull()
	}
	if value := res.Get("defaultAction.snmpConfig.id"); value.Exists() && !data.DefaultActionSnmpAlertId.IsNull() {
		data.DefaultActionSnmpAlertId = types.StringValue(value.String())
	} else {
		data.DefaultActionSnmpAlertId = types.StringNull()
	}
	if value := res.Get("defaultAction.intrusionPolicy.id"); value.Exists() && !data.DefaultActionIntrusionPolicyId.IsNull() {
		data.DefaultActionIntrusionPolicyId = types.StringValue(value.String())
	} else {
		data.DefaultActionIntrusionPolicyId = types.StringNull()
	}
	if value := res.Get("defaultAction.variableSet.id"); value.Exists() && !data.DefaultActionVariableSetId.IsNull() {
		data.DefaultActionVariableSetId = types.StringValue(value.String())
	} else {
		data.DefaultActionVariableSetId = types.StringNull()
	}
	if value := res.Get("prefilterPolicySetting.id"); value.Exists() && !data.PrefilterPolicyId.IsNull() {
		data.PrefilterPolicyId = types.StringValue(value.String())
	} else {
		data.PrefilterPolicyId = types.StringNull()
	}
	if value := res.Get("decryptionPolicySetting.id"); value.Exists() && !data.DecryptionPolicyId.IsNull() {
		data.DecryptionPolicyId = types.StringValue(value.String())
	} else {
		data.DecryptionPolicyId = types.StringNull()
	}
	categoriesArray := res.Get("dummy_categories").Array()
	{
		l := len(categoriesArray)
		tflog.Debug(ctx, fmt.Sprintf("dummy_categories array resizing from %d to %d", len(data.Categories), l))
		for i := len(data.Categories); i < l; i++ {
			data.Categories = append(data.Categories, AccessControlPolicyCategories{})
		}
		if len(data.Categories) > l {
			data.Categories = data.Categories[:l]
		}
	}
	for i := range data.Categories {
		parent := &data
		data := (*parent).Categories[i]
		res := categoriesArray[i]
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
		(*parent).Categories[i] = data
	}
	rulesArray := res.Get("dummy_rules").Array()
	{
		l := len(rulesArray)
		tflog.Debug(ctx, fmt.Sprintf("dummy_rules array resizing from %d to %d", len(data.Rules), l))
		for i := len(data.Rules); i < l; i++ {
			data.Rules = append(data.Rules, AccessControlPolicyRules{})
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
		if value := res.Get("action"); value.Exists() && !data.Action.IsNull() {
			data.Action = types.StringValue(value.String())
		} else {
			data.Action = types.StringNull()
		}
		if value := res.Get("name"); value.Exists() && !data.Name.IsNull() {
			data.Name = types.StringValue(value.String())
		} else {
			data.Name = types.StringNull()
		}
		if value := res.Get("metadata.category"); value.Exists() && !data.CategoryName.IsNull() {
			data.CategoryName = types.StringValue(value.String())
		} else {
			data.CategoryName = types.StringNull()
		}
		if value := res.Get("metadata.section"); value.Exists() && !data.Section.IsNull() {
			data.Section = types.StringValue(value.String())
		} else {
			data.Section = types.StringNull()
		}
		if value := res.Get("enabled"); value.Exists() && !data.Enabled.IsNull() {
			data.Enabled = types.BoolValue(value.Bool())
		} else if data.Enabled.ValueBool() != true {
			data.Enabled = types.BoolNull()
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
		vlanTagLiteralsArray := res.Get("vlanTags.literals")
		for i := 0; i < len(data.VlanTagLiterals); i++ {
			keys := [...]string{"startTag", "endTag"}
			keyValues := [...]string{data.VlanTagLiterals[i].StartTag.ValueString(), data.VlanTagLiterals[i].EndTag.ValueString()}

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
			(*parent).VlanTagObjects[i] = data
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
		sourceDynamicObjectsArray := res.Get("sourceDynamicObjects.objects")
		for i := 0; i < len(data.SourceDynamicObjects); i++ {
			keys := [...]string{"id"}
			keyValues := [...]string{data.SourceDynamicObjects[i].Id.ValueString()}

			parent := &data
			data := (*parent).SourceDynamicObjects[i]
			var res gjson.Result

			sourceDynamicObjectsArray.ForEach(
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
				tflog.Debug(ctx, fmt.Sprintf("removing SourceDynamicObjects[%d] = %+v",
					i,
					(*parent).SourceDynamicObjects[i],
				))
				(*parent).SourceDynamicObjects = slices.Delete((*parent).SourceDynamicObjects, i, i+1)
				i--

				continue
			}
			if value := res.Get("id"); value.Exists() && !data.Id.IsNull() {
				data.Id = types.StringValue(value.String())
			} else {
				data.Id = types.StringNull()
			}
			(*parent).SourceDynamicObjects[i] = data
		}
		destinationDynamicObjectsArray := res.Get("destinationDynamicObjects.objects")
		for i := 0; i < len(data.DestinationDynamicObjects); i++ {
			keys := [...]string{"id"}
			keyValues := [...]string{data.DestinationDynamicObjects[i].Id.ValueString()}

			parent := &data
			data := (*parent).DestinationDynamicObjects[i]
			var res gjson.Result

			destinationDynamicObjectsArray.ForEach(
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
				tflog.Debug(ctx, fmt.Sprintf("removing DestinationDynamicObjects[%d] = %+v",
					i,
					(*parent).DestinationDynamicObjects[i],
				))
				(*parent).DestinationDynamicObjects = slices.Delete((*parent).DestinationDynamicObjects, i, i+1)
				i--

				continue
			}
			if value := res.Get("id"); value.Exists() && !data.Id.IsNull() {
				data.Id = types.StringValue(value.String())
			} else {
				data.Id = types.StringNull()
			}
			(*parent).DestinationDynamicObjects[i] = data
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
		sourceSgtObjectsArray := res.Get("sourceSecurityGroupTags.objects")
		for i := 0; i < len(data.SourceSgtObjects); i++ {
			keys := [...]string{"id"}
			keyValues := [...]string{data.SourceSgtObjects[i].Id.ValueString()}

			parent := &data
			data := (*parent).SourceSgtObjects[i]
			var res gjson.Result

			sourceSgtObjectsArray.ForEach(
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
				tflog.Debug(ctx, fmt.Sprintf("removing SourceSgtObjects[%d] = %+v",
					i,
					(*parent).SourceSgtObjects[i],
				))
				(*parent).SourceSgtObjects = slices.Delete((*parent).SourceSgtObjects, i, i+1)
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
			(*parent).SourceSgtObjects[i] = data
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
		destinationSgtObjectsArray := res.Get("destinationSecurityGroupTags.objects")
		for i := 0; i < len(data.DestinationSgtObjects); i++ {
			keys := [...]string{"id"}
			keyValues := [...]string{data.DestinationSgtObjects[i].Id.ValueString()}

			parent := &data
			data := (*parent).DestinationSgtObjects[i]
			var res gjson.Result

			destinationSgtObjectsArray.ForEach(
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
				tflog.Debug(ctx, fmt.Sprintf("removing DestinationSgtObjects[%d] = %+v",
					i,
					(*parent).DestinationSgtObjects[i],
				))
				(*parent).DestinationSgtObjects = slices.Delete((*parent).DestinationSgtObjects, i, i+1)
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
			(*parent).DestinationSgtObjects[i] = data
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
			(*parent).DestinationZones[i] = data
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
		if value := res.Get("logBegin"); value.Exists() && !data.LogConnectionBegin.IsNull() {
			data.LogConnectionBegin = types.BoolValue(value.Bool())
		} else if data.LogConnectionBegin.ValueBool() != false {
			data.LogConnectionBegin = types.BoolNull()
		}
		if value := res.Get("logEnd"); value.Exists() && !data.LogConnectionEnd.IsNull() {
			data.LogConnectionEnd = types.BoolValue(value.Bool())
		} else if data.LogConnectionEnd.ValueBool() != false {
			data.LogConnectionEnd = types.BoolNull()
		}
		if value := res.Get("logFiles"); value.Exists() && !data.LogFiles.IsNull() {
			data.LogFiles = types.BoolValue(value.Bool())
		} else if data.LogFiles.ValueBool() != false {
			data.LogFiles = types.BoolNull()
		}
		if value := res.Get("sendEventsToFMC"); value.Exists() && !data.SendEventsToFmc.IsNull() {
			data.SendEventsToFmc = types.BoolValue(value.Bool())
		} else if data.SendEventsToFmc.ValueBool() != false {
			data.SendEventsToFmc = types.BoolNull()
		}
		if value := res.Get("enableSyslog"); value.Exists() && !data.SendSyslog.IsNull() {
			data.SendSyslog = types.BoolValue(value.Bool())
		} else if data.SendSyslog.ValueBool() != false {
			data.SendSyslog = types.BoolNull()
		}
		if value := res.Get("syslogConfig.id"); value.Exists() && !data.SyslogAlertId.IsNull() {
			data.SyslogAlertId = types.StringValue(value.String())
		} else {
			data.SyslogAlertId = types.StringNull()
		}
		if value := res.Get("syslogSeverity"); value.Exists() && !data.SyslogSeverity.IsNull() {
			data.SyslogSeverity = types.StringValue(value.String())
		} else {
			data.SyslogSeverity = types.StringNull()
		}
		if value := res.Get("snmpConfig.id"); value.Exists() && !data.SnmpAlertId.IsNull() {
			data.SnmpAlertId = types.StringValue(value.String())
		} else {
			data.SnmpAlertId = types.StringNull()
		}
		if value := res.Get("filePolicy.id"); value.Exists() && !data.FilePolicyId.IsNull() {
			data.FilePolicyId = types.StringValue(value.String())
		} else {
			data.FilePolicyId = types.StringNull()
		}
		if value := res.Get("ipsPolicy.id"); value.Exists() && !data.IntrusionPolicyId.IsNull() {
			data.IntrusionPolicyId = types.StringValue(value.String())
		} else {
			data.IntrusionPolicyId = types.StringNull()
		}
		if value := res.Get("timeRangeObjects.0.id"); value.Exists() && !data.TimeRangeId.IsNull() {
			data.TimeRangeId = types.StringValue(value.String())
		} else {
			data.TimeRangeId = types.StringNull()
		}
		if value := res.Get("variableSet.id"); value.Exists() && !data.VariableSetId.IsNull() {
			data.VariableSetId = types.StringValue(value.String())
		} else {
			data.VariableSetId = types.StringNull()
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
				data.ApplicationFilters = append(data.ApplicationFilters, AccessControlPolicyRulesApplicationFilters{})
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
			(*parent).ApplicationFilters[i] = data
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
		(*parent).Rules[i] = data
	}
}

// End of section. //template:end fromBodyPartial

// adjustFromBody applies a few corrections after an auto-generated fromBody/fromBodyPartial.
func (data *AccessControlPolicy) adjustFromBody(ctx context.Context, res gjson.Result) {
	for i := range data.Rules {
		if data.Rules[i].CategoryName.Equal(types.StringValue("--Undefined--")) {
			data.Rules[i].CategoryName = types.StringNull()
		}

		switch data.Rules[i].CategoryName.ValueString() {
		case "":
			// API has "Mandatory", OAS has "mandatory".
			data.Rules[i].Section = helpers.ToLower(data.Rules[i].Section)
		default:
			if !data.Rules[i].Section.IsUnknown() {
				data.Rules[i].Section = types.StringNull()
			}
		}
	}

	for i := range data.Categories {
		// API has "Mandatory", OAS has "mandatory".
		data.Categories[i].Section = helpers.ToLower(data.Categories[i].Section)
	}
}

// Section below is generated&owned by "gen/generator.go". //template:begin fromBodyUnknowns

// fromBodyUnknowns updates the Unknown Computed tfstate values from a JSON.
// Known values are not changed (usual for Computed attributes with UseStateForUnknown or with Default).
func (data *AccessControlPolicy) fromBodyUnknowns(ctx context.Context, res gjson.Result) {
	if data.Type.IsUnknown() {
		if value := res.Get("type"); value.Exists() {
			data.Type = types.StringValue(value.String())
		} else {
			data.Type = types.StringNull()
		}
	}
	if data.DefaultActionId.IsUnknown() {
		if value := res.Get("defaultAction.id"); value.Exists() {
			data.DefaultActionId = types.StringValue(value.String())
		} else {
			data.DefaultActionId = types.StringNull()
		}
	}
	categoriesArray := res.Get("dummy_categories").Array()
	for i := range data.Categories {
		var r gjson.Result
		if i < len(categoriesArray) {
			r = categoriesArray[i]
		}
		if v := data.Categories[i]; v.Id.IsUnknown() {
			if value := r.Get("id"); value.Exists() {
				v.Id = types.StringValue(value.String())
			} else {
				v.Id = types.StringNull()
			}
			data.Categories[i] = v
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

// NewValidAccessControlPolicy validates the terraform Plan and converts it to a new AccessControlPolicy object.
// Does not tolerate unknown values (IsUnknown), primarily because tfplan.Get cannot unmarshal unknown lists to []T
// and `.rules` and `.categories` attributes have type []T.
func NewValidAccessControlPolicy(ctx context.Context, tfplan tfsdk.Plan) (AccessControlPolicy, diag.Diagnostics) {
	var plan AccessControlPolicy
	diags := tfplan.Get(ctx, &plan)
	if diags.HasError() {
		return plan, diags
	}

	// Validate categories.*.section
	def := types.StringNull()
	insertion := len(plan.Categories)
	for i, cat := range plan.Categories {
		switch {
		case !def.IsNull() && cat.Section.Equal(types.StringValue("mandatory")):
			diags.AddAttributeError(path.Root("categories"), "Wrong order of categories",
				fmt.Sprintf("Category %s must be somewhere above category %s, not below it.\n"+
					"This is because the section=\"mandatory\" categories must precede all other categories.\n",
					cat.Name, def))
			return plan, diags
		case !def.IsNull():
			continue
		case !cat.Section.Equal(types.StringValue("mandatory")):
			def = cat.Name
			insertion = i
		}
	}

	// Validate rules.*.category_name clash with rules.*.section
	for _, rule := range plan.Rules {
		switch {
		case !rule.CategoryName.IsNull() && rule.GetSection() != "":
			diags.AddAttributeError(path.Root("rules"), "Cannot use section together with category_name",
				fmt.Sprintf("Rule %s cannot have both section and category_name specified.", rule.Name))
			return plan, diags
		case rule.CategoryName.Equal(types.StringValue("--Undefined--")):
			diags.AddAttributeError(path.Root("rules"), "Invalid category_name value",
				fmt.Sprintf("Cannot use category_name=%s that value is reserved for internal use.", rule.CategoryName))
			return plan, diags
		}
	}

	// Validate rules.*.action==MONITOR clash
	for _, rule := range plan.Rules {
		switch {
		case rule.Action.ValueString() == "MONITOR" && rule.LogConnectionBegin.ValueBool():
			diags.AddAttributeError(path.Root("rules"), "Cannot use log_connection_begin=true when action=\"MONITOR\"",
				fmt.Sprintf("Rule %s has action=\"MONITOR\" so it must use:\n	log_connection_begin=null/false,\n	log_connection_end=true,\n	send_events_to_fmc=true,", rule.Name))
			return plan, diags
		case rule.Action.ValueString() == "MONITOR" && !rule.LogConnectionEnd.ValueBool():
			diags.AddAttributeError(path.Root("rules"), "Cannot use log_connection_end=false when action=\"MONITOR\"",
				fmt.Sprintf("Rule %s has action=\"MONITOR\" so it must use:\n	log_connection_begin=null/false,\n	log_connection_end=true,\n	send_events_to_fmc=true,", rule.Name))
			return plan, diags
		case rule.Action.ValueString() == "MONITOR" && !rule.SendEventsToFmc.ValueBool():
			diags.AddAttributeError(path.Root("rules"), "Cannot use send_events_to_fmc=false when action=\"MONITOR\"",
				fmt.Sprintf("Rule %s has action=\"MONITOR\" so it must use:\n	log_connection_begin=null/false,\n	log_connection_end=true,\n	send_events_to_fmc=true,", rule.Name))
			return plan, diags
		}
	}

	// Validate rules.*.category_name relative order and rules.*.section relative order.
	type Node struct {
		sec string
		cat string
	}

	ranks := map[Node]int{}
	cat2sec := map[string]string{}
	count := 0
	for _, cat := range plan.Categories {
		if count == insertion {
			ranks[Node{sec: "mandatory", cat: ""}] = count
			count++
		}

		var node Node
		node.cat = cat.Name.ValueString()
		node.sec = cat.Section.ValueString()
		if node.sec == "" {
			node.sec = "default"
		}
		cat2sec[node.cat] = node.sec
		ranks[node] = count
		count++
	}
	ranks[Node{sec: "default", cat: ""}] = math.MaxInt

	var prev Node
	reached := 0
	for i, rule := range plan.Rules {
		var node Node
		node.cat = rule.CategoryName.ValueString()
		node.sec = cat2sec[node.cat]
		if node.sec == "" {
			node.sec = rule.GetSection()
		}

		// Never return to earlier rank.
		if ranks[node] < reached {
			diags.AddAttributeError(path.Root("rules"), "Wrong order of rules",
				fmt.Sprintf("Rule %s must be somewhere above rule %s, not directly below it.\n"+
					"  - rule %s: category_name=%s  section=%s\n"+
					"  - rule %s: category_name=%s  section=%s\n\n"+
					"That's because rules must be in this order (1->4):\n"+
					"  1. All rules from \"mandatory\" categories, in the order of their categories,\n"+
					"  2. then rules from \"mandatory\" section (uncategorized),\n"+
					"  3. then rules from non-mandatory categories, in the order of their categories,\n"+
					"  4. then rules from non-mandatory section (uncategorized).\n",
					plan.Rules[i].Name, plan.Rules[i-1].Name,
					plan.Rules[i-1].Name, plan.Rules[i-1].CategoryName, prev.sec, plan.Rules[i].Name, plan.Rules[i].CategoryName, node.sec))
			return plan, diags
		}

		reached = ranks[node]
		prev = node
	}

	// Only ISESecurityTagGroups are supported for destination SGT objects
	for _, rule := range plan.Rules {
		for _, sgtObject := range rule.DestinationSgtObjects {
			tflog.Debug(ctx, fmt.Sprintf("sgtObject: %+v", sgtObject))
			if sgtObject.Type.ValueString() != "ISESecurityGroupTag" {
				diags.AddError("Invalid Configuration", fmt.Sprintf("Rule: %s, destination_sgt_objects: object type %s is not supported. Only ISESecurityGroupTag is allowed.", rule.Name.ValueString(), sgtObject.Type.ValueString()))
			}
		}
	}

	return plan, diags
}

// filterByPolicyName removes rules / categories inherited from parent policies.
// Keeps rules where metadata.accessPolicy.name matches policyName,
// or where that field is absent (defensive: treat as owned).
func (data *AccessControlPolicy) filterByPolicyName(responseJSON string, policyName string) string {
	if responseJSON == "" || responseJSON == "[]" {
		return "[]"
	}
	parsed := gjson.Parse(responseJSON)
	if !parsed.IsArray() {
		return responseJSON
	}
	var b strings.Builder
	b.WriteByte('[')
	first := true
	parsed.ForEach(func(_, rule gjson.Result) bool {
		ap := rule.Get("metadata.accessPolicy.name")
		if !ap.Exists() || ap.String() == policyName {
			if !first {
				b.WriteByte(',')
			}
			b.WriteString(rule.Raw)
			first = false
		}
		return true
	})
	b.WriteByte(']')
	return b.String()
}
