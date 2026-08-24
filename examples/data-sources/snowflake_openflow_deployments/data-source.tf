# all Openflow deployments
data "snowflake_openflow_deployments" "all" {
}

# filtered by name, without DESCRIBE output
data "snowflake_openflow_deployments" "filtered" {
  with_describe = false
  like          = "deployment-name"
}
