package permission

import (
	"context"
	"time"

	"go.laravel.com/model"
)

// Role is a named group of permissions, stored in the roles table.
type Role struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// TableName returns roles.
func (Role) TableName() string { return "roles" }

// Permission is a named ability, such as posts.update, stored in the
// permissions table.
type Permission struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// TableName returns permissions.
func (Permission) TableName() string { return "permissions" }

// subject is the polymorphic reference to a model that holds roles or
// permissions: its morph name and primary key.
type subject struct {
	typ string
	key any
}

func subjectOf[M any](m *M) subject {
	return subject{typ: model.MorphName[M](), key: model.Keys([]M{*m})[0]}
}

// AllRoles returns every role, ordered by name.
func AllRoles(ctx context.Context) ([]Role, error) {
	return model.Query[Role]().OrderBy("name").Get(ctx)
}

// AllPermissions returns every permission, ordered by name.
func AllPermissions(ctx context.Context) ([]Permission, error) {
	return model.Query[Permission]().OrderBy("name").Get(ctx)
}
