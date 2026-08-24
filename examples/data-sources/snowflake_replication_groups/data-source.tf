data "snowflake_replication_groups" "current" {
}

# in another account
data "snowflake_replication_groups" "in_account" {
  in_account = "<account_locator>"
}
