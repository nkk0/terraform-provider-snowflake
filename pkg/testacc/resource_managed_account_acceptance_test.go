//go:build non_account_level_tests

package testacc

import (
	"fmt"
	"testing"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/helpers/random"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/acceptance/testenvs"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/provider/resources"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/tfversion"
)

const (
	managedAccountComment = "Created by a Terraform acceptance test"
)

func TestAcc_ManagedAccount(t *testing.T) {
	// TODO [SNOW-1011985]: unskip the tests
	testenvs.SkipTestIfSet(t, testenvs.SkipManagedAccountTest, "error: 090337 (23001): Number of managed accounts allowed exceeded the limit. Please contact Snowflake support")

	id := testClient().Ids.RandomAccountObjectIdentifier()
	adminName := random.AdminName()
	adminPass := random.Password()

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		CheckDestroy: CheckDestroy(t, resources.ManagedAccount),
		Steps: []resource.TestStep{
			{
				Config: managedAccountConfig(id.Name(), adminName, adminPass),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("snowflake_managed_account.test", "name", id.Name()),
					resource.TestCheckResourceAttr("snowflake_managed_account.test", "fully_qualified_name", id.FullyQualifiedName()),
					resource.TestCheckResourceAttr("snowflake_managed_account.test", "admin_name", adminName),
					resource.TestCheckResourceAttr("snowflake_managed_account.test", "admin_password", adminPass),
					resource.TestCheckResourceAttr("snowflake_managed_account.test", "comment", managedAccountComment),
					resource.TestCheckResourceAttr("snowflake_managed_account.test", "type", "READER"),
				),
			},
			// changing the admin credentials after creation is ignored and does not plan a replacement
			{
				Config:   managedAccountConfig(id.Name(), fmt.Sprintf("%s_changed", adminName), random.Password()),
				PlanOnly: true,
			},
			// IMPORT
			{
				ResourceName:            "snowflake_managed_account.test",
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"admin_name", "admin_password"},
			},
		},
	})
}

// proves that a pre-existing managed account can be imported and planned without recreating it,
// even though the admin credentials cannot be read back from Snowflake
func TestAcc_ManagedAccount_Import(t *testing.T) {
	testenvs.SkipTestIfSet(t, testenvs.SkipManagedAccountTest, "error: 090337 (23001): Number of managed accounts allowed exceeded the limit. Please contact Snowflake support")

	id := testClient().Ids.RandomAccountObjectIdentifier()
	adminName := random.AdminName()
	adminPass := random.Password()

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		CheckDestroy: CheckDestroy(t, resources.ManagedAccount),
		Steps: []resource.TestStep{
			{
				PreConfig: func() {
					_, cleanup := testClient().ManagedAccount.CreateManagedAccountWithRequest(t, id,
						sdk.NewCreateManagedAccountRequest(id, *sdk.NewCreateManagedAccountParamsRequest(adminName, adminPass).WithComment(managedAccountComment)))
					t.Cleanup(cleanup)
				},
				// the credentials in the config intentionally differ from the ones used at creation
				Config:             managedAccountConfig(id.Name(), fmt.Sprintf("%s_other", adminName), random.Password()),
				ResourceName:       "snowflake_managed_account.test",
				ImportState:        true,
				ImportStatePersist: true,
				ImportStateId:      id.Name(),
			},
			{
				Config:   managedAccountConfig(id.Name(), fmt.Sprintf("%s_other", adminName), random.Password()),
				PlanOnly: true,
			},
		},
	})
}

func managedAccountConfig(accName, aName, aPass string) string {
	return fmt.Sprintf(`
resource "snowflake_managed_account" "test" {
	name           = "%v"
	admin_name     = "%v"
	admin_password = "%v"
	comment        = "%v"
}
`, accName, aName, aPass, managedAccountComment)
}
