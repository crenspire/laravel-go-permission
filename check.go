package permission

import (
	"context"
	"slices"
	"strings"

	"go.laravel.com/db"
)

// RolesOf returns the names of the roles m holds, ordered by name.
func RolesOf[M any](ctx context.Context, m *M) ([]string, error) {
	s := subjectOf(m)

	return db.Table("roles").
		Join("model_has_roles", "model_has_roles.role_id", "=", "roles.id").
		WhereEq("model_has_roles.model_type", s.typ).
		WhereEq("model_has_roles.model_id", s.key).
		OrderBy("roles.name").
		Pluck[string](ctx, "roles.name")
}

// DirectPermissionsOf returns the names of the permissions m was given
// directly, ordered by name.
func DirectPermissionsOf[M any](ctx context.Context, m *M) ([]string, error) {
	s := subjectOf(m)

	return db.Table("permissions").
		Join("model_has_permissions", "model_has_permissions.permission_id", "=", "permissions.id").
		WhereEq("model_has_permissions.model_type", s.typ).
		WhereEq("model_has_permissions.model_id", s.key).
		OrderBy("permissions.name").
		Pluck[string](ctx, "permissions.name")
}

// PermissionsOf returns the names of every permission m holds, directly or
// through its roles, ordered by name. Wildcard permissions such as posts.*
// appear as granted, not expanded.
func PermissionsOf[M any](ctx context.Context, m *M) ([]string, error) {
	direct, err := DirectPermissionsOf(ctx, m)
	if err != nil {
		return nil, err
	}

	s := subjectOf(m)
	viaRoles, err := db.Table("permissions").
		Join("role_has_permissions", "role_has_permissions.permission_id", "=", "permissions.id").
		Join("model_has_roles", "model_has_roles.role_id", "=", "role_has_permissions.role_id").
		WhereEq("model_has_roles.model_type", s.typ).
		WhereEq("model_has_roles.model_id", s.key).
		Pluck[string](ctx, "permissions.name")
	if err != nil {
		return nil, err
	}

	return unique(slices.Concat(direct, viaRoles)), nil
}

// HasRole reports whether m holds the role named role.
func HasRole[M any](ctx context.Context, m *M, role string) (bool, error) {
	return HasAnyRole(ctx, m, role)
}

// HasAnyRole reports whether m holds at least one of roles.
func HasAnyRole[M any](ctx context.Context, m *M, roles ...string) (bool, error) {
	held, err := RolesOf(ctx, m)
	if err != nil {
		return false, err
	}

	return slices.ContainsFunc(roles, func(role string) bool { return slices.Contains(held, role) }), nil
}

// HasAllRoles reports whether m holds every one of roles.
func HasAllRoles[M any](ctx context.Context, m *M, roles ...string) (bool, error) {
	held, err := RolesOf(ctx, m)
	if err != nil {
		return false, err
	}
	for _, role := range roles {
		if !slices.Contains(held, role) {
			return false, nil
		}
	}

	return true, nil
}

// HasPermissionTo reports whether m holds permission, directly or through a
// role. With wildcards on, a granted posts.* or * also matches. A holder of
// the super admin role passes every check.
func HasPermissionTo[M any](ctx context.Context, m *M, permission string) (bool, error) {
	return HasAnyPermission(ctx, m, permission)
}

// HasAnyPermission reports whether m holds at least one of permissions.
func HasAnyPermission[M any](ctx context.Context, m *M, permissions ...string) (bool, error) {
	g, err := grantsOf(ctx, m)
	if err != nil {
		return false, err
	}

	return slices.ContainsFunc(permissions, g.allows), nil
}

// HasAllPermissions reports whether m holds every one of permissions.
func HasAllPermissions[M any](ctx context.Context, m *M, permissions ...string) (bool, error) {
	g, err := grantsOf(ctx, m)
	if err != nil {
		return false, err
	}
	for _, permission := range permissions {
		if !g.allows(permission) {
			return false, nil
		}
	}

	return true, nil
}

// grants are what a model may do: its permissions, and whether it is a
// super admin.
type grants struct {
	superAdmin  bool
	wildcards   bool
	permissions []string
}

func grantsOf[M any](ctx context.Context, m *M) (grants, error) {
	cfg := From(ctx).Config()
	g := grants{wildcards: cfg.Wildcards}

	if cfg.SuperAdminRole != "" {
		super, err := HasRole(ctx, m, cfg.SuperAdminRole)
		if err != nil {
			return g, err
		}
		if super {
			g.superAdmin = true

			return g, nil
		}
	}

	permissions, err := PermissionsOf(ctx, m)
	if err != nil {
		return g, err
	}
	g.permissions = permissions

	return g, nil
}

func (g grants) allows(permission string) bool {
	if g.superAdmin {
		return true
	}
	if !g.wildcards {
		_, found := slices.BinarySearch(g.permissions, permission)

		return found
	}

	return slices.ContainsFunc(g.permissions, func(granted string) bool {
		return Matches(granted, permission)
	})
}

// Matches reports whether the granted permission covers permission. Names
// are split into parts at dots. A * part matches any one part, and a final
// * matches every remaining part, so posts.* covers posts.update and
// posts.comments.delete, *.view covers posts.view, and * covers everything:
//
//	permission.Matches("posts.*", "posts.update") // true
//	permission.Matches("posts.update", "posts.delete") // false
func Matches(granted, permission string) bool {
	if granted == permission {
		return true
	}

	want := strings.Split(permission, ".")
	have := strings.Split(granted, ".")
	for i, part := range have {
		if part == "*" && i == len(have)-1 {
			return len(want) >= len(have)
		}
		if i >= len(want) || (part != "*" && part != want[i]) {
			return false
		}
	}

	return len(have) == len(want)
}
