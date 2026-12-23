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

func TestAccFmcAccessControlPolicySecurityIntelligence(t *testing.T) {
	var checks []resource.TestCheckFunc
	checks = append(checks, resource.TestCheckResourceAttrSet("fmc_access_control_policy_security_intelligence.test", "type"))
	checks = append(checks, resource.TestCheckResourceAttr("fmc_access_control_policy_security_intelligence.test", "networks_allowlist.0.id", "d8eea83e-6167-11e1-a154-589de99bfdf1"))
	checks = append(checks, resource.TestCheckResourceAttr("fmc_access_control_policy_security_intelligence.test", "networks_allowlist.0.type", "SINetworkList"))
	checks = append(checks, resource.TestCheckResourceAttr("fmc_access_control_policy_security_intelligence.test", "urls_allowlist.0.id", "5915d129-0d33-4e9c-969a-eab3cde32156"))
	checks = append(checks, resource.TestCheckResourceAttr("fmc_access_control_policy_security_intelligence.test", "urls_allowlist.0.type", "SIURLList"))

	var steps []resource.TestStep
	if os.Getenv("SKIP_MINIMUM_TEST") == "" {
		steps = append(steps, resource.TestStep{
			Config: testAccFmcAccessControlPolicySecurityIntelligencePrerequisitesConfig + testAccFmcAccessControlPolicySecurityIntelligenceConfig_minimum(),
		})
	}
	steps = append(steps, resource.TestStep{
		Config: testAccFmcAccessControlPolicySecurityIntelligencePrerequisitesConfig + testAccFmcAccessControlPolicySecurityIntelligenceConfig_all(),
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

const testAccFmcAccessControlPolicySecurityIntelligencePrerequisitesConfig = `
resource "fmc_access_control_policy" "test" {
  name           = "acp_security_intelligence"
  default_action = "BLOCK"
}
`

// End of section. //template:end testPrerequisites

// Section below is generated&owned by "gen/generator.go". //template:begin testAccConfigMinimal

func testAccFmcAccessControlPolicySecurityIntelligenceConfig_minimum() string {
	config := `resource "fmc_access_control_policy_security_intelligence" "test" {` + "\n"
	config += `	access_control_policy_id = fmc_access_control_policy.test.id` + "\n"
	config += `}` + "\n"
	return config
}

// End of section. //template:end testAccConfigMinimal

// Section below is generated&owned by "gen/generator.go". //template:begin testAccConfigAll

func testAccFmcAccessControlPolicySecurityIntelligenceConfig_all() string {
	config := `resource "fmc_access_control_policy_security_intelligence" "test" {` + "\n"
	config += `	access_control_policy_id = fmc_access_control_policy.test.id` + "\n"
	config += `	networks_allowlist = [{` + "\n"
	config += `		id = "d8eea83e-6167-11e1-a154-589de99bfdf1"` + "\n"
	config += `		type = "SINetworkList"` + "\n"
	config += `	}]` + "\n"
	config += `	urls_allowlist = [{` + "\n"
	config += `		id = "5915d129-0d33-4e9c-969a-eab3cde32156"` + "\n"
	config += `		type = "SIURLList"` + "\n"
	config += `	}]` + "\n"
	config += `}` + "\n"
	return config
}

// End of section. //template:end testAccConfigAll
