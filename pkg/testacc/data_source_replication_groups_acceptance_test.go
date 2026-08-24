//go:build non_account_level_tests

package testacc

import (
	"fmt"
	"testing"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/tfversion"
)

func TestAcc_ReplicationGroups(t *testing.T) {
	replicationGroupId := testClient().Ids.RandomAccountObjectIdentifier()
	currentAccountId := testClient().Account.GetAccountIdentifier(t)
	secondaryAccountId := secondaryTestClient().Account.GetAccountIdentifier(t)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		CheckDestroy: nil,
		Steps: []resource.TestStep{
			{
				Config: replicationGroupsConfig(replicationGroupId, currentAccountId, secondaryAccountId),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet("data.snowflake_replication_groups.d", "replication_groups.#"),
					resource.TestCheckTypeSetElemNestedAttrs("data.snowflake_replication_groups.d", "replication_groups.*", map[string]string{
						"account_name": currentAccountId.AccountName(),
						"is_primary":   "true",
						"type":         "REPLICATION",
					}),
				),
			},
		},
	})
}

func replicationGroupsConfig(replicationGroupId sdk.AccountObjectIdentifier, currentAccountId sdk.AccountIdentifier, allowedAccountId sdk.AccountIdentifier) string {
	return fmt.Sprintf(`
	resource "snowflake_replication_group" "source_replication_group" {
		name                      = "%s"
		object_types              = ["ROLES"]
		allowed_accounts          = ["%s", "%s"]
	}

	data "snowflake_replication_groups" "d" {
		depends_on = [snowflake_replication_group.source_replication_group]
	}
	`, replicationGroupId.Name(), currentAccountId.Name(), allowedAccountId.Name())
}
