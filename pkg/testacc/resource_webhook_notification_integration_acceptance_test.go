//go:build non_account_level_tests

package testacc

import (
	"fmt"
	"testing"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/provider/resources"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/tfversion"
)

func TestAcc_WebhookNotificationIntegration(t *testing.T) {
	id := testClient().Ids.RandomAccountObjectIdentifier()
	const webhookUrl = "https://hooks.slack.com/services/SNOWFLAKE_WEBHOOK_SECRET"
	const webhookOtherUrl = "https://hooks.slack.com/services/other/SNOWFLAKE_WEBHOOK_SECRET"
	const webhookBodyTemplate = `{\"text\": \"SNOWFLAKE_WEBHOOK_MESSAGE\"}`

	resourceName := "snowflake_webhook_notification_integration.test"
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		CheckDestroy: CheckDestroy(t, resources.WebhookNotificationIntegration),
		Steps: []resource.TestStep{
			// create with only the required fields
			{
				Config: webhookNotificationIntegrationConfig(id.Name(), webhookUrl),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "name", id.Name()),
					resource.TestCheckResourceAttr(resourceName, "fully_qualified_name", id.FullyQualifiedName()),
					resource.TestCheckResourceAttr(resourceName, "enabled", "true"),
					resource.TestCheckResourceAttr(resourceName, "webhook_url", webhookUrl),
					resource.TestCheckResourceAttr(resourceName, "webhook_body_template", ""),
					resource.TestCheckResourceAttr(resourceName, "webhook_headers.%", "0"),
					resource.TestCheckResourceAttr(resourceName, "comment", ""),
				),
			},
			// set all optional fields
			{
				Config: webhookNotificationIntegrationConfigComplete(id.Name(), webhookOtherUrl, webhookBodyTemplate),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "name", id.Name()),
					resource.TestCheckResourceAttr(resourceName, "enabled", "false"),
					resource.TestCheckResourceAttr(resourceName, "webhook_url", webhookOtherUrl),
					resource.TestCheckResourceAttr(resourceName, "webhook_body_template", `{"text": "SNOWFLAKE_WEBHOOK_MESSAGE"}`),
					resource.TestCheckResourceAttr(resourceName, "webhook_headers.%", "2"),
					resource.TestCheckResourceAttr(resourceName, "webhook_headers.Content-Type", "application/json"),
					resource.TestCheckResourceAttr(resourceName, "webhook_headers.Custom-Header", "custom-value"),
					resource.TestCheckResourceAttr(resourceName, "comment", "webhook notification integration"),
				),
			},
			// unset the optional fields again
			{
				Config: webhookNotificationIntegrationConfig(id.Name(), webhookUrl),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "name", id.Name()),
					resource.TestCheckResourceAttr(resourceName, "enabled", "true"),
					resource.TestCheckResourceAttr(resourceName, "webhook_url", webhookUrl),
					resource.TestCheckResourceAttr(resourceName, "webhook_body_template", ""),
					resource.TestCheckResourceAttr(resourceName, "webhook_headers.%", "0"),
					resource.TestCheckResourceAttr(resourceName, "comment", ""),
				),
			},
			// IMPORT
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func TestAcc_WebhookNotificationIntegration_WithSecret(t *testing.T) {
	id := testClient().Ids.RandomAccountObjectIdentifier()
	secretId := testClient().Ids.RandomSchemaObjectIdentifier()
	const webhookUrl = "https://hooks.slack.com/services/SNOWFLAKE_WEBHOOK_SECRET"

	resourceName := "snowflake_webhook_notification_integration.test"
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: TestAccProtoV6ProviderFactories,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.RequireAbove(tfversion.Version1_5_0),
		},
		CheckDestroy: CheckDestroy(t, resources.WebhookNotificationIntegration),
		Steps: []resource.TestStep{
			{
				Config: webhookNotificationIntegrationConfigWithSecret(id.Name(), webhookUrl, secretId.DatabaseName(), secretId.SchemaName(), secretId.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "name", id.Name()),
					resource.TestCheckResourceAttr(resourceName, "webhook_url", webhookUrl),
					resource.TestCheckResourceAttr(resourceName, "webhook_secret", secretId.FullyQualifiedName()),
				),
			},
			// IMPORT (webhook_secret cannot be read back)
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"webhook_secret"},
			},
		},
	})
}

func webhookNotificationIntegrationConfig(name string, webhookUrl string) string {
	return fmt.Sprintf(`
resource "snowflake_webhook_notification_integration" "test" {
	name        = "%s"
	enabled     = true
	webhook_url = "%s"
}
`, name, webhookUrl)
}

func webhookNotificationIntegrationConfigComplete(name string, webhookUrl string, webhookBodyTemplate string) string {
	return fmt.Sprintf(`
resource "snowflake_webhook_notification_integration" "test" {
	name                  = "%s"
	enabled               = false
	webhook_url           = "%s"
	webhook_body_template = "%s"
	webhook_headers = {
		"Content-Type"  = "application/json"
		"Custom-Header" = "custom-value"
	}
	comment = "webhook notification integration"
}
`, name, webhookUrl, webhookBodyTemplate)
}

func webhookNotificationIntegrationConfigWithSecret(name string, webhookUrl string, secretDatabase string, secretSchema string, secretName string) string {
	return fmt.Sprintf(`
resource "snowflake_secret_with_generic_string" "test" {
	database      = "%[3]s"
	schema        = "%[4]s"
	name          = "%[5]s"
	secret_string = "test_secret_string"
}

resource "snowflake_webhook_notification_integration" "test" {
	name           = "%[1]s"
	enabled        = true
	webhook_url    = "%[2]s"
	webhook_secret = snowflake_secret_with_generic_string.test.fully_qualified_name
}
`, name, webhookUrl, secretDatabase, secretSchema, secretName)
}
