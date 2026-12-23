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
	"os"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// End of section. //template:end imports

// Section below is generated&owned by "gen/generator.go". //template:begin testAcc

func TestAccFmcDevicePolicyBasedRoute(t *testing.T) {
	if os.Getenv("TF_VAR_device_id") == "" || os.Getenv("TF_VAR_interface_name") == "" {
		t.Skip("skipping test, set environment variable TF_VAR_device_id and TF_VAR_interface_name")
	}
	var checks []resource.TestCheckFunc
	checks = append(checks, resource.TestCheckResourceAttrSet("fmc_device_policy_based_route.test", "type"))
	checks = append(checks, resource.TestCheckResourceAttr("fmc_device_policy_based_route.test", "forwarding_actions.0.forwarding_action_type", "SET_EGRESS_INTF_BY_PRIORITY"))
	checks = append(checks, resource.TestCheckResourceAttr("fmc_device_policy_based_route.test", "forwarding_actions.0.egress_interfaces.0.id", "76d24097-41c4-4558-a4d0-a8c07ac08470"))

	var steps []resource.TestStep
	if os.Getenv("SKIP_MINIMUM_TEST") == "" {
		steps = append(steps, resource.TestStep{
			Config: testAccFmcDevicePolicyBasedRoutePrerequisitesConfig + testAccFmcDevicePolicyBasedRouteConfig_minimum(),
		})
	}
	steps = append(steps, resource.TestStep{
		Config: testAccFmcDevicePolicyBasedRoutePrerequisitesConfig + testAccFmcDevicePolicyBasedRouteConfig_all(),
		Check:  resource.ComposeTestCheckFunc(checks...),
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

const testAccFmcDevicePolicyBasedRoutePrerequisitesConfig = `
variable "device_id" { default = null } // tests will set $TF_VAR_device_id
variable "interface_name" { default = null } // tests will set $TF_VAR_interface_name

resource "fmc_device_physical_interface" "test" {
  device_id    = var.device_id
  name         = var.interface_name
  logical_name = "pbr-test"
  mode         = "NONE"
}

resource "fmc_extended_access_list" "test" {
  name = "pbr_acl_test"
  entries = [{ action = "PERMIT", logging = "DISABLED" }]
}
`

// End of section. //template:end testPrerequisites

// Section below is generated&owned by "gen/generator.go". //template:begin testAccConfigMinimal

func testAccFmcDevicePolicyBasedRouteConfig_minimum() string {
	config := `resource "fmc_device_policy_based_route" "test" {` + "\n"
	config += `	device_id = fmc_device_physical_interface.test.device_id` + "\n"
	config += `	ingress_interfaces = [{` + "\n"
	config += `		id = fmc_device_physical_interface.test.id` + "\n"
	config += `	}]` + "\n"
	config += `	forwarding_actions = [{` + "\n"
	config += `		match_criteria_id = fmc_extended_access_list.test.id` + "\n"
	config += `		forwarding_action_type = "SET_EGRESS_INTF_BY_PRIORITY"` + "\n"
	config += `	}]` + "\n"
	config += `}` + "\n"
	return config
}

// End of section. //template:end testAccConfigMinimal

// Section below is generated&owned by "gen/generator.go". //template:begin testAccConfigAll

func testAccFmcDevicePolicyBasedRouteConfig_all() string {
	config := `resource "fmc_device_policy_based_route" "test" {` + "\n"
	config += `	device_id = fmc_device_physical_interface.test.device_id` + "\n"
	config += `	ingress_interfaces = [{` + "\n"
	config += `		id = fmc_device_physical_interface.test.id` + "\n"
	config += `	}]` + "\n"
	config += `	forwarding_actions = [{` + "\n"
	config += `		match_criteria_id = fmc_extended_access_list.test.id` + "\n"
	config += `		forwarding_action_type = "SET_EGRESS_INTF_BY_PRIORITY"` + "\n"
	config += `		egress_interfaces = [{` + "\n"
	config += `			id = "76d24097-41c4-4558-a4d0-a8c07ac08470"` + "\n"
	config += `		}]` + "\n"
	config += `	}]` + "\n"
	config += `}` + "\n"
	return config
}

// End of section. //template:end testAccConfigAll
