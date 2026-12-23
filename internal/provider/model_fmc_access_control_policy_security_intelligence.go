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

	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/tidwall/gjson"
	"github.com/tidwall/sjson"
)

// End of section. //template:end imports

// Section below is generated&owned by "gen/generator.go". //template:begin types

type AccessControlPolicySecurityIntelligence struct {
	Id                                        types.String                                               `tfsdk:"id"`
	Domain                                    types.String                                               `tfsdk:"domain"`
	AccessControlPolicyId                     types.String                                               `tfsdk:"access_control_policy_id"`
	Type                                      types.String                                               `tfsdk:"type"`
	NetworksAllowlist                         []AccessControlPolicySecurityIntelligenceNetworksAllowlist `tfsdk:"networks_allowlist"`
	NetworksBlocklist                         []AccessControlPolicySecurityIntelligenceNetworksBlocklist `tfsdk:"networks_blocklist"`
	NetworksBlocklistLoggingEnabled           types.Bool                                                 `tfsdk:"networks_blocklist_logging_enabled"`
	NetworksBlocklistLoggingSendToEventViewer types.Bool                                                 `tfsdk:"networks_blocklist_logging_send_to_event_viewer"`
	NetworksBlocklistLoggingSendToSyslog      types.Bool                                                 `tfsdk:"networks_blocklist_logging_send_to_syslog"`
	NetworksBlocklistLoggingSyslogSeverity    types.String                                               `tfsdk:"networks_blocklist_logging_syslog_severity"`
	NetworksBlocklistLoggingSyslogAlertId     types.String                                               `tfsdk:"networks_blocklist_logging_syslog_alert_id"`
	NetworksBlocklistLoggingSnmpAlertId       types.String                                               `tfsdk:"networks_blocklist_logging_snmp_alert_id"`
	UrlsAllowlist                             []AccessControlPolicySecurityIntelligenceUrlsAllowlist     `tfsdk:"urls_allowlist"`
	UrlsBlocklist                             []AccessControlPolicySecurityIntelligenceUrlsBlocklist     `tfsdk:"urls_blocklist"`
	UrlsBlocklistLoggingEnabled               types.Bool                                                 `tfsdk:"urls_blocklist_logging_enabled"`
	UrlsBlocklistLoggingSendToEventViewer     types.Bool                                                 `tfsdk:"urls_blocklist_logging_send_to_event_viewer"`
	UrlsBlocklistLoggingSendToSyslog          types.Bool                                                 `tfsdk:"urls_blocklist_logging_send_to_syslog"`
	UrlsBlocklistLoggingSyslogSeverity        types.String                                               `tfsdk:"urls_blocklist_logging_syslog_severity"`
	UrlsBlocklistLoggingSyslogAlertId         types.String                                               `tfsdk:"urls_blocklist_logging_syslog_alert_id"`
	UrlsBlocklistLoggingSnmpAlertId           types.String                                               `tfsdk:"urls_blocklist_logging_snmp_alert_id"`
	DnsPolicyId                               types.String                                               `tfsdk:"dns_policy_id"`
	DnsBlocklistLoggingEnabled                types.Bool                                                 `tfsdk:"dns_blocklist_logging_enabled"`
	DnsBlocklistLoggingSendToEventViewer      types.Bool                                                 `tfsdk:"dns_blocklist_logging_send_to_event_viewer"`
	DnsBlocklistLoggingSendToSyslog           types.Bool                                                 `tfsdk:"dns_blocklist_logging_send_to_syslog"`
	DnsBlocklistLoggingSyslogSeverity         types.String                                               `tfsdk:"dns_blocklist_logging_syslog_severity"`
	DnsBlocklistLoggingSyslogAlertId          types.String                                               `tfsdk:"dns_blocklist_logging_syslog_alert_id"`
	DnsBlocklistLoggingSnmpAlertId            types.String                                               `tfsdk:"dns_blocklist_logging_snmp_alert_id"`
	UmbrellaDnsPolicyId                       types.String                                               `tfsdk:"umbrella_dns_policy_id"`
}

type AccessControlPolicySecurityIntelligenceNetworksAllowlist struct {
	Id   types.String `tfsdk:"id"`
	Type types.String `tfsdk:"type"`
}

type AccessControlPolicySecurityIntelligenceNetworksBlocklist struct {
	Id   types.String `tfsdk:"id"`
	Type types.String `tfsdk:"type"`
}

type AccessControlPolicySecurityIntelligenceUrlsAllowlist struct {
	Id   types.String `tfsdk:"id"`
	Type types.String `tfsdk:"type"`
}

type AccessControlPolicySecurityIntelligenceUrlsBlocklist struct {
	Id   types.String `tfsdk:"id"`
	Type types.String `tfsdk:"type"`
}

// End of section. //template:end types

// Section below is generated&owned by "gen/generator.go". //template:begin minimumVersions

// End of section. //template:end minimumVersions

// Section below is generated&owned by "gen/generator.go". //template:begin getPath

func (data AccessControlPolicySecurityIntelligence) getPath() string {
	return fmt.Sprintf("/api/fmc_config/v1/domain/{DOMAIN_UUID}/policy/accesspolicies/%v/securityintelligencepolicies", url.QueryEscape(data.AccessControlPolicyId.ValueString()))
}

// End of section. //template:end getPath

// Section below is generated&owned by "gen/generator.go". //template:begin toBody

func (data AccessControlPolicySecurityIntelligence) toBody(ctx context.Context, state AccessControlPolicySecurityIntelligence) string {
	body := ""
	if data.Id.ValueString() != "" {
		body, _ = sjson.Set(body, "id", data.Id.ValueString())
	}
	if len(data.NetworksAllowlist) > 0 {
		var networksAllowlistBody strings.Builder
		networksAllowlistBody.WriteString("[")
		for _, item := range data.NetworksAllowlist {
			itemBody := ""
			if !item.Id.IsNull() {
				itemBody, _ = sjson.Set(itemBody, "network.id", item.Id.ValueString())
			}
			if !item.Type.IsNull() {
				itemBody, _ = sjson.Set(itemBody, "network.type", item.Type.ValueString())
			}
			if itemBody != "" {
				if networksAllowlistBody.Len() > 1 {
					networksAllowlistBody.WriteString(",")
				}
				networksAllowlistBody.WriteString(itemBody)
			}
		}
		networksAllowlistBody.WriteString("]")
		body, _ = sjson.SetRaw(body, "networks.allowlist", networksAllowlistBody.String())
	}
	if len(data.NetworksBlocklist) > 0 {
		var networksBlocklistBody strings.Builder
		networksBlocklistBody.WriteString("[")
		for _, item := range data.NetworksBlocklist {
			itemBody := ""
			if !item.Id.IsNull() {
				itemBody, _ = sjson.Set(itemBody, "network.id", item.Id.ValueString())
			}
			if !item.Type.IsNull() {
				itemBody, _ = sjson.Set(itemBody, "network.type", item.Type.ValueString())
			}
			if itemBody != "" {
				if networksBlocklistBody.Len() > 1 {
					networksBlocklistBody.WriteString(",")
				}
				networksBlocklistBody.WriteString(itemBody)
			}
		}
		networksBlocklistBody.WriteString("]")
		body, _ = sjson.SetRaw(body, "networks.blocklist", networksBlocklistBody.String())
	}
	if !data.NetworksBlocklistLoggingEnabled.IsNull() {
		body, _ = sjson.Set(body, "networks.blocklistLogging.enableLogging", data.NetworksBlocklistLoggingEnabled.ValueBool())
	}
	if !data.NetworksBlocklistLoggingSendToEventViewer.IsNull() {
		body, _ = sjson.Set(body, "networks.blocklistLogging.sendLogsToEventViewer", data.NetworksBlocklistLoggingSendToEventViewer.ValueBool())
	}
	if !data.NetworksBlocklistLoggingSendToSyslog.IsNull() {
		body, _ = sjson.Set(body, "networks.blocklistLogging.sendLogsToSyslogServer", data.NetworksBlocklistLoggingSendToSyslog.ValueBool())
	}
	if !data.NetworksBlocklistLoggingSyslogSeverity.IsNull() {
		body, _ = sjson.Set(body, "networks.blocklistLogging.overrideSeverity", data.NetworksBlocklistLoggingSyslogSeverity.ValueString())
	}
	if !data.NetworksBlocklistLoggingSyslogAlertId.IsNull() {
		body, _ = sjson.Set(body, "networks.blocklistLogging.overrideSyslogServer.id", data.NetworksBlocklistLoggingSyslogAlertId.ValueString())
	}
	if !data.NetworksBlocklistLoggingSnmpAlertId.IsNull() {
		body, _ = sjson.Set(body, "networks.blocklistLogging.snmpTrap.id", data.NetworksBlocklistLoggingSnmpAlertId.ValueString())
	}
	if len(data.UrlsAllowlist) > 0 {
		var urlsAllowlistBody strings.Builder
		urlsAllowlistBody.WriteString("[")
		for _, item := range data.UrlsAllowlist {
			itemBody := ""
			if !item.Id.IsNull() {
				itemBody, _ = sjson.Set(itemBody, "url.id", item.Id.ValueString())
			}
			if !item.Type.IsNull() {
				itemBody, _ = sjson.Set(itemBody, "url.type", item.Type.ValueString())
			}
			if itemBody != "" {
				if urlsAllowlistBody.Len() > 1 {
					urlsAllowlistBody.WriteString(",")
				}
				urlsAllowlistBody.WriteString(itemBody)
			}
		}
		urlsAllowlistBody.WriteString("]")
		body, _ = sjson.SetRaw(body, "urls.allowlist", urlsAllowlistBody.String())
	}
	if len(data.UrlsBlocklist) > 0 {
		var urlsBlocklistBody strings.Builder
		urlsBlocklistBody.WriteString("[")
		for _, item := range data.UrlsBlocklist {
			itemBody := ""
			if !item.Id.IsNull() {
				itemBody, _ = sjson.Set(itemBody, "url.id", item.Id.ValueString())
			}
			if !item.Type.IsNull() {
				itemBody, _ = sjson.Set(itemBody, "url.type", item.Type.ValueString())
			}
			if itemBody != "" {
				if urlsBlocklistBody.Len() > 1 {
					urlsBlocklistBody.WriteString(",")
				}
				urlsBlocklistBody.WriteString(itemBody)
			}
		}
		urlsBlocklistBody.WriteString("]")
		body, _ = sjson.SetRaw(body, "urls.blocklist", urlsBlocklistBody.String())
	}
	if !data.UrlsBlocklistLoggingEnabled.IsNull() {
		body, _ = sjson.Set(body, "urls.blocklistLogging.enableLogging", data.UrlsBlocklistLoggingEnabled.ValueBool())
	}
	if !data.UrlsBlocklistLoggingSendToEventViewer.IsNull() {
		body, _ = sjson.Set(body, "urls.blocklistLogging.sendLogsToEventViewer", data.UrlsBlocklistLoggingSendToEventViewer.ValueBool())
	}
	if !data.UrlsBlocklistLoggingSendToSyslog.IsNull() {
		body, _ = sjson.Set(body, "urls.blocklistLogging.sendLogsToSyslogServer", data.UrlsBlocklistLoggingSendToSyslog.ValueBool())
	}
	if !data.UrlsBlocklistLoggingSyslogSeverity.IsNull() {
		body, _ = sjson.Set(body, "urls.blocklistLogging.overrideSeverity", data.UrlsBlocklistLoggingSyslogSeverity.ValueString())
	}
	if !data.UrlsBlocklistLoggingSyslogAlertId.IsNull() {
		body, _ = sjson.Set(body, "urls.blocklistLogging.overrideSyslogServer.id", data.UrlsBlocklistLoggingSyslogAlertId.ValueString())
	}
	if !data.UrlsBlocklistLoggingSnmpAlertId.IsNull() {
		body, _ = sjson.Set(body, "urls.blocklistLogging.snmpTrap.id", data.UrlsBlocklistLoggingSnmpAlertId.ValueString())
	}
	if !data.DnsPolicyId.IsNull() {
		body, _ = sjson.Set(body, "dnsPolicy.id", data.DnsPolicyId.ValueString())
	}
	if !data.DnsBlocklistLoggingEnabled.IsNull() {
		body, _ = sjson.Set(body, "dnsPolicy.blocklistLogging.enableLogging", data.DnsBlocklistLoggingEnabled.ValueBool())
	}
	if !data.DnsBlocklistLoggingSendToEventViewer.IsNull() {
		body, _ = sjson.Set(body, "dnsPolicy.blocklistLogging.sendLogsToEventViewer", data.DnsBlocklistLoggingSendToEventViewer.ValueBool())
	}
	if !data.DnsBlocklistLoggingSendToSyslog.IsNull() {
		body, _ = sjson.Set(body, "dnsPolicy.blocklistLogging.sendLogsToSyslogServer", data.DnsBlocklistLoggingSendToSyslog.ValueBool())
	}
	if !data.DnsBlocklistLoggingSyslogSeverity.IsNull() {
		body, _ = sjson.Set(body, "dnsPolicy.blocklistLogging.overrideSeverity", data.DnsBlocklistLoggingSyslogSeverity.ValueString())
	}
	if !data.DnsBlocklistLoggingSyslogAlertId.IsNull() {
		body, _ = sjson.Set(body, "dnsPolicy.blocklistLogging.overrideSyslogServer.id", data.DnsBlocklistLoggingSyslogAlertId.ValueString())
	}
	if !data.DnsBlocklistLoggingSnmpAlertId.IsNull() {
		body, _ = sjson.Set(body, "dnsPolicy.blocklistLogging.snmpTrap.id", data.DnsBlocklistLoggingSnmpAlertId.ValueString())
	}
	if !data.UmbrellaDnsPolicyId.IsNull() {
		body, _ = sjson.Set(body, "umbrellaDNSPolicy.id", data.UmbrellaDnsPolicyId.ValueString())
	}
	return body
}

// End of section. //template:end toBody

// Section below is generated&owned by "gen/generator.go". //template:begin fromBody

func (data *AccessControlPolicySecurityIntelligence) fromBody(ctx context.Context, res gjson.Result) {
	if value := res.Get("type"); value.Exists() {
		data.Type = types.StringValue(value.String())
	} else {
		data.Type = types.StringNull()
	}
	if value := res.Get("networks.allowlist"); value.Exists() {
		data.NetworksAllowlist = make([]AccessControlPolicySecurityIntelligenceNetworksAllowlist, 0, int(value.Get("#").Int()))
		value.ForEach(func(k, res gjson.Result) bool {
			parent := &data
			data := AccessControlPolicySecurityIntelligenceNetworksAllowlist{}
			if value := res.Get("network.id"); value.Exists() {
				data.Id = types.StringValue(value.String())
			} else {
				data.Id = types.StringNull()
			}
			if value := res.Get("network.type"); value.Exists() {
				data.Type = types.StringValue(value.String())
			} else {
				data.Type = types.StringNull()
			}
			(*parent).NetworksAllowlist = append((*parent).NetworksAllowlist, data)
			return true
		})
	}
	if value := res.Get("networks.blocklist"); value.Exists() {
		data.NetworksBlocklist = make([]AccessControlPolicySecurityIntelligenceNetworksBlocklist, 0, int(value.Get("#").Int()))
		value.ForEach(func(k, res gjson.Result) bool {
			parent := &data
			data := AccessControlPolicySecurityIntelligenceNetworksBlocklist{}
			if value := res.Get("network.id"); value.Exists() {
				data.Id = types.StringValue(value.String())
			} else {
				data.Id = types.StringNull()
			}
			if value := res.Get("network.type"); value.Exists() {
				data.Type = types.StringValue(value.String())
			} else {
				data.Type = types.StringNull()
			}
			(*parent).NetworksBlocklist = append((*parent).NetworksBlocklist, data)
			return true
		})
	}
	if value := res.Get("networks.blocklistLogging.enableLogging"); value.Exists() {
		data.NetworksBlocklistLoggingEnabled = types.BoolValue(value.Bool())
	} else {
		data.NetworksBlocklistLoggingEnabled = types.BoolNull()
	}
	if value := res.Get("networks.blocklistLogging.sendLogsToEventViewer"); value.Exists() {
		data.NetworksBlocklistLoggingSendToEventViewer = types.BoolValue(value.Bool())
	} else {
		data.NetworksBlocklistLoggingSendToEventViewer = types.BoolNull()
	}
	if value := res.Get("networks.blocklistLogging.sendLogsToSyslogServer"); value.Exists() {
		data.NetworksBlocklistLoggingSendToSyslog = types.BoolValue(value.Bool())
	} else {
		data.NetworksBlocklistLoggingSendToSyslog = types.BoolNull()
	}
	if value := res.Get("networks.blocklistLogging.overrideSeverity"); value.Exists() {
		data.NetworksBlocklistLoggingSyslogSeverity = types.StringValue(value.String())
	} else {
		data.NetworksBlocklistLoggingSyslogSeverity = types.StringNull()
	}
	if value := res.Get("networks.blocklistLogging.overrideSyslogServer.id"); value.Exists() {
		data.NetworksBlocklistLoggingSyslogAlertId = types.StringValue(value.String())
	} else {
		data.NetworksBlocklistLoggingSyslogAlertId = types.StringNull()
	}
	if value := res.Get("networks.blocklistLogging.snmpTrap.id"); value.Exists() {
		data.NetworksBlocklistLoggingSnmpAlertId = types.StringValue(value.String())
	} else {
		data.NetworksBlocklistLoggingSnmpAlertId = types.StringNull()
	}
	if value := res.Get("urls.allowlist"); value.Exists() {
		data.UrlsAllowlist = make([]AccessControlPolicySecurityIntelligenceUrlsAllowlist, 0, int(value.Get("#").Int()))
		value.ForEach(func(k, res gjson.Result) bool {
			parent := &data
			data := AccessControlPolicySecurityIntelligenceUrlsAllowlist{}
			if value := res.Get("url.id"); value.Exists() {
				data.Id = types.StringValue(value.String())
			} else {
				data.Id = types.StringNull()
			}
			if value := res.Get("url.type"); value.Exists() {
				data.Type = types.StringValue(value.String())
			} else {
				data.Type = types.StringNull()
			}
			(*parent).UrlsAllowlist = append((*parent).UrlsAllowlist, data)
			return true
		})
	}
	if value := res.Get("urls.blocklist"); value.Exists() {
		data.UrlsBlocklist = make([]AccessControlPolicySecurityIntelligenceUrlsBlocklist, 0, int(value.Get("#").Int()))
		value.ForEach(func(k, res gjson.Result) bool {
			parent := &data
			data := AccessControlPolicySecurityIntelligenceUrlsBlocklist{}
			if value := res.Get("url.id"); value.Exists() {
				data.Id = types.StringValue(value.String())
			} else {
				data.Id = types.StringNull()
			}
			if value := res.Get("url.type"); value.Exists() {
				data.Type = types.StringValue(value.String())
			} else {
				data.Type = types.StringNull()
			}
			(*parent).UrlsBlocklist = append((*parent).UrlsBlocklist, data)
			return true
		})
	}
	if value := res.Get("urls.blocklistLogging.enableLogging"); value.Exists() {
		data.UrlsBlocklistLoggingEnabled = types.BoolValue(value.Bool())
	} else {
		data.UrlsBlocklistLoggingEnabled = types.BoolNull()
	}
	if value := res.Get("urls.blocklistLogging.sendLogsToEventViewer"); value.Exists() {
		data.UrlsBlocklistLoggingSendToEventViewer = types.BoolValue(value.Bool())
	} else {
		data.UrlsBlocklistLoggingSendToEventViewer = types.BoolNull()
	}
	if value := res.Get("urls.blocklistLogging.sendLogsToSyslogServer"); value.Exists() {
		data.UrlsBlocklistLoggingSendToSyslog = types.BoolValue(value.Bool())
	} else {
		data.UrlsBlocklistLoggingSendToSyslog = types.BoolNull()
	}
	if value := res.Get("urls.blocklistLogging.overrideSeverity"); value.Exists() {
		data.UrlsBlocklistLoggingSyslogSeverity = types.StringValue(value.String())
	} else {
		data.UrlsBlocklistLoggingSyslogSeverity = types.StringNull()
	}
	if value := res.Get("urls.blocklistLogging.overrideSyslogServer.id"); value.Exists() {
		data.UrlsBlocklistLoggingSyslogAlertId = types.StringValue(value.String())
	} else {
		data.UrlsBlocklistLoggingSyslogAlertId = types.StringNull()
	}
	if value := res.Get("urls.blocklistLogging.snmpTrap.id"); value.Exists() {
		data.UrlsBlocklistLoggingSnmpAlertId = types.StringValue(value.String())
	} else {
		data.UrlsBlocklistLoggingSnmpAlertId = types.StringNull()
	}
	if value := res.Get("dnsPolicy.id"); value.Exists() {
		data.DnsPolicyId = types.StringValue(value.String())
	} else {
		data.DnsPolicyId = types.StringNull()
	}
	if value := res.Get("dnsPolicy.blocklistLogging.enableLogging"); value.Exists() {
		data.DnsBlocklistLoggingEnabled = types.BoolValue(value.Bool())
	} else {
		data.DnsBlocklistLoggingEnabled = types.BoolNull()
	}
	if value := res.Get("dnsPolicy.blocklistLogging.sendLogsToEventViewer"); value.Exists() {
		data.DnsBlocklistLoggingSendToEventViewer = types.BoolValue(value.Bool())
	} else {
		data.DnsBlocklistLoggingSendToEventViewer = types.BoolNull()
	}
	if value := res.Get("dnsPolicy.blocklistLogging.sendLogsToSyslogServer"); value.Exists() {
		data.DnsBlocklistLoggingSendToSyslog = types.BoolValue(value.Bool())
	} else {
		data.DnsBlocklistLoggingSendToSyslog = types.BoolNull()
	}
	if value := res.Get("dnsPolicy.blocklistLogging.overrideSeverity"); value.Exists() {
		data.DnsBlocklistLoggingSyslogSeverity = types.StringValue(value.String())
	} else {
		data.DnsBlocklistLoggingSyslogSeverity = types.StringNull()
	}
	if value := res.Get("dnsPolicy.blocklistLogging.overrideSyslogServer.id"); value.Exists() {
		data.DnsBlocklistLoggingSyslogAlertId = types.StringValue(value.String())
	} else {
		data.DnsBlocklistLoggingSyslogAlertId = types.StringNull()
	}
	if value := res.Get("dnsPolicy.blocklistLogging.snmpTrap.id"); value.Exists() {
		data.DnsBlocklistLoggingSnmpAlertId = types.StringValue(value.String())
	} else {
		data.DnsBlocklistLoggingSnmpAlertId = types.StringNull()
	}
	if value := res.Get("umbrellaDNSPolicy.id"); value.Exists() {
		data.UmbrellaDnsPolicyId = types.StringValue(value.String())
	} else {
		data.UmbrellaDnsPolicyId = types.StringNull()
	}
}

// End of section. //template:end fromBody

// Section below is generated&owned by "gen/generator.go". //template:begin fromBodyPartial

// fromBodyPartial reads values from a gjson.Result into a tfstate model. It ignores null attributes in order to
// uncouple the provider from the exact values that the backend API might summon to replace nulls. (Such behavior might
// easily change across versions of the backend API.) For List/Set/Map attributes, the func only updates the
// "managed" elements, instead of all elements.
func (data *AccessControlPolicySecurityIntelligence) fromBodyPartial(ctx context.Context, res gjson.Result) {
	if value := res.Get("type"); value.Exists() && !data.Type.IsNull() {
		data.Type = types.StringValue(value.String())
	} else {
		data.Type = types.StringNull()
	}
	networksAllowlistArray := res.Get("networks.allowlist")
	for i := 0; i < len(data.NetworksAllowlist); i++ {
		keys := [...]string{"network.id"}
		keyValues := [...]string{data.NetworksAllowlist[i].Id.ValueString()}

		parent := &data
		data := (*parent).NetworksAllowlist[i]
		var res gjson.Result

		networksAllowlistArray.ForEach(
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
			tflog.Debug(ctx, fmt.Sprintf("removing NetworksAllowlist[%d] = %+v",
				i,
				(*parent).NetworksAllowlist[i],
			))
			(*parent).NetworksAllowlist = slices.Delete((*parent).NetworksAllowlist, i, i+1)
			i--

			continue
		}
		if value := res.Get("network.id"); value.Exists() && !data.Id.IsNull() {
			data.Id = types.StringValue(value.String())
		} else {
			data.Id = types.StringNull()
		}
		if value := res.Get("network.type"); value.Exists() && !data.Type.IsNull() {
			data.Type = types.StringValue(value.String())
		} else {
			data.Type = types.StringNull()
		}
		(*parent).NetworksAllowlist[i] = data
	}
	networksBlocklistArray := res.Get("networks.blocklist")
	for i := 0; i < len(data.NetworksBlocklist); i++ {
		keys := [...]string{"network.id"}
		keyValues := [...]string{data.NetworksBlocklist[i].Id.ValueString()}

		parent := &data
		data := (*parent).NetworksBlocklist[i]
		var res gjson.Result

		networksBlocklistArray.ForEach(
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
			tflog.Debug(ctx, fmt.Sprintf("removing NetworksBlocklist[%d] = %+v",
				i,
				(*parent).NetworksBlocklist[i],
			))
			(*parent).NetworksBlocklist = slices.Delete((*parent).NetworksBlocklist, i, i+1)
			i--

			continue
		}
		if value := res.Get("network.id"); value.Exists() && !data.Id.IsNull() {
			data.Id = types.StringValue(value.String())
		} else {
			data.Id = types.StringNull()
		}
		if value := res.Get("network.type"); value.Exists() && !data.Type.IsNull() {
			data.Type = types.StringValue(value.String())
		} else {
			data.Type = types.StringNull()
		}
		(*parent).NetworksBlocklist[i] = data
	}
	if value := res.Get("networks.blocklistLogging.enableLogging"); value.Exists() && !data.NetworksBlocklistLoggingEnabled.IsNull() {
		data.NetworksBlocklistLoggingEnabled = types.BoolValue(value.Bool())
	} else {
		data.NetworksBlocklistLoggingEnabled = types.BoolNull()
	}
	if value := res.Get("networks.blocklistLogging.sendLogsToEventViewer"); value.Exists() && !data.NetworksBlocklistLoggingSendToEventViewer.IsNull() {
		data.NetworksBlocklistLoggingSendToEventViewer = types.BoolValue(value.Bool())
	} else {
		data.NetworksBlocklistLoggingSendToEventViewer = types.BoolNull()
	}
	if value := res.Get("networks.blocklistLogging.sendLogsToSyslogServer"); value.Exists() && !data.NetworksBlocklistLoggingSendToSyslog.IsNull() {
		data.NetworksBlocklistLoggingSendToSyslog = types.BoolValue(value.Bool())
	} else {
		data.NetworksBlocklistLoggingSendToSyslog = types.BoolNull()
	}
	if value := res.Get("networks.blocklistLogging.overrideSeverity"); value.Exists() && !data.NetworksBlocklistLoggingSyslogSeverity.IsNull() {
		data.NetworksBlocklistLoggingSyslogSeverity = types.StringValue(value.String())
	} else {
		data.NetworksBlocklistLoggingSyslogSeverity = types.StringNull()
	}
	if value := res.Get("networks.blocklistLogging.overrideSyslogServer.id"); value.Exists() && !data.NetworksBlocklistLoggingSyslogAlertId.IsNull() {
		data.NetworksBlocklistLoggingSyslogAlertId = types.StringValue(value.String())
	} else {
		data.NetworksBlocklistLoggingSyslogAlertId = types.StringNull()
	}
	if value := res.Get("networks.blocklistLogging.snmpTrap.id"); value.Exists() && !data.NetworksBlocklistLoggingSnmpAlertId.IsNull() {
		data.NetworksBlocklistLoggingSnmpAlertId = types.StringValue(value.String())
	} else {
		data.NetworksBlocklistLoggingSnmpAlertId = types.StringNull()
	}
	urlsAllowlistArray := res.Get("urls.allowlist")
	for i := 0; i < len(data.UrlsAllowlist); i++ {
		keys := [...]string{"url.id"}
		keyValues := [...]string{data.UrlsAllowlist[i].Id.ValueString()}

		parent := &data
		data := (*parent).UrlsAllowlist[i]
		var res gjson.Result

		urlsAllowlistArray.ForEach(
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
			tflog.Debug(ctx, fmt.Sprintf("removing UrlsAllowlist[%d] = %+v",
				i,
				(*parent).UrlsAllowlist[i],
			))
			(*parent).UrlsAllowlist = slices.Delete((*parent).UrlsAllowlist, i, i+1)
			i--

			continue
		}
		if value := res.Get("url.id"); value.Exists() && !data.Id.IsNull() {
			data.Id = types.StringValue(value.String())
		} else {
			data.Id = types.StringNull()
		}
		if value := res.Get("url.type"); value.Exists() && !data.Type.IsNull() {
			data.Type = types.StringValue(value.String())
		} else {
			data.Type = types.StringNull()
		}
		(*parent).UrlsAllowlist[i] = data
	}
	urlsBlocklistArray := res.Get("urls.blocklist")
	for i := 0; i < len(data.UrlsBlocklist); i++ {
		keys := [...]string{"url.id"}
		keyValues := [...]string{data.UrlsBlocklist[i].Id.ValueString()}

		parent := &data
		data := (*parent).UrlsBlocklist[i]
		var res gjson.Result

		urlsBlocklistArray.ForEach(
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
			tflog.Debug(ctx, fmt.Sprintf("removing UrlsBlocklist[%d] = %+v",
				i,
				(*parent).UrlsBlocklist[i],
			))
			(*parent).UrlsBlocklist = slices.Delete((*parent).UrlsBlocklist, i, i+1)
			i--

			continue
		}
		if value := res.Get("url.id"); value.Exists() && !data.Id.IsNull() {
			data.Id = types.StringValue(value.String())
		} else {
			data.Id = types.StringNull()
		}
		if value := res.Get("url.type"); value.Exists() && !data.Type.IsNull() {
			data.Type = types.StringValue(value.String())
		} else {
			data.Type = types.StringNull()
		}
		(*parent).UrlsBlocklist[i] = data
	}
	if value := res.Get("urls.blocklistLogging.enableLogging"); value.Exists() && !data.UrlsBlocklistLoggingEnabled.IsNull() {
		data.UrlsBlocklistLoggingEnabled = types.BoolValue(value.Bool())
	} else {
		data.UrlsBlocklistLoggingEnabled = types.BoolNull()
	}
	if value := res.Get("urls.blocklistLogging.sendLogsToEventViewer"); value.Exists() && !data.UrlsBlocklistLoggingSendToEventViewer.IsNull() {
		data.UrlsBlocklistLoggingSendToEventViewer = types.BoolValue(value.Bool())
	} else {
		data.UrlsBlocklistLoggingSendToEventViewer = types.BoolNull()
	}
	if value := res.Get("urls.blocklistLogging.sendLogsToSyslogServer"); value.Exists() && !data.UrlsBlocklistLoggingSendToSyslog.IsNull() {
		data.UrlsBlocklistLoggingSendToSyslog = types.BoolValue(value.Bool())
	} else {
		data.UrlsBlocklistLoggingSendToSyslog = types.BoolNull()
	}
	if value := res.Get("urls.blocklistLogging.overrideSeverity"); value.Exists() && !data.UrlsBlocklistLoggingSyslogSeverity.IsNull() {
		data.UrlsBlocklistLoggingSyslogSeverity = types.StringValue(value.String())
	} else {
		data.UrlsBlocklistLoggingSyslogSeverity = types.StringNull()
	}
	if value := res.Get("urls.blocklistLogging.overrideSyslogServer.id"); value.Exists() && !data.UrlsBlocklistLoggingSyslogAlertId.IsNull() {
		data.UrlsBlocklistLoggingSyslogAlertId = types.StringValue(value.String())
	} else {
		data.UrlsBlocklistLoggingSyslogAlertId = types.StringNull()
	}
	if value := res.Get("urls.blocklistLogging.snmpTrap.id"); value.Exists() && !data.UrlsBlocklistLoggingSnmpAlertId.IsNull() {
		data.UrlsBlocklistLoggingSnmpAlertId = types.StringValue(value.String())
	} else {
		data.UrlsBlocklistLoggingSnmpAlertId = types.StringNull()
	}
	if value := res.Get("dnsPolicy.id"); value.Exists() && !data.DnsPolicyId.IsNull() {
		data.DnsPolicyId = types.StringValue(value.String())
	} else {
		data.DnsPolicyId = types.StringNull()
	}
	if value := res.Get("dnsPolicy.blocklistLogging.enableLogging"); value.Exists() && !data.DnsBlocklistLoggingEnabled.IsNull() {
		data.DnsBlocklistLoggingEnabled = types.BoolValue(value.Bool())
	} else {
		data.DnsBlocklistLoggingEnabled = types.BoolNull()
	}
	if value := res.Get("dnsPolicy.blocklistLogging.sendLogsToEventViewer"); value.Exists() && !data.DnsBlocklistLoggingSendToEventViewer.IsNull() {
		data.DnsBlocklistLoggingSendToEventViewer = types.BoolValue(value.Bool())
	} else {
		data.DnsBlocklistLoggingSendToEventViewer = types.BoolNull()
	}
	if value := res.Get("dnsPolicy.blocklistLogging.sendLogsToSyslogServer"); value.Exists() && !data.DnsBlocklistLoggingSendToSyslog.IsNull() {
		data.DnsBlocklistLoggingSendToSyslog = types.BoolValue(value.Bool())
	} else {
		data.DnsBlocklistLoggingSendToSyslog = types.BoolNull()
	}
	if value := res.Get("dnsPolicy.blocklistLogging.overrideSeverity"); value.Exists() && !data.DnsBlocklistLoggingSyslogSeverity.IsNull() {
		data.DnsBlocklistLoggingSyslogSeverity = types.StringValue(value.String())
	} else {
		data.DnsBlocklistLoggingSyslogSeverity = types.StringNull()
	}
	if value := res.Get("dnsPolicy.blocklistLogging.overrideSyslogServer.id"); value.Exists() && !data.DnsBlocklistLoggingSyslogAlertId.IsNull() {
		data.DnsBlocklistLoggingSyslogAlertId = types.StringValue(value.String())
	} else {
		data.DnsBlocklistLoggingSyslogAlertId = types.StringNull()
	}
	if value := res.Get("dnsPolicy.blocklistLogging.snmpTrap.id"); value.Exists() && !data.DnsBlocklistLoggingSnmpAlertId.IsNull() {
		data.DnsBlocklistLoggingSnmpAlertId = types.StringValue(value.String())
	} else {
		data.DnsBlocklistLoggingSnmpAlertId = types.StringNull()
	}
	if value := res.Get("umbrellaDNSPolicy.id"); value.Exists() && !data.UmbrellaDnsPolicyId.IsNull() {
		data.UmbrellaDnsPolicyId = types.StringValue(value.String())
	} else {
		data.UmbrellaDnsPolicyId = types.StringNull()
	}
}

// End of section. //template:end fromBodyPartial

// Section below is generated&owned by "gen/generator.go". //template:begin fromBodyUnknowns

// fromBodyUnknowns updates the Unknown Computed tfstate values from a JSON.
// Known values are not changed (usual for Computed attributes with UseStateForUnknown or with Default).
func (data *AccessControlPolicySecurityIntelligence) fromBodyUnknowns(ctx context.Context, res gjson.Result) {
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

// Manual section: the FMC rejects a PUT without networks and urls, so clearing sends empty lists.
func (data AccessControlPolicySecurityIntelligence) toBodyPutDelete(ctx context.Context) string {
	body := ""
	body, _ = sjson.SetRaw(body, "networks", `{"allowlist":[],"blocklist":[]}`)
	body, _ = sjson.SetRaw(body, "urls", `{"allowlist":[],"blocklist":[]}`)
	if data.Id.ValueString() != "" {
		body, _ = sjson.Set(body, "id", data.Id.ValueString())
	}
	if data.Type.ValueString() != "" {
		body, _ = sjson.Set(body, "type", data.Type.ValueString())
	}
	return body
}

// End of manual section.

// Manual section: the FMC rejects a PUT without networks and urls, so both objects are always sent.
func (data AccessControlPolicySecurityIntelligence) adjustBody(ctx context.Context, req string) string {
	for _, key := range []string{"networks", "urls"} {
		if !gjson.Get(req, key).Exists() {
			req, _ = sjson.SetRaw(req, key, `{}`)
		}
	}
	return req
}

// End of manual section.

// Section below is generated&owned by "gen/generator.go". //template:begin adjustBodyBulk

// End of section. //template:end adjustBodyBulk

// Section below is generated&owned by "gen/generator.go". //template:begin toBodyOverrides

// End of section. //template:end toBodyOverrides

// Section below is generated&owned by "gen/generator.go". //template:begin synthesizeOverrides

// End of section. //template:end synthesizeOverrides
