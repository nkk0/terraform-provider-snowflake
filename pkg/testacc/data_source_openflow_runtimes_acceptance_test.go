//go:build non_account_level_tests

package testacc

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/tfversion"
)

func TestAcc_OpenflowRuntimes(t *testing.T) {
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		Steps: []resource.TestStep{
			// listing all runtimes works even when there are none
			{
				Config: openflowRuntimesConfigAll(),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet("data.snowflake_openflow_runtimes.d", "openflow_runtimes.#"),
				),
			},
			// a like filter matching nothing returns an empty collection
			{
				Config: openflowRuntimesConfigLike(testClient().Ids.RandomAccountObjectIdentifier().Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("data.snowflake_openflow_runtimes.d", "openflow_runtimes.#", "0"),
				),
			},
			// filtering by schema returns an empty collection for a schema without runtimes
			{
				Config: openflowRuntimesConfigInSchema(testClient().Ids.DatabaseId().Name(), testClient().Ids.SchemaId().Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("data.snowflake_openflow_runtimes.d", "openflow_runtimes.#", "0"),
				),
			},
		},
	})
}

func openflowRuntimesConfigAll() string {
	return `
	data "snowflake_openflow_runtimes" "d" {
	}
	`
}

func openflowRuntimesConfigLike(pattern string) string {
	return fmt.Sprintf(`
	data "snowflake_openflow_runtimes" "d" {
		like = "%s"
	}
	`, pattern)
}

func openflowRuntimesConfigInSchema(database, schemaName string) string {
	return fmt.Sprintf(`
	data "snowflake_openflow_runtimes" "d" {
		in {
			schema = "\"%s\".\"%s\""
		}
	}
	`, database, schemaName)
}
