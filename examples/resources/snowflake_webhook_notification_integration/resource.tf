resource "snowflake_secret_with_generic_string" "webhook_secret" {
  database      = "SECRETS_DB"
  schema        = "SECRETS"
  name          = "SLACK_WEBHOOK_TOKEN"
  secret_string = var.slack_webhook_token
}

resource "snowflake_webhook_notification_integration" "slack" {
  name           = "SLACK_WEBHOOK_INTEGRATION"
  enabled        = true
  webhook_url    = "https://hooks.slack.com/services/SNOWFLAKE_WEBHOOK_SECRET"
  webhook_secret = snowflake_secret_with_generic_string.webhook_secret.fully_qualified_name

  webhook_body_template = "{\"text\": \"SNOWFLAKE_WEBHOOK_MESSAGE\"}"
  webhook_headers = {
    "Content-Type" = "application/json"
  }
}
