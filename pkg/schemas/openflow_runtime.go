package schemas

import (
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/collections"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// ShowOpenflowRuntimeSchema represents output of SHOW query for the single OpenflowRuntime.
// It is handwritten because the generator does not support the identifier slice in
// external_access_integrations.
var ShowOpenflowRuntimeSchema = map[string]*schema.Schema{
	"name": {
		Type:     schema.TypeString,
		Computed: true,
	},
	"status": {
		Type:     schema.TypeString,
		Computed: true,
	},
	"deployment": {
		Type:     schema.TypeString,
		Computed: true,
	},
	"min_nodes": {
		Type:     schema.TypeInt,
		Computed: true,
	},
	"max_nodes": {
		Type:     schema.TypeInt,
		Computed: true,
	},
	"node_type": {
		Type:     schema.TypeString,
		Computed: true,
	},
	"display_name": {
		Type:     schema.TypeString,
		Computed: true,
	},
	"external_access_integrations": {
		Type:     schema.TypeList,
		Computed: true,
		Elem:     &schema.Schema{Type: schema.TypeString},
	},
	"initially_suspended": {
		Type:     schema.TypeBool,
		Computed: true,
	},
	"execute_as_role": {
		Type:     schema.TypeString,
		Computed: true,
	},
	"owner": {
		Type:     schema.TypeString,
		Computed: true,
	},
	"comment": {
		Type:     schema.TypeString,
		Computed: true,
	},
	"created_on": {
		Type:     schema.TypeString,
		Computed: true,
	},
	"updated_on": {
		Type:     schema.TypeString,
		Computed: true,
	},
}

func OpenflowRuntimeToSchema(openflowRuntime *sdk.OpenflowRuntime) map[string]any {
	openflowRuntimeSchema := map[string]any{
		"name":       openflowRuntime.Name,
		"status":     string(openflowRuntime.Status),
		"deployment": openflowRuntime.Deployment,
		"min_nodes":  openflowRuntime.MinNodes,
		"max_nodes":  openflowRuntime.MaxNodes,
		"node_type":  string(openflowRuntime.NodeType),
		"external_access_integrations": collections.Map(openflowRuntime.ExternalAccessIntegrations, func(id sdk.AccountObjectIdentifier) string {
			return id.FullyQualifiedName()
		}),
		"initially_suspended": openflowRuntime.InitiallySuspended,
		"execute_as_role":     openflowRuntime.ExecuteAsRole,
		"owner":               openflowRuntime.Owner,
		"created_on":          openflowRuntime.CreatedOn.String(),
		"updated_on":          openflowRuntime.UpdatedOn.String(),
	}
	if openflowRuntime.DisplayName != nil {
		openflowRuntimeSchema["display_name"] = *openflowRuntime.DisplayName
	}
	if openflowRuntime.Comment != nil {
		openflowRuntimeSchema["comment"] = *openflowRuntime.Comment
	}
	return openflowRuntimeSchema
}

// DescribeOpenflowRuntimeDetailsSchema represents output of DESCRIBE query for the single OpenflowRuntime.
var DescribeOpenflowRuntimeDetailsSchema = map[string]*schema.Schema{
	"name": {
		Type:     schema.TypeString,
		Computed: true,
	},
	"status": {
		Type:     schema.TypeString,
		Computed: true,
	},
	"deployment": {
		Type:     schema.TypeString,
		Computed: true,
	},
	"min_nodes": {
		Type:     schema.TypeInt,
		Computed: true,
	},
	"max_nodes": {
		Type:     schema.TypeInt,
		Computed: true,
	},
	"node_type": {
		Type:     schema.TypeString,
		Computed: true,
	},
	"display_name": {
		Type:     schema.TypeString,
		Computed: true,
	},
	"external_access_integrations": {
		Type:     schema.TypeList,
		Computed: true,
		Elem:     &schema.Schema{Type: schema.TypeString},
	},
	"initially_suspended": {
		Type:     schema.TypeBool,
		Computed: true,
	},
	"execute_as_role": {
		Type:     schema.TypeString,
		Computed: true,
	},
	"owner": {
		Type:     schema.TypeString,
		Computed: true,
	},
	"comment": {
		Type:     schema.TypeString,
		Computed: true,
	},
	"server_url": {
		Type:     schema.TypeString,
		Computed: true,
	},
	"created_on": {
		Type:     schema.TypeString,
		Computed: true,
	},
	"updated_on": {
		Type:     schema.TypeString,
		Computed: true,
	},
	"error_code": {
		Type:     schema.TypeString,
		Computed: true,
	},
	"status_message": {
		Type:     schema.TypeString,
		Computed: true,
	},
}

func OpenflowRuntimeDetailsToSchema(details sdk.OpenflowRuntimeDetails) map[string]any {
	result := map[string]any{
		"name":       details.Name,
		"status":     string(details.Status),
		"deployment": details.Deployment,
		"min_nodes":  details.MinNodes,
		"max_nodes":  details.MaxNodes,
		"node_type":  string(details.NodeType),
		"external_access_integrations": collections.Map(details.ExternalAccessIntegrations, func(id sdk.AccountObjectIdentifier) string {
			return id.FullyQualifiedName()
		}),
		"initially_suspended": details.InitiallySuspended,
		"execute_as_role":     details.ExecuteAsRole,
		"owner":               details.Owner,
		"created_on":          details.CreatedOn.String(),
		"updated_on":          details.UpdatedOn.String(),
	}
	if details.DisplayName != nil {
		result["display_name"] = *details.DisplayName
	}
	if details.Comment != nil {
		result["comment"] = *details.Comment
	}
	if details.ServerUrl != nil {
		result["server_url"] = *details.ServerUrl
	}
	if details.ErrorCode != nil {
		result["error_code"] = *details.ErrorCode
	}
	if details.StatusMessage != nil {
		result["status_message"] = *details.StatusMessage
	}
	return result
}
