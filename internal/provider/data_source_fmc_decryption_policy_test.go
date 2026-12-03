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

func TestAccDataSourceFmcDecryptionPolicy(t *testing.T) {
	var checks []resource.TestCheckFunc
	checks = append(checks, resource.TestCheckResourceAttr("data.fmc_decryption_policy.test", "name", "my_decryption_policy"))
	checks = append(checks, resource.TestCheckResourceAttrSet("data.fmc_decryption_policy.test", "type"))
	checks = append(checks, resource.TestCheckResourceAttr("data.fmc_decryption_policy.test", "description", "My Decryption Policy"))
	checks = append(checks, resource.TestCheckResourceAttr("data.fmc_decryption_policy.test", "mode", "EXPERT"))
	checks = append(checks, resource.TestCheckResourceAttr("data.fmc_decryption_policy.test", "default_action", "DO_NOT_DECRYPT"))
	checks = append(checks, resource.TestCheckResourceAttr("data.fmc_decryption_policy.test", "default_action_log", "LOG_NONE"))
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		ErrorCheck:               func(err error) error { return testAccErrorCheck(t, err) },
		Steps: []resource.TestStep{
			{
				Config: testAccDataSourceFmcDecryptionPolicyConfig(),
				Check:  resource.ComposeTestCheckFunc(checks...),
			},
			{
				Config: testAccNamedDataSourceFmcDecryptionPolicyConfig(),
				Check:  resource.ComposeTestCheckFunc(checks...),
			},
		},
	})
}

// Section below is generated&owned by "gen/generator.go". //template:begin testPrerequisites
// End of section. //template:end testPrerequisites

// Section below is generated&owned by "gen/generator.go". //template:begin testAccDataSourceConfig

func testAccDataSourceFmcDecryptionPolicyConfig() string {
	config := `resource "fmc_decryption_policy" "test" {` + "\n"
	config += `	name = "my_decryption_policy"` + "\n"
	config += `	description = "My Decryption Policy"` + "\n"
	config += `	mode = "EXPERT"` + "\n"
	config += `	default_action = "DO_NOT_DECRYPT"` + "\n"
	config += `	default_action_log = "LOG_NONE"` + "\n"
	config += `	rules = [{` + "\n"
	config += `		name = "rule_1"` + "\n"
	config += `		enabled = true` + "\n"
	config += `		rule_action = "DO_NOT_DECRYPT"` + "\n"
	config += `		source_network_literals = [{` + "\n"
	config += `			value = "10.1.1.0/24"` + "\n"
	config += `		}]` + "\n"
	config += `		destination_network_literals = [{` + "\n"
	config += `			value = "10.2.2.0/24"` + "\n"
	config += `		}]` + "\n"
	config += `	}]` + "\n"
	config += `}` + "\n"

	config += `
		data "fmc_decryption_policy" "test" {
			id = fmc_decryption_policy.test.id
		}
	`
	return config
}

func testAccNamedDataSourceFmcDecryptionPolicyConfig() string {
	config := `resource "fmc_decryption_policy" "test" {` + "\n"
	config += `	name = "my_decryption_policy"` + "\n"
	config += `	description = "My Decryption Policy"` + "\n"
	config += `	mode = "EXPERT"` + "\n"
	config += `	default_action = "DO_NOT_DECRYPT"` + "\n"
	config += `	default_action_log = "LOG_NONE"` + "\n"
	config += `	rules = [{` + "\n"
	config += `		name = "rule_1"` + "\n"
	config += `		enabled = true` + "\n"
	config += `		rule_action = "DO_NOT_DECRYPT"` + "\n"
	config += `		source_network_literals = [{` + "\n"
	config += `			value = "10.1.1.0/24"` + "\n"
	config += `		}]` + "\n"
	config += `		destination_network_literals = [{` + "\n"
	config += `			value = "10.2.2.0/24"` + "\n"
	config += `		}]` + "\n"
	config += `	}]` + "\n"
	config += `}` + "\n"

	config += `
		data "fmc_decryption_policy" "test" {
			name = fmc_decryption_policy.test.name
		}
	`
	return config
}

// End of section. //template:end testAccDataSourceConfig
