resource "snowflake_resource_monitor" "monitor" {
  name         = "ACCOUNT_LEVEL_MONITOR"
  credit_quota = 100
}

resource "snowflake_account_resource_monitor_attachment" "attachment" {
  resource_monitor = snowflake_resource_monitor.monitor.name
}
