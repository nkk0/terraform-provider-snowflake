package resources

import (
	"context"
	"errors"
	"fmt"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/provider/previewfeatures"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/provider/resources"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/provider"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/helpers"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

var accountResourceMonitorAttachmentSchema = map[string]*schema.Schema{
	"resource_monitor": {
		Type:             schema.TypeString,
		Required:         true,
		ForceNew:         true,
		Description:      relatedResourceDescription("Name of the resource monitor to set at the account level.", resources.ResourceMonitor),
		ValidateDiagFunc: IsValidIdentifier[sdk.AccountObjectIdentifier](),
		DiffSuppressFunc: suppressIdentifierQuoting,
	},
}

func AccountResourceMonitorAttachment() *schema.Resource {
	return &schema.Resource{
		Description: "Specifies the resource monitor used to monitor the credit usage of the current account (`ALTER ACCOUNT SET RESOURCE_MONITOR`). To set the resource monitor of a different account, use a provider alias.",

		CreateContext: PreviewFeatureCreateContextWrapper(string(previewfeatures.AccountResourceMonitorAttachmentResource), TrackingCreateWrapper(resources.AccountResourceMonitorAttachment, CreateAccountResourceMonitorAttachment)),
		ReadContext:   PreviewFeatureReadContextWrapper(string(previewfeatures.AccountResourceMonitorAttachmentResource), TrackingReadWrapper(resources.AccountResourceMonitorAttachment, ReadAccountResourceMonitorAttachment)),
		DeleteContext: PreviewFeatureDeleteContextWrapper(string(previewfeatures.AccountResourceMonitorAttachmentResource), TrackingDeleteWrapper(resources.AccountResourceMonitorAttachment, DeleteAccountResourceMonitorAttachment)),

		Schema: accountResourceMonitorAttachmentSchema,
		Importer: &schema.ResourceImporter{
			StateContext: schema.ImportStatePassthroughContext,
		},
		Timeouts: defaultTimeouts,
	}
}

// CreateAccountResourceMonitorAttachment implements schema.CreateFunc.
func CreateAccountResourceMonitorAttachment(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	client := meta.(*provider.Context).Client

	resourceMonitor, err := sdk.ParseAccountObjectIdentifier(d.Get("resource_monitor").(string))
	if err != nil {
		return diag.FromErr(err)
	}

	if err := client.Accounts.Alter(ctx, sdk.NewAlterAccountRequest().
		WithSet(*sdk.NewAccountSetRequest().WithResourceMonitor(resourceMonitor))); err != nil {
		return diag.FromErr(err)
	}

	d.SetId(helpers.EncodeResourceIdentifier(resourceMonitor))

	return ReadAccountResourceMonitorAttachment(ctx, d, meta)
}

func ReadAccountResourceMonitorAttachment(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	client := meta.(*provider.Context).Client

	id, err := sdk.ParseAccountObjectIdentifier(d.Id())
	if err != nil {
		return diag.FromErr(err)
	}

	resourceMonitor, err := client.ResourceMonitors.ShowByIDSafely(ctx, id)
	if err != nil {
		if errors.Is(err, sdk.ErrObjectNotFound) {
			d.SetId("")
			return diag.Diagnostics{
				diag.Diagnostic{
					Severity: diag.Warning,
					Summary:  "Failed to query resource monitor. Marking the resource as removed.",
					Detail:   fmt.Sprintf("Resource monitor id: %s, Err: %s", id.FullyQualifiedName(), err),
				},
			}
		}
		return diag.FromErr(err)
	}

	// the attachment exists only when the monitor is set at the account level
	if resourceMonitor.Level == nil || *resourceMonitor.Level != sdk.ResourceMonitorLevelAccount {
		d.SetId("")
		return diag.Diagnostics{
			diag.Diagnostic{
				Severity: diag.Warning,
				Summary:  "Resource monitor is no longer set at the account level. Marking the resource as removed.",
				Detail:   fmt.Sprintf("Resource monitor id: %s", id.FullyQualifiedName()),
			},
		}
	}

	if err := d.Set("resource_monitor", id.Name()); err != nil {
		return diag.FromErr(err)
	}

	return nil
}

// DeleteAccountResourceMonitorAttachment implements schema.DeleteFunc.
func DeleteAccountResourceMonitorAttachment(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	client := meta.(*provider.Context).Client

	if err := client.Accounts.Alter(ctx, sdk.NewAlterAccountRequest().
		WithUnset(*sdk.NewAccountUnsetRequest().WithResourceMonitor(true))); err != nil {
		return diag.FromErr(err)
	}

	return nil
}
