package permission

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"
)

// AssignRole gives m the roles named roles. Every role must exist, and roles
// that m already holds are left as they are:
//
//	err := permission.AssignRole(r, &user, "editor")
func AssignRole[M any](ctx context.Context, m *M, roles ...string) error {
	ids, err := roleIDs(ctx, roles)
	if err != nil {
		return err
	}

	return attach(ctx, "model_has_roles", "role_id", subjectOf(m), ids)
}

// RemoveRole takes the roles named roles away from m.
func RemoveRole[M any](ctx context.Context, m *M, roles ...string) error {
	_, err := pivot("model_has_roles", subjectOf(m)).
		WhereIn("role_id", model.Query[Role]().WhereIn("name", roles).Select("id")).
		Delete(ctx)

	return err
}

// SyncRoles makes roles the only roles m holds. Calling it with no roles
// takes every role away from m.
func SyncRoles[M any](ctx context.Context, m *M, roles ...string) error {
	ids, err := roleIDs(ctx, roles)
	if err != nil {
		return err
	}
	s := subjectOf(m)

	return db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := pivot("model_has_roles", s).Delete(ctx); err != nil {
			return err
		}

		return attach(ctx, "model_has_roles", "role_id", s, ids)
	})
}

// GivePermissionTo gives m the permissions named permissions directly,
// whatever roles it holds. Every permission must exist.
func GivePermissionTo[M any](ctx context.Context, m *M, permissions ...string) error {
	ids, err := permissionIDs(ctx, permissions)
	if err != nil {
		return err
	}

	return attach(ctx, "model_has_permissions", "permission_id", subjectOf(m), ids)
}

// RevokePermissionTo takes away permissions that m was given directly. It
// doesn't change m's roles, so m keeps any of the permissions its roles
// grant.
func RevokePermissionTo[M any](ctx context.Context, m *M, permissions ...string) error {
	_, err := pivot("model_has_permissions", subjectOf(m)).
		WhereIn("permission_id", model.Query[Permission]().WhereIn("name", permissions).Select("id")).
		Delete(ctx)

	return err
}

// SyncPermissions makes permissions the only permissions m is given
// directly.
func SyncPermissions[M any](ctx context.Context, m *M, permissions ...string) error {
	ids, err := permissionIDs(ctx, permissions)
	if err != nil {
		return err
	}
	s := subjectOf(m)

	return db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := pivot("model_has_permissions", s).Delete(ctx); err != nil {
			return err
		}

		return attach(ctx, "model_has_permissions", "permission_id", s, ids)
	})
}

// Forget takes every role and direct permission away from m. Call it when
// you delete a model that holds roles, for example from the model's
// deleting hook, since the pivot tables can't hold a foreign key to every
// model type.
func Forget[M any](ctx context.Context, m *M) error {
	s := subjectOf(m)

	return db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := pivot("model_has_roles", s).Delete(ctx); err != nil {
			return err
		}
		_, err := pivot("model_has_permissions", s).Delete(ctx)

		return err
	})
}

// pivot returns a query of table's rows that belong to s.
func pivot(table string, s subject) *db.Query {
	return db.Table(table).WhereEq("model_type", s.typ).WhereEq("model_id", s.key)
}

func attach(ctx context.Context, table, column string, s subject, ids []int64) error {
	if len(ids) == 0 {
		return nil
	}
	rows := make([]db.Values, len(ids))
	for i, id := range ids {
		rows[i] = db.Values{column: id, "model_type": s.typ, "model_id": s.key}
	}
	_, err := db.Table(table).InsertOrIgnore(ctx, rows...)

	return err
}
