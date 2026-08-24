package sdk

import (
	"errors"
	"testing"
)

func TestReplicationGroupsCreate(t *testing.T) {
	t.Run("complete", func(t *testing.T) {
		opts := &CreateReplicationGroupOptions{
			IfNotExists: Bool(true),
			name:        NewAccountObjectIdentifier("rg1"),
			ObjectTypes: []PluralObjectType{
				PluralObjectTypeShares,
				PluralObjectTypeDatabases,
			},
			AllowedDatabases: []AccountObjectIdentifier{
				NewAccountObjectIdentifier("db1"),
			},
			AllowedShares: []AccountObjectIdentifier{
				NewAccountObjectIdentifier("share1"),
			},
			AllowedAccounts: []AccountIdentifier{
				NewAccountIdentifier("MY_ORG", "MY_ACCOUNT"),
			},
			IgnoreEditionCheck:  Bool(true),
			ReplicationSchedule: String("10 MINUTE"),
		}
		assertOptsValidAndSQLEquals(t, opts, `CREATE REPLICATION GROUP IF NOT EXISTS "rg1" OBJECT_TYPES = SHARES, DATABASES ALLOWED_DATABASES = "db1" ALLOWED_SHARES = "share1" ALLOWED_ACCOUNTS = "MY_ORG"."MY_ACCOUNT" IGNORE EDITION CHECK REPLICATION_SCHEDULE = '10 MINUTE'`)
	})

	t.Run("minimal", func(t *testing.T) {
		opts := &CreateReplicationGroupOptions{
			IfNotExists: Bool(true),
			name:        NewAccountObjectIdentifier("rg1"),
			ObjectTypes: []PluralObjectType{
				PluralObjectTypeRoles,
			},
			AllowedAccounts: []AccountIdentifier{
				NewAccountIdentifier("MY_ORG", "MY_ACCOUNT"),
			},
		}
		assertOptsValidAndSQLEquals(t, opts, `CREATE REPLICATION GROUP IF NOT EXISTS "rg1" OBJECT_TYPES = ROLES ALLOWED_ACCOUNTS = "MY_ORG"."MY_ACCOUNT"`)
	})

	t.Run("validate: invalid identifier", func(t *testing.T) {
		opts := &CreateReplicationGroupOptions{
			name: emptyAccountObjectIdentifier,
		}
		assertOptsInvalidJoinedErrors(t, opts, ErrInvalidObjectIdentifier)
	})
}

func TestReplicationGroupsCreateSecondary(t *testing.T) {
	opts := &CreateSecondaryReplicationGroupOptions{
		IfNotExists:             Bool(true),
		name:                    NewAccountObjectIdentifier("rg1"),
		PrimaryReplicationGroup: NewExternalObjectIdentifierFromFullyQualifiedName("myorg.myaccount.rg1"),
	}
	assertOptsValidAndSQLEquals(t, opts, `CREATE REPLICATION GROUP IF NOT EXISTS "rg1" AS REPLICA OF "myorg"."myaccount"."rg1"`)
}

func TestReplicationGroupsAlterSource(t *testing.T) {
	id := NewAccountObjectIdentifier("rg1")

	t.Run("validate: no alter action", func(t *testing.T) {
		opts := &AlterSourceReplicationGroupOptions{
			name: id,
		}
		assertOptsInvalidJoinedErrors(t, opts, errExactlyOneOf("AlterSourceReplicationGroupOptions", "RenameTo", "Set", "Unset", "Add", "Move", "Remove"))
	})

	t.Run("validate: empty unset", func(t *testing.T) {
		opts := &AlterSourceReplicationGroupOptions{
			name:  id,
			Unset: &ReplicationGroupUnset{},
		}
		assertOptsInvalidJoinedErrors(t, opts, errAtLeastOneOf("AlterSourceReplicationGroupOptions.Unset", "ReplicationSchedule"))
	})

	t.Run("unset replication schedule", func(t *testing.T) {
		opts := &AlterSourceReplicationGroupOptions{
			name: id,
			Unset: &ReplicationGroupUnset{
				ReplicationSchedule: Bool(true),
			},
		}
		assertOptsValidAndSQLEquals(t, opts, `ALTER REPLICATION GROUP "rg1" UNSET REPLICATION_SCHEDULE`)
	})

	t.Run("rename", func(t *testing.T) {
		opts := &AlterSourceReplicationGroupOptions{
			name:     id,
			RenameTo: Pointer(NewAccountObjectIdentifier("myrg1")),
		}
		assertOptsValidAndSQLEquals(t, opts, `ALTER REPLICATION GROUP "rg1" RENAME TO "myrg1"`)
	})

	t.Run("set object types and replication schedule", func(t *testing.T) {
		opts := &AlterSourceReplicationGroupOptions{
			name: id,
			Set: &ReplicationGroupSet{
				ObjectTypes:         []PluralObjectType{PluralObjectTypeShares},
				ReplicationSchedule: String("10 MINUTE"),
			},
		}
		assertOptsValidAndSQLEquals(t, opts, `ALTER REPLICATION GROUP "rg1" SET OBJECT_TYPES = SHARES REPLICATION_SCHEDULE = '10 MINUTE'`)
	})

	t.Run("validate: set integration types without INTEGRATIONS object type", func(t *testing.T) {
		opts := &AlterSourceReplicationGroupOptions{
			name: id,
			Set: &ReplicationGroupSet{
				ObjectTypes:             []PluralObjectType{PluralObjectTypeShares},
				AllowedIntegrationTypes: []IntegrationType{IntegrationTypeSecurityIntegrations},
			},
		}
		assertOptsInvalidJoinedErrors(t, opts, errors.New("INTEGRATIONS must be set in OBJECT_TYPES when setting allowed integration types"))
	})

	t.Run("add database account object", func(t *testing.T) {
		opts := &AlterSourceReplicationGroupOptions{
			name: id,
			Add: &ReplicationGroupAdd{
				AllowedDatabases: []AccountObjectIdentifier{
					NewAccountObjectIdentifier("db1"),
				},
			},
		}
		assertOptsValidAndSQLEquals(t, opts, `ALTER REPLICATION GROUP "rg1" ADD "db1" TO ALLOWED_DATABASES`)
	})

	t.Run("remove database account object", func(t *testing.T) {
		opts := &AlterSourceReplicationGroupOptions{
			name: id,
			Remove: &ReplicationGroupRemove{
				AllowedDatabases: []AccountObjectIdentifier{
					NewAccountObjectIdentifier("db1"),
				},
			},
		}
		assertOptsValidAndSQLEquals(t, opts, `ALTER REPLICATION GROUP "rg1" REMOVE "db1" FROM ALLOWED_DATABASES`)
	})

	t.Run("add allowed accounts", func(t *testing.T) {
		opts := &AlterSourceReplicationGroupOptions{
			name: id,
			Add: &ReplicationGroupAdd{
				AllowedAccounts: []AccountIdentifier{
					NewAccountIdentifier("MY_ORG", "MY_ACCOUNT"),
				},
			},
		}
		assertOptsValidAndSQLEquals(t, opts, `ALTER REPLICATION GROUP "rg1" ADD "MY_ORG"."MY_ACCOUNT" TO ALLOWED_ACCOUNTS`)
	})

	t.Run("add allowed accounts with ignore edition check", func(t *testing.T) {
		opts := &AlterSourceReplicationGroupOptions{
			name: id,
			Add: &ReplicationGroupAdd{
				AllowedAccounts: []AccountIdentifier{
					NewAccountIdentifier("MY_ORG", "MY_ACCOUNT"),
				},
				IgnoreEditionCheck: Bool(true),
			},
		}
		assertOptsValidAndSQLEquals(t, opts, `ALTER REPLICATION GROUP "rg1" ADD "MY_ORG"."MY_ACCOUNT" TO ALLOWED_ACCOUNTS IGNORE EDITION CHECK`)
	})

	t.Run("remove allowed accounts", func(t *testing.T) {
		opts := &AlterSourceReplicationGroupOptions{
			name: id,
			Remove: &ReplicationGroupRemove{
				AllowedAccounts: []AccountIdentifier{
					NewAccountIdentifier("MY_ORG", "MY_ACCOUNT"),
				},
			},
		}
		assertOptsValidAndSQLEquals(t, opts, `ALTER REPLICATION GROUP "rg1" REMOVE "MY_ORG"."MY_ACCOUNT" FROM ALLOWED_ACCOUNTS`)
	})

	t.Run("add share account object", func(t *testing.T) {
		opts := &AlterSourceReplicationGroupOptions{
			name: id,
			Add: &ReplicationGroupAdd{
				AllowedShares: []AccountObjectIdentifier{
					NewAccountObjectIdentifier("share1"),
				},
			},
		}
		assertOptsValidAndSQLEquals(t, opts, `ALTER REPLICATION GROUP "rg1" ADD "share1" TO ALLOWED_SHARES`)
	})

	t.Run("remove share account object", func(t *testing.T) {
		opts := &AlterSourceReplicationGroupOptions{
			name: id,
			Remove: &ReplicationGroupRemove{
				AllowedShares: []AccountObjectIdentifier{
					NewAccountObjectIdentifier("share1"),
				},
			},
		}
		assertOptsValidAndSQLEquals(t, opts, `ALTER REPLICATION GROUP "rg1" REMOVE "share1" FROM ALLOWED_SHARES`)
	})

	t.Run("move shares to another replication group", func(t *testing.T) {
		opts := &AlterSourceReplicationGroupOptions{
			name: id,
			Move: &ReplicationGroupMove{
				Shares: []AccountObjectIdentifier{
					NewAccountObjectIdentifier("share1"),
				},
				To: NewAccountObjectIdentifier("rg2"),
			},
		}
		assertOptsValidAndSQLEquals(t, opts, `ALTER REPLICATION GROUP "rg1" MOVE SHARES "share1" TO REPLICATION GROUP "rg2"`)
	})

	t.Run("move databases to another replication group", func(t *testing.T) {
		opts := &AlterSourceReplicationGroupOptions{
			name: id,
			Move: &ReplicationGroupMove{
				Databases: []AccountObjectIdentifier{
					NewAccountObjectIdentifier("db1"),
				},
				To: NewAccountObjectIdentifier("rg2"),
			},
		}
		assertOptsValidAndSQLEquals(t, opts, `ALTER REPLICATION GROUP "rg1" MOVE DATABASES "db1" TO REPLICATION GROUP "rg2"`)
	})
}

func TestReplicationGroupsAlterTarget(t *testing.T) {
	id := NewAccountObjectIdentifier("rg1")

	t.Run("validate: no alter action", func(t *testing.T) {
		opts := &AlterTargetReplicationGroupOptions{
			name: id,
		}
		assertOptsInvalidJoinedErrors(t, opts, errExactlyOneOf("AlterTargetReplicationGroupOptions", "Refresh", "Suspend", "Resume"))
	})

	t.Run("refresh", func(t *testing.T) {
		opts := &AlterTargetReplicationGroupOptions{
			name:    id,
			Refresh: Bool(true),
		}
		assertOptsValidAndSQLEquals(t, opts, `ALTER REPLICATION GROUP "rg1" REFRESH`)
	})

	t.Run("suspend", func(t *testing.T) {
		opts := &AlterTargetReplicationGroupOptions{
			name:    id,
			Suspend: Bool(true),
		}
		assertOptsValidAndSQLEquals(t, opts, `ALTER REPLICATION GROUP "rg1" SUSPEND`)
	})

	t.Run("resume", func(t *testing.T) {
		opts := &AlterTargetReplicationGroupOptions{
			name:   id,
			Resume: Bool(true),
		}
		assertOptsValidAndSQLEquals(t, opts, `ALTER REPLICATION GROUP "rg1" RESUME`)
	})
}

func TestReplicationGroupsDrop(t *testing.T) {
	t.Run("only name", func(t *testing.T) {
		opts := &DropReplicationGroupOptions{
			name: NewAccountObjectIdentifier("rg1"),
		}
		assertOptsValidAndSQLEquals(t, opts, `DROP REPLICATION GROUP "rg1"`)
	})

	t.Run("with IfExists", func(t *testing.T) {
		opts := &DropReplicationGroupOptions{
			name:     NewAccountObjectIdentifier("rg1"),
			IfExists: Bool(true),
		}
		assertOptsValidAndSQLEquals(t, opts, `DROP REPLICATION GROUP IF EXISTS "rg1"`)
	})
}

func TestReplicationGroupsShow(t *testing.T) {
	t.Run("without show options", func(t *testing.T) {
		opts := &ShowReplicationGroupOptions{}
		assertOptsValidAndSQLEquals(t, opts, `SHOW REPLICATION GROUPS`)
	})

	t.Run("with show options", func(t *testing.T) {
		opts := &ShowReplicationGroupOptions{
			InAccount: NewAccountIdentifierFromAccountLocator("abcd123"),
		}
		assertOptsValidAndSQLEquals(t, opts, `SHOW REPLICATION GROUPS IN ACCOUNT "abcd123"`)
	})
}

func TestReplicationGroupsShowDatabases(t *testing.T) {
	opts := &ShowReplicationGroupDatabasesReplicationGroupOptions{
		In: NewAccountObjectIdentifier("rg1"),
	}
	assertOptsValidAndSQLEquals(t, opts, `SHOW DATABASES IN REPLICATION GROUP "rg1"`)
}

func TestReplicationGroupsShowShares(t *testing.T) {
	opts := &ShowReplicationGroupSharesReplicationGroupOptions{
		In: NewAccountObjectIdentifier("rg1"),
	}
	assertOptsValidAndSQLEquals(t, opts, `SHOW SHARES IN REPLICATION GROUP "rg1"`)
}
