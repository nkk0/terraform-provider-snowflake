//go:build account_level_tests

package testacc

import (
	"fmt"
	"testing"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/tfversion"
)

func TestAcc_AccountResourceMonitorAttachment_BasicUseCase(t *testing.T) {
	id := testClient().Ids.RandomAccountObjectIdentifier()

	resourceName := "snowflake_account_resource_monitor_attachment.att"
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		CheckDestroy: CheckAccountResourceMonitorAttachmentDestroy(t),
		Steps: []resource.TestStep{
			{
				Config: accountResourceMonitorAttachmentConfig(id),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "resource_monitor", id.Name()),
					resource.TestCheckResourceAttr(resourceName, "id", id.Name()),
				),
			},
			// IMPORT
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func accountResourceMonitorAttachmentConfig(id sdk.AccountObjectIdentifier) string {
	return fmt.Sprintf(`
resource "snowflake_resource_monitor" "rm" {
	name         = "%s"
	credit_quota = 100
}

resource "snowflake_account_resource_monitor_attachment" "att" {
	resource_monitor = snowflake_resource_monitor.rm.name
}
`, id.Name())
}
