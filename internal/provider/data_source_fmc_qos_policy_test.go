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

func TestAccDataSourceFmcQoSPolicy(t *testing.T) {
	var checks []resource.TestCheckFunc
	checks = append(checks, resource.TestCheckResourceAttr("data.fmc_qos_policy.test", "name", "my_qos_policy"))
	checks = append(checks, resource.TestCheckResourceAttrSet("data.fmc_qos_policy.test", "type"))
	checks = append(checks, resource.TestCheckResourceAttr("data.fmc_qos_policy.test", "description", "My QoS Policy"))
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		ErrorCheck:               func(err error) error { return testAccErrorCheck(t, err) },
		Steps: []resource.TestStep{
			{
				Config: testAccDataSourceFmcQoSPolicyPrerequisitesConfig + testAccDataSourceFmcQoSPolicyConfig(),
				Check:  resource.ComposeTestCheckFunc(checks...),
			},
			{
				Config: testAccDataSourceFmcQoSPolicyPrerequisitesConfig + testAccNamedDataSourceFmcQoSPolicyConfig(),
				Check:  resource.ComposeTestCheckFunc(checks...),
			},
		},
	})
}

// Section below is generated&owned by "gen/generator.go". //template:begin testPrerequisites

const testAccDataSourceFmcQoSPolicyPrerequisitesConfig = `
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

// Section below is generated&owned by "gen/generator.go". //template:begin testAccDataSourceConfig

func testAccDataSourceFmcQoSPolicyConfig() string {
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

	config += `
		data "fmc_qos_policy" "test" {
			id = fmc_qos_policy.test.id
		}
	`
	return config
}

func testAccNamedDataSourceFmcQoSPolicyConfig() string {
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

	config += `
		data "fmc_qos_policy" "test" {
			name = fmc_qos_policy.test.name
		}
	`
	return config
}

// End of section. //template:end testAccDataSourceConfig
