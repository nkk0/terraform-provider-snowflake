package resources

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strconv"
	"strings"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/provider/previewfeatures"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/provider/resources"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/helpers"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/provider"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/provider/validators"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/schemas"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/sdk"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

var replicationGroupSchema = map[string]*schema.Schema{
	"name": {
		Type:        schema.TypeString,
		Required:    true,
		ForceNew:    true,
		Description: "Specifies the identifier for the replication group. The identifier must start with an alphabetic character and cannot contain spaces or special characters unless the identifier string is enclosed in double quotes (e.g. \"My object\"). Identifiers enclosed in double quotes are also case-sensitive.",
		DiffSuppressFunc: func(k, old, new string, d *schema.ResourceData) bool {
			return strings.EqualFold(old, new)
		},
	},
	"object_types": {
		Type: schema.TypeSet,
		Elem: &schema.Schema{
			Type:             schema.TypeString,
			ValidateDiagFunc: validators.NormalizeValidation(sdk.ToPluralObjectType),
		},
		Optional:      true,
		ConflictsWith: []string{"from_replica"},
		Description:   "Type(s) of objects for which you are enabling replication from the source account to the target account. The following object types are supported: \"ACCOUNT PARAMETERS\", \"DATABASES\", \"INTEGRATIONS\", \"NETWORK POLICIES\", \"RESOURCE MONITORS\", \"ROLES\", \"SHARES\", \"USERS\", \"WAREHOUSES\"",
	},
	"allowed_databases": {
		Type:          schema.TypeSet,
		Elem:          &schema.Schema{Type: schema.TypeString},
		Optional:      true,
		ConflictsWith: []string{"from_replica"},
		Description:   "Specifies the database or list of databases for which you are enabling replication from the source account to the target account. The OBJECT_TYPES list must include DATABASES to set this parameter.",
	},
	"allowed_shares": {
		Type:          schema.TypeSet,
		Elem:          &schema.Schema{Type: schema.TypeString},
		Optional:      true,
		ConflictsWith: []string{"from_replica"},
		Description:   "Specifies the share or list of shares for which you are enabling replication from the source account to the target account. The OBJECT_TYPES list must include SHARES to set this parameter.",
	},
	"allowed_integration_types": {
		Type:          schema.TypeSet,
		Elem:          &schema.Schema{Type: schema.TypeString},
		Optional:      true,
		ConflictsWith: []string{"from_replica"},
		Description:   "Type(s) of integrations for which you are enabling replication from the source account to the target account. This property requires that the OBJECT_TYPES list include INTEGRATIONS to set this parameter. The following integration types are supported: \"SECURITY INTEGRATIONS\", \"API INTEGRATIONS\", \"STORAGE INTEGRATIONS\", \"EXTERNAL ACCESS INTEGRATIONS\", \"NOTIFICATION INTEGRATIONS\"",
	},
	"allowed_accounts": {
		Type:          schema.TypeSet,
		Elem:          &schema.Schema{Type: schema.TypeString},
		Optional:      true,
		ConflictsWith: []string{"from_replica"},
		Description:   "Specifies the target account or list of target accounts to which replication of specified objects from the source account is enabled. Expected in the form `<org_name>.<target_account_name>`. This value is case-sensitive.",
	},
	"ignore_edition_check": {
		Type:          schema.TypeBool,
		Optional:      true,
		Default:       false,
		ConflictsWith: []string{"from_replica"},
		Description:   "Allows replicating objects to accounts on lower editions.",
	},
	"from_replica": {
		Type:          schema.TypeList,
		Optional:      true,
		ForceNew:      true,
		MaxItems:      1,
		ConflictsWith: []string{"object_types", "allowed_accounts", "allowed_databases", "allowed_shares", "allowed_integration_types", "ignore_edition_check", "replication_schedule"},
		Description:   "Specifies the name of the primary replication group to use as the source for the secondary replication group.",
		Elem: &schema.Resource{
			Schema: map[string]*schema.Schema{
				"organization_name": {
					Type:        schema.TypeString,
					Required:    true,
					Description: "Name of your Snowflake organization.",
				},
				"source_account_name": {
					Type:        schema.TypeString,
					Required:    true,
					Description: "Source account from which you are enabling replication of the specified objects.",
				},
				"name": {
					Type:        schema.TypeString,
					Required:    true,
					Description: "Identifier for the primary replication group in the source account.",
				},
			},
		},
	},
	"replication_schedule": {
		Type:          schema.TypeList,
		Optional:      true,
		MaxItems:      1,
		Description:   "Specifies the schedule for refreshing secondary replication groups.",
		ConflictsWith: []string{"from_replica"},
		Elem: &schema.Resource{
			Schema: map[string]*schema.Schema{
				"cron": {
					Type:          schema.TypeList,
					Optional:      true,
					MaxItems:      1,
					ConflictsWith: []string{"replication_schedule.interval"},
					Description:   "Specifies the cron expression for the replication schedule. The cron expression must be in the following format: \"minute hour day-of-month month day-of-week\". The following values are supported: minute: 0-59 hour: 0-23 day-of-month: 1-31 month: 1-12 day-of-week: 0-6 (0 is Sunday)",
					Elem: &schema.Resource{
						Schema: map[string]*schema.Schema{
							"expression": {
								Type:        schema.TypeString,
								Required:    true,
								Description: "Specifies the cron expression for the replication schedule. The cron expression must be in the following format: \"minute hour day-of-month month day-of-week\". The following values are supported: minute: 0-59 hour: 0-23 day-of-month: 1-31 month: 1-12 day-of-week: 0-6 (0 is Sunday)",
							},
							"time_zone": {
								Type:        schema.TypeString,
								Required:    true,
								Description: "Specifies the time zone for secondary group refresh.",
							},
						},
					},
				},
				"interval": {
					Type:          schema.TypeInt,
					Optional:      true,
					ConflictsWith: []string{"replication_schedule.cron"},
					Description:   "Specifies the interval in minutes for the replication schedule. The interval must be greater than 0 and less than 1440 (24 hours).",
				},
			},
		},
	},
	FullyQualifiedNameAttributeName: schemas.FullyQualifiedNameSchema,
}

func ReplicationGroup() *schema.Resource {
	deleteFunc := ResourceDeleteContextFunc(
		helpers.DecodeSnowflakeIDErrLegacy[sdk.AccountObjectIdentifier],
		func(client *sdk.Client) DropSafelyFunc[sdk.AccountObjectIdentifier] {
			return client.ReplicationGroups.DropSafely
		},
	)

	return &schema.Resource{
		CreateContext: PreviewFeatureCreateContextWrapper(string(previewfeatures.ReplicationGroupResource), TrackingCreateWrapper(resources.ReplicationGroup, CreateReplicationGroup)),
		ReadContext:   PreviewFeatureReadContextWrapper(string(previewfeatures.ReplicationGroupResource), TrackingReadWrapper(resources.ReplicationGroup, ReadReplicationGroup)),
		UpdateContext: PreviewFeatureUpdateContextWrapper(string(previewfeatures.ReplicationGroupResource), TrackingUpdateWrapper(resources.ReplicationGroup, UpdateReplicationGroup)),
		DeleteContext: PreviewFeatureDeleteContextWrapper(string(previewfeatures.ReplicationGroupResource), TrackingDeleteWrapper(resources.ReplicationGroup, deleteFunc)),

		Description: "Resource used to manage replication groups. For more information, check [replication group documentation](https://docs.snowflake.com/en/sql-reference/sql/create-replication-group). Unlike failover groups, replication groups are available on all Snowflake editions.",

		Schema: replicationGroupSchema,
		Importer: &schema.ResourceImporter{
			StateContext: schema.ImportStatePassthroughContext,
		},
		Timeouts: defaultTimeouts,
	}
}

// CreateReplicationGroup implements schema.CreateFunc.
func CreateReplicationGroup(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	client := meta.(*provider.Context).Client
	name := d.Get("name").(string)
	id := sdk.NewAccountObjectIdentifier(name)

	if v, ok := d.GetOk("from_replica"); ok {
		fromReplica := v.([]any)[0].(map[string]any)
		organizationName := fromReplica["organization_name"].(string)
		sourceAccountName := fromReplica["source_account_name"].(string)
		sourceReplicationGroupName := fromReplica["name"].(string)

		primaryReplicationGroupID := sdk.NewExternalObjectIdentifier(sdk.NewAccountIdentifier(organizationName, sourceAccountName), sdk.NewAccountObjectIdentifier(sourceReplicationGroupName))
		err := client.ReplicationGroups.CreateSecondary(ctx, sdk.NewCreateSecondaryReplicationGroupRequest(id, primaryReplicationGroupID))
		if err != nil {
			return diag.FromErr(err)
		}
		d.SetId(name)
		return ReadReplicationGroup(ctx, d, meta)
	}

	if _, ok := d.GetOk("object_types"); !ok {
		return diag.FromErr(errors.New("object_types field is required when from_replica is not set"))
	}
	objectTypesList := expandStringList(d.Get("object_types").(*schema.Set).List())
	objectTypes := make([]sdk.PluralObjectType, len(objectTypesList))
	for i, v := range objectTypesList {
		objectType, err := sdk.ToPluralObjectType(v)
		if err != nil {
			return diag.FromErr(err)
		}
		objectTypes[i] = objectType
	}

	if _, ok := d.GetOk("allowed_accounts"); !ok {
		return diag.FromErr(errors.New("allowed_accounts field is required when from_replica is not set"))
	}
	aaList := expandStringList(d.Get("allowed_accounts").(*schema.Set).List())
	allowedAccounts := make([]sdk.AccountIdentifier, len(aaList))
	for i, v := range aaList {
		parts := strings.Split(v, ".")
		if len(parts) != 2 {
			return diag.FromErr(fmt.Errorf("allowed_account %s cannot be an account locator and must be of the format <org_name>.<target_account_name>", v))
		}
		allowedAccounts[i] = sdk.NewAccountIdentifier(parts[0], parts[1])
	}

	req := sdk.NewCreateReplicationGroupRequest(id, objectTypes, allowedAccounts)

	if v, ok := d.GetOk("allowed_databases"); ok {
		allowedDatabasesList := expandStringList(v.(*schema.Set).List())
		allowedDatabaseIdentifiers := make([]sdk.AccountObjectIdentifier, len(allowedDatabasesList))
		for i, v := range allowedDatabasesList {
			allowedDatabaseIdentifiers[i] = sdk.NewAccountObjectIdentifier(v)
		}
		req.WithAllowedDatabases(allowedDatabaseIdentifiers)
	}

	if v, ok := d.GetOk("allowed_shares"); ok {
		allowedSharesList := expandStringList(v.(*schema.Set).List())
		allowedShareIdentifiers := make([]sdk.AccountObjectIdentifier, len(allowedSharesList))
		for i, v := range allowedSharesList {
			allowedShareIdentifiers[i] = sdk.NewAccountObjectIdentifier(v)
		}
		req.WithAllowedShares(allowedShareIdentifiers)
	}

	if v, ok := d.GetOk("allowed_integration_types"); ok {
		allowedIntegrationTypesList := expandStringList(v.(*schema.Set).List())
		allowedIntegrationTypes := make([]sdk.IntegrationType, len(allowedIntegrationTypesList))
		for i, v := range allowedIntegrationTypesList {
			allowedIntegrationTypes[i] = sdk.IntegrationType(v)
		}
		req.WithAllowedIntegrationTypes(allowedIntegrationTypes)
	}

	if v, ok := d.GetOk("ignore_edition_check"); ok {
		req.WithIgnoreEditionCheck(v.(bool))
	}

	if v, ok := d.GetOk("replication_schedule"); ok {
		replicationSchedule := v.([]any)[0].(map[string]any)
		if v, ok := replicationSchedule["cron"]; ok {
			c := v.([]any)
			if len(c) > 0 {
				cron := c[0].(map[string]any)
				cronExpression := cron["expression"].(string)
				if v, ok := cron["time_zone"]; ok {
					timeZone := v.(string)
					cronExpression += " " + timeZone
				}
				req.WithReplicationSchedule("USING CRON " + cronExpression)
			}
		}
		if v, ok := replicationSchedule["interval"]; ok {
			interval := v.(int)
			if interval > 1 {
				req.WithReplicationSchedule(fmt.Sprintf("%d MINUTE", interval))
			}
		}
	}

	err := client.ReplicationGroups.Create(ctx, req)
	if err != nil {
		return diag.FromErr(err)
	}

	d.SetId(name)
	return ReadReplicationGroup(ctx, d, meta)
}

// ReadReplicationGroup implements schema.ReadFunc.
func ReadReplicationGroup(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	client := meta.(*provider.Context).Client
	id := helpers.DecodeSnowflakeIDLegacy(d.Id()).(sdk.AccountObjectIdentifier)
	replicationGroup, err := client.ReplicationGroups.ShowByIDSafely(ctx, id)
	if err != nil {
		if errors.Is(err, sdk.ErrObjectNotFound) {
			d.SetId("")
			return diag.Diagnostics{
				diag.Diagnostic{
					Severity: diag.Warning,
					Summary:  "Failed to query replication group. Marking the resource as removed.",
					Detail:   fmt.Sprintf("Replication group id: %s, Err: %s", id.FullyQualifiedName(), err),
				},
			}
		}
		return diag.FromErr(err)
	}

	if err := d.Set(FullyQualifiedNameAttributeName, id.FullyQualifiedName()); err != nil {
		return diag.FromErr(err)
	}

	if err := d.Set("name", replicationGroup.Name); err != nil {
		return diag.FromErr(err)
	}
	if _, ok := d.GetOk("from_replica"); ok {
		return nil
	}

	replicationSchedule := replicationGroup.ReplicationSchedule
	if replicationSchedule != "" {
		if strings.Contains(replicationSchedule, "MINUTE") {
			interval, err := strconv.Atoi(strings.TrimSuffix(replicationSchedule, " MINUTE"))
			if err != nil {
				return diag.FromErr(err)
			}
			err = d.Set("replication_schedule", []any{
				map[string]any{
					"interval": interval,
				},
			})
			if err != nil {
				return diag.FromErr(err)
			}
		} else {
			repScheduleParts := strings.Split(replicationSchedule, " ")
			timeZone := repScheduleParts[len(repScheduleParts)-1]
			expression := strings.TrimSuffix(strings.TrimPrefix(replicationSchedule, "USING CRON "), " "+timeZone)
			err = d.Set("replication_schedule", []any{
				map[string]any{
					"cron": []any{
						map[string]any{
							"expression": expression,
							"time_zone":  timeZone,
						},
					},
				},
			})
			if err != nil {
				return diag.FromErr(err)
			}
		}
	}

	objectTypes := make([]any, len(replicationGroup.ObjectTypes))
	for i, v := range replicationGroup.ObjectTypes {
		objectTypes[i] = string(v)
	}
	objectTypesSet := schema.NewSet(schema.HashString, objectTypes)
	if err := d.Set("object_types", objectTypesSet); err != nil {
		return diag.FromErr(err)
	}

	allowedIntegrationTypes := make([]any, len(replicationGroup.AllowedIntegrationTypes))
	for i, v := range replicationGroup.AllowedIntegrationTypes {
		allowedIntegrationTypes[i] = string(v)
	}
	allowedIntegrationsTypesSet := schema.NewSet(schema.HashString, allowedIntegrationTypes)
	if err := d.Set("allowed_integration_types", allowedIntegrationsTypesSet); err != nil {
		return diag.FromErr(err)
	}

	allowedAccounts := make([]any, len(replicationGroup.AllowedAccounts))
	for i, v := range replicationGroup.AllowedAccounts {
		allowedAccounts[i] = v.Name()
	}
	allowedAccountsSet := schema.NewSet(schema.HashString, allowedAccounts)
	if err := d.Set("allowed_accounts", allowedAccountsSet); err != nil {
		return diag.FromErr(err)
	}

	databases, err := client.ReplicationGroups.ShowDatabases(ctx, id)
	if err != nil {
		return diag.FromErr(err)
	}
	allowedDatabases := make([]any, len(databases))
	for i, database := range databases {
		allowedDatabases[i] = database.Name()
	}
	allowedDatabasesSet := schema.NewSet(schema.HashString, allowedDatabases)
	if len(allowedDatabases) > 0 {
		if err := d.Set("allowed_databases", allowedDatabasesSet); err != nil {
			return diag.FromErr(err)
		}
	} else {
		if err := d.Set("allowed_databases", nil); err != nil {
			return diag.FromErr(err)
		}
	}

	shares, err := client.ReplicationGroups.ShowShares(ctx, id)
	if err != nil {
		return diag.FromErr(err)
	}
	allowedShares := make([]any, len(shares))
	for i, share := range shares {
		allowedShares[i] = share.Name()
	}
	allowedSharesSet := schema.NewSet(schema.HashString, allowedShares)
	if len(allowedShares) > 0 {
		if err := d.Set("allowed_shares", allowedSharesSet); err != nil {
			return diag.FromErr(err)
		}
	} else {
		if err := d.Set("allowed_shares", nil); err != nil {
			return diag.FromErr(err)
		}
	}

	return nil
}

// UpdateReplicationGroup implements schema.UpdateFunc.
func UpdateReplicationGroup(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	client := meta.(*provider.Context).Client
	id := helpers.DecodeSnowflakeIDLegacy(d.Id()).(sdk.AccountObjectIdentifier)

	set := sdk.NewReplicationGroupSetRequest()

	if d.HasChange("object_types") {
		_, n := d.GetChange("object_types")
		newObjectTypes := expandStringList(n.(*schema.Set).List())
		objectTypes := make([]sdk.PluralObjectType, len(newObjectTypes))
		for i, v := range newObjectTypes {
			objectType, err := sdk.ToPluralObjectType(v)
			if err != nil {
				return diag.FromErr(err)
			}
			objectTypes[i] = objectType
		}
		set.WithObjectTypes(objectTypes)
		if slices.Contains(objectTypes, sdk.PluralObjectTypeIntegrations) {
			ait := expandStringList(d.Get("allowed_integration_types").(*schema.Set).List())
			allowedIntegrationTypes := make([]sdk.IntegrationType, len(ait))
			for i, v := range ait {
				allowedIntegrationTypes[i] = sdk.IntegrationType(v)
			}
			set.WithAllowedIntegrationTypes(allowedIntegrationTypes)
		}
	}

	if d.HasChange("allowed_integration_types") {
		_, n := d.GetChange("allowed_integration_types")
		newAllowedIntegrationTypes := expandStringList(n.(*schema.Set).List())
		allowedIntegrationTypes := make([]sdk.IntegrationType, len(newAllowedIntegrationTypes))
		for i, v := range newAllowedIntegrationTypes {
			allowedIntegrationTypes[i] = sdk.IntegrationType(v)
		}
		set.WithAllowedIntegrationTypes(allowedIntegrationTypes)
	}
	if !reflect.DeepEqual(set, sdk.NewReplicationGroupSetRequest()) {
		req := sdk.NewAlterSourceReplicationGroupRequest(id).WithSet(*set)
		if err := client.ReplicationGroups.AlterSource(ctx, req); err != nil {
			return diag.FromErr(err)
		}
	}

	if d.HasChange("replication_schedule") {
		replicationSchedules := d.Get("replication_schedule").([]any)
		if len(replicationSchedules) > 0 {
			replicationSchedule := replicationSchedules[0].(map[string]any)
			crons := replicationSchedule["cron"].([]any)
			var updatedReplicationSchedule string
			if len(crons) > 0 {
				cron := crons[0].(map[string]any)
				cronExpression := cron["expression"].(string)
				cronExpression = "USING CRON " + cronExpression
				if v, ok := cron["time_zone"]; ok {
					timeZone := v.(string)
					if timeZone != "" {
						cronExpression = cronExpression + " " + timeZone
					}
				}
				updatedReplicationSchedule = cronExpression
			} else {
				updatedReplicationSchedule = fmt.Sprintf("%d MINUTE", replicationSchedule["interval"].(int))
			}
			req := sdk.NewAlterSourceReplicationGroupRequest(id).WithSet(*sdk.NewReplicationGroupSetRequest().WithReplicationSchedule(updatedReplicationSchedule))
			if err := client.ReplicationGroups.AlterSource(ctx, req); err != nil {
				return diag.FromErr(err)
			}
		} else {
			req := sdk.NewAlterSourceReplicationGroupRequest(id).WithUnset(*sdk.NewReplicationGroupUnsetRequest().WithReplicationSchedule(true))
			if err := client.ReplicationGroups.AlterSource(ctx, req); err != nil {
				return diag.FromErr(err)
			}
		}
	}

	if d.HasChange("allowed_databases") {
		o, n := d.GetChange("allowed_databases")
		oad := expandStringList(o.(*schema.Set).List())
		oldAllowedDatabases := make([]sdk.AccountObjectIdentifier, len(oad))
		for i, v := range oad {
			oldAllowedDatabases[i] = sdk.NewAccountObjectIdentifier(v)
		}
		nad := expandStringList(n.(*schema.Set).List())
		newAllowedDatabases := make([]sdk.AccountObjectIdentifier, len(nad))
		for i, v := range nad {
			newAllowedDatabases[i] = sdk.NewAccountObjectIdentifier(v)
		}

		var removedDatabases []sdk.AccountObjectIdentifier
		for _, v := range oldAllowedDatabases {
			if !slices.Contains(newAllowedDatabases, v) {
				removedDatabases = append(removedDatabases, v)
			}
		}
		if len(removedDatabases) > 0 {
			req := sdk.NewAlterSourceReplicationGroupRequest(id).WithRemove(*sdk.NewReplicationGroupRemoveRequest().WithAllowedDatabases(removedDatabases))
			if err := client.ReplicationGroups.AlterSource(ctx, req); err != nil {
				return diag.FromErr(fmt.Errorf("error removing allowed databases for replication group %v err = %w", id.Name(), err))
			}
		}

		var addedDatabases []sdk.AccountObjectIdentifier
		for _, v := range newAllowedDatabases {
			if !slices.Contains(oldAllowedDatabases, v) {
				addedDatabases = append(addedDatabases, v)
			}
		}
		if len(addedDatabases) > 0 {
			req := sdk.NewAlterSourceReplicationGroupRequest(id).WithAdd(*sdk.NewReplicationGroupAddRequest().WithAllowedDatabases(addedDatabases))
			if err := client.ReplicationGroups.AlterSource(ctx, req); err != nil {
				return diag.FromErr(fmt.Errorf("error adding allowed databases for replication group %v err = %w", id.Name(), err))
			}
		}
	}

	if d.HasChange("allowed_shares") {
		o, n := d.GetChange("allowed_shares")
		oas := expandStringList(o.(*schema.Set).List())
		oldAllowedShares := make([]sdk.AccountObjectIdentifier, len(oas))
		for i, v := range oas {
			oldAllowedShares[i] = sdk.NewAccountObjectIdentifier(v)
		}
		nas := expandStringList(n.(*schema.Set).List())
		newAllowedShares := make([]sdk.AccountObjectIdentifier, len(nas))
		for i, v := range nas {
			newAllowedShares[i] = sdk.NewAccountObjectIdentifier(v)
		}

		var removedShares []sdk.AccountObjectIdentifier
		for _, v := range oldAllowedShares {
			if !slices.Contains(newAllowedShares, v) {
				removedShares = append(removedShares, v)
			}
		}
		if len(removedShares) > 0 {
			req := sdk.NewAlterSourceReplicationGroupRequest(id).WithRemove(*sdk.NewReplicationGroupRemoveRequest().WithAllowedShares(removedShares))
			if err := client.ReplicationGroups.AlterSource(ctx, req); err != nil {
				return diag.FromErr(fmt.Errorf("error removing allowed shares for replication group %v err = %w", id.Name(), err))
			}
		}

		var addedShares []sdk.AccountObjectIdentifier
		for _, v := range newAllowedShares {
			if !slices.Contains(oldAllowedShares, v) {
				addedShares = append(addedShares, v)
			}
		}
		if len(addedShares) > 0 {
			req := sdk.NewAlterSourceReplicationGroupRequest(id).WithAdd(*sdk.NewReplicationGroupAddRequest().WithAllowedShares(addedShares))
			if err := client.ReplicationGroups.AlterSource(ctx, req); err != nil {
				return diag.FromErr(fmt.Errorf("error adding allowed shares for replication group %v err = %w", id.Name(), err))
			}
		}
	}

	if d.HasChange("allowed_accounts") {
		o, n := d.GetChange("allowed_accounts")
		oaa := expandStringList(o.(*schema.Set).List())
		oldAllowedAccounts := make([]sdk.AccountIdentifier, len(oaa))
		for i, v := range oaa {
			parts := strings.Split(v, ".")
			oldAllowedAccounts[i] = sdk.NewAccountIdentifier(parts[0], parts[1])
		}
		naa := expandStringList(n.(*schema.Set).List())
		newAllowedAccounts := make([]sdk.AccountIdentifier, len(naa))
		for i, v := range naa {
			parts := strings.Split(v, ".")
			newAllowedAccounts[i] = sdk.NewAccountIdentifier(parts[0], parts[1])
		}

		var removedAccounts []sdk.AccountIdentifier
		for _, v := range oldAllowedAccounts {
			if !slices.Contains(newAllowedAccounts, v) {
				removedAccounts = append(removedAccounts, v)
			}
		}
		if len(removedAccounts) > 0 {
			req := sdk.NewAlterSourceReplicationGroupRequest(id).WithRemove(*sdk.NewReplicationGroupRemoveRequest().WithAllowedAccounts(removedAccounts))
			if err := client.ReplicationGroups.AlterSource(ctx, req); err != nil {
				return diag.FromErr(fmt.Errorf("error removing allowed accounts for replication group %v err = %w", id.Name(), err))
			}
		}

		var addedAccounts []sdk.AccountIdentifier
		for _, v := range newAllowedAccounts {
			if !slices.Contains(oldAllowedAccounts, v) {
				addedAccounts = append(addedAccounts, v)
			}
		}
		if len(addedAccounts) > 0 {
			addReq := sdk.NewReplicationGroupAddRequest().WithAllowedAccounts(addedAccounts)
			if d.Get("ignore_edition_check").(bool) {
				addReq.WithIgnoreEditionCheck(true)
			}
			req := sdk.NewAlterSourceReplicationGroupRequest(id).WithAdd(*addReq)
			if err := client.ReplicationGroups.AlterSource(ctx, req); err != nil {
				return diag.FromErr(fmt.Errorf("error adding allowed accounts for replication group %v err = %w", id.Name(), err))
			}
		}
	}

	return ReadReplicationGroup(ctx, d, meta)
}
