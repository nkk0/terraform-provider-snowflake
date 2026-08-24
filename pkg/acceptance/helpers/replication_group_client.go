package helpers

import (
	"context"
	"testing"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/stretchr/testify/require"
)

type ReplicationGroupClient struct {
	context *TestClientContext
	ids     *IdsGenerator
}

func NewReplicationGroupClient(context *TestClientContext, idsGenerator *IdsGenerator) *ReplicationGroupClient {
	return &ReplicationGroupClient{
		context: context,
		ids:     idsGenerator,
	}
}

func (c *ReplicationGroupClient) client() sdk.ReplicationGroups {
	return c.context.client.ReplicationGroups
}

func (c *ReplicationGroupClient) Create(t *testing.T) (*sdk.ReplicationGroup, func()) {
	t.Helper()
	return c.CreateWithRequest(t, sdk.NewCreateReplicationGroupRequest(
		c.ids.RandomAccountObjectIdentifier(),
		[]sdk.PluralObjectType{sdk.PluralObjectTypeRoles},
		[]sdk.AccountIdentifier{c.ids.AccountIdentifierWithLocator()},
	))
}

func (c *ReplicationGroupClient) CreateWithRequest(t *testing.T, req *sdk.CreateReplicationGroupRequest) (*sdk.ReplicationGroup, func()) {
	t.Helper()
	ctx := context.Background()

	err := c.client().Create(ctx, req)
	require.NoError(t, err)

	replicationGroup, err := c.client().ShowByID(ctx, req.GetName())
	require.NoError(t, err)

	return replicationGroup, c.DropFunc(t, req.GetName())
}

func (c *ReplicationGroupClient) DropFunc(t *testing.T, id sdk.AccountObjectIdentifier) func() {
	t.Helper()
	ctx := context.Background()

	return func() {
		err := c.client().Drop(ctx, sdk.NewDropReplicationGroupRequest(id).WithIfExists(true))
		require.NoError(t, err)
	}
}
