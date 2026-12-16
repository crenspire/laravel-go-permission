package permission

import (
	"go.laravel.com/db"
	"go.laravel.com/model"
)

// WithRole is a query scope that keeps the models holding at least one of
// roles:
//
//	editors, err := model.Query[models.User]().Scope(permission.WithRole[models.User]("editor")).Get(r)
//
// It matches on the model's id column.
func WithRole[M any](roles ...string) func(q *model.Builder[M]) *model.Builder[M] {
	return func(q *model.Builder[M]) *model.Builder[M] {
		return q.WhereIn("id", holdersOfRoles[M](roles))
	}
}

// WithoutRole is a query scope that keeps the models holding none of roles.
func WithoutRole[M any](roles ...string) func(q *model.Builder[M]) *model.Builder[M] {
	return func(q *model.Builder[M]) *model.Builder[M] {
		return q.WhereNotIn("id", holdersOfRoles[M](roles))
	}
}

// WithPermission is a query scope that keeps the models holding at least one
// of permissions, directly or through a role. It matches permission names
// exactly: wildcard grants and the super admin role aren't considered.
func WithPermission[M any](permissions ...string) func(q *model.Builder[M]) *model.Builder[M] {
	return func(q *model.Builder[M]) *model.Builder[M] {
		typ := model.MorphName[M]()
		direct := db.Table("model_has_permissions").
			Join("permissions", "permissions.id", "=", "model_has_permissions.permission_id").
			WhereEq("model_has_permissions.model_type", typ).
			WhereIn("permissions.name", permissions).
			Select("model_has_permissions.model_id")
		viaRoles := db.Table("model_has_roles").
			Join("role_has_permissions", "role_has_permissions.role_id", "=", "model_has_roles.role_id").
			Join("permissions", "permissions.id", "=", "role_has_permissions.permission_id").
			WhereEq("model_has_roles.model_type", typ).
			WhereIn("permissions.name", permissions).
			Select("model_has_roles.model_id")

		return q.WhereIn("id", direct.Union(viaRoles))
	}
}

func holdersOfRoles[M any](roles []string) *db.Query {
	return db.Table("model_has_roles").
		Join("roles", "roles.id", "=", "model_has_roles.role_id").
		WhereEq("model_has_roles.model_type", model.MorphName[M]()).
		WhereIn("roles.name", roles).
		Select("model_has_roles.model_id")
}
