variable "database_role_name" {
  type = string
}

variable "user_name" {
  type = string
}

variable "database" {
  type = string
}

resource "snowflake_database_role" "test" {
  database = var.database
  name     = var.database_role_name
}

resource "snowflake_user" "test" {
  name = var.user_name
}

resource "snowflake_grant_database_role" "test" {
  database_role_name = "\"${var.database}\".\"${snowflake_database_role.test.name}\""
  user_name          = snowflake_user.test.name
}
