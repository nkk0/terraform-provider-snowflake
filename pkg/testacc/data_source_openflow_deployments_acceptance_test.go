//go:build non_account_level_tests

package testacc

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/tfversion"
)

func TestAcc_OpenflowDeployments(t *testing.T) {
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		Steps: []resource.TestStep{
			// listing all deployments works even when there are none
			{
				Config: openflowDeploymentsConfigAll(),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet("data.snowflake_openflow_deployments.d", "openflow_deployments.#"),
				),
			},
			// a like filter matching nothing returns an empty collection
			{
				Config: openflowDeploymentsConfigLike(testClient().Ids.RandomAccountObjectIdentifier().Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("data.snowflake_openflow_deployments.d", "openflow_deployments.#", "0"),
				),
			},
		},
	})
}

func openflowDeploymentsConfigAll() string {
	return `
	data "snowflake_openflow_deployments" "d" {
	}
	`
}

func openflowDeploymentsConfigLike(pattern string) string {
	return fmt.Sprintf(`
	data "snowflake_openflow_deployments" "d" {
		like = "%s"
	}
	`, pattern)
}
