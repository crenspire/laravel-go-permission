// Package migrations creates the tables that store roles and permissions.
package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// For returns the package's migrations, with the model_id columns of the
// pivot tables created as keyType ("int", "uuid", or "string").
func For(keyType string) []db.Migration {
	return []db.Migration{
		{Name: "2026_12_03_000001_create_permission_tables", Run: createPermissionTables(keyType)},
	}
}

func createPermissionTables(keyType string) func(ctx context.Context) error {
	return func(ctx context.Context) error {
		err := schema.Create(ctx, "permissions", func(table *schema.Blueprint) {
			table.ID()
			table.String("name").Unique()
			table.Timestamps()
		})
		if err != nil {
			return err
		}

		err = schema.Create(ctx, "roles", func(table *schema.Blueprint) {
			table.ID()
			table.String("name").Unique()
			table.Timestamps()
		})
		if err != nil {
			return err
		}

		err = schema.Create(ctx, "role_has_permissions", func(table *schema.Blueprint) {
			table.ForeignID("permission_id").Constrained().CascadeOnDelete()
			table.ForeignID("role_id").Constrained().CascadeOnDelete()
			table.Primary("permission_id", "role_id")
			table.Index("role_id")
		})
		if err != nil {
			return err
		}

		err = schema.Create(ctx, "model_has_roles", func(table *schema.Blueprint) {
			table.ForeignID("role_id").Constrained().CascadeOnDelete()
			table.String("model_type")
			modelKey(table, keyType)
			table.Primary("role_id", "model_type", "model_id")
			table.Index("model_id", "model_type")
		})
		if err != nil {
			return err
		}

		return schema.Create(ctx, "model_has_permissions", func(table *schema.Blueprint) {
			table.ForeignID("permission_id").Constrained().CascadeOnDelete()
			table.String("model_type")
			modelKey(table, keyType)
			table.Primary("permission_id", "model_type", "model_id")
			table.Index("model_id", "model_type")
		})
	}
}

func modelKey(table *schema.Blueprint, keyType string) {
	switch keyType {
	case "uuid":
		table.UUID("model_id")
	case "string":
		table.String("model_id")
	default:
		table.BigInteger("model_id")
	}
}
