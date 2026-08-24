# all Openflow runtimes
data "snowflake_openflow_runtimes" "all" {
}

# runtimes in the given schema
data "snowflake_openflow_runtimes" "in_schema" {
  in {
    schema = "\"database_name\".\"schema_name\""
  }
}
