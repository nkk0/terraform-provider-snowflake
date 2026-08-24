package schemas

import (
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// DescribeOpenflowDeploymentDetailsSchema represents output of DESCRIBE query for the single OpenflowDeployment.
var DescribeOpenflowDeploymentDetailsSchema = map[string]*schema.Schema{
	"name": {
		Type:     schema.TypeString,
		Computed: true,
	},
	"type": {
		Type:     schema.TypeString,
		Computed: true,
	},
	"status": {
		Type:     schema.TypeString,
		Computed: true,
	},
	"vpc_type": {
		Type:     schema.TypeString,
		Computed: true,
	},
	"display_name": {
		Type:     schema.TypeString,
		Computed: true,
	},
	"use_private_link": {
		Type:     schema.TypeBool,
		Computed: true,
	},
	"use_user_auth_over_private_link": {
		Type:     schema.TypeBool,
		Computed: true,
	},
	"custom_ingress_hostname": {
		Type:     schema.TypeString,
		Computed: true,
	},
	"openflow_key": {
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
	"error_code": {
		Type:     schema.TypeString,
		Computed: true,
	},
	"status_message": {
		Type:     schema.TypeString,
		Computed: true,
	},
}

func OpenflowDeploymentDetailsToSchema(details sdk.OpenflowDeploymentDetails) map[string]any {
	result := map[string]any{
		"name":                            details.Name,
		"type":                            string(details.Type),
		"status":                          string(details.Status),
		"use_private_link":                details.UsePrivateLink,
		"use_user_auth_over_private_link": details.UseUserAuthOverPrivateLink,
		"owner":                           details.Owner,
		"created_on":                      details.CreatedOn.String(),
		"updated_on":                      details.UpdatedOn.String(),
	}
	if details.VpcType != nil {
		result["vpc_type"] = string(*details.VpcType)
	}
	if details.DisplayName != nil {
		result["display_name"] = *details.DisplayName
	}
	if details.CustomIngressHostname != nil {
		result["custom_ingress_hostname"] = *details.CustomIngressHostname
	}
	if details.OpenflowKey != nil {
		result["openflow_key"] = *details.OpenflowKey
	}
	if details.Comment != nil {
		result["comment"] = *details.Comment
	}
	if details.ErrorCode != nil {
		result["error_code"] = *details.ErrorCode
	}
	if details.StatusMessage != nil {
		result["status_message"] = *details.StatusMessage
	}
	return result
}
