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

var openflowDeploymentsSchema = map[string]*schema.Schema{
	"with_describe": {
		Type:        schema.TypeBool,
		Optional:    true,
		Default:     true,
		Description: "Runs DESCRIBE OPENFLOW DEPLOYMENT for each Openflow deployment returned by SHOW OPENFLOW DEPLOYMENTS. The output of describe is saved to the describe_output field. By default this value is set to true.",
	},
	"like": likeSchema,
	"openflow_deployments": {
		Type:        schema.TypeList,
		Computed:    true,
		Description: "Holds the aggregated output of all Openflow deployment details queries.",
		Elem: &schema.Resource{
			Schema: map[string]*schema.Schema{
				resources.ShowOutputAttributeName: {
					Type:        schema.TypeList,
					Computed:    true,
					Description: "Holds the output of SHOW OPENFLOW DEPLOYMENTS.",
					Elem: &schema.Resource{
						Schema: schemas.ShowOpenflowDeploymentSchema,
					},
				},
				resources.DescribeOutputAttributeName: {
					Type:        schema.TypeList,
					Computed:    true,
					Description: "Holds the output of DESCRIBE OPENFLOW DEPLOYMENT.",
					Elem: &schema.Resource{
						Schema: schemas.DescribeOpenflowDeploymentDetailsSchema,
					},
				},
			},
		},
	},
}

func OpenflowDeployments() *schema.Resource {
	return &schema.Resource{
		ReadContext: PreviewFeatureReadWrapper(string(previewfeatures.OpenflowDeploymentsDatasource), TrackingReadWrapper(datasources.OpenflowDeployments, ReadOpenflowDeployments)),
		Schema:      openflowDeploymentsSchema,
		Description: "Data source used to get details of filtered Openflow deployments. Filtering is aligned with the current possibilities for SHOW OPENFLOW DEPLOYMENTS query." +
			" The results of SHOW and DESCRIBE are encapsulated in one output collection `openflow_deployments`.",
	}
}

func ReadOpenflowDeployments(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	client := meta.(*provider.Context).Client
	req := sdk.ShowOpenflowDeploymentRequest{}

	handleLike(d, &req.Like)

	openflowDeployments, err := client.OpenflowDeployments.Show(ctx, &req)
	if err != nil {
		return diag.FromErr(err)
	}
	d.SetId("openflow_deployments_read")

	flattened := make([]map[string]any, len(openflowDeployments))
	for i := range openflowDeployments {
		deployment := openflowDeployments[i]
		var describeOutput []map[string]any
		if d.Get("with_describe").(bool) {
			details, err := client.OpenflowDeployments.Describe(ctx, deployment.ID())
			if err != nil {
				return diag.FromErr(err)
			}
			describeOutput = []map[string]any{schemas.OpenflowDeploymentDetailsToSchema(*details)}
		}
		flattened[i] = map[string]any{
			resources.ShowOutputAttributeName:     []map[string]any{schemas.OpenflowDeploymentToSchema(&deployment)},
			resources.DescribeOutputAttributeName: describeOutput,
		}
	}
	if err := d.Set("openflow_deployments", flattened); err != nil {
		return diag.FromErr(err)
	}
	return nil
}
