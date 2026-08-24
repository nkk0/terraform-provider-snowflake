package helpers

import (
	"context"
	"testing"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/stretchr/testify/require"
)

type ManagedAccountClient struct {
	context *TestClientContext
	ids     *IdsGenerator
}

func NewManagedAccountClient(context *TestClientContext, idsGenerator *IdsGenerator) *ManagedAccountClient {
	return &ManagedAccountClient{
		context: context,
		ids:     idsGenerator,
	}
}

func (c *ManagedAccountClient) client() sdk.ManagedAccounts {
	return c.context.client.ManagedAccounts
}

func (c *ManagedAccountClient) CreateManagedAccountWithRequest(t *testing.T, id sdk.AccountObjectIdentifier, req *sdk.CreateManagedAccountRequest) (*sdk.ManagedAccount, func()) {
	t.Helper()
	ctx := context.Background()

	err := c.client().Create(ctx, req)
	require.NoError(t, err)

	managedAccount, err := c.client().ShowByID(ctx, id)
	require.NoError(t, err)

	return managedAccount, c.DropFunc(t, id)
}

func (c *ManagedAccountClient) DropFunc(t *testing.T, id sdk.AccountObjectIdentifier) func() {
	t.Helper()
	ctx := context.Background()

	return func() {
		err := c.client().Drop(ctx, sdk.NewDropManagedAccountRequest(id).WithIfExists(true))
		require.NoError(t, err)
	}
}
