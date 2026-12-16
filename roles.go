package permission

import (
	"context"
	"fmt"
	"net/http"
	"slices"

	"go.laravel.com/db"
	"go.laravel.com/model"
)

// NotFoundError reports a role or permission name that doesn't exist. It
// responds with a 404 when a handler passes it to web.Fail.
type NotFoundError struct {
	// Kind is "role" or "permission".
	Kind string
	// Names are the names that don't exist.
	Names []string
}

func (e *NotFoundError) Error() string {
	return fmt.Sprintf("permission: there is no %s named %q", e.Kind, e.Names)
}

// StatusCode returns 404.
func (e *NotFoundError) StatusCode() int { return http.StatusNotFound }

// CreateRole creates the role named name, or returns it if it already exists.
func CreateRole(ctx context.Context, name string) (Role, error) {
	role, _, err := model.FirstOrCreate[Role](ctx, db.Values{"name": name}, db.Values{})

	return role, err
}

// CreatePermission creates the permission named name, or returns it if it
// already exists.
func CreatePermission(ctx context.Context, name string) (Permission, error) {
	permission, _, err := model.FirstOrCreate[Permission](ctx, db.Values{"name": name}, db.Values{})

	return permission, err
}

// FindRole returns the role named name, or a [*NotFoundError].
func FindRole(ctx context.Context, name string) (Role, error) {
	role, err := model.Query[Role]().WhereEq("name", name).First(ctx)
	if db.IsNotFound(err) {
		return Role{}, &NotFoundError{Kind: "role", Names: []string{name}}
	}

	return role, err
}

// FindPermission returns the permission named name, or a [*NotFoundError].
func FindPermission(ctx context.Context, name string) (Permission, error) {
	permission, err := model.Query[Permission]().WhereEq("name", name).First(ctx)
	if db.IsNotFound(err) {
		return Permission{}, &NotFoundError{Kind: "permission", Names: []string{name}}
	}

	return permission, err
}

// DeleteRole deletes the role named name and takes it away from every model
// that holds it. Deleting a role that doesn't exist does nothing.
func DeleteRole(ctx context.Context, name string) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		ids := model.Query[Role]().WhereEq("name", name).Select("id")
		if _, err := db.Table("role_has_permissions").WhereIn("role_id", ids).Delete(ctx); err != nil {
			return err
		}
		if _, err := db.Table("model_has_roles").WhereIn("role_id", ids).Delete(ctx); err != nil {
			return err
		}
		_, err := db.Table("roles").WhereEq("name", name).Delete(ctx)

		return err
	})
}

// DeletePermission deletes the permission named name and takes it away from
// every role and model that holds it. Deleting a permission that doesn't
// exist does nothing.
func DeletePermission(ctx context.Context, name string) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		ids := model.Query[Permission]().WhereEq("name", name).Select("id")
		if _, err := db.Table("role_has_permissions").WhereIn("permission_id", ids).Delete(ctx); err != nil {
			return err
		}
		if _, err := db.Table("model_has_permissions").WhereIn("permission_id", ids).Delete(ctx); err != nil {
			return err
		}
		_, err := db.Table("permissions").WhereEq("name", name).Delete(ctx)

		return err
	})
}

// GivePermissionToRole grants permissions to the role named role. The role
// and every permission must exist.
func GivePermissionToRole(ctx context.Context, role string, permissions ...string) error {
	r, err := FindRole(ctx, role)
	if err != nil {
		return err
	}
	ids, err := permissionIDs(ctx, permissions)
	if err != nil {
		return err
	}

	return giveRolePermissions(ctx, r.ID, ids)
}

// RevokePermissionFromRole takes permissions away from the role named role.
func RevokePermissionFromRole(ctx context.Context, role string, permissions ...string) error {
	r, err := FindRole(ctx, role)
	if err != nil {
		return err
	}
	_, err = db.Table("role_has_permissions").
		WhereEq("role_id", r.ID).
		WhereIn("permission_id", model.Query[Permission]().WhereIn("name", permissions).Select("id")).
		Delete(ctx)

	return err
}

// SyncRolePermissions makes permissions the only permissions of the role
// named role.
func SyncRolePermissions(ctx context.Context, role string, permissions ...string) error {
	r, err := FindRole(ctx, role)
	if err != nil {
		return err
	}
	ids, err := permissionIDs(ctx, permissions)
	if err != nil {
		return err
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := db.Table("role_has_permissions").WhereEq("role_id", r.ID).Delete(ctx); err != nil {
			return err
		}

		return giveRolePermissions(ctx, r.ID, ids)
	})
}

// RolePermissions returns the names of the permissions the role named role
// grants, ordered by name.
func RolePermissions(ctx context.Context, role string) ([]string, error) {
	return db.Table("permissions").
		Join("role_has_permissions", "role_has_permissions.permission_id", "=", "permissions.id").
		Join("roles", "roles.id", "=", "role_has_permissions.role_id").
		WhereEq("roles.name", role).
		OrderBy("permissions.name").
		Pluck[string](ctx, "permissions.name")
}

func giveRolePermissions(ctx context.Context, roleID int64, permissionIDs []int64) error {
	if len(permissionIDs) == 0 {
		return nil
	}
	rows := make([]db.Values, len(permissionIDs))
	for i, id := range permissionIDs {
		rows[i] = db.Values{"role_id": roleID, "permission_id": id}
	}
	_, err := db.Table("role_has_permissions").InsertOrIgnore(ctx, rows...)

	return err
}

// roleIDs returns the IDs of the roles named names, or a [*NotFoundError]
// listing the names that don't exist.
func roleIDs(ctx context.Context, names []string) ([]int64, error) {
	return idsOf(ctx, "role", names)
}

// permissionIDs returns the IDs of the permissions named names, or a
// [*NotFoundError] listing the names that don't exist.
func permissionIDs(ctx context.Context, names []string) ([]int64, error) {
	return idsOf(ctx, "permission", names)
}

func idsOf(ctx context.Context, kind string, names []string) ([]int64, error) {
	names = unique(names)
	if len(names) == 0 {
		return nil, nil
	}

	type row struct {
		ID   int64
		Name string
	}
	table := "roles"
	if kind == "permission" {
		table = "permissions"
	}
	found, err := db.Table(table).Select("id", "name").WhereIn("name", names).Get[row](ctx)
	if err != nil {
		return nil, err
	}

	ids := make([]int64, 0, len(found))
	for _, r := range found {
		ids = append(ids, r.ID)
	}
	if len(found) < len(names) {
		var missing []string
		for _, name := range names {
			if !slices.ContainsFunc(found, func(r row) bool { return r.Name == name }) {
				missing = append(missing, name)
			}
		}

		return nil, &NotFoundError{Kind: kind, Names: missing}
	}

	return ids, nil
}

func unique(names []string) []string {
	out := slices.Clone(names)
	slices.Sort(out)

	return slices.Compact(out)
}
