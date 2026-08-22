package resources

import (
	"context"
	"testing"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/provider"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/stretchr/testify/require"
)

// Regression tests for importing snowflake_stage / snowflake_alert with an id that is not in the
// documented pipe-delimited format (e.g. the fully-qualified `"db"."schema"."name"` form used by
// the newer resources). ImportStatePassthroughContext accepts any string, so the malformed id
// previously reached the read/update implementations and crashed the whole provider with
// `panic: interface conversion: sdk.ObjectIdentifier is sdk.AccountObjectIdentifier, not
// sdk.SchemaObjectIdentifier` (stage.go / alert.go). These operations must fail with a
// diagnostic instead.

func testResourceDataWithId(t *testing.T, resource *schema.Resource, id string) *schema.ResourceData {
	t.Helper()
	d := schema.TestResourceDataRaw(t, resource.Schema, map[string]any{})
	d.SetId(id)
	return d
}

func Test_ReadStage_invalidId(t *testing.T) {
	for _, id := range []string{
		`"RAW"."FIRCO"."FIRCO_S3_STAGE"`,
		`RAW.FIRCO.FIRCO_S3_STAGE`,
		`db|name`,
	} {
		t.Run(id, func(t *testing.T) {
			d := testResourceDataWithId(t, Stage(), id)

			diags := ReadStage(context.Background(), d, &provider.Context{})

			require.True(t, diags.HasError())
			require.Contains(t, diags[0].Summary, "unable to read the resource id")
		})
	}
}

func Test_UpdateStage_invalidId(t *testing.T) {
	d := testResourceDataWithId(t, Stage(), `"RAW"."FIRCO"."FIRCO_S3_STAGE"`)

	diags := UpdateStage(context.Background(), d, &provider.Context{})

	require.True(t, diags.HasError())
	require.Contains(t, diags[0].Summary, "unable to read the resource id")
}

func Test_ReadAlert_invalidId(t *testing.T) {
	for _, id := range []string{
		`"RAW"."MWB_PRIMARY"."NO DATA ALERT"`,
		`RAW.MWB_PRIMARY.SOME_ALERT`,
	} {
		t.Run(id, func(t *testing.T) {
			d := testResourceDataWithId(t, Alert(), id)

			diags := ReadAlert(context.Background(), d, &provider.Context{})

			require.True(t, diags.HasError())
			require.Contains(t, diags[0].Summary, "unable to read the resource id")
		})
	}
}

func Test_UpdateAlert_invalidId(t *testing.T) {
	d := testResourceDataWithId(t, Alert(), `"RAW"."MWB_PRIMARY"."NO DATA ALERT"`)

	diags := UpdateAlert(context.Background(), d, &provider.Context{})

	require.True(t, diags.HasError())
	require.Contains(t, diags[0].Summary, "unable to read the resource id")
}
