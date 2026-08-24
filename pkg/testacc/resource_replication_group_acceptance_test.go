//go:build non_account_level_tests

package testacc

import (
	"fmt"
	"regexp"
	"strings"
	"testing"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/collections"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/provider/resources"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/tfversion"
)

func TestAcc_ReplicationGroupBasic(t *testing.T) {
	id := testClient().Ids.RandomAccountObjectIdentifier()
	currentAccountId := testClient().Account.GetAccountIdentifier(t)
	secondaryAccountId := secondaryTestClient().Account.GetAccountIdentifier(t)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		CheckDestroy: CheckDestroy(t, resources.ReplicationGroup),
		Steps: []resource.TestStep{
			{
				Config: replicationGroupBasic(id, currentAccountId, secondaryAccountId, testClient().Ids.DatabaseId()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("snowflake_replication_group.rg", "name", id.Name()),
					resource.TestCheckResourceAttr("snowflake_replication_group.rg", "fully_qualified_name", id.FullyQualifiedName()),
					resource.TestCheckResourceAttr("snowflake_replication_group.rg", "object_types.#", "4"),
					resource.TestCheckResourceAttr("snowflake_replication_group.rg", "allowed_accounts.#", "2"),
					resource.TestCheckResourceAttr("snowflake_replication_group.rg", "allowed_databases.#", "1"),
					resource.TestCheckTypeSetElemAttr("snowflake_replication_group.rg", "allowed_integration_types.*", "SECURITY INTEGRATIONS"),
					resource.TestCheckTypeSetElemAttr("snowflake_replication_group.rg", "allowed_integration_types.*", "API INTEGRATIONS"),
					resource.TestCheckTypeSetElemAttr("snowflake_replication_group.rg", "allowed_integration_types.*", "STORAGE INTEGRATIONS"),
					resource.TestCheckTypeSetElemAttr("snowflake_replication_group.rg", "allowed_integration_types.*", "EXTERNAL ACCESS INTEGRATIONS"),
					resource.TestCheckTypeSetElemAttr("snowflake_replication_group.rg", "allowed_integration_types.*", "NOTIFICATION INTEGRATIONS"),
					resource.TestCheckResourceAttr("snowflake_replication_group.rg", "replication_schedule.0.cron.0.expression", "0 0 10-20 * TUE,THU"),
					resource.TestCheckResourceAttr("snowflake_replication_group.rg", "replication_schedule.0.cron.0.time_zone", "UTC"),
				),
			},
			// IMPORT
			{
				ResourceName:            "snowflake_replication_group.rg",
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"ignore_edition_check"},
			},
		},
	})
}

func TestAcc_ReplicationGroupInterval(t *testing.T) {
	id := testClient().Ids.RandomAccountObjectIdentifier()
	currentAccountId := testClient().Account.GetAccountIdentifier(t)
	secondaryAccountId := secondaryTestClient().Account.GetAccountIdentifier(t)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		CheckDestroy: CheckDestroy(t, resources.ReplicationGroup),
		Steps: []resource.TestStep{
			{
				Config: replicationGroupWithInterval(id, currentAccountId, secondaryAccountId, 10, testClient().Ids.DatabaseId()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("snowflake_replication_group.rg", "name", id.Name()),
					resource.TestCheckResourceAttr("snowflake_replication_group.rg", "object_types.#", "4"),
					resource.TestCheckResourceAttr("snowflake_replication_group.rg", "allowed_accounts.#", "2"),
					resource.TestCheckResourceAttr("snowflake_replication_group.rg", "allowed_databases.#", "1"),
					resource.TestCheckResourceAttr("snowflake_replication_group.rg", "allowed_integration_types.#", "1"),
					resource.TestCheckResourceAttr("snowflake_replication_group.rg", "replication_schedule.#", "1"),
					resource.TestCheckResourceAttr("snowflake_replication_group.rg", "replication_schedule.0.cron.#", "0"),
					resource.TestCheckResourceAttr("snowflake_replication_group.rg", "replication_schedule.0.interval", "10"),
				),
			},
			// Update Interval
			{
				Config: replicationGroupWithInterval(id, currentAccountId, secondaryAccountId, 20, testClient().Ids.DatabaseId()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("snowflake_replication_group.rg", "name", id.Name()),
					resource.TestCheckResourceAttr("snowflake_replication_group.rg", "replication_schedule.0.interval", "20"),
				),
			},
			// Change to Cron Expression
			{
				Config: replicationGroupWithCronExpression(id, currentAccountId, secondaryAccountId, "0 0 10-20 * TUE,THU", testClient().Ids.DatabaseId()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("snowflake_replication_group.rg", "name", id.Name()),
					resource.TestCheckResourceAttr("snowflake_replication_group.rg", "replication_schedule.#", "1"),
					resource.TestCheckResourceAttr("snowflake_replication_group.rg", "replication_schedule.0.interval", "0"),
					resource.TestCheckResourceAttr("snowflake_replication_group.rg", "replication_schedule.0.cron.#", "1"),
					resource.TestCheckResourceAttr("snowflake_replication_group.rg", "replication_schedule.0.cron.0.expression", "0 0 10-20 * TUE,THU"),
					resource.TestCheckResourceAttr("snowflake_replication_group.rg", "replication_schedule.0.cron.0.time_zone", "UTC"),
				),
			},
			// Remove replication schedule
			{
				Config: replicationGroupWithoutReplicationSchedule(id, currentAccountId, secondaryAccountId, testClient().Ids.DatabaseId()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("snowflake_replication_group.rg", "name", id.Name()),
					resource.TestCheckResourceAttr("snowflake_replication_group.rg", "replication_schedule.#", "0"),
				),
			},
			// IMPORT
			{
				ResourceName:            "snowflake_replication_group.rg",
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"ignore_edition_check"},
			},
		},
	})
}

func TestAcc_ReplicationGroup_UpdateAllowedAccounts(t *testing.T) {
	id := testClient().Ids.RandomAccountObjectIdentifier()

	// The current account must stay in allowed_accounts. Otherwise, we will get an error:
	// Error: error removing allowed accounts for replication group TEST err = 003909 (55000): Disabling replication of the replication group to the account in which the primary currently resides is not allowed.
	accountIdentifier := testClient().Context.CurrentAccountIdentifier(t)
	secondaryAccountIdentifier := secondaryTestClient().Account.GetAccountIdentifier(t)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		CheckDestroy: CheckDestroy(t, resources.ReplicationGroup),
		Steps: []resource.TestStep{
			{
				Config: replicationGroupWithAccounts(id.Name(), TestDatabaseName, accountIdentifier, secondaryAccountIdentifier),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("snowflake_replication_group.rg", "name", id.Name()),
					resource.TestCheckResourceAttr("snowflake_replication_group.rg", "allowed_accounts.#", "2"),
					resource.TestCheckTypeSetElemAttr("snowflake_replication_group.rg", "allowed_accounts.*", accountIdentifier.Name()),
					resource.TestCheckTypeSetElemAttr("snowflake_replication_group.rg", "allowed_accounts.*", secondaryAccountIdentifier.Name()),
				),
			},
			// Remove an allowed account
			{
				Config: replicationGroupWithAccounts(id.Name(), TestDatabaseName, accountIdentifier),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("snowflake_replication_group.rg", "name", id.Name()),
					resource.TestCheckResourceAttr("snowflake_replication_group.rg", "allowed_accounts.#", "1"),
					resource.TestCheckTypeSetElemAttr("snowflake_replication_group.rg", "allowed_accounts.*", accountIdentifier.Name()),
				),
			},
			// Add it back again
			{
				Config: replicationGroupWithAccounts(id.Name(), TestDatabaseName, accountIdentifier, secondaryAccountIdentifier),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("snowflake_replication_group.rg", "name", id.Name()),
					resource.TestCheckResourceAttr("snowflake_replication_group.rg", "allowed_accounts.#", "2"),
					resource.TestCheckTypeSetElemAttr("snowflake_replication_group.rg", "allowed_accounts.*", accountIdentifier.Name()),
					resource.TestCheckTypeSetElemAttr("snowflake_replication_group.rg", "allowed_accounts.*", secondaryAccountIdentifier.Name()),
				),
			},
		},
	})
}

func TestAcc_ReplicationGroup_InvalidObjectType(t *testing.T) {
	id := testClient().Ids.RandomAccountObjectIdentifier()

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		CheckDestroy: CheckDestroy(t, resources.ReplicationGroup),
		Steps: []resource.TestStep{
			// An object type outside the supported plural object type set is rejected during create.
			{
				Config:      replicationGroupWithObjectTypes(id.Name(), `"DATABASES", "INVALID OBJECT TYPE;"`),
				ExpectError: regexp.MustCompile("invalid plural object type: INVALID OBJECT TYPE;"),
			},
		},
	})
}

func replicationGroupBasic(replicationGroupId sdk.AccountObjectIdentifier, currentAccountId sdk.AccountIdentifier, allowedAccountId sdk.AccountIdentifier, databaseId sdk.AccountObjectIdentifier) string {
	return fmt.Sprintf(`
resource "snowflake_replication_group" "rg" {
	name = "%s"
	object_types = ["WAREHOUSES", "DATABASES", "INTEGRATIONS", "ROLES"]
	allowed_accounts= ["%s", "%s"]
	allowed_databases = ["%s"]
	allowed_integration_types = ["SECURITY INTEGRATIONS", "API INTEGRATIONS", "STORAGE INTEGRATIONS", "EXTERNAL ACCESS INTEGRATIONS", "NOTIFICATION INTEGRATIONS"]
	replication_schedule {
		cron {
			expression = "0 0 10-20 * TUE,THU"
			time_zone = "UTC"
		}
	}
}
`, replicationGroupId.Name(), currentAccountId.Name(), allowedAccountId.Name(), databaseId.Name())
}

func replicationGroupWithInterval(id sdk.AccountObjectIdentifier, currentAccountId sdk.AccountIdentifier, allowedAccountId sdk.AccountIdentifier, interval int, databaseId sdk.AccountObjectIdentifier) string {
	return fmt.Sprintf(`
resource "snowflake_replication_group" "rg" {
	name = "%s"
	object_types = ["WAREHOUSES","DATABASES", "INTEGRATIONS", "ROLES"]
	allowed_accounts= ["%s", "%s"]
	allowed_databases = ["%s"]
	allowed_integration_types = ["SECURITY INTEGRATIONS"]
	replication_schedule {
		interval = %d
	}
}
`, id.Name(), currentAccountId.Name(), allowedAccountId.Name(), databaseId.Name(), interval)
}

func replicationGroupWithCronExpression(id sdk.AccountObjectIdentifier, currentAccountId sdk.AccountIdentifier, allowedAccountId sdk.AccountIdentifier, expression string, databaseId sdk.AccountObjectIdentifier) string {
	return fmt.Sprintf(`
resource "snowflake_replication_group" "rg" {
	name = "%s"
	object_types = ["WAREHOUSES","DATABASES", "INTEGRATIONS", "ROLES"]
	allowed_accounts= ["%s", "%s"]
	allowed_databases = ["%s"]
	allowed_integration_types = ["SECURITY INTEGRATIONS"]
	replication_schedule {
		cron {
			expression = "%s"
			time_zone  = "UTC"
		}
	}
}
`, id.Name(), currentAccountId.Name(), allowedAccountId.Name(), databaseId.Name(), expression)
}

func replicationGroupWithoutReplicationSchedule(id sdk.AccountObjectIdentifier, currentAccountId sdk.AccountIdentifier, allowedAccountId sdk.AccountIdentifier, databaseId sdk.AccountObjectIdentifier) string {
	return fmt.Sprintf(`
resource "snowflake_replication_group" "rg" {
	name = "%s"
	object_types = ["WAREHOUSES","DATABASES", "INTEGRATIONS", "ROLES"]
	allowed_accounts= ["%s", "%s"]
	allowed_databases = ["%s"]
	allowed_integration_types = ["SECURITY INTEGRATIONS"]
}
`, id.Name(), currentAccountId.Name(), allowedAccountId.Name(), databaseId.Name())
}

func replicationGroupWithAccounts(name, databaseName string, accountIds ...sdk.AccountIdentifier) string {
	accountNames := collections.Map(accountIds, func(account sdk.AccountIdentifier) string {
		return fmt.Sprintf(`"%s"`, account.Name())
	})
	return fmt.Sprintf(`
resource "snowflake_replication_group" "rg" {
	name = "%s"
	object_types = ["DATABASES"]
	allowed_databases = ["%s"]
	allowed_accounts = [ %s ]
}
`, name, databaseName, strings.Join(accountNames, ", "))
}

func replicationGroupWithObjectTypes(name, objectTypes string) string {
	return fmt.Sprintf(`
resource "snowflake_replication_group" "rg" {
	name         = "%[1]s"
	object_types = [%[2]s]
}
`, name, objectTypes)
}
