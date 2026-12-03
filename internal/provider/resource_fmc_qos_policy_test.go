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
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// End of section. //template:end imports

// Section below is generated&owned by "gen/generator.go". //template:begin testAcc

func TestAccFmcQoSPolicy(t *testing.T) {
	var checks []resource.TestCheckFunc
	checks = append(checks, resource.TestCheckResourceAttr("fmc_qos_policy.test", "name", "my_qos_policy"))
	checks = append(checks, resource.TestCheckResourceAttrSet("fmc_qos_policy.test", "type"))
	checks = append(checks, resource.TestCheckResourceAttr("fmc_qos_policy.test", "description", "My QoS Policy"))
	checks = append(checks, resource.TestCheckResourceAttr("fmc_qos_policy.test", "rules.0.name", "rule_1"))
	checks = append(checks, resource.TestCheckResourceAttr("fmc_qos_policy.test", "rules.0.enabled", "true"))
	checks = append(checks, resource.TestCheckResourceAttr("fmc_qos_policy.test", "rules.0.apply_on", "SOURCE_INTERFACE"))
	checks = append(checks, resource.TestCheckResourceAttr("fmc_qos_policy.test", "rules.0.traffic_download_limit", "100"))
	checks = append(checks, resource.TestCheckResourceAttr("fmc_qos_policy.test", "rules.0.traffic_upload_limit", "50"))
	checks = append(checks, resource.TestCheckResourceAttr("fmc_qos_policy.test", "rules.0.source_network_literals.0.value", "10.1.1.0/24"))
	checks = append(checks, resource.TestCheckResourceAttr("fmc_qos_policy.test", "rules.0.destination_network_literals.0.value", "10.2.2.0/24"))
	checks = append(checks, resource.TestCheckResourceAttr("fmc_qos_policy.test", "rules.0.source_port_literals.0.protocol", "6"))
	checks = append(checks, resource.TestCheckResourceAttr("fmc_qos_policy.test", "rules.0.source_port_literals.0.port", "80"))
	checks = append(checks, resource.TestCheckResourceAttr("fmc_qos_policy.test", "rules.0.destination_port_literals.0.type", "PortLiteral"))
	checks = append(checks, resource.TestCheckResourceAttr("fmc_qos_policy.test", "rules.0.destination_port_literals.0.port", "80"))
	checks = append(checks, resource.TestCheckResourceAttr("fmc_qos_policy.test", "rules.0.destination_port_literals.0.protocol", "6"))
	checks = append(checks, resource.TestCheckResourceAttr("fmc_qos_policy.test", "rules.0.application_filters.0.search", "Azure"))
	checks = append(checks, resource.TestCheckResourceAttr("fmc_qos_policy.test", "rules.0.application_filters.0.types.0.id", "WEBAPP"))
	checks = append(checks, resource.TestCheckResourceAttr("fmc_qos_policy.test", "rules.0.application_filters.0.risks.0.id", "VERY_LOW"))
	checks = append(checks, resource.TestCheckResourceAttr("fmc_qos_policy.test", "rules.0.application_filters.0.business_relevances.0.id", "LOW"))
	checks = append(checks, resource.TestCheckResourceAttr("fmc_qos_policy.test", "rules.0.application_filters.0.categories.0.id", "118"))
	checks = append(checks, resource.TestCheckResourceAttr("fmc_qos_policy.test", "rules.0.application_filters.0.tags.0.id", "24"))

	var steps []resource.TestStep
	steps = append(steps, resource.TestStep{
		Config: testAccFmcQoSPolicyPrerequisitesConfig + testAccFmcQoSPolicyConfig_all(),
		Check:  resource.ComposeTestCheckFunc(checks...),
	})
	steps = append(steps, resource.TestStep{
		ResourceName: "fmc_qos_policy.test",
		ImportState:  true,
	})

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		ErrorCheck:               func(err error) error { return testAccErrorCheck(t, err) },
		Steps:                    steps,
	})
}

// End of section. //template:end testAcc

// Section below is generated&owned by "gen/generator.go". //template:begin testPrerequisites

const testAccFmcQoSPolicyPrerequisitesConfig = `
resource "fmc_security_zone" "test" {
  name           = "qos_policy_zone"
  interface_type = "ROUTED"
}

resource "fmc_network" "test" {
  name   = "qos_policy_network"
  prefix = "10.0.0.0/24"
}

resource "fmc_host" "test" {
  name = "qos_policy_host"
  ip   = "10.1.1.1"
}

resource "fmc_port" "test" {
  name     = "qos_policy_port"
  protocol = "UDP"
  port     = "53"
}

resource "fmc_url" "test" {
  name = "qos_policy_url"
  url  = "www.example.com"
}
`

// End of section. //template:end testPrerequisites

// Section below is generated&owned by "gen/generator.go". //template:begin testAccConfigMinimal
// End of section. //template:end testAccConfigMinimal

// Section below is generated&owned by "gen/generator.go". //template:begin testAccConfigAll

func testAccFmcQoSPolicyConfig_all() string {
	config := `resource "fmc_qos_policy" "test" {` + "\n"
	config += `	name = "my_qos_policy"` + "\n"
	config += `	description = "My QoS Policy"` + "\n"
	config += `	rules = [{` + "\n"
	config += `		name = "rule_1"` + "\n"
	config += `		enabled = true` + "\n"
	config += `		apply_on = "SOURCE_INTERFACE"` + "\n"
	config += `		traffic_download_limit = "100"` + "\n"
	config += `		traffic_upload_limit = "50"` + "\n"
	config += `		source_interfaces = [{` + "\n"
	config += `			id = fmc_security_zone.test.id` + "\n"
	config += `			type = fmc_security_zone.test.type` + "\n"
	config += `		}]` + "\n"
	config += `		source_network_literals = [{` + "\n"
	config += `			value = "10.1.1.0/24"` + "\n"
	config += `		}]` + "\n"
	config += `		source_network_objects = [{` + "\n"
	config += `			id = fmc_network.test.id` + "\n"
	config += `			type = fmc_network.test.type` + "\n"
	config += `		}]` + "\n"
	config += `		destination_network_literals = [{` + "\n"
	config += `			value = "10.2.2.0/24"` + "\n"
	config += `		}]` + "\n"
	config += `		destination_network_objects = [{` + "\n"
	config += `			id = fmc_host.test.id` + "\n"
	config += `			type = fmc_host.test.type` + "\n"
	config += `		}]` + "\n"
	config += `		source_port_literals = [{` + "\n"
	config += `			protocol = "6"` + "\n"
	config += `			port = "80"` + "\n"
	config += `		}]` + "\n"
	config += `		destination_port_literals = [{` + "\n"
	config += `			type = "PortLiteral"` + "\n"
	config += `			port = "80"` + "\n"
	config += `			protocol = "6"` + "\n"
	config += `		}]` + "\n"
	config += `		application_filters = [{` + "\n"
	config += `			search = "Azure"` + "\n"
	config += `			types = [{` + "\n"
	config += `				id = "WEBAPP"` + "\n"
	config += `			}]` + "\n"
	config += `			risks = [{` + "\n"
	config += `				id = "VERY_LOW"` + "\n"
	config += `			}]` + "\n"
	config += `			business_relevances = [{` + "\n"
	config += `				id = "LOW"` + "\n"
	config += `			}]` + "\n"
	config += `			categories = [{` + "\n"
	config += `				id = "118"` + "\n"
	config += `			}]` + "\n"
	config += `			tags = [{` + "\n"
	config += `				id = "24"` + "\n"
	config += `			}]` + "\n"
	config += `		}]` + "\n"
	config += `	}]` + "\n"
	config += `}` + "\n"
	return config
}

// End of section. //template:end testAccConfigAll
