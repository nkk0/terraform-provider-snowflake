package resources

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strings"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/provider/previewfeatures"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/provider/resources"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/provider"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/schemas"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/helpers"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

var webhookNotificationIntegrationSchema = map[string]*schema.Schema{
	"name": {
		Type:             schema.TypeString,
		Required:         true,
		ForceNew:         true,
		Description:      blocklistedCharactersFieldDescription("Specifies the identifier for the webhook notification integration; must be unique in your account."),
		DiffSuppressFunc: suppressIdentifierQuoting,
	},
	"enabled": {
		Type:        schema.TypeBool,
		Required:    true,
		Description: "Specifies whether the notification integration is enabled.",
	},
	"webhook_url": {
		Type:        schema.TypeString,
		Required:    true,
		Description: "URL of the webhook endpoint to send notifications to. The URL can contain the SNOWFLAKE_WEBHOOK_SECRET placeholder, which is replaced with the value of the secret specified in webhook_secret.",
	},
	"webhook_secret": {
		Type:             schema.TypeString,
		Optional:         true,
		ValidateDiagFunc: IsValidIdentifier[sdk.SchemaObjectIdentifier](),
		DiffSuppressFunc: suppressIdentifierQuoting,
		Description:      relatedResourceDescription(externalChangesNotDetectedFieldDescription("Fully qualified name of the secret providing the value for the SNOWFLAKE_WEBHOOK_SECRET placeholder."), resources.SecretWithGenericString),
	},
	"webhook_body_template": {
		Type:        schema.TypeString,
		Optional:    true,
		Description: "Template of the message body sent to the webhook. It can contain the SNOWFLAKE_WEBHOOK_SECRET and SNOWFLAKE_WEBHOOK_MESSAGE placeholders.",
	},
	"webhook_headers": {
		Type:        schema.TypeMap,
		Optional:    true,
		Elem:        &schema.Schema{Type: schema.TypeString},
		Description: "Map of HTTP headers sent with the webhook request. Header values can contain the SNOWFLAKE_WEBHOOK_SECRET placeholder.",
	},
	"comment": {
		Type:        schema.TypeString,
		Optional:    true,
		Description: "A comment for the webhook notification integration.",
	},
	FullyQualifiedNameAttributeName: schemas.FullyQualifiedNameSchema,
}

func WebhookNotificationIntegration() *schema.Resource {
	deleteFunc := ResourceDeleteContextFunc(
		helpers.DecodeSnowflakeIDErrLegacy[sdk.AccountObjectIdentifier],
		func(client *sdk.Client) DropSafelyFunc[sdk.AccountObjectIdentifier] {
			return client.NotificationIntegrations.DropSafely
		},
	)

	return &schema.Resource{
		CreateContext: PreviewFeatureCreateContextWrapper(string(previewfeatures.WebhookNotificationIntegrationResource), TrackingCreateWrapper(resources.WebhookNotificationIntegration, CreateWebhookNotificationIntegration)),
		ReadContext:   PreviewFeatureReadContextWrapper(string(previewfeatures.WebhookNotificationIntegrationResource), TrackingReadWrapper(resources.WebhookNotificationIntegration, ReadWebhookNotificationIntegration)),
		UpdateContext: PreviewFeatureUpdateContextWrapper(string(previewfeatures.WebhookNotificationIntegrationResource), TrackingUpdateWrapper(resources.WebhookNotificationIntegration, UpdateWebhookNotificationIntegration)),
		DeleteContext: PreviewFeatureDeleteContextWrapper(string(previewfeatures.WebhookNotificationIntegrationResource), TrackingDeleteWrapper(resources.WebhookNotificationIntegration, deleteFunc)),
		Description:   "Resource used to manage webhook notification integrations. For more information, check [webhook notifications documentation](https://docs.snowflake.com/en/user-guide/notifications/webhook-notifications).",

		Schema: webhookNotificationIntegrationSchema,
		Importer: &schema.ResourceImporter{
			StateContext: schema.ImportStatePassthroughContext,
		},
		Timeouts: defaultTimeouts,
	}
}

func toWebhookHeaders(headers map[string]any) []sdk.WebhookHeaderRequest {
	webhookHeaders := make([]sdk.WebhookHeaderRequest, 0, len(headers))
	for header, value := range headers {
		webhookHeaders = append(webhookHeaders, *sdk.NewWebhookHeaderRequest(header, value.(string)))
	}
	return webhookHeaders
}

// CreateWebhookNotificationIntegration implements schema.CreateFunc.
func CreateWebhookNotificationIntegration(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	client := meta.(*provider.Context).Client

	name := d.Get("name").(string)
	id := sdk.NewAccountObjectIdentifier(name)
	enabled := d.Get("enabled").(bool)

	createRequest := sdk.NewCreateNotificationIntegrationRequest(id, enabled)

	if v, ok := d.GetOk("comment"); ok {
		createRequest.WithComment(v.(string))
	}

	webhookParamsRequest := sdk.NewWebhookParamsRequest(d.Get("webhook_url").(string))
	if v, ok := d.GetOk("webhook_secret"); ok {
		secretId, err := sdk.ParseSchemaObjectIdentifier(v.(string))
		if err != nil {
			return diag.FromErr(err)
		}
		webhookParamsRequest.WithWebhookSecret(secretId)
	}
	if v, ok := d.GetOk("webhook_body_template"); ok {
		webhookParamsRequest.WithWebhookBodyTemplate(v.(string))
	}
	if v, ok := d.GetOk("webhook_headers"); ok {
		webhookParamsRequest.WithWebhookHeaders(toWebhookHeaders(v.(map[string]any)))
	}
	createRequest.WithWebhookParams(*webhookParamsRequest)

	err := client.NotificationIntegrations.Create(ctx, createRequest)
	if err != nil {
		return diag.FromErr(fmt.Errorf("error creating notification integration: %w", err))
	}

	d.SetId(helpers.EncodeSnowflakeID(id))

	return ReadWebhookNotificationIntegration(ctx, d, meta)
}

// ReadWebhookNotificationIntegration implements schema.ReadFunc.
func ReadWebhookNotificationIntegration(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	client := meta.(*provider.Context).Client
	id := helpers.DecodeSnowflakeIDLegacy(d.Id()).(sdk.AccountObjectIdentifier)

	integration, err := client.NotificationIntegrations.ShowByIDSafely(ctx, id)
	if err != nil {
		if errors.Is(err, sdk.ErrObjectNotFound) {
			d.SetId("")
			return diag.Diagnostics{
				diag.Diagnostic{
					Severity: diag.Warning,
					Summary:  "Failed to query webhook notification integration. Marking the resource as removed.",
					Detail:   fmt.Sprintf("Webhook notification integration id: %s, Err: %s", id.FullyQualifiedName(), err),
				},
			}
		}
		return diag.FromErr(err)
	}

	if integration.NotificationType != "WEBHOOK" {
		return diag.FromErr(fmt.Errorf("expected notification integration type WEBHOOK, got: %s", integration.NotificationType))
	}

	if err := d.Set(FullyQualifiedNameAttributeName, id.FullyQualifiedName()); err != nil {
		return diag.FromErr(err)
	}

	if err := d.Set("name", integration.Name); err != nil {
		return diag.FromErr(err)
	}

	if err := d.Set("enabled", integration.Enabled); err != nil {
		return diag.FromErr(err)
	}

	if err := d.Set("comment", integration.Comment); err != nil {
		return diag.FromErr(err)
	}

	// Some properties come from the DESCRIBE INTEGRATION call
	integrationProperties, err := client.NotificationIntegrations.Describe(ctx, id)
	if err != nil {
		return diag.FromErr(fmt.Errorf("could not describe notification integration: %w", err))
	}
	webhookUrl := ""
	webhookBodyTemplate := ""
	webhookHeaders := make(map[string]any)
	for _, property := range integrationProperties {
		name := property.Name
		value := property.Value

		switch name {
		case "WEBHOOK_URL":
			webhookUrl = value
		case "WEBHOOK_BODY_TEMPLATE":
			webhookBodyTemplate = value
		case "WEBHOOK_HEADERS":
			if value != "" {
				for _, entry := range strings.Split(value, ",") {
					header, headerValue, found := strings.Cut(entry, "=")
					if !found {
						log.Printf("[WARN] unexpected webhook header format %v returned from Snowflake", entry)
						continue
					}
					webhookHeaders[header] = headerValue
				}
			}
		case "WEBHOOK_SECRET", "ENABLED", "COMMENT":
			// WEBHOOK_SECRET external changes are not detected (the config value is kept);
			// ENABLED and COMMENT are read from SHOW.
		default:
			log.Printf("[WARN] unexpected notification integration property %v returned from Snowflake", name)
		}
	}
	if err := errors.Join(
		d.Set("webhook_url", webhookUrl),
		d.Set("webhook_body_template", webhookBodyTemplate),
		d.Set("webhook_headers", webhookHeaders),
	); err != nil {
		return diag.FromErr(err)
	}

	return nil
}

// UpdateWebhookNotificationIntegration implements schema.UpdateFunc.
func UpdateWebhookNotificationIntegration(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	client := meta.(*provider.Context).Client
	id := helpers.DecodeSnowflakeIDLegacy(d.Id()).(sdk.AccountObjectIdentifier)

	var runSetStatement bool
	var runUnsetStatement bool
	setRequest := sdk.NewNotificationIntegrationSetRequest()
	setWebhookParamsRequest := sdk.NewSetWebhookParamsRequest()
	unsetRequest := sdk.NewNotificationIntegrationUnsetWebhookParamsRequest()

	if d.HasChange("comment") {
		v := d.Get("comment").(string)
		if v == "" {
			runUnsetStatement = true
			unsetRequest.WithComment(true)
		} else {
			runSetStatement = true
			setRequest.WithComment(v)
		}
	}

	if d.HasChange("enabled") {
		runSetStatement = true
		setRequest.WithEnabled(d.Get("enabled").(bool))
	}

	var runSetWebhookParams bool
	if d.HasChange("webhook_url") {
		runSetWebhookParams = true
		setWebhookParamsRequest.WithWebhookUrl(d.Get("webhook_url").(string))
	}

	if d.HasChange("webhook_secret") {
		v := d.Get("webhook_secret").(string)
		if v == "" {
			runUnsetStatement = true
			unsetRequest.WithWebhookSecret(true)
		} else {
			secretId, err := sdk.ParseSchemaObjectIdentifier(v)
			if err != nil {
				return diag.FromErr(err)
			}
			runSetWebhookParams = true
			setWebhookParamsRequest.WithWebhookSecret(secretId)
		}
	}

	if d.HasChange("webhook_body_template") {
		v := d.Get("webhook_body_template").(string)
		if v == "" {
			runUnsetStatement = true
			unsetRequest.WithWebhookBodyTemplate(true)
		} else {
			runSetWebhookParams = true
			setWebhookParamsRequest.WithWebhookBodyTemplate(v)
		}
	}

	if d.HasChange("webhook_headers") {
		v := d.Get("webhook_headers").(map[string]any)
		if len(v) == 0 {
			runUnsetStatement = true
			unsetRequest.WithWebhookHeaders(true)
		} else {
			runSetWebhookParams = true
			setWebhookParamsRequest.WithWebhookHeaders(toWebhookHeaders(v))
		}
	}

	if runSetWebhookParams {
		runSetStatement = true
		setRequest.WithSetWebhookParams(*setWebhookParamsRequest)
	}

	if runSetStatement {
		err := client.NotificationIntegrations.Alter(ctx, sdk.NewAlterNotificationIntegrationRequest(id).WithSet(*setRequest))
		if err != nil {
			return diag.FromErr(fmt.Errorf("error updating notification integration: %w", err))
		}
	}

	if runUnsetStatement {
		err := client.NotificationIntegrations.Alter(ctx, sdk.NewAlterNotificationIntegrationRequest(id).WithUnsetWebhookParams(*unsetRequest))
		if err != nil {
			return diag.FromErr(fmt.Errorf("error updating notification integration: %w", err))
		}
	}

	return ReadWebhookNotificationIntegration(ctx, d, meta)
}
