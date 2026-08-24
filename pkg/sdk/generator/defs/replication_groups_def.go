package defs

import (
	g "github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk/generator/gen"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk/generator/gen/sdkcommons"
)

var ReplicationGroupSecondaryStateEnumDef = g.NewEnum(
	"ReplicationGroupSecondaryState", "ReplicationGroupSecondaryStates",
	"SUSPENDED", "STARTED", "NULL",
)

var replicationGroupsDef = g.NewInterface(
	"ReplicationGroups",
	"ReplicationGroup",
	g.KindOfT[sdkcommons.AccountObjectIdentifier](),
).CreateOperation(
	"https://docs.snowflake.com/en/sql-reference/sql/create-replication-group",
	g.NewQueryStruct("CreateReplicationGroup").
		Create().
		SQL("REPLICATION GROUP").
		IfNotExists().
		Name().
		ListAssignment("OBJECT_TYPES", "PluralObjectType", g.ParameterOptions().Required()).
		ListAssignment("ALLOWED_DATABASES", "AccountObjectIdentifier", g.ParameterOptions()).
		ListAssignment("ALLOWED_SHARES", "AccountObjectIdentifier", g.ParameterOptions()).
		ListAssignment("ALLOWED_INTEGRATION_TYPES", "IntegrationType", g.ParameterOptions()).
		ListAssignment("ALLOWED_ACCOUNTS", "AccountIdentifier", g.ParameterOptions().Required()).
		OptionalSQL("IGNORE EDITION CHECK").
		OptionalTextAssignment("REPLICATION_SCHEDULE", g.ParameterOptions().SingleQuotes()).
		WithValidation(g.ValidIdentifier, "name"),
).CustomOperation(
	"CreateSecondary",
	"https://docs.snowflake.com/en/sql-reference/sql/create-replication-group",
	g.NewQueryStruct("CreateSecondaryReplicationGroup").
		Create().
		SQL("REPLICATION GROUP").
		IfNotExists().
		Name().
		Identifier("PrimaryReplicationGroup", g.KindOfT[sdkcommons.ExternalObjectIdentifier](),
			g.IdentifierOptions().SQL("AS REPLICA OF").Required()).
		WithValidation(g.ValidIdentifier, "name").
		WithValidation(g.ValidIdentifier, "PrimaryReplicationGroup"),
).CustomOperation(
	"AlterSource",
	"https://docs.snowflake.com/en/sql-reference/sql/alter-replication-group",
	g.NewQueryStruct("AlterSourceReplicationGroup").
		Alter().
		SQL("REPLICATION GROUP").
		IfExists().
		Name().
		RenameTo().
		OptionalQueryStructField("Set",
			g.NewQueryStruct("ReplicationGroupSet").
				ListAssignment("OBJECT_TYPES", "PluralObjectType", g.ParameterOptions()).
				ListAssignment("ALLOWED_INTEGRATION_TYPES", "IntegrationType", g.ParameterOptions()).
				OptionalTextAssignment("REPLICATION_SCHEDULE", g.ParameterOptions().SingleQuotes()).
				WithAdditionalValidations(),
			g.KeywordOptions().SQL("SET")).
		OptionalQueryStructField("Unset",
			g.NewQueryStruct("ReplicationGroupUnset").
				OptionalSQL("REPLICATION_SCHEDULE").
				WithValidation(g.AtLeastOneValueSet, "ReplicationSchedule"),
			g.KeywordOptions().SQL("UNSET")).
		OptionalQueryStructField("Add",
			g.NewQueryStruct("ReplicationGroupAdd").
				ListAssignmentWithFieldName("TO ALLOWED_DATABASES", "AccountObjectIdentifier", g.ParameterOptions().Reverse(), "AllowedDatabases").
				ListAssignmentWithFieldName("TO ALLOWED_SHARES", "AccountObjectIdentifier", g.ParameterOptions().Reverse(), "AllowedShares").
				ListAssignmentWithFieldName("TO ALLOWED_ACCOUNTS", "AccountIdentifier", g.ParameterOptions().Reverse(), "AllowedAccounts").
				OptionalSQL("IGNORE EDITION CHECK"),
			g.KeywordOptions().SQL("ADD")).
		OptionalQueryStructField("Move",
			g.NewQueryStruct("ReplicationGroupMove").
				ListAssignment("DATABASES", "AccountObjectIdentifier", g.ParameterOptions().NoEquals()).
				ListAssignment("SHARES", "AccountObjectIdentifier", g.ParameterOptions().NoEquals()).
				Identifier("To", g.KindOfT[sdkcommons.AccountObjectIdentifier](),
					g.IdentifierOptions().SQL("TO REPLICATION GROUP").Required()),
			g.KeywordOptions().SQL("MOVE")).
		OptionalQueryStructField("Remove",
			g.NewQueryStruct("ReplicationGroupRemove").
				ListAssignmentWithFieldName("FROM ALLOWED_DATABASES", "AccountObjectIdentifier", g.ParameterOptions().Reverse(), "AllowedDatabases").
				ListAssignmentWithFieldName("FROM ALLOWED_SHARES", "AccountObjectIdentifier", g.ParameterOptions().Reverse(), "AllowedShares").
				ListAssignmentWithFieldName("FROM ALLOWED_ACCOUNTS", "AccountIdentifier", g.ParameterOptions().Reverse(), "AllowedAccounts"),
			g.KeywordOptions().SQL("REMOVE")).
		WithValidation(g.ValidIdentifier, "name").
		WithValidation(g.ExactlyOneValueSet, "RenameTo", "Set", "Unset", "Add", "Move", "Remove"),
).CustomOperation(
	"AlterTarget",
	"https://docs.snowflake.com/en/sql-reference/sql/alter-replication-group",
	g.NewQueryStruct("AlterTargetReplicationGroup").
		Alter().
		SQL("REPLICATION GROUP").
		IfExists().
		Name().
		OptionalSQL("REFRESH").
		OptionalSQL("SUSPEND").
		OptionalSQL("RESUME").
		WithValidation(g.ValidIdentifier, "name").
		WithValidation(g.ExactlyOneValueSet, "Refresh", "Suspend", "Resume"),
).DropOperation(
	"https://docs.snowflake.com/en/sql-reference/sql/drop-replication-group",
	g.NewQueryStruct("DropReplicationGroup").
		Drop().
		SQL("REPLICATION GROUP").
		IfExists().
		Name().
		WithValidation(g.ValidIdentifier, "name"),
).ShowOperationWithPairedStructs(
	"https://docs.snowflake.com/en/sql-reference/sql/show-replication-groups",
	g.StructPair("replicationGroupDBRow", "ReplicationGroup").
		Text("region_group").
		Text("snowflake_region").
		Time("created_on").
		Text("account_name").
		Text("name").
		Text("type").
		OptionalText("comment", g.WithRequiredInPlain()).
		Field("is_primary", "bool", "bool").
		// ExternalObjectIdentifier: NewExternalObjectIdentifierFromFullyQualifiedName has no error return
		Field("primary", "string", "ExternalObjectIdentifier", g.WithManualConvert()).
		// CSV with special-case "ACCOUNT PARAMETERS" rewrite
		Field("object_types", "string", "[]PluralObjectType", g.WithManualConvert()).
		// CSV with underscore→space replacement
		Field("allowed_integration_types", "string", "[]IntegrationType", g.WithManualConvert()).
		// CSV of "org.account" pairs
		Field("allowed_accounts", "string", "[]AccountIdentifier", g.WithManualConvert()).
		Text("organization_name").
		Text("account_locator").
		OptionalText("replication_schedule", g.WithRequiredInPlain()).
		// sql.NullString → ReplicationGroupSecondaryState with non-zero default
		Field("secondary_state", "sql.NullString", "ReplicationGroupSecondaryState", g.WithManualConvert()).
		OptionalText("next_scheduled_refresh", g.WithRequiredInPlain()).
		OptionalText("owner", g.WithRequiredInPlain()),
	g.NewQueryStruct("ShowReplicationGroups").
		Show().
		SQL("REPLICATION GROUPS").
		WithField(g.NewField("InAccount", "AccountIdentifier", g.Tags().Identifier().SQL("IN ACCOUNT"), nil)),
	g.ShowByIDNoFiltering,
).CustomShowOperationWithPairedStructs(
	"ShowReplicationGroupDatabases",
	g.ShowMappingKindSlice,
	"https://docs.snowflake.com/en/sql-reference/sql/show-databases-in-replication-group",
	g.StructPair("replicationGroupDatabaseDBRow", "ReplicationGroupDatabase").
		Text("name"),
	g.NewQueryStruct("ShowReplicationGroupDatabases").
		Show().
		SQL("DATABASES").
		Identifier("In", g.KindOfT[sdkcommons.AccountObjectIdentifier](),
			g.IdentifierOptions().SQL("IN REPLICATION GROUP").Required()),
).CustomShowOperationWithPairedStructs(
	"ShowReplicationGroupShares",
	g.ShowMappingKindSlice,
	"https://docs.snowflake.com/en/sql-reference/sql/show-shares-in-replication-group",
	g.StructPair("replicationGroupShareDBRow", "ReplicationGroupShare").
		Text("name").
		Text("owner_account"),
	g.NewQueryStruct("ShowReplicationGroupShares").
		Show().
		SQL("SHARES").
		Identifier("In", g.KindOfT[sdkcommons.AccountObjectIdentifier](),
			g.IdentifierOptions().SQL("IN REPLICATION GROUP").Required()),
).
	WithShowByIDFindPredicateKind(g.ShowByIDFindPredicateNameAndLocator).
	WithCustomInterfaceMethod(
		"ShowDatabases",
		"ShowDatabases returns the list of databases in the replication group as identifiers.",
		[]*g.MethodParameter{
			g.NewMethodParameter("id", "AccountObjectIdentifier"),
		},
		"[]AccountObjectIdentifier", "error",
	).
	WithCustomInterfaceMethod(
		"ShowShares",
		"ShowShares returns the list of shares in the replication group as identifiers.",
		[]*g.MethodParameter{
			g.NewMethodParameter("id", "AccountObjectIdentifier"),
		},
		"[]AccountObjectIdentifier", "error",
	).
	WithEnums(
		ReplicationGroupSecondaryStateEnumDef,
	)
