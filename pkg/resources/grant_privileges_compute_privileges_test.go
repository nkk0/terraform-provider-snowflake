package resources

import (
	"testing"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/stretchr/testify/assert"
)

func TestComputePrivileges_GrantsWithEmptyGrantedByAreNotDropped(t *testing.T) {
	roleId := sdk.NewAccountObjectIdentifier("MY_ROLE")
	databaseId := sdk.NewAccountObjectIdentifier("MY_DATABASE")
	grantedOn := sdk.ObjectTypeDatabase
	id := NewGrantPrivilegesToAccountRoleIdOnAccountObject(roleId, false, false, false, sdk.ObjectTypeDatabase, databaseId, "USAGE", "MONITOR")

	grant := func(privilege string, grantedBy sdk.AccountObjectIdentifier) sdk.Grant {
		return sdk.Grant{
			Privilege:   privilege,
			GrantedOn:   sdk.ObjectTypeDatabase,
			Name:        databaseId,
			GrantedTo:   sdk.ObjectTypeRole,
			GranteeName: roleId,
			GrantOption: false,
			GrantedBy:   grantedBy,
		}
	}

	t.Run("grant with granted_by present", func(t *testing.T) {
		grants := []sdk.Grant{grant("USAGE", sdk.NewAccountObjectIdentifier("ACCOUNTADMIN"))}
		assert.Equal(t, []string{"USAGE"}, computePrivileges(id, grants, &grantedOn, &sdk.ShowGrantOptions{}, false))
	})

	t.Run("grant with empty granted_by (granting role dropped) is still counted", func(t *testing.T) {
		grants := []sdk.Grant{
			grant("USAGE", sdk.NewAccountObjectIdentifier("ACCOUNTADMIN")),
			grant("MONITOR", sdk.AccountObjectIdentifier{}),
		}
		assert.Equal(t, []string{"USAGE", "MONITOR"}, computePrivileges(id, grants, &grantedOn, &sdk.ShowGrantOptions{}, false))
	})
}

func TestComputeDatabaseRolePrivileges_GrantsWithEmptyGrantedByAreNotDropped(t *testing.T) {
	databaseRoleId := sdk.NewDatabaseObjectIdentifier("MY_DATABASE", "MY_DATABASE_ROLE")
	databaseId := sdk.NewAccountObjectIdentifier("MY_DATABASE")
	grantedOn := sdk.ObjectTypeDatabase
	id := NewGrantPrivilegesToDatabaseRoleIdOnDatabase(databaseRoleId, false, false, false, databaseId, "USAGE", "MONITOR")

	grant := func(privilege string, grantedBy sdk.AccountObjectIdentifier) sdk.Grant {
		return sdk.Grant{
			Privilege:   privilege,
			GrantedOn:   sdk.ObjectTypeDatabase,
			Name:        databaseId,
			GrantedTo:   sdk.ObjectTypeDatabaseRole,
			GranteeName: sdk.NewAccountObjectIdentifier(databaseRoleId.Name()),
			GrantOption: false,
			GrantedBy:   grantedBy,
		}
	}

	t.Run("grant with granted_by present", func(t *testing.T) {
		grants := []sdk.Grant{grant("USAGE", sdk.NewAccountObjectIdentifier("ACCOUNTADMIN"))}
		assert.Equal(t, []string{"USAGE"}, computeDatabaseRolePrivileges(id, grants, &grantedOn, &sdk.ShowGrantOptions{}))
	})

	t.Run("grant with empty granted_by (granting role dropped) is still counted", func(t *testing.T) {
		grants := []sdk.Grant{
			grant("USAGE", sdk.NewAccountObjectIdentifier("ACCOUNTADMIN")),
			grant("MONITOR", sdk.AccountObjectIdentifier{}),
		}
		assert.Equal(t, []string{"USAGE", "MONITOR"}, computeDatabaseRolePrivileges(id, grants, &grantedOn, &sdk.ShowGrantOptions{}))
	})
}
