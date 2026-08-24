package datasources

import (
	"context"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/provider/datasources"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/provider/previewfeatures"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/provider"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/resources"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/schemas"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

var openflowRuntimesSchema = map[string]*schema.Schema{
	"like": likeSchema,
	"in":   inSchema,
	"openflow_runtimes": {
		Type:        schema.TypeList,
		Computed:    true,
		Description: "Holds the aggregated output of all Openflow runtime details queries.",
		Elem: &schema.Resource{
			Schema: map[string]*schema.Schema{
				resources.ShowOutputAttributeName: {
					Type:        schema.TypeList,
					Computed:    true,
					Description: "Holds the output of SHOW OPENFLOW RUNTIMES.",
					Elem: &schema.Resource{
						Schema: schemas.ShowOpenflowRuntimeSchema,
					},
				},
			},
		},
	},
}

func OpenflowRuntimes() *schema.Resource {
	return &schema.Resource{
		ReadContext: PreviewFeatureReadWrapper(string(previewfeatures.OpenflowRuntimesDatasource), TrackingReadWrapper(datasources.OpenflowRuntimes, ReadOpenflowRuntimes)),
		Schema:      openflowRuntimesSchema,
		Description: "Data source used to get details of filtered Openflow runtimes. Filtering is aligned with the current possibilities for SHOW OPENFLOW RUNTIMES query." +
			" The results of SHOW are encapsulated in one output collection `openflow_runtimes`. DESCRIBE output is not included because SHOW OPENFLOW RUNTIMES does not return the database and schema of a runtime, so its identifier cannot be reconstructed from the SHOW output alone.",
	}
}

func ReadOpenflowRuntimes(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	client := meta.(*provider.Context).Client
	req := sdk.ShowOpenflowRuntimeRequest{}

	handleLike(d, &req.Like)
	if err := handleIn(d, &req.In); err != nil {
		return diag.FromErr(err)
	}

	openflowRuntimes, err := client.OpenflowRuntimes.Show(ctx, &req)
	if err != nil {
		return diag.FromErr(err)
	}
	d.SetId("openflow_runtimes_read")

	flattened := make([]map[string]any, len(openflowRuntimes))
	for i := range openflowRuntimes {
		flattened[i] = map[string]any{
			resources.ShowOutputAttributeName: []map[string]any{schemas.OpenflowRuntimeToSchema(&openflowRuntimes[i])},
		}
	}
	if err := d.Set("openflow_runtimes", flattened); err != nil {
		return diag.FromErr(err)
	}
	return nil
}
