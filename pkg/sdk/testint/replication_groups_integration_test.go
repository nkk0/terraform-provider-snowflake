//go:build non_account_level_tests

package testint

import (
	"slices"
	"testing"
	"time"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestInt_ReplicationGroupsCreate(t *testing.T) {
	client := testClient(t)
	ctx := testContext(t)
	shareTest, shareCleanup := testClientHelper().Share.CreateShare(t)
	t.Cleanup(shareCleanup)

	secondaryAccountId := secondaryTestClientHelper().Account.GetAccountIdentifier(t)

	t.Run("test complete", func(t *testing.T) {
		id := testClientHelper().Ids.RandomAccountObjectIdentifier()
		objectTypes := []sdk.PluralObjectType{
			sdk.PluralObjectTypeShares,
			sdk.PluralObjectTypeDatabases,
		}
		allowedAccounts := []sdk.AccountIdentifier{
			secondaryAccountId,
		}
		replicationSchedule := "10 MINUTE"
		err := client.ReplicationGroups.Create(ctx, sdk.NewCreateReplicationGroupRequest(id, objectTypes, allowedAccounts).
			WithIfNotExists(true).
			WithAllowedDatabases([]sdk.AccountObjectIdentifier{testClientHelper().Ids.DatabaseId()}).
			WithAllowedShares([]sdk.AccountObjectIdentifier{shareTest.ID()}).
			WithIgnoreEditionCheck(true).
			WithReplicationSchedule(replicationSchedule))
		require.NoError(t, err)
		t.Cleanup(testClientHelper().ReplicationGroup.DropFunc(t, id))

		replicationGroup, err := client.ReplicationGroups.ShowByID(ctx, id)
		require.NoError(t, err)
		assert.Equal(t, id.Name(), replicationGroup.Name)
		slices.Sort(objectTypes)
		slices.Sort(replicationGroup.ObjectTypes)
		assert.Equal(t, objectTypes, replicationGroup.ObjectTypes)
		assert.Empty(t, replicationGroup.AllowedIntegrationTypes)
		// this is length 2 because it automatically adds the current account to allowed accounts list
		assert.Len(t, replicationGroup.AllowedAccounts, 2)
		for _, allowedAccount := range allowedAccounts {
			assert.Contains(t, replicationGroup.AllowedAccounts, allowedAccount)
		}
		assert.Equal(t, replicationSchedule, replicationGroup.ReplicationSchedule)
		assert.True(t, replicationGroup.IsPrimary)

		rgDBS, err := client.ReplicationGroups.ShowDatabases(ctx, id)
		require.NoError(t, err)
		assert.Len(t, rgDBS, 1)
		assert.Equal(t, testClientHelper().Ids.DatabaseId().Name(), rgDBS[0].Name())

		rgShares, err := client.ReplicationGroups.ShowShares(ctx, id)
		require.NoError(t, err)
		assert.Len(t, rgShares, 1)
		assert.Equal(t, shareTest.ID().Name(), rgShares[0].Name())
	})

	t.Run("test with allowed integration types", func(t *testing.T) {
		id := testClientHelper().Ids.RandomAccountObjectIdentifier()
		objectTypes := []sdk.PluralObjectType{
			sdk.PluralObjectTypeIntegrations,
			sdk.PluralObjectTypeRoles,
		}
		allowedAccounts := []sdk.AccountIdentifier{
			secondaryAccountId,
		}
		allowedIntegrationTypes := []sdk.IntegrationType{
			sdk.IntegrationTypeSecurityIntegrations,
			sdk.IntegrationTypeAPIIntegrations,
			sdk.IntegrationTypeStorageIntegrations,
			sdk.IntegrationTypeExternalAccessIntegrations,
			sdk.IntegrationTypeNotificationIntegrations,
		}
		err := client.ReplicationGroups.Create(ctx, sdk.NewCreateReplicationGroupRequest(id, objectTypes, allowedAccounts).
			WithAllowedIntegrationTypes(allowedIntegrationTypes).
			WithIgnoreEditionCheck(true))
		require.NoError(t, err)
		t.Cleanup(testClientHelper().ReplicationGroup.DropFunc(t, id))

		replicationGroup, err := client.ReplicationGroups.ShowByID(ctx, id)
		require.NoError(t, err)
		assert.Equal(t, id.Name(), replicationGroup.Name)
		slices.Sort(allowedIntegrationTypes)
		slices.Sort(replicationGroup.AllowedIntegrationTypes)
		assert.Equal(t, allowedIntegrationTypes, replicationGroup.AllowedIntegrationTypes)
	})
}

func TestInt_ReplicationGroupsCreateSecondary(t *testing.T) {
	client := testClient(t)
	ctx := testContext(t)
	primaryAccountID := testClientHelper().Account.GetAccountIdentifier(t)
	secondaryClient := testSecondaryClient(t)
	secondaryClientID := secondaryTestClientHelper().Account.GetAccountIdentifier(t)

	shareTest, cleanupShare := testClientHelper().Share.CreateShare(t)
	t.Cleanup(cleanupShare)

	id := testClientHelper().Ids.RandomAccountObjectIdentifier()

	allowedAccounts := []sdk.AccountIdentifier{
		primaryAccountID,
		secondaryClientID,
	}
	objectTypes := []sdk.PluralObjectType{
		sdk.PluralObjectTypeShares,
	}
	err := client.ReplicationGroups.Create(ctx, sdk.NewCreateReplicationGroupRequest(id, objectTypes, allowedAccounts).
		WithAllowedShares([]sdk.AccountObjectIdentifier{shareTest.ID()}).
		WithReplicationSchedule("10 MINUTE"))
	require.NoError(t, err)
	replicationGroup, err := client.ReplicationGroups.ShowByID(ctx, id)
	require.NoError(t, err)

	// there is a delay between creating a replication group and it being available for replication
	time.Sleep(1 * time.Second)

	// create a replica of the replication group in the target account
	err = secondaryClient.ReplicationGroups.CreateSecondary(ctx,
		sdk.NewCreateSecondaryReplicationGroupRequest(replicationGroup.ID(), replicationGroup.ExternalID()).
			WithIfNotExists(true))
	require.NoError(t, err)

	// cleanup replication groups with retry (in case of replication delay)
	cleanupReplicationGroups := func() {
		secondaryClientReplicationGroupDropped := func() bool {
			return secondaryClient.ReplicationGroups.Drop(ctx, sdk.NewDropReplicationGroupRequest(replicationGroup.ID())) == nil
		}
		assert.Eventually(t, secondaryClientReplicationGroupDropped, 10*time.Second, time.Second)
		replicationGroupDropped := func() bool {
			return client.ReplicationGroups.Drop(ctx, sdk.NewDropReplicationGroupRequest(replicationGroup.ID())) == nil
		}
		assert.Eventually(t, replicationGroupDropped, 10*time.Second, time.Second)
	}
	t.Cleanup(cleanupReplicationGroups)

	secondaryReplicationGroup, err := secondaryClient.ReplicationGroups.ShowByID(ctx, replicationGroup.ID())
	require.NoError(t, err)
	assert.False(t, secondaryReplicationGroup.IsPrimary)
	assert.Equal(t, replicationGroup.ExternalID(), secondaryReplicationGroup.Primary)
}

func TestInt_ReplicationGroupsAlterSource(t *testing.T) {
	client := testClient(t)
	ctx := testContext(t)

	t.Run("rename the replication group", func(t *testing.T) {
		replicationGroup, replicationGroupCleanup := testClientHelper().ReplicationGroup.Create(t)
		t.Cleanup(replicationGroupCleanup)
		oldID := replicationGroup.ID()
		newID := testClientHelper().Ids.RandomAccountObjectIdentifier()
		err := client.ReplicationGroups.AlterSource(ctx, sdk.NewAlterSourceReplicationGroupRequest(oldID).WithRenameTo(newID))
		require.NoError(t, err)
		t.Cleanup(testClientHelper().ReplicationGroup.DropFunc(t, newID))
		replicationGroup, err = client.ReplicationGroups.ShowByID(ctx, newID)
		require.NoError(t, err)
		assert.Equal(t, newID.Name(), replicationGroup.Name)
	})

	t.Run("reset the list of specified object types enabled for replication", func(t *testing.T) {
		replicationGroup, cleanupReplicationGroup := testClientHelper().ReplicationGroup.Create(t)
		t.Cleanup(cleanupReplicationGroup)
		objectTypes := []sdk.PluralObjectType{
			sdk.PluralObjectTypeDatabases,
		}
		err := client.ReplicationGroups.AlterSource(ctx, sdk.NewAlterSourceReplicationGroupRequest(replicationGroup.ID()).
			WithSet(*sdk.NewReplicationGroupSetRequest().WithObjectTypes(objectTypes)))
		require.NoError(t, err)
		replicationGroup, err = client.ReplicationGroups.ShowByID(ctx, replicationGroup.ID())
		require.NoError(t, err)
		assert.Equal(t, objectTypes, replicationGroup.ObjectTypes)
	})

	t.Run("set and unset the replication schedule", func(t *testing.T) {
		replicationGroup, cleanupReplicationGroup := testClientHelper().ReplicationGroup.Create(t)
		t.Cleanup(cleanupReplicationGroup)
		replicationSchedule := "USING CRON 0 0 10-20 * TUE,THU UTC"

		err := client.ReplicationGroups.AlterSource(ctx, sdk.NewAlterSourceReplicationGroupRequest(replicationGroup.ID()).
			WithSet(*sdk.NewReplicationGroupSetRequest().WithReplicationSchedule(replicationSchedule)))
		require.NoError(t, err)

		replicationGroup, err = client.ReplicationGroups.ShowByID(ctx, replicationGroup.ID())
		require.NoError(t, err)
		assert.Equal(t, replicationSchedule, replicationGroup.ReplicationSchedule)

		err = client.ReplicationGroups.AlterSource(ctx, sdk.NewAlterSourceReplicationGroupRequest(replicationGroup.ID()).
			WithUnset(*sdk.NewReplicationGroupUnsetRequest().WithReplicationSchedule(true)))
		require.NoError(t, err)

		replicationGroup, err = client.ReplicationGroups.ShowByID(ctx, replicationGroup.ID())
		require.NoError(t, err)
		require.Empty(t, replicationGroup.ReplicationSchedule)
	})

	t.Run("add and remove database account object", func(t *testing.T) {
		replicationGroup, cleanupReplicationGroup := testClientHelper().ReplicationGroup.Create(t)
		t.Cleanup(cleanupReplicationGroup)

		// first add databases to allowed object types
		err := client.ReplicationGroups.AlterSource(ctx, sdk.NewAlterSourceReplicationGroupRequest(replicationGroup.ID()).
			WithSet(*sdk.NewReplicationGroupSetRequest().WithObjectTypes([]sdk.PluralObjectType{sdk.PluralObjectTypeDatabases})))
		require.NoError(t, err)

		// now add database to allowed databases
		err = client.ReplicationGroups.AlterSource(ctx, sdk.NewAlterSourceReplicationGroupRequest(replicationGroup.ID()).
			WithAdd(*sdk.NewReplicationGroupAddRequest().WithAllowedDatabases([]sdk.AccountObjectIdentifier{testClientHelper().Ids.DatabaseId()})))
		require.NoError(t, err)
		allowedDBs, err := client.ReplicationGroups.ShowDatabases(ctx, replicationGroup.ID())
		require.NoError(t, err)
		assert.Len(t, allowedDBs, 1)
		assert.Equal(t, testClientHelper().Ids.DatabaseId().Name(), allowedDBs[0].Name())

		// now remove database from allowed databases
		err = client.ReplicationGroups.AlterSource(ctx, sdk.NewAlterSourceReplicationGroupRequest(replicationGroup.ID()).
			WithRemove(*sdk.NewReplicationGroupRemoveRequest().WithAllowedDatabases([]sdk.AccountObjectIdentifier{testClientHelper().Ids.DatabaseId()})))
		require.NoError(t, err)
		allowedDBs, err = client.ReplicationGroups.ShowDatabases(ctx, replicationGroup.ID())
		require.NoError(t, err)
		assert.Empty(t, allowedDBs)
	})

	t.Run("add and remove share account object", func(t *testing.T) {
		shareTest, cleanupShare := testClientHelper().Share.CreateShare(t)
		t.Cleanup(cleanupShare)

		replicationGroup, cleanupReplicationGroup := testClientHelper().ReplicationGroup.Create(t)
		t.Cleanup(cleanupReplicationGroup)

		// first add shares to allowed object types
		err := client.ReplicationGroups.AlterSource(ctx, sdk.NewAlterSourceReplicationGroupRequest(replicationGroup.ID()).
			WithSet(*sdk.NewReplicationGroupSetRequest().WithObjectTypes([]sdk.PluralObjectType{sdk.PluralObjectTypeShares})))
		require.NoError(t, err)

		// now add share to allowed shares
		err = client.ReplicationGroups.AlterSource(ctx, sdk.NewAlterSourceReplicationGroupRequest(replicationGroup.ID()).
			WithAdd(*sdk.NewReplicationGroupAddRequest().WithAllowedShares([]sdk.AccountObjectIdentifier{shareTest.ID()})))
		require.NoError(t, err)
		allowedShares, err := client.ReplicationGroups.ShowShares(ctx, replicationGroup.ID())
		require.NoError(t, err)
		assert.Len(t, allowedShares, 1)
		assert.Equal(t, shareTest.ID().Name(), allowedShares[0].Name())

		// now remove share from allowed shares
		err = client.ReplicationGroups.AlterSource(ctx, sdk.NewAlterSourceReplicationGroupRequest(replicationGroup.ID()).
			WithRemove(*sdk.NewReplicationGroupRemoveRequest().WithAllowedShares([]sdk.AccountObjectIdentifier{shareTest.ID()})))
		require.NoError(t, err)
		allowedShares, err = client.ReplicationGroups.ShowShares(ctx, replicationGroup.ID())
		require.NoError(t, err)
		assert.Empty(t, allowedShares)
	})

	t.Run("add and remove allowed accounts", func(t *testing.T) {
		secondaryAccountId := secondaryTestClientHelper().Account.GetAccountIdentifier(t)

		replicationGroup, cleanupReplicationGroup := testClientHelper().ReplicationGroup.Create(t)
		t.Cleanup(cleanupReplicationGroup)

		err := client.ReplicationGroups.AlterSource(ctx, sdk.NewAlterSourceReplicationGroupRequest(replicationGroup.ID()).
			WithAdd(*sdk.NewReplicationGroupAddRequest().
				WithAllowedAccounts([]sdk.AccountIdentifier{secondaryAccountId}).
				WithIgnoreEditionCheck(true)))
		require.NoError(t, err)
		replicationGroup, err = client.ReplicationGroups.ShowByID(ctx, replicationGroup.ID())
		require.NoError(t, err)
		assert.Contains(t, replicationGroup.AllowedAccounts, secondaryAccountId)

		err = client.ReplicationGroups.AlterSource(ctx, sdk.NewAlterSourceReplicationGroupRequest(replicationGroup.ID()).
			WithRemove(*sdk.NewReplicationGroupRemoveRequest().WithAllowedAccounts([]sdk.AccountIdentifier{secondaryAccountId})))
		require.NoError(t, err)
		replicationGroup, err = client.ReplicationGroups.ShowByID(ctx, replicationGroup.ID())
		require.NoError(t, err)
		assert.NotContains(t, replicationGroup.AllowedAccounts, secondaryAccountId)
	})

	t.Run("move databases to another replication group", func(t *testing.T) {
		databaseTest, cleanupDatabase := testClientHelper().Database.CreateDatabase(t)
		t.Cleanup(cleanupDatabase)

		allowedAccounts := []sdk.AccountIdentifier{secondaryTestClientHelper().Account.GetAccountIdentifier(t)}
		objectTypes := []sdk.PluralObjectType{sdk.PluralObjectTypeDatabases}

		sourceId := testClientHelper().Ids.RandomAccountObjectIdentifier()
		err := client.ReplicationGroups.Create(ctx, sdk.NewCreateReplicationGroupRequest(sourceId, objectTypes, allowedAccounts).
			WithAllowedDatabases([]sdk.AccountObjectIdentifier{databaseTest.ID()}).
			WithIgnoreEditionCheck(true))
		require.NoError(t, err)
		t.Cleanup(testClientHelper().ReplicationGroup.DropFunc(t, sourceId))

		targetId := testClientHelper().Ids.RandomAccountObjectIdentifier()
		err = client.ReplicationGroups.Create(ctx, sdk.NewCreateReplicationGroupRequest(targetId, objectTypes, allowedAccounts).
			WithIgnoreEditionCheck(true))
		require.NoError(t, err)
		t.Cleanup(testClientHelper().ReplicationGroup.DropFunc(t, targetId))

		err = client.ReplicationGroups.AlterSource(ctx, sdk.NewAlterSourceReplicationGroupRequest(sourceId).
			WithMove(*sdk.NewReplicationGroupMoveRequest(targetId).
				WithDatabases([]sdk.AccountObjectIdentifier{databaseTest.ID()})))
		require.NoError(t, err)

		targetDBs, err := client.ReplicationGroups.ShowDatabases(ctx, targetId)
		require.NoError(t, err)
		assert.Len(t, targetDBs, 1)
		assert.Equal(t, databaseTest.ID().Name(), targetDBs[0].Name())
	})
}

func TestInt_ReplicationGroupsAlterTarget(t *testing.T) {
	client := testClient(t)
	ctx := testContext(t)
	primaryAccountID := testClientHelper().Account.GetAccountIdentifier(t)
	secondaryClient := testSecondaryClient(t)
	secondaryClientID := secondaryTestClientHelper().Account.GetAccountIdentifier(t)

	id := testClientHelper().Ids.RandomAccountObjectIdentifier()
	allowedAccounts := []sdk.AccountIdentifier{
		primaryAccountID,
		secondaryClientID,
	}
	objectTypes := []sdk.PluralObjectType{
		sdk.PluralObjectTypeRoles,
	}
	err := client.ReplicationGroups.Create(ctx, sdk.NewCreateReplicationGroupRequest(id, objectTypes, allowedAccounts))
	require.NoError(t, err)
	replicationGroup, err := client.ReplicationGroups.ShowByID(ctx, id)
	require.NoError(t, err)

	// there is a delay between creating a replication group and it being available for replication
	time.Sleep(1 * time.Second)

	err = secondaryClient.ReplicationGroups.CreateSecondary(ctx,
		sdk.NewCreateSecondaryReplicationGroupRequest(replicationGroup.ID(), replicationGroup.ExternalID()).
			WithIfNotExists(true))
	require.NoError(t, err)

	cleanupReplicationGroups := func() {
		secondaryClientReplicationGroupDropped := func() bool {
			return secondaryClient.ReplicationGroups.Drop(ctx, sdk.NewDropReplicationGroupRequest(replicationGroup.ID())) == nil
		}
		assert.Eventually(t, secondaryClientReplicationGroupDropped, 10*time.Second, time.Second)
		replicationGroupDropped := func() bool {
			return client.ReplicationGroups.Drop(ctx, sdk.NewDropReplicationGroupRequest(replicationGroup.ID())) == nil
		}
		assert.Eventually(t, replicationGroupDropped, 10*time.Second, time.Second)
	}
	t.Cleanup(cleanupReplicationGroups)

	t.Run("refresh the secondary replication group", func(t *testing.T) {
		err := secondaryClient.ReplicationGroups.AlterTarget(ctx, sdk.NewAlterTargetReplicationGroupRequest(replicationGroup.ID()).
			WithRefresh(true))
		require.NoError(t, err)
	})

	t.Run("suspend and resume the secondary replication group", func(t *testing.T) {
		err := secondaryClient.ReplicationGroups.AlterTarget(ctx, sdk.NewAlterTargetReplicationGroupRequest(replicationGroup.ID()).
			WithSuspend(true))
		require.NoError(t, err)

		secondaryReplicationGroup, err := secondaryClient.ReplicationGroups.ShowByID(ctx, replicationGroup.ID())
		require.NoError(t, err)
		assert.Equal(t, sdk.ReplicationGroupSecondaryStateSuspended, secondaryReplicationGroup.SecondaryState)

		err = secondaryClient.ReplicationGroups.AlterTarget(ctx, sdk.NewAlterTargetReplicationGroupRequest(replicationGroup.ID()).
			WithResume(true))
		require.NoError(t, err)

		secondaryReplicationGroup, err = secondaryClient.ReplicationGroups.ShowByID(ctx, replicationGroup.ID())
		require.NoError(t, err)
		assert.Equal(t, sdk.ReplicationGroupSecondaryStateStarted, secondaryReplicationGroup.SecondaryState)
	})
}

func TestInt_ReplicationGroupsDrop(t *testing.T) {
	client := testClient(t)
	ctx := testContext(t)

	t.Run("no options", func(t *testing.T) {
		replicationGroup, _ := testClientHelper().ReplicationGroup.Create(t)
		err := client.ReplicationGroups.Drop(ctx, sdk.NewDropReplicationGroupRequest(replicationGroup.ID()))
		require.NoError(t, err)

		_, err = client.ReplicationGroups.ShowByID(ctx, replicationGroup.ID())
		require.ErrorIs(t, err, sdk.ErrObjectNotFound)
	})

	t.Run("with IfExists", func(t *testing.T) {
		id := testClientHelper().Ids.RandomAccountObjectIdentifier()
		err := client.ReplicationGroups.Drop(ctx, sdk.NewDropReplicationGroupRequest(id).WithIfExists(true))
		require.NoError(t, err)
	})
}

func TestInt_ReplicationGroupsShow(t *testing.T) {
	client := testClient(t)
	ctx := testContext(t)

	replicationGroup, cleanupReplicationGroup := testClientHelper().ReplicationGroup.Create(t)
	t.Cleanup(cleanupReplicationGroup)

	replicationGroups, err := client.ReplicationGroups.Show(ctx, sdk.NewShowReplicationGroupRequest())
	require.NoError(t, err)

	replicationGroupNames := make([]string, len(replicationGroups))
	for i, rg := range replicationGroups {
		replicationGroupNames[i] = rg.Name
	}
	assert.Contains(t, replicationGroupNames, replicationGroup.Name)
}
